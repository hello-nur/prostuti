package feature_test

import (
	"math"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/smsgateway"
	"app/tests"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.001 }

func TestCostDashboardSumsEachLine(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	student := client.Create(studentFrom("ssc-science", "Dhaka"))

	ai := func(purpose string, tokens int, at time.Time) {
		if err := db.Table("ai_requests").Insert(ctx, db.Values{
			"purpose": purpose, "provider": "groq", "model": "test", "ok": true, "tokens": tokens, "created_at": at, "updated_at": at,
		}); err != nil {
			t.Fatal(err)
		}
	}
	ai("tutor", 500_000, dhakaTime(2027, 1, 8, 10, 0))
	ai("write", 250_000, dhakaTime(2027, 1, 8, 23, 0))
	ai("tutor", 1_000_000, dhakaTime(2027, 1, 9, 1, 0))  // just after midnight in Bangladesh: the 9th, though the 8th in UTC
	ai("tutor", 9_000_000, dhakaTime(2027, 1, 10, 9, 0)) // today is not finished, so not shown

	cfg, err := settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dhakaTime(2027, 1, 9, 15, 0))
	if _, err := smsgateway.Send(ctx, cfg, smsgateway.PurposeSignIn, "+8801712345678", "Your Prostuti code is 123456"); err != nil {
		t.Fatal(err)
	}
	if _, err := smsgateway.Send(ctx, cfg, smsgateway.PurposeAlert, "+8801712345678", "প্রস্তুতি: এটি একটি দীর্ঘ বাংলা বার্তা যা সত্তরটি অক্ষরের বেশি, তাই এটি দুটি অংশে পাঠানো হবে বলে আমরা আশা করি।"); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	client.AssertDatabaseHas("sms_sends", map[string]any{"purpose": smsgateway.PurposeAlert, "segments": 2})
	if err := db.Table("xp_events").Insert(ctx, db.Values{"user_id": student.ID, "kind": models.XPDaily, "ref": "day:x", "points": 5, "day": time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC), "created_at": dhakaTime(2027, 1, 9, 12, 0)}); err != nil {
		t.Fatal(err)
	}

	prices := url.Values{"ai_taka_per_million": {"100"}, "sms_taka": {"0.5"}, "server_taka_per_month": {"3100"}}
	client.ActingAs(&reviewer).From("/admin/costs").Put("/admin/costs", prices).AssertForbidden()
	client.ActingAs(&admin).From("/admin/costs").Put("/admin/costs", prices).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "settings.costs_updated", "user_id": admin.ID})

	page := client.ActingAs(&admin).Get("/admin/costs").AssertOK().AssertInertia("Admin/Costs")
	costs := page.Prop[actions.Costs]("costs")
	if len(costs.Days) != 14 || costs.Days[13].Format(time.DateOnly) != "2027-01-09" {
		t.Fatalf("days = %v", costs.Days)
	}
	line := func(kind, key string) actions.CostLine {
		for _, l := range costs.Lines {
			if l.Kind == kind && l.Key == key {
				return l
			}
		}
		t.Fatalf("no %s %s line in %+v", kind, key, costs.Lines)
		return actions.CostLine{}
	}
	tutor, write, sms, server := line("ai", "tutor"), line("ai", "write"), line("sms", "sms"), line("server", "server")
	// January has 31 days, so the 3,100 taka server bill is 100 taka a day.
	checks := []struct {
		name      string
		got, want float64
	}{
		{"tutor on the 8th", tutor.Taka[12], 50}, {"tutor on the 9th", tutor.Taka[13], 100}, {"tutor sum", tutor.Sum, 150},
		{"write on the 8th", write.Taka[12], 25}, {"sms on the 9th", sms.Taka[13], 1.5}, {"server a day", server.Taka[0], 100},
		{"total on the 9th", costs.Total[13], 100 + 1.5 + 100}, {"total on the 8th", costs.Total[12], 50 + 25 + 100},
		{"week", costs.Week, 150 + 25 + 1.5 + 700},
	}
	for _, c := range checks {
		if !near(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if sms.Count[13] != 3 || tutor.Count[13] != 1_000_000 {
		t.Errorf("counts: sms %v, tutor %v", sms.Count[13], tutor.Count[13])
	}
	if costs.WeeklyActive != 1 || costs.PerStudent == nil || !near(*costs.PerStudent, costs.Week) {
		t.Errorf("per student = %v of %d", costs.PerStudent, costs.WeeklyActive)
	}
}

func TestSponsorCreditShowsOnlyOnAllowedTrackPages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))

	client.ActingAs(&admin).From("/admin/costs").Upload("/admin/sponsors", map[string][]string{
		"name": {"Bad"}, "link": {"javascript:alert(1)"},
	}, webtest.File{Field: "logo", Name: "logo.exe", Content: []byte("x")}).AssertRedirectBackWithErrors("link", "logo")
	client.ActingAs(&admin).From("/admin/costs").Upload("/admin/sponsors", map[string][]string{
		"name": {"Green Bank Foundation"}, "link": {"https://greenbank.example/csr"}, "active": {"true"},
		"tracks[]": {"ssc-science", "class-3"},
	}, webtest.FakeImage("logo", "logo.png", 200, 60)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "sponsor.created", "user_id": admin.ID})
	sponsor, err := model.Query[models.Sponsor]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(sponsor.Tracks.V) != 1 || sponsor.Tracks.V[0] != "ssc-science" || sponsor.LogoPath == nil {
		t.Fatalf("sponsor = %+v (Class 1–5 must be dropped, logo kept)", sponsor)
	}
	// Even if a Class 1–5 group got onto the list, its page stays clear.
	if _, err := db.Table("sponsors").WhereEq("id", sponsor.ID).Update(client.Context(), db.Values{"tracks": db.JSON[[]string]{V: []string{"ssc-science", "class-3"}}}); err != nil {
		t.Fatal(err)
	}

	client.Get("/learn/ssc/ssc-science").AssertOK().AssertSee("Supported by Green Bank Foundation").AssertSee("https://greenbank.example/csr")
	client.Get("/learn/primary/class-3").AssertOK().AssertDontSee("Green Bank")
	client.Get("/learn/ssc/ssc-business").AssertOK().AssertDontSee("Green Bank")
	client.Get("/learn/ssc/ssc-science/ssc_phy").AssertOK().AssertDontSee("Green Bank")

	// Practice screens never carry it.
	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertDontSee("Green Bank")
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertDontSee("Green Bank")

	// Hidden, it leaves the page.
	client.ActingAs(&admin).From("/admin/costs").Put("/admin/sponsors/"+id(sponsor.ID), url.Values{
		"name": {"Green Bank Foundation"}, "link": {"https://greenbank.example/csr"}, "tracks[]": {"ssc-science"},
	}).AssertRedirectBackWithoutErrors()
	client.Get("/learn/ssc/ssc-science").AssertOK().AssertDontSee("Green Bank")
}
