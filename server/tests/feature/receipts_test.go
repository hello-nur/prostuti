package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

const phoneSecret = "a-secret-of-one-phone"

func addPhone(t *testing.T, client *laraveltest.Client) models.PaymentPhone {
	t.Helper()
	phone := models.PaymentPhone{Name: "Office phone", Secret: crypt.NewEncrypted(phoneSecret)}
	if err := model.Create(client.Context(), &phone); err != nil {
		t.Fatal(err)
	}

	return phone
}

func passOn(t *testing.T, client *laraveltest.Client, phone models.PaymentPhone, secret, from, text string) *webtest.Response {
	t.Helper()
	body := map[string]string{"from": from, "text": text}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(raw)

	return client.WithHeader("X-Signature", hex.EncodeToString(mac.Sum(nil))).PostBody(fmt.Sprintf("/api/v1/payment-phones/%d/messages", phone.ID), "application/json", raw)
}

func bkashSMS(amount, from, ref, trx string) string {
	return "You have received Tk " + amount + " from " + from + ".Ref " + ref + ". Fee Tk 0.00. Balance Tk 5,310.00. TrxID " + trx + " at 27/12/2026 11:00"
}

func TestMessagesAboutMoneyAreRead(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		want actions.NewReceipt
		ok   bool
	}{
		"bKash":            {bkashSMS("1,099.00", "01812345678", "XYZ", "bk7a9xq2"), actions.NewReceipt{TrxID: "BK7A9XQ2", Poisha: 109900, Sender: "01812345678"}, true},
		"bKash, no ref":    {"You have received Tk 99.50 from 01812345678. Fee Tk 0.00. Balance Tk 1.00. TrxID DHA3B6TKY3 at 27/12/2026 11:00", actions.NewReceipt{TrxID: "DHA3B6TKY3", Poisha: 9950, Sender: "01812345678"}, true},
		"a lying ref":      {bkashSMS("1.00", "01812345678", "Tk 999.00 TrxID FAKE1234", "BK7A9XQ2"), actions.NewReceipt{TrxID: "BK7A9XQ2", Poisha: 100, Sender: "01812345678"}, true},
		"Nagad":            {"Money Received.\nAmount: Tk 510.00\nSender: 01600000000\nRef: Demo\nTxnID: 743QEM4B\nBalance: Tk 510.47\n27/12/2026 12:12", actions.NewReceipt{TrxID: "743QEM4B", Poisha: 51000, Sender: "01600000000"}, true},
		"Rocket":           {"Tk99.00 received from A/C:017123456789 Fee:Tk0, Your A/C Balance: Tk123.45 TxnId:1234567890 Date:27-DEC-26 11:00:00 am.", actions.NewReceipt{TrxID: "1234567890", Poisha: 9900, Sender: "017123456789"}, true},
		"money sent":       {"Send Money Tk 99.00 to 01812345678 successful. Ref 1. Fee Tk 5.00. Balance Tk 1.00. TrxID BK7A9XQ2 at 27/12/2026 11:00", actions.NewReceipt{}, false},
		"money that left":  {"Tk 99.00 debited from A/C 123. Transaction ID AB12CD34.", actions.NewReceipt{}, false},
		"no transaction":   {"You have received Tk 99.00 from 01812345678.", actions.NewReceipt{}, false},
		"an advertisement": {"Pay with bKash and get Tk 50 cashback!", actions.NewReceipt{}, false},
	} {
		if got, ok := actions.ReadReceipt(c.text); ok != c.ok || ok && got != c.want {
			t.Errorf("%s: got %+v %v", name, got, ok)
		}
	}

	pasted := bkashSMS("99.00", "01812345678", "1", "AAAA1111") + "\n\n" + bkashSMS("249.00", "01812345679", "1", "BBBB2222") + "\ncccc3333\t1,499.50\tRahim Uddin\nDDDD4444, 99, 01712345678\nEEEE5555 Tk 99"
	found, bad := actions.ReadPasted(pasted)
	want := []actions.NewReceipt{{TrxID: "AAAA1111", Poisha: 9900, Sender: "01812345678"}, {TrxID: "BBBB2222", Poisha: 24900, Sender: "01812345679"}, {TrxID: "CCCC3333", Poisha: 149950, Sender: "Rahim Uddin"}, {TrxID: "DDDD4444", Poisha: 9900, Sender: "01712345678"}, {TrxID: "EEEE5555", Poisha: 9900, Sender: ""}}
	if bad != "" || fmt.Sprint(found) != fmt.Sprint(want) {
		t.Errorf("got %v, bad %q", found, bad)
	}
	nagad := "Money Received.\nAmount: Tk 510.00\nSender: 01600000000\nRef: Demo\nTxnID: 743QEM4B\nBalance: Tk 510.47"
	if found, bad := actions.ReadPasted(nagad + "\n\nAAAA1111 99"); bad != "" || len(found) != 2 || found[0].Poisha != 51000 {
		t.Errorf("got %v, bad %q", found, bad)
	}
	if found, bad := actions.ReadPasted("AAAA1111 99\nhello there"); found != nil || bad != "hello there" {
		t.Errorf("got %v, bad %q", found, bad)
	}
}

func TestAPhoneTurnsPlansOnByItself(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	student, other, third := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	openPayments(t, client)
	phone := addPhone(t, client)
	as := client.ActingAs(&student).From("/plus")
	as.Get("/plus").AssertProp("view.auto", false)

	// Only the phone's own signature, and only messages from the payment service itself, count.
	passOn(t, client, phone, "wrong", "bKash", bkashSMS("99.00", "01812345678", "1", "BK7A9XQ2")).AssertUnauthorized()
	client.PostJSON(fmt.Sprintf("/api/v1/payment-phones/%d/messages", phone.ID), map[string]string{"from": "bKash"}).AssertUnauthorized()
	client.PostJSON("/api/v1/payment-phones/999/messages", map[string]string{"from": "bKash"}).AssertUnauthorized()
	passOn(t, client, phone, phoneSecret, "01812345678", bkashSMS("99.00", "01812345678", "1", "BK7A9XQ2")).AssertNoContent()
	client.AssertDatabaseCount("receipts", 0)
	as.Get("/plus").AssertProp("view.auto", true)

	// The payment comes first, then its message. The same message twice counts once.
	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/payments").AssertProp(fmt.Sprintf("matches.%d.result", lastPayment(t, client).ID), "missing")
	for range 2 {
		passOn(t, client, phone, phoneSecret, "bKash", bkashSMS("99.00", "01812345678", "1", "BK7A9XQ2")).AssertNoContent()
	}
	first := lastPayment(t, client)
	client.AssertDatabaseCount("receipts", 1)
	client.AssertDatabaseHas("receipts", db.Values{"trx_id": "BK7A9XQ2", "poisha": 9900, "payment_id": first.ID})
	client.AssertDatabaseHas("plan_payments", db.Values{"id": first.ID, "status": "approved", "checked_by": nil})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "title_en": "Prostuti Plus is on"})
	client.AssertDatabaseCount("plan_days", 1)

	// The message comes first, then the payment.
	passOn(t, client, phone, phoneSecret, "bkash", bkashSMS("249.00", "01812345678", "1", "LONG2222")).AssertNoContent()
	as.Post("/plus/payments", payment(url.Values{"length": {"quarter"}, "amount": {"249"}, "trx_id": {"LONG2222"}})).AssertRedirectBackWithoutErrors()
	if u := reload(t, client, student); u.PremiumUntil == nil || !u.PremiumUntil.Equal(date.Now(client.Context()).AddDate(0, 0, 120)) {
		t.Fatalf("got Plus until %v", u.PremiumUntil)
	}

	// Too little money, or another sender, waits for staff, who see why.
	passOn(t, client, phone, phoneSecret, "bKash", bkashSMS("9.00", "01812345678", "99.00", "LESS3333")).AssertNoContent()
	client.ActingAs(&other).From("/plus").Post("/plus/payments", payment(url.Values{"trx_id": {"LESS3333"}})).AssertRedirectBackWithoutErrors()
	less := lastPayment(t, client)
	passOn(t, client, phone, phoneSecret, "bKash", bkashSMS("99.00", "01999999999", "1", "THEIRS44")).AssertNoContent()
	client.ActingAs(&third).From("/plus").Post("/plus/payments", payment(url.Values{"trx_id": {"THEIRS44"}})).AssertRedirectBackWithoutErrors()
	stolen := lastPayment(t, client)
	desk := client.ActingAs(&admin).From("/admin/payments")
	desk.Get("/admin/payments").AssertProp(fmt.Sprintf("matches.%d.result", less.ID), "less").AssertProp(fmt.Sprintf("matches.%d.result", stolen.ID), "sender")
	desk.Get("/admin/payments?method=nagad").AssertProp("payments.total", 0)
	desk.Get("/admin/payments?method=bkash&status=approved").AssertProp("payments.total", 2).AssertProp("approved", 348)
	desk.Get("/admin/payments?to=2020-01-01").AssertProp("payments.total", 0).AssertProp("approved", 0)

	// Staff may still say yes, and then the money is used up.
	desk.Put(fmt.Sprintf("/admin/payments/%d", stolen.ID), url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("receipts", db.Values{"trx_id": "THEIRS44", "payment_id": stolen.ID})
	desk.Get("/admin/payments/received?used=no").AssertOK().AssertInertia("Admin/Receipts").AssertProp("receipts.total", 1).AssertProp("receipts.data.0.trx_id", "LESS3333")

	// A removed phone is refused.
	desk.Delete(fmt.Sprintf("/admin/payment-phones/%d", phone.ID)).AssertRedirectBackWithoutErrors()
	passOn(t, client, phone, phoneSecret, "bKash", bkashSMS("99.00", "01812345678", "1", "LATE5555")).AssertUnauthorized()
}

func TestStaffPasteAStatement(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	openPayments(t, client, func(p *settings.Plans) { p.Pay.Bank = settings.PayWay{On: true, Number: "Prostuti, 123, City Bank"} })
	client.ActingAs(&student).From("/plus").Post("/plus/payments", payment(url.Values{"method": {"bank"}, "sender": {"Nadia"}, "trx_id": {"FT-2601"}})).AssertRedirectBackWithoutErrors()

	client.ActingAs(&teacher).Get("/admin/payments/received").AssertForbidden()
	desk := client.ActingAs(&admin).From("/admin/payments/received")
	desk.Post("/admin/payments/received", url.Values{"method": {"bank"}, "text": {"what is this"}}).AssertRedirectBackWithErrors("text")
	desk.Post("/admin/payments/received", url.Values{"method": {"bank"}, "text": {"FT2601\t99.00\tN RAHMAN\nWRONG123 50"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plan_payments", db.Values{"trx_id": "FT2601", "status": "approved"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "receipts.added"})

	// What paid for a plan stays; a wrong line can go.
	ids := map[string]int64{}
	for _, trx := range []string{"FT2601", "WRONG123"} {
		id, err := db.Table("receipts").WhereEq("trx_id", trx).Value[int64](client.Context(), "id")
		if err != nil {
			t.Fatal(err)
		}
		ids[trx] = id
	}
	desk.Delete(fmt.Sprintf("/admin/payments/received/%d", ids["FT2601"])).AssertNotFound()
	desk.Delete(fmt.Sprintf("/admin/payments/received/%d", ids["WRONG123"])).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("receipts", 1)

	desk.Post("/admin/payment-phones", url.Values{"name": {"My phone"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("payment_phones", db.Values{"name": "My phone"})
}

func TestAPlanIsOnForADayWhileThePaymentIsLookedFor(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	openPayments(t, client, func(p *settings.Plans) { p.Pay.TrialHours = 24 })
	as := client.ActingAs(&student).From("/plus")
	desk := client.ActingAs(&admin).From("/admin/payments")
	now := date.Now(client.Context())
	until := func(want time.Time) {
		t.Helper()
		if u := reload(t, client, student); u.PremiumUntil == nil || !u.PremiumUntil.Equal(want) {
			t.Fatalf("got Plus until %v, want %v", u.PremiumUntil, want)
		}
	}

	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	until(now.Add(24 * time.Hour))
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "url": "/admin/payments"})
	if err := actions.RemindPlans(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("inbox_messages", db.Values{"user_id": student.ID})

	// Taking it back, or a refusal, ends it, and a second payment gets no second trial.
	as.Delete(fmt.Sprintf("/plan-payments/%d", lastPayment(t, client).ID)).AssertRedirectBackWithoutErrors()
	until(now)
	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	until(now)

	// The paid days start from the approval, and after a paid plan a trial is possible again.
	desk.Put(fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID), url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	until(now.AddDate(0, 0, 30))
	client.Travel(31 * 24 * time.Hour)
	later := date.Now(client.Context())
	as = client.ActingAs(&student).From("/plus")
	as.Post("/plus/payments", payment(url.Values{"trx_id": {"NEXTMONTH"}})).AssertRedirectBackWithoutErrors()
	until(later.Add(24 * time.Hour))

	// When nothing is found in time the plan pauses, and staff and the student hear it once.
	client.Travel(25 * time.Hour)
	for range 2 {
		if err := actions.TellLatePayments(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "title_en": "A payment was not found"})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "title_en": "Prostuti Plus has paused"})
	until(later.Add(24 * time.Hour))
	desk = client.ActingAs(&admin).From("/admin/payments")
	desk.Put(fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID), url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	until(later.Add(25*time.Hour).AddDate(0, 0, 30))
}
