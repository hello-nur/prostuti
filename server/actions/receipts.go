package actions

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
	"app/settings"
)

// NewReceipt is money that arrived.
type NewReceipt struct {
	TrxID  string
	Poisha int64
	Sender string
}

const takaAmount = `(\d{1,3}(?:,\d{2,3})+(?:\.\d{1,2})?|\d+(?:\.\d{1,2})?)`

var (
	// The payer writes the reference, so only what stands before it says what arrived.
	smsRef      = regexp.MustCompile(`(?i)\bref(?:erence)?\b\s*[:.]?`)
	smsArrived  = regexp.MustCompile(`(?i)\b(?:received|cash in|credited|deposited)\b`)
	smsLeft     = regexp.MustCompile(`(?i)\b(?:debited|cash out|withdrawn)\b`)
	smsAmount   = regexp.MustCompile(`(?i)(?:tk|bdt)\.?\s*` + takaAmount)
	smsSender   = regexp.MustCompile(`(?i)(?:from|sender)\s*:?\s*(?:a/c\s*:?\s*)?(\+?[\dxX*]{8,16})`)
	smsTrx      = regexp.MustCompile(`(?i)\b(?:trx|txn|transaction)\s*(?:id|no)?\s*[:.]?\s*([a-z0-9]{6,40})\b`)
	receiptLine = regexp.MustCompile(`^([A-Za-z0-9]{6,40})[\s,;]+(?:(?i:tk|bdt)\.?\s*)?` + takaAmount + `(?:[\s,;]+(.{1,60}))?$`)
	blankLine   = regexp.MustCompile(`\n\s*\n`)
	notDigit    = regexp.MustCompile(`\D`)
)

func poishaOf(amount string) int64 {
	whole, part, _ := strings.Cut(strings.ReplaceAll(amount, ",", ""), ".")
	n, err := strconv.ParseInt(whole+(part + "00")[:2], 10, 64)
	if err != nil {
		return 0
	}

	return n
}

// ReadReceipt reads a message that says money arrived. It knows the messages of bKash, Nagad and Rocket, and those of
// banks that name the amount and a transaction ID.
func ReadReceipt(text string) (NewReceipt, bool) {
	head := text
	if at := smsRef.FindStringIndex(text); at != nil && smsAmount.MatchString(text[:at[0]]) {
		head = text[:at[0]]
	}
	amount := smsAmount.FindStringSubmatch(head)
	ids := smsTrx.FindAllStringSubmatch(text, -1)
	if amount == nil || len(ids) == 0 || !smsArrived.MatchString(head) || smsLeft.MatchString(head) {
		return NewReceipt{}, false
	}
	// The service writes its own ID after the reference.
	in := NewReceipt{TrxID: strings.ToUpper(ids[len(ids)-1][1]), Poisha: poishaOf(amount[1])}
	if sender := smsSender.FindStringSubmatch(head); sender != nil {
		in.Sender = sender[1]
	}

	return in, in.Poisha > 0
}

// readLine reads a message on one line, or a line with a transaction ID, an amount and maybe the sender.
func readLine(line string) (NewReceipt, bool) {
	if in, ok := ReadReceipt(line); ok {
		return in, true
	}
	m := receiptLine.FindStringSubmatch(line)
	if m == nil {
		return NewReceipt{}, false
	}
	in := NewReceipt{TrxID: strings.ToUpper(m[1]), Poisha: poishaOf(m[2]), Sender: strings.TrimSpace(m[3])}

	return in, in.Poisha > 0
}

// ReadPasted reads what staff paste: whole messages with an empty line between them, or one line for each payment with
// the transaction ID, the amount and, if they like, the sender. bad is the first piece it could not read.
func ReadPasted(text string) (found []NewReceipt, bad string) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	for _, block := range blankLine.Split(text, -1) {
		lines, unread := []NewReceipt{}, ""
		for line := range strings.SplitSeq(block, "\n") {
			line = strings.TrimSpace(line)
			if in, ok := readLine(line); ok {
				lines = append(lines, in)
			} else if line != "" && unread == "" {
				unread = line
			}
		}
		// A message over several lines is one receipt, and none of its lines is one alone.
		if whole, ok := ReadReceipt(block); ok && len(lines) == 0 && len(smsTrx.FindAllString(block, -1)) == 1 {
			found = append(found, whole)
			continue
		}
		if unread != "" {
			return nil, unread
		}
		found = append(found, lines...)
	}

	return found, ""
}

// AddReceipts saves money that arrived, once for each transaction, and turns on the plans that were waiting for it. It
// returns how many were new. addedBy is nil for a phone.
func AddReceipts(ctx context.Context, method string, addedBy *int64, in ...NewReceipt) (int, error) {
	source := models.FromPhone
	if addedBy != nil {
		source = models.FromStaff
	}
	now := date.Now(ctx)
	added := 0
	for _, r := range in {
		n, err := db.Table("receipts").InsertOrIgnore(ctx, db.Values{
			"method": method, "trx_id": r.TrxID, "poisha": r.Poisha, "sender": r.Sender, "source": source, "added_by": addedBy,
			"created_at": now, "updated_at": now,
		})
		if err != nil {
			return added, err
		}
		added += int(n)
		waiting, err := model.Query[models.PlanPayment]().WhereEq("method", method).WhereEq("trx_id", r.TrxID).
			WhereEq("status", models.PaymentWaiting).Get(ctx)
		if err != nil {
			return added, err
		}
		for _, p := range waiting {
			if _, err := settlePayment(ctx, p.ID); err != nil {
				return added, err
			}
		}
	}

	return added, nil
}

// How a payment compares with the money that arrived under its transaction ID.
const (
	ReceiptMissing = "missing"
	ReceiptUsed    = "used"
	ReceiptLess    = "less"
	ReceiptSender  = "sender"
	ReceiptMatches = "matches"
)

// CompareReceipt says whether the money that arrived pays for p.
func CompareReceipt(p models.PlanPayment, r *models.Receipt) string {
	switch {
	case r == nil:
		return ReceiptMissing
	case r.PaymentID != nil && *r.PaymentID != p.ID:
		return ReceiptUsed
	case r.Poisha < int64(p.Amount)*100:
		return ReceiptLess
	case p.Method != "bank" && p.Method != "other" && !sameNumber(p.Sender, r.Sender):
		return ReceiptSender
	}

	return ReceiptMatches
}

// sameNumber compares a typed number with the one in a message, which may hide its middle digits, have Rocket's extra
// digit, or be missing.
func sameNumber(typed, seen string) bool {
	digits := notDigit.ReplaceAllString(seen, "")
	if len(digits) >= len(typed) {
		return strings.Contains(digits, typed)
	}
	if hidden := strings.LastIndexAny(seen, "xX*"); hidden >= 0 {
		return strings.HasSuffix(typed, seen[hidden+1:])
	}

	return digits == ""
}

// settlePayment turns a waiting payment's plan on when the money for it has arrived. Anything that does not match waits
// for staff.
func settlePayment(ctx context.Context, id int64) (models.PlanPayment, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return models.PlanPayment{}, err
	}
	var p models.PlanPayment
	err = db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if p, err = model.Query[models.PlanPayment]().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}
		if !cfg.Plans.Pay.Auto || p.Status != models.PaymentWaiting {
			return nil
		}
		receipt, err := model.Query[models.Receipt]().WhereEq("method", p.Method).WhereEq("trx_id", p.TrxID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil || CompareReceipt(p, &receipt) != ReceiptMatches {
			return err
		}

		return answerPayment(ctx, &p, nil, models.PaymentApproved, "")
	})

	return p, err
}

// ChecksPayments reports whether the system finds payments by itself: it is on, and a phone has passed a message on.
func ChecksPayments(ctx context.Context, cfg settings.Settings) (bool, error) {
	if !cfg.Plans.Pay.Auto {
		return false, nil
	}

	return model.Query[models.PaymentPhone]().WhereNotNull("seen_at").Exists(ctx)
}

// TellLatePayments asks staff to look when a trial ended and the money was not found, and tells the person. It runs
// hourly.
func TellLatePayments(ctx context.Context) error {
	now := date.Now(ctx)
	late, err := model.Query[models.PlanPayment]().WhereEq("status", models.PaymentWaiting).WhereLe("trial_until", now).
		WhereGt("trial_until", now.AddDate(0, 0, -2)).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range late {
		if p.UserID == nil {
			continue
		}
		en, bn := PlanName(ctx, p.Plan)
		err := NotifyStaff(ctx, permissions.PaymentsManage, 0, Note{
			Kind: models.NoteStaff, URL: PaymentsPage, Dedupe: fmt.Sprintf("payment-late:%d", p.ID),
			TitleEn: "A payment was not found", TitleBn: "একটি পেমেন্ট পাওয়া যায়নি",
			BodyEn: fmt.Sprintf("Look for transaction %s of Tk %d yourself. %s has paused for this person.", p.TrxID, p.Amount, en),
			BodyBn: fmt.Sprintf("%d টাকার লেনদেন %s নিজে খুঁজে দেখুন। এই ব্যক্তির %s এখন থেমে আছে।", p.Amount, p.TrxID, bn),
		})
		if err != nil {
			return err
		}
		err = Notify(ctx, []int64{*p.UserID}, Note{
			Kind: models.NoteAccount, URL: PlanPage(p.Plan), Dedupe: fmt.Sprintf("payment-paused:%d", p.ID),
			TitleEn: en + " has paused", TitleBn: bn + " এখন থেমে আছে",
			BodyEn: "We have not found the payment yet, so a person is checking it. If the transaction ID was wrong, take the payment back and send it again.",
			BodyBn: "পেমেন্টটি এখনো পাওয়া যায়নি, তাই একজন মানুষ দেখছেন। লেনদেন নম্বর ভুল হলে পেমেন্টটি ফিরিয়ে নিয়ে আবার পাঠানো যাবে।",
		})
		if err != nil {
			return err
		}
	}

	return nil
}
