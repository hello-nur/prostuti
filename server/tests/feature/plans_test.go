package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/permissions"
	"app/settings"
	"app/tests"
)

// openPayments turns bKash on, so the plans can be bought.
func openPayments(t *testing.T, client *laraveltest.Client, change ...func(*settings.Plans)) {
	t.Helper()
	changeGroups(t, client, func(s *settings.Settings) {
		s.Plans.Pay.Bkash = settings.PayWay{On: true, Number: "01712345678", Senders: "bKash"}
		s.Plans.Pay.TrialHours = 0
		for _, c := range change {
			c(&s.Plans)
		}
	})
}

func payment(change url.Values) url.Values {
	out := url.Values{"length": {"month"}, "amount": {"99"}, "method": {"bkash"}, "sender": {"01812-345678"}, "trx_id": {"bk7 a9xq2"}, "agree": {"true"}}
	for k, v := range change {
		out[k] = v
	}

	return out
}

func lastPayment(t *testing.T, client *laraveltest.Client) models.PlanPayment {
	t.Helper()
	p, err := model.Query[models.PlanPayment]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func reload(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()
	fresh, err := model.Query[models.User]().With("student").Find(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func TestAStudentPaysAndStaffTurnPlusOn(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	as := client.ActingAs(&student).From("/plus")

	// The page is there before payments open, but takes no money.
	as.Get("/plus").AssertOK().AssertInertia("Plus/Show").AssertProp("view.can_pay", false).AssertProp("view.lengths.0.amount", 99)
	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithErrors("payment")

	openPayments(t, client)
	as.Get("/plus").AssertOK().AssertProp("view.can_pay", true).AssertProp("view.ways.0.number", "01712345678").AssertProp("view.until", nil)
	as.Post("/plus/payments", payment(url.Values{"agree": {"false"}})).AssertRedirectBackWithErrors("agree")
	as.Post("/plus/payments", payment(url.Values{"amount": {"9"}})).AssertRedirectBackWithErrors("payment")
	as.Post("/plus/payments", payment(url.Values{"length": {"year"}})).AssertRedirectBackWithErrors("payment")
	as.Post("/plus/payments", payment(url.Values{"method": {"nagad"}})).AssertRedirectBackWithErrors("payment")
	as.Post("/plus/payments", payment(url.Values{"trx_id": {"ab"}})).AssertRedirectBackWithErrors("trx_id")
	as.Post("/plus/payments", payment(url.Values{"sender": {"12345"}})).AssertRedirectBackWithErrors("sender")
	client.AssertDatabaseCount("plan_payments", 0)

	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plan_payments", db.Values{"user_id": student.ID, "payer_id": student.ID, "amount": 99, "days": 30, "sender": "01812345678", "trx_id": "BK7A9XQ2", "status": "waiting"})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": admin.ID, "url": "/admin/payments"})
	client.AssertDatabaseMissing("inbox_messages", db.Values{"user_id": teacher.ID, "url": "/admin/payments"})
	as.Post("/plus/payments", payment(url.Values{"trx_id": {"ANOTHER1"}})).AssertRedirectBackWithErrors("payment")
	client.ActingAs(&other).From("/plus").Post("/plus/payments", payment(nil)).AssertRedirectBackWithErrors("trx_id")

	// Only staff with the permission check it, and a payment is answered once.
	p := lastPayment(t, client)
	at := fmt.Sprintf("/admin/payments/%d", p.ID)
	client.ActingAs(&student).Get("/admin/payments").AssertForbidden()
	client.ActingAs(&teacher).Put(at, url.Values{"status": {"approved"}}).AssertForbidden()
	desk := client.ActingAs(&admin).From("/admin/payments")
	desk.Get("/admin/payments").AssertOK().AssertInertia("Admin/Payments").AssertProp("payments.data.0.trx_id", "BK7A9XQ2").AssertProp("totals.plus", 0)
	desk.Put(at, url.Values{"status": {"refused"}}).AssertRedirectBackWithErrors("note")
	desk.Put(at, url.Values{"status": {"refunded"}, "note": {"x"}}).AssertRedirectBackWithErrors("status")
	desk.Put(at, url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	desk.Put(at, url.Values{"status": {"approved"}}).AssertRedirectBackWithErrors("status")
	client.AssertDatabaseCount("plan_days", 1)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "payment.approved", "subject_id": p.ID})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "title_en": "Prostuti Plus is on"})
	desk.Get("/admin/payments").AssertProp("totals.month", 99).AssertProp("totals.plus", 1)

	now := date.Now(client.Context())
	if u := reload(t, client, student); u.PremiumUntil == nil || !u.PremiumUntil.Equal(now.AddDate(0, 0, 30)) {
		t.Fatalf("got Plus until %v", u.PremiumUntil)
	}

	// Paying again adds to the days that are left, and a refund takes only its own days back.
	as.Post("/plus/payments", payment(url.Values{"length": {"quarter"}, "amount": {"249"}, "trx_id": {"SECOND99"}})).AssertRedirectBackWithoutErrors()
	second := fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID)
	desk.Put(second, url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	if u := reload(t, client, student); !u.PremiumUntil.Equal(now.AddDate(0, 0, 120)) {
		t.Fatalf("got Plus until %v", u.PremiumUntil)
	}
	desk.Put(second, url.Values{"status": {"refunded"}, "note": {"Sent back to the same number."}}).AssertRedirectBackWithoutErrors()
	if u := reload(t, client, student); !u.PremiumUntil.Equal(now.AddDate(0, 0, 30)) {
		t.Fatalf("got Plus until %v", u.PremiumUntil)
	}
	client.ActingAs(&student).Get("/account/export").AssertOK()
}

func TestARefusedOrTakenBackPaymentCanBeSentAgain(t *testing.T) {
	client := tests.New(t)
	openPayments(t, client)
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	as := client.ActingAs(&student).From("/plus")
	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	first := lastPayment(t, client)
	client.ActingAs(&other).From("/plus").Delete(fmt.Sprintf("/plan-payments/%d", first.ID))
	client.AssertDatabaseCount("plan_payments", 1)
	as.Delete(fmt.Sprintf("/plan-payments/%d", first.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("plan_payments", 0)

	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/payments").Put(fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID),
		url.Values{"status": {"refused"}, "note": {"We did not find this transaction."}}).AssertRedirectBackWithoutErrors()
	as.Get("/plus").AssertProp("view.payments.0.status", "refused").AssertProp("view.payments.0.note", "We did not find this transaction.")
	if u := reload(t, client, student); u.PremiumUntil != nil {
		t.Fatal("a refused payment gave Plus")
	}
	as.Post("/plus/payments", payment(nil)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("plan_payments", 2)
}

func TestNothingIsSoldToClassOneToFiveOrToStaff(t *testing.T) {
	client := tests.New(t)
	openPayments(t, client)
	child := client.Create(studentOf("primary", "class-5"))
	parent := client.Create(factories.User)
	admin := client.Create(factories.Staff(models.Admin))
	client.ActingAs(&child).Get("/plus").AssertRedirect("/dashboard")
	client.ActingAs(&child).Get("/exam-plan").AssertRedirect("/plus")
	client.ActingAs(&child).Post("/plus/payments", payment(nil)).AssertRedirect("/dashboard")
	client.ActingAs(&admin).Get("/teacher/plan").AssertRedirect("/teacher")
	if hidden := client.ActingAs(&child).Get("/dashboard").AssertOK().Prop[[]string]("hiddenPages"); !strings.Contains(strings.Join(hidden, " "), "/plus") {
		t.Fatalf("a Class 5 student has Plus in the menu: %v", hidden)
	}

	code, err := actions.ParentCode(client.Context(), child.ID)
	if err != nil {
		t.Fatal(err)
	}
	link, err := actions.LinkChild(client.Context(), &parent, code)
	if err != nil {
		t.Fatal(err)
	}
	wantCount(t, client.ActingAs(&parent).Get("/parent").AssertOK(), "plus", 0)
	client.ActingAs(&parent).Get(fmt.Sprintf("/parent/children/%d/plus", link.ID)).AssertRedirect("/parent")
	client.ActingAs(&parent).Post(fmt.Sprintf("/parent/children/%d/plus", link.ID), payment(nil)).AssertRedirect("/parent")
	client.ActingAs(&admin).From("/admin/payments").Post("/admin/plan-days", url.Values{"who": {*child.Email}, "days": {"7"}, "note": {"x"}}).AssertRedirectBackWithErrors("who")
	client.AssertDatabaseCount("plan_payments", 0)
	client.AssertDatabaseCount("plan_days", 0)
}

func TestAParentPaysForTheirChild(t *testing.T) {
	client := tests.New(t)
	openPayments(t, client)
	child, stranger := client.Create(factories.Student), client.Create(factories.User)
	parent, admin := client.Create(factories.User), client.Create(factories.Staff(models.Admin))
	code, err := actions.ParentCode(client.Context(), child.ID)
	if err != nil {
		t.Fatal(err)
	}
	link, err := actions.LinkChild(client.Context(), &parent, code)
	if err != nil {
		t.Fatal(err)
	}
	at := fmt.Sprintf("/parent/children/%d/plus", link.ID)
	client.ActingAs(&stranger).Get(at).AssertNotFound()
	client.ActingAs(&stranger).Post(at, payment(nil)).AssertNotFound()
	client.ActingAs(&parent).Get("/parent").AssertProp("plus.0.link_id", link.ID)
	client.ActingAs(&parent).Get(at).AssertOK().AssertInertia("Parent/Plus").AssertProp("view.post_to", at)
	client.ActingAs(&parent).From(at).Post(at, payment(nil)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plan_payments", db.Values{"user_id": child.ID, "payer_id": parent.ID})
	// The child sees that it is being checked, but not the parent's transaction.
	client.ActingAs(&child).Get("/plus").AssertProp("view.payments.0.status", "waiting").AssertProp("view.payments.0.mine", false).AssertProp("view.payments.0.trx_id", "")

	client.ActingAs(&admin).From("/admin/payments").Put(fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID), url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	if u := reload(t, client, child); u.PremiumUntil == nil {
		t.Fatal("the child has no Plus")
	}
	if u := reload(t, client, parent); u.PremiumUntil != nil {
		t.Fatal("the parent got Plus")
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": parent.ID, "url": "/parent"})
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": child.ID, "url": "/plus"})
}

func TestAdminsChangeEveryPriceAndFeature(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	student := client.Create(factories.Student)
	client.ActingAs(&teacher).Get("/admin/plans").AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/plans")
	as.Get("/admin/plans").AssertOK().AssertInertia("Admin/Plans").AssertProp("plans.student.prices.month", 99).AssertProp("plans.teacher.prices.month", 149)

	plans := settings.DefaultPlans()
	plans.Pay.Nagad = settings.PayWay{On: true}
	as.PutJSON("/admin/plans", plans).AssertInvalid("pay.nagad")
	plans.Pay.Nagad.Number = "123"
	as.PutJSON("/admin/plans", plans).AssertInvalid("pay.nagad")
	plans.Pay.Nagad.Number = "+88 01912-345678"
	plans.Student.ExamPlan = "some"
	as.PutJSON("/admin/plans", plans).AssertInvalid("student.exam_plan")
	plans.Student.ExamPlan, plans.Student.Prices.Month, plans.Student.BattlesPerDay = settings.ForEveryone, 120, 40
	as.PutJSON("/admin/plans", plans)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.plans_updated"})

	client.ActingAs(&student).Get("/plus").AssertProp("view.lengths.0.amount", 120).AssertProp("view.ways.0.number", "01912345678").
		AssertProp("view.features.0.key", "battles").AssertProp("view.features.0.paid", 40)
	// The exam plan is free for everyone now.
	client.ActingAs(&student).Get("/exam-plan").AssertOK().AssertInertia("Plus/ExamPlan")

	plans.Student.On = false
	as.PutJSON("/admin/plans", plans)
	client.ActingAs(&student).Get("/plus").AssertRedirect("/dashboard")
	if !permissions.Exists(permissions.PaymentsManage) {
		t.Fatal("the permission is not on the Roles screen")
	}
}

func TestStaffOpenTheExamPlanWithoutPlus(t *testing.T) {
	client := tests.New(t)
	for _, role := range []models.LegacyRole{models.Admin, models.Teacher} {
		staff := client.Create(factories.Staff(role).HasOne("student", factories.StudentProfile))
		as := client.ActingAs(&staff).From("/exam-plan")
		as.Get("/exam-plan").AssertOK().AssertInertia("Plus/ExamPlan")
		as.Put("/exam-plan", url.Values{"exam_on": {time.Now().AddDate(0, 0, 30).Format(time.DateOnly)}}).AssertRedirect("/exam-plan")
		// Plus is not for them, so its page would only send them back to the dashboard.
		hidden := as.Get("/dashboard").AssertOK().Prop[[]string]("hiddenPages")
		if !slices.Contains(hidden, "/plus") || slices.Contains(hidden, "/exam-plan") {
			t.Errorf("%s: got hidden pages %v", role, hidden)
		}
	}

	openPayments(t, client, func(p *settings.Plans) { p.Student.ExamPlan = settings.ForNobody })
	staff := client.Create(factories.Staff(models.Admin).HasOne("student", factories.StudentProfile))
	client.ActingAs(&staff).Get("/exam-plan").AssertRedirect("/plus")
}

func TestPlusRaisesTheLimitsOfBattlesGroupsAndAI(t *testing.T) {
	client := tests.New(t)
	openPayments(t, client, func(p *settings.Plans) { p.Student.BattlesPerDay, p.Student.Groups = 2, 2 })
	changeGroups(t, client, func(s *settings.Settings) {
		s.Battles.PerDay, s.Groups.Max = 1, 1
		s.AILimits.Students, s.AILimits.Plus = 3, 9
	})
	ctx := client.Context()
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin))
	battle := url.Values{"subject_id": {id(subject(t, client, "ssc_che").ID)}}
	group := func(name string) error { _, err := actions.CreateGroup(ctx, student.ID, name, 100); return err }
	as := client.ActingAs(&student).From("/battles")

	as.Post("/battles", battle).AssertValid()
	as.Post("/battles", battle).AssertRedirectBackWithErrors("battle")
	if err := group("One"); err != nil {
		t.Fatal(err)
	}
	if err := group("Two"); err != actions.ErrGroupLimitFree {
		t.Fatalf("got %v", err)
	}

	client.ActingAs(&admin).From("/admin/payments").Post("/admin/plan-days", url.Values{"who": {*student.Email}, "days": {"7"}, "note": {"Scholarship"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plan_days", db.Values{"user_id": student.ID, "source": "staff", "days": 7, "given_by": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "plan.days_given"})
	as.Post("/battles", battle).AssertValid()
	as.Post("/battles", battle).AssertRedirectBackWithErrors("battle")
	if err := group("Two"); err != nil {
		t.Fatal(err)
	}
	if err := group("Three"); err != actions.ErrAlreadyInGroups {
		t.Fatalf("got %v", err)
	}
	if access, _, err := actions.StudentAI(ctx, student.ID); err == nil && access.PerDay != 9 {
		t.Fatalf("got %d AI requests a day", access.PerDay)
	}
}

func TestTeacherProAddsSetsAndTakesTheLineOffPapers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	admin := client.Create(factories.Staff(models.Admin))
	chapter := chapterOf(t, client, "ssc_che", 2)
	mcqIn(t, client, chapter, "Which one is a metal?")
	make := func() url.Values {
		return url.Values{"school": {"A school"}, "title": {"Class test"}, "minutes": {"20"}, "version": {"bn"},
			"subject_id": {id(chapter.SubjectID)}, "chapter_ids[0]": {id(chapter.ID)}, "mcqs": {"1"}, "written": {"0"}}
	}
	as := client.ActingAs(&teacher).From("/teacher/papers/create")
	as.Post("/teacher/papers", make()).AssertValid()
	paper, err := model.Query[models.TeacherPaper]().WhereEq("teacher_id", teacher.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	at := fmt.Sprintf("/teacher/papers/%d", paper.ID)
	// While nobody can buy the plan, papers carry no line.
	as.Get(at).AssertOK().AssertProp("tools.clean", true).AssertProp("tools.sets", false).AssertProp("tools.offer", true)
	openPayments(t, client, func(p *settings.Plans) { p.Teacher.PapersFree = 1 })
	as.Get(at).AssertProp("tools.clean", false)
	as.Post("/teacher/papers", make()).AssertRedirectBackWithErrors("mcqs")

	as.Get("/teacher/plan").AssertOK().AssertInertia("Teacher/Plan").AssertProp("view.lengths.0.amount", 149)
	as.From("/teacher/plan").Post("/teacher/plan/payments", payment(url.Values{"amount": {"149"}})).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/payments").Put(fmt.Sprintf("/admin/payments/%d", lastPayment(t, client).ID), url.Values{"status": {"approved"}}).AssertRedirectBackWithoutErrors()
	if u := reload(t, client, teacher); u.TeacherProUntil == nil || u.PremiumUntil != nil {
		t.Fatal("the teacher did not get Teacher Pro, or got Plus")
	}
	pro := reload(t, client, teacher)
	as = client.ActingAs(&pro).From("/teacher/papers/create")
	as.Get(at).AssertProp("tools.clean", true).AssertProp("tools.sets", true).AssertProp("tools.offer", false)
	as.Post("/teacher/papers", make()).AssertValid()
}

func TestPeopleHearBeforeAndAfterTheirPlanEnds(t *testing.T) {
	client := tests.New(t)
	openPayments(t, client)
	ctx := client.Context()
	now := date.Now(ctx)
	until := func(days int) models.User {
		u := client.Create(factories.Student)
		if err := model.Update(ctx, &u, db.Values{"premium_until": now.AddDate(0, 0, days)}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	soon, later, ended, long := until(2), until(10), until(-1), until(-30)
	for range 2 {
		if err := actions.RemindPlans(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		user models.User
		want int64
	}{{soon, 1}, {later, 0}, {ended, 1}, {long, 0}} {
		n, err := db.Table("inbox_messages").WhereEq("user_id", c.user.ID).WhereEq("url", "/plus").Count(ctx)
		if err != nil || int64(n) != c.want {
			t.Errorf("got %d messages (%v), want %d", n, err, c.want)
		}
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": ended.ID, "title_en": "Prostuti Plus has ended"})
}

func TestTheExamPlanSpreadsChaptersOverTheDaysLeft(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.TravelTo(time.Date(2027, 1, 4, 6, 0, 0, 0, time.UTC)) // Monday
	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/exam-plan").AssertRedirect("/plus")
	if _, _, err := actions.AddPlanDays(ctx, actions.NewPlanDays{UserID: student.ID, Plan: settings.StudentPlan, Days: 30, Source: models.DaysStaff, Ref: "test"}); err != nil {
		t.Fatal(err)
	}
	student = reload(t, client, student)
	as := client.ActingAs(&student).From("/exam-plan")
	if _, err := db.Table("exam_routines").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	as.Get("/exam-plan").AssertOK().AssertInertia("Plus/ExamPlan").AssertProp("plan.exam_on", "")
	as.Put("/exam-plan", url.Values{"exam_on": {"2027-01-04"}}).AssertRedirectBackWithErrors("exam_on")
	as.Put("/exam-plan", url.Values{"exam_on": {"soon"}}).AssertRedirectBackWithErrors("exam_on")
	as.Put("/exam-plan", url.Values{"exam_on": {"2027-01-24"}}).AssertRedirectBackWithoutErrors()

	student = reload(t, client, student)
	plan, err := actions.ExamPlanOf(ctx, &student)
	if err != nil {
		t.Fatal(err)
	}
	if plan.DaysLeft != 20 || !plan.Own || len(plan.Days) != 7 || plan.PerDay < 1 || plan.PerDay > 4 || plan.Chapters == 0 {
		t.Fatalf("got %+v", plan)
	}
	if !plan.Days[4].Mock || plan.Days[3].Mock {
		t.Fatal("the mock test is not on Friday")
	}
	seen := map[int64]bool{}
	for _, d := range plan.Days {
		for _, c := range d.Chapters {
			if seen[c.ID] {
				t.Fatalf("%s is in the week twice", c.Name)
			}
			seen[c.ID] = true
		}
	}

	// A chapter practised today counts for today and leaves the list; one that is strong leaves the plan.
	today := actions.Today(ctx)
	chapters := plan.Days[0].Chapters
	for i, level := range []int{models.Practised, models.Strong} {
		c := plan.Days[i].Chapters[0]
		if err := model.Create(ctx, &models.Mastery{UserID: student.ID, ChapterID: c.ID, Answered: 10, Correct: 8, Score: 80, Level: level, LastOn: new(today.AddDate(0, 0, -i))}); err != nil {
			t.Fatal(err)
		}
	}
	next, err := actions.ExamPlanOf(ctx, &student)
	if err != nil {
		t.Fatal(err)
	}
	if next.Strong != 1 || len(next.DoneToday) != 1 || len(next.Days[0].Chapters) != plan.PerDay-1 || next.Days[0].Kind != "study" {
		t.Fatalf("got strong %d, done %d, first day %+v", next.Strong, len(next.DoneToday), next.Days[0])
	}
	for _, d := range next.Days {
		for _, c := range d.Chapters {
			if c.ID == chapters[0].ID || c.ID == plan.Days[1].Chapters[0].ID {
				t.Fatalf("%s is still in the plan", c.Name)
			}
		}
	}

	// The last day is the exam itself.
	client.TravelTo(time.Date(2027, 1, 23, 6, 0, 0, 0, time.UTC))
	if last, err := actions.ExamPlanOf(ctx, &student); err != nil || len(last.Days) != 2 || last.Days[1].Kind != "exam" {
		t.Fatalf("got %+v (%v)", last.Days, err)
	}
}
