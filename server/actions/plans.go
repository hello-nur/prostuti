package actions

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
	"app/settings"
	"app/smsgateway"
)

// PlanRule is a rule of the paid plans someone ran into.
type PlanRule string

func (r PlanRule) Error() string { return string(r) }

const (
	ErrPlanClosed    = PlanRule("payment is not open right now")
	ErrPlanPrice     = PlanRule("the price has changed. Read it again before you pay")
	ErrPlanWaiting   = PlanRule("we are still checking your last payment. Please wait for the answer")
	ErrTrxUsed       = PlanRule("this transaction ID was already sent to us. Check the ID, or write to support")
	ErrTrxWrong      = PlanRule("write the transaction ID from the payment message, letters and numbers only")
	ErrPaymentClosed = PlanRule("this payment was already checked")
	ErrNoPlan        = PlanRule("there is no paid plan for this account")
)

// What a student on the free plan reads at a limit that Plus raises.
const (
	ErrBattleLimitFree = PlanRule("you have started all of today's battles. Try again tomorrow, or see what Plus adds")
	ErrGroupLimitFree  = GroupRule("You are in as many groups as the free plan allows. Leave one first, or see what Plus adds. · ফ্রি প্ল্যানে যত গ্রুপে থাকা যায়, তুমি তত গ্রুপে আছ। আগে একটি ছাড়ো, অথবা প্লাসে কী আছে দেখো।")
)

// PlanOf returns the paid plan for this person: Plus for students of Class 6 and up, Teacher Pro for people whose only
// staff work is teaching, and "" for everyone else.
func PlanOf(ctx context.Context, user *models.User) (string, error) {
	if !user.IsStaff() {
		if InLeagues(user.LevelSlug(), user.TrackSlug()) {
			return settings.StudentPlan, nil
		}
		return "", nil
	}
	access, err := user.Access(ctx)
	if err != nil {
		return "", err
	}
	if access.OnlyTeaches() && access.Can(permissions.ClassesTeach, models.Anywhere) {
		return settings.TeacherPlan, nil
	}

	return "", nil
}

// plusLimit is a student's own limit where Plus gives more than the free plan, and whether Plus would raise it for them.
func plusLimit(ctx context.Context, cfg settings.Settings, userID int64, free, plus int) (limit int, offer bool, err error) {
	if plus <= free {
		return free, false, nil
	}
	user, err := model.Query[models.User]().With("student").Find(ctx, userID)
	if err != nil {
		return free, false, err
	}
	if user.IsPremium(date.Now(ctx)) {
		return plus, false, nil
	}
	plan, err := PlanOf(ctx, &user)

	return free, plan == settings.StudentPlan && cfg.Plans.CanPay(plan), err
}

// planUntil is when a person's plan ends, or ended.
func planUntil(user *models.User, plan string) *time.Time {
	if plan == settings.TeacherPlan {
		return user.TeacherProUntil
	}

	return user.PremiumUntil
}

func planColumn(plan string) string {
	if plan == settings.TeacherPlan {
		return "teacher_pro_until"
	}

	return "premium_until"
}

// PlanName is a plan's name in both languages.
func PlanName(ctx context.Context, plan string) (en, bn string) {
	if plan == settings.TeacherPlan {
		return "Teacher Pro", "টিচার প্রো"
	}

	site := SiteName(ctx)

	return site.En("Prostuti Plus"), site.Bn("প্রস্তুতি প্লাস")
}

// TeacherTools is what a teacher's plan lets them do with question papers now.
type TeacherTools struct {
	// Clean prints papers without Prostuti's line. While nobody can buy the plan, no paper has the line.
	Clean bool `json:"clean"`
	Sets  bool `json:"sets"`
	// Offer says that Teacher Pro would add something.
	Offer bool `json:"offer"`
	// PerMonth is the most new papers in 30 days; 0 is no limit.
	PerMonth int `json:"per_month"`
}

func ToolsOf(ctx context.Context, cfg settings.Settings, teacher *models.User) (TeacherTools, error) {
	plan, err := PlanOf(ctx, teacher)
	if err != nil {
		return TeacherTools{}, err
	}
	t := cfg.Plans.Teacher
	// Admins and other staff who also teach are not sold the plan, so they have all of it.
	paid := plan == "" || teacher.IsPro(date.Now(ctx))
	tools := TeacherTools{
		Clean:    settings.Allowed(t.CleanPapers, paid) || !cfg.Plans.CanPay(settings.TeacherPlan),
		Sets:     settings.Allowed(t.PaperSets, paid),
		Offer:    !paid && t.On && t.PaperSets == settings.ForPaid,
		PerMonth: t.PapersFree,
	}
	if paid {
		tools.PerMonth = t.PapersPro
	}

	return tools, nil
}

// PlanFeature is one line of the comparison. Free and Paid are 0 or 1 for a yes or no, and else a number, where 0 means
// no limit for a NoLimit one.
type PlanFeature struct {
	Key     string `json:"key"`
	Count   bool   `json:"count"`
	NoLimit bool   `json:"no_limit"`
	Free    int    `json:"free"`
	Paid    int    `json:"paid"`
}

// PlanFeatures lists only what a plan really adds under today's settings.
func PlanFeatures(cfg settings.Settings, plan string) []PlanFeature {
	out := []PlanFeature{}
	choice := func(key, who string) {
		if who == settings.ForPaid {
			out = append(out, PlanFeature{Key: key, Paid: 1})
		}
	}
	count := func(key string, free, paid int) {
		if paid > free {
			out = append(out, PlanFeature{Key: key, Count: true, Free: free, Paid: paid})
		}
	}
	if plan == settings.TeacherPlan {
		t := cfg.Plans.Teacher
		choice("paper_sets", t.PaperSets)
		choice("clean_papers", t.CleanPapers)
		if t.PapersFree > 0 && (t.PapersPro == 0 || t.PapersPro > t.PapersFree) {
			out = append(out, PlanFeature{Key: "papers", Count: true, NoLimit: true, Free: t.PapersFree, Paid: t.PapersPro})
		}
		return out
	}

	s := cfg.Plans.Student
	choice("exam_plan", s.ExamPlan)
	choice("lab", cfg.Lab.Who)
	if cfg.Lab.Who == settings.ForEveryone {
		tries := func(key string, free, plus int) {
			if free > 0 && (plus == 0 || plus > free) {
				out = append(out, PlanFeature{Key: key, Count: true, NoLimit: true, Free: free, Paid: plus})
			}
		}
		tries("lab_tries", cfg.Lab.FreePerDay, cfg.Lab.PlusPerDay)
		for _, l := range cfg.Lab.Subjects {
			if l.On {
				tries("lab_"+l.Key, l.FreePerDay, l.PlusPerDay)
			}
		}
	}
	if cfg.Battles.On {
		count("battles", cfg.Battles.PerDay, s.BattlesPerDay)
	}
	if cfg.Groups.On {
		count("groups", cfg.Groups.Max, s.Groups)
	}
	if c := cfg.Chats; c.Friends || c.Teachers {
		count("messages", c.Free.PerDay, c.Premium.PerDay)
		files := c.Friends && c.TypedFriends && c.FilesFriends || c.Teachers && c.TypedTeachers && c.FilesTeachers
		if files && c.Premium.Files {
			free := c.Free.FilesPerDay
			if !c.Free.Files {
				free = 0
			}
			count("chat_files", free, c.Premium.FilesPerDay)
		}
	}
	if g := cfg.Groups; g.On && g.Typed && g.Files {
		count("group_files", g.FilesFree, g.FilesPremium)
		count("file_mb", g.FileMBFree, g.FileMBPremium)
	}
	if cfg.StudentAI && cfg.AILimits.Students > 0 {
		count("ai", cfg.AILimits.Students, cfg.AILimits.Plus)
	}

	return out
}

// NewPlanDays is a change to how long someone has a plan.
type NewPlanDays struct {
	UserID int64
	Plan   string
	// Days is negative to take days back.
	Days   int
	Source string
	// Ref names what the days are for. The same Ref never counts twice.
	Ref     string
	Note    *string
	GivenBy *int64
}

// AddPlanDays gives someone days of a plan, after the ones they still have. It reports when the plan ends now, and false
// when the days for this Ref were given before.
func AddPlanDays(ctx context.Context, in NewPlanDays) (time.Time, bool, error) {
	var ends time.Time
	added := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The person's row is held, so two changes at once add up.
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, in.UserID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		ends = now
		if until := planUntil(&user, in.Plan); until != nil && until.After(now) {
			ends = *until
		}
		ends = ends.AddDate(0, 0, in.Days)
		if ends.Before(now) {
			ends = now
		}
		n, err := db.Table("plan_days").InsertOrIgnore(ctx, db.Values{
			"user_id": in.UserID, "plan": in.Plan, "days": in.Days, "source": in.Source, "ref": in.Ref, "note": in.Note,
			"given_by": in.GivenBy, "ends_at": ends, "created_at": now, "updated_at": now,
		})
		if err != nil || n == 0 {
			return err
		}
		added = true

		return model.Update(ctx, &user, db.Values{planColumn(in.Plan): ends})
	})
	if err != nil {
		return ends, false, fmt.Errorf("add plan days: %w", err)
	}

	return ends, added, nil
}

// PlanClaim is what someone who sent money tells us.
type PlanClaim struct {
	Plan   string
	Length string
	// Amount is the price they saw, so a price that changed meanwhile is not a surprise.
	Amount int
	Method string
	Sender string
	TrxID  string
}

var trxID = regexp.MustCompile(`^[A-Z0-9]{6,40}$`)

// ClaimPayment records money someone says they sent for a plan, and turns the plan on when that money has arrived.
// Otherwise it waits for the message about the money, or for staff. forUser gets the plan and payer sent the money.
func ClaimPayment(ctx context.Context, forUser, payer *models.User, claim PlanClaim) (*models.PlanPayment, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	plan, err := PlanOf(ctx, forUser)
	if err != nil {
		return nil, err
	}
	if plan == "" || plan != claim.Plan {
		return nil, ErrNoPlan
	}
	if !cfg.Plans.CanPay(plan) || !slices.ContainsFunc(cfg.Plans.Pay.Open(), func(w settings.OpenWay) bool { return w.Key == claim.Method }) {
		return nil, ErrPlanClosed
	}
	lengths := cfg.Plans.Prices(plan).Lengths()
	i := slices.IndexFunc(lengths, func(l settings.PlanLength) bool { return l.Key == claim.Length })
	if i < 0 || lengths[i].Amount != claim.Amount {
		return nil, ErrPlanPrice
	}
	trx := strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(claim.TrxID))
	if !trxID.MatchString(trx) {
		return nil, ErrTrxWrong
	}
	sender := strings.TrimSpace(claim.Sender)
	if claim.Method != "bank" && claim.Method != "other" {
		if sender, err = smsgateway.Normalize(sender); err != nil {
			return nil, PlanRule("enter an 11-digit mobile number, such as 01712345678")
		}
		sender = strings.TrimPrefix(sender, "+88")
	}

	payment := models.PlanPayment{
		UserID: &forUser.ID, PayerID: &payer.ID, Plan: plan, Days: lengths[i].Days, Amount: lengths[i].Amount,
		Method: claim.Method, Sender: sender, TrxID: trx,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		// Both rules also have a unique index; holding the person's row makes the usual double tap a clear message.
		if _, err := model.Query[models.User]().LockForUpdate().Find(ctx, forUser.ID); err != nil {
			return err
		}
		waiting, err := model.Query[models.PlanPayment]().WhereEq("user_id", forUser.ID).WhereEq("plan", plan).
			WhereEq("status", models.PaymentWaiting).Exists(ctx)
		if err != nil {
			return err
		}
		if waiting {
			return ErrPlanWaiting
		}
		used, err := model.Query[models.PlanPayment]().WhereEq("method", claim.Method).WhereEq("trx_id", trx).
			Where("status", "<>", models.PaymentRefused).Exists(ctx)
		if err != nil {
			return err
		}
		if used {
			return ErrTrxUsed
		}

		return model.Create(ctx, &payment)
	})
	if err != nil {
		return nil, err
	}
	payment, err = settlePayment(ctx, payment.ID)
	if err != nil || payment.Status != models.PaymentWaiting {
		return &payment, err
	}
	if err := startTrial(ctx, cfg, &payment); err != nil {
		return nil, err
	}
	en, bn := PlanName(ctx, plan)
	wayEn, wayBn := cfg.Plans.Pay.Name(payment.Method)
	err = NotifyStaff(ctx, permissions.PaymentsManage, payer.ID, Note{
		Kind: models.NoteStaff, URL: PaymentsPage, Dedupe: fmt.Sprintf("payment:%d", payment.ID),
		TitleEn: "A payment to check", TitleBn: "একটি পেমেন্ট যাচাই করুন",
		BodyEn: fmt.Sprintf("Tk %d by %s for %s, transaction %s.", payment.Amount, wayEn, en, trx),
		BodyBn: fmt.Sprintf("%s-এর জন্য %s দিয়ে %d টাকা, লেনদেন নম্বর %s।", bn, wayBn, payment.Amount, trx),
	})

	return &payment, err
}

// startTrial turns the plan on for a few hours while the payment is looked for, so nobody waits for staff to be awake.
// Someone who has the plan does not need it, and nobody gets a second one before a payment of theirs is approved.
func startTrial(ctx context.Context, cfg settings.Settings, p *models.PlanPayment) error {
	if cfg.Plans.Pay.TrialHours <= 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// It may have been found a moment ago. The payment is held before the person everywhere, so two changes never wait for each other.
		held, err := model.Query[models.PlanPayment]().LockForUpdate().Find(ctx, p.ID)
		if err != nil {
			return err
		}
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, *p.UserID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		if until := planUntil(&user, p.Plan); held.Status != models.PaymentWaiting || until != nil && until.After(now) {
			return nil
		}
		last, err := db.Table("plan_days").WhereEq("user_id", user.ID).WhereEq("plan", p.Plan).
			WhereIn("source", []string{models.DaysTrial, models.DaysPaid}).OrderByDesc("id").Value[string](ctx, "source")
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if last == models.DaysTrial {
			return nil
		}
		ends := now.Add(time.Duration(cfg.Plans.Pay.TrialHours) * time.Hour)
		if err := db.Table("plan_days").Insert(ctx, db.Values{
			"user_id": user.ID, "plan": p.Plan, "days": 0, "source": models.DaysTrial, "ref": fmt.Sprintf("trial:%d", p.ID),
			"ends_at": ends, "created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
		if err := model.Update(ctx, p, db.Values{"trial_until": ends}); err != nil {
			return err
		}

		return model.Update(ctx, &user, db.Values{planColumn(p.Plan): ends})
	})
}

// EndTrial takes the rest of a payment's trial back once the payment is answered or taken back. Days that were added
// meanwhile stay.
func EndTrial(ctx context.Context, p models.PlanPayment) error {
	now := date.Now(ctx)
	if p.UserID == nil || p.TrialUntil == nil || !p.TrialUntil.After(now) {
		return nil
	}
	column := planColumn(p.Plan)
	_, err := db.Table("users").WhereEq("id", *p.UserID).WhereEq(column, *p.TrialUntil).Update(ctx, db.Values{column: now})

	return err
}

// PaymentsPage is where staff check payments.
const PaymentsPage = "/admin/payments"

// PaymentsWaiting counts the payments staff still have to check.
func PaymentsWaiting(ctx context.Context) (int, error) {
	return model.Query[models.PlanPayment]().WhereEq("status", models.PaymentWaiting).Count(ctx)
}

// CheckPayment is staff's answer on a payment: approved adds the days, refused tells the person why, and refunded takes
// the days of an approved payment back.
func CheckPayment(ctx context.Context, staff *models.User, id int64, status models.PaymentStatus, note string) (models.PlanPayment, error) {
	var p models.PlanPayment
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if p, err = model.Query[models.PlanPayment]().LockForUpdate().Find(ctx, id); err != nil {
			return err
		}
		from := models.PaymentWaiting
		if status == models.PaymentRefunded {
			from = models.PaymentApproved
		}
		if p.Status != from {
			return ErrPaymentClosed
		}

		return answerPayment(ctx, &p, &staff.ID, status, note)
	})

	return p, err
}

// answerPayment changes a payment whose row is held. A nil by is the system's own answer.
func answerPayment(ctx context.Context, p *models.PlanPayment, by *int64, status models.PaymentStatus, note string) error {
	now := date.Now(ctx)
	change := db.Values{"status": status, "checked_by": by, "checked_at": now}
	if note != "" {
		change["note"] = note
	}
	if err := model.Update(ctx, p, change); err != nil {
		return err
	}
	if status == models.PaymentApproved {
		_, err := model.Query[models.Receipt]().WhereEq("method", p.Method).WhereEq("trx_id", p.TrxID).WhereNull("payment_id").
			Update(ctx, db.Values{"payment_id": p.ID})
		if err != nil {
			return err
		}
	}
	if p.UserID == nil {
		return nil
	}
	if err := EndTrial(ctx, *p); err != nil {
		return err
	}
	days := NewPlanDays{UserID: *p.UserID, Plan: p.Plan, Days: p.Days, Source: models.DaysPaid, Ref: fmt.Sprintf("payment:%d", p.ID), GivenBy: by}
	var ends time.Time
	var err error
	switch status {
	case models.PaymentApproved:
		if ends, _, err = AddPlanDays(ctx, days); err != nil {
			return err
		}
	case models.PaymentRefunded:
		days.Days, days.Source, days.Ref = -p.Days, models.DaysRefunded, fmt.Sprintf("refund:%d", p.ID)
		if _, _, err = AddPlanDays(ctx, days); err != nil {
			return err
		}
	}

	return tellPayment(ctx, *p, status, note, ends)
}

func tellPayment(ctx context.Context, p models.PlanPayment, status models.PaymentStatus, note string, ends time.Time) error {
	en, bn := PlanName(ctx, p.Plan)
	n := Note{Kind: models.NoteAccount, Dedupe: fmt.Sprintf("payment:%d:%s", p.ID, status)}
	switch status {
	case models.PaymentApproved:
		n.TitleEn, n.TitleBn = en+" is on", bn+" চালু হয়েছে"
		n.BodyEn = "We got the payment. The plan is on until " + dayEn(ends) + "."
		n.BodyBn = "পেমেন্ট পেয়েছি। প্ল্যান চলবে " + dayBn(ends) + " পর্যন্ত।"
	case models.PaymentRefunded:
		n.TitleEn, n.TitleBn = "Payment returned", "টাকা ফেরত দেওয়া হয়েছে"
		n.BodyEn = fmt.Sprintf("We returned Tk %d for %s. %s", p.Amount, en, note)
		n.BodyBn = fmt.Sprintf("%s-এর %d টাকা ফেরত দেওয়া হয়েছে। %s", bn, p.Amount, note)
	default:
		n.TitleEn, n.TitleBn = "We could not match your payment", "পেমেন্টটি মেলানো যায়নি"
		n.BodyEn = fmt.Sprintf("Transaction %s: %s You can send it again.", p.TrxID, note)
		n.BodyBn = fmt.Sprintf("লেনদেন %s: %s আবার পাঠানো যাবে।", p.TrxID, note)
	}
	n.URL = PlanPage(p.Plan)
	if err := Notify(ctx, []int64{*p.UserID}, n); err != nil {
		return err
	}
	if p.PayerID == nil || *p.PayerID == *p.UserID {
		return nil
	}
	n.URL = "/parent"

	return Notify(ctx, []int64{*p.PayerID}, n)
}

// PlanPage is where someone reads about their plan.
func PlanPage(plan string) string {
	if plan == settings.TeacherPlan {
		return "/teacher/plan"
	}

	return "/plus"
}

func dayEn(at time.Time) string { return at.In(Dhaka).Format("2 January 2006") }

func dayBn(at time.Time) string {
	d := at.In(Dhaka)

	return toBanglaDigits.Replace(BanglaDay(d) + d.Format(" 2006"))
}

// RemindPlans tells people that their plan ends soon, and once when it has ended. It runs daily and only while the plan
// can be bought again.
func RemindPlans(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	for _, plan := range []string{settings.StudentPlan, settings.TeacherPlan} {
		if !cfg.Plans.CanPay(plan) {
			continue
		}
		column := planColumn(plan)
		// Someone whose last change was a trial hears about the payment instead.
		people, err := model.Query[models.User]().
			WhereRaw("coalesce((select source from plan_days where user_id = users.id and plan = ? order by id desc limit 1), '') <> ?", plan, models.DaysTrial).
			WhereGt(column, now.AddDate(0, 0, -2)).
			WhereLe(column, now.AddDate(0, 0, cfg.Plans.RemindDays)).OrderBy("id").Get(ctx)
		if err != nil {
			return err
		}
		en, bn := PlanName(ctx, plan)
		for _, u := range people {
			until := *planUntil(&u, plan)
			n := Note{Kind: models.NoteAccount, URL: PlanPage(plan)}
			if until.After(now) {
				n.Dedupe = "plan-ends:" + plan + ":" + DayOf(until).Format(time.DateOnly)
				n.TitleEn, n.TitleBn = en+" ends on "+dayEn(until), bn+" শেষ হবে "+dayBn(until)
				n.BodyEn = "Nothing is taken from you by itself. Pay again only if you want to keep it. What was free stays free."
				n.BodyBn = "নিজে থেকে কোনো টাকা কাটা হয় না। রাখতে চাইলে তবেই আবার পেমেন্ট। যা ফ্রি ছিল, ফ্রিই থাকবে।"
			} else {
				n.Dedupe = "plan-ended:" + plan + ":" + DayOf(until).Format(time.DateOnly)
				n.TitleEn, n.TitleBn = en+" has ended", bn+" শেষ হয়েছে"
				n.BodyEn = "You are on the free plan again. Your answers, progress and papers are all still here."
				n.BodyBn = "এখন আবার ফ্রি প্ল্যান চলছে। আগের সব উত্তর, অগ্রগতি ও প্রশ্নপত্র ঠিক আছে।"
			}
			if err := Notify(ctx, []int64{u.ID}, n); err != nil {
				return err
			}
		}
	}

	return nil
}

// TellFreeDays tells someone that staff gave them days of a plan.
func TellFreeDays(ctx context.Context, userID int64, plan string, days int, ends time.Time) error {
	en, bn := PlanName(ctx, plan)

	return Notify(ctx, []int64{userID}, Note{
		Kind: models.NoteAccount, URL: PlanPage(plan),
		TitleEn: fmt.Sprintf("%d free days of %s", days, en), TitleBn: fmt.Sprintf("%s-এর %s দিন ফ্রি", bn, toBanglaDigits.Replace(fmt.Sprint(days))),
		BodyEn: SiteName(ctx).En("A gift from Prostuti. The plan is on until ") + dayEn(ends) + ".", BodyBn: SiteName(ctx).Bn("প্রস্তুতির উপহার। প্ল্যান চলবে ") + dayBn(ends) + " পর্যন্ত।",
	})
}
