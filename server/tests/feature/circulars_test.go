package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func postCircular(title, kind, deadline string, tracks ...string) url.Values {
	v := url.Values{
		"kind": {kind}, "title_en": {title}, "title_bn": {title + " বাংলা"}, "organisation": {"Test Board"},
		"deadline": {deadline}, "link": {"https://example.gov.bd/circular"}, "published": {"true"},
		"apply_from": {"2027-01-01"}, "details": {"Eligibility: SSC pass."},
	}
	for _, t := range tracks {
		v.Add("tracks[]", t)
	}

	return v
}

func TestCircularsAreFilteredByTrackOnTheSiteAndInTheApp(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	science := client.Create(studentFrom("hsc-science", "Dhaka"))
	bcs := client.Create(studentFrom("job-bcs", "Dhaka"))

	client.ActingAs(&reviewer).From("/admin/circulars").Post("/admin/circulars", postCircular("X", "job", "2027-02-01T17:00")).AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/circulars")
	as.Post("/admin/circulars", postCircular("Bad", "lottery", "soon", "no-such-track")).AssertRedirectBackWithErrors("kind", "deadline", "tracks.0")
	as.Post("/admin/circulars", postCircular("DU Ka unit admission", "admission", "2027-02-01T17:00", "hsc-science")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/circulars", postCircular("46th BCS", "job", "2027-02-05T17:00", "job-bcs")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/circulars", postCircular("Scholarship for all", "admission", "2027-02-10T17:00")).AssertRedirectBackWithoutErrors()
	as.Post("/admin/circulars", postCircular("Old circular", "job", "2027-01-05T17:00", "job-bcs")).AssertRedirectBackWithoutErrors()
	hidden := postCircular("Draft circular", "job", "2027-02-05T17:00", "job-bcs")
	hidden.Set("published", "false")
	as.Post("/admin/circulars", hidden).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", map[string]any{"action": "circular.created", "user_id": admin.ID})

	du, err := model.Query[models.Circular]().WhereEq("title_en", "DU Ka unit admission").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2027, 2, 1, 11, 0, 0, 0, time.UTC); !du.Deadline.Equal(want) {
		t.Fatalf("deadline = %v, want %v (5pm Bangladesh time)", du.Deadline, want)
	}

	// The public page lists a student's own group by default, and any group on request.
	client.ActingAs(&science).Get("/circulars").AssertOK().
		AssertSee("DU Ka unit admission").AssertSee("Scholarship for all").AssertDontSee("46th BCS").AssertDontSee("Draft circular")
	client.Get("/circulars?track=job-bcs").AssertOK().
		AssertSee("46th BCS").AssertSee("Scholarship for all").AssertDontSee("DU Ka unit").AssertDontSee("Old circular")
	client.Get("/circulars?track=all&kind=job").AssertOK().AssertSee("46th BCS").AssertDontSee("Scholarship")

	// Each circular has its own page, reached by a readable link.
	client.Get(du.Path()).AssertOK().AssertSee("DU Ka unit admission").AssertSee("https://example.gov.bd/circular")
	client.Get("/circulars/" + id(du.ID)).AssertRedirect(du.Path())
	client.Get("/circulars/999999-nothing").AssertNotFound()

	// The app gets only the student's group.
	res := tokenBrowser(t, client, &bcs).Get("/api/v1/circulars").AssertOK()
	got := res.JSON[struct {
		Circulars []struct {
			TitleEn string `json:"title_en"`
			URL     string `json:"url"`
		} `json:"circulars"`
	}]()
	if len(got.Circulars) != 2 || got.Circulars[0].TitleEn != "46th BCS" || got.Circulars[1].TitleEn != "Scholarship for all" {
		t.Fatalf("app circulars = %+v", got.Circulars)
	}

	client.Get("/sitemap.xml").AssertOK().AssertSee(du.Path()).AssertDontSee("draft-circular")

	// Admins can switch the public pages off; the app keeps working.
	section := func(on string) url.Values {
		v := url.Values{}
		for _, k := range []string{"learn", "routines", "circulars"} {
			v.Set(k+"[on]", on)
			v.Set(k+"[title]", "Title")
			v.Set(k+"[description]", "Words.")
		}
		return v
	}
	off := section("false")
	off.Set("circulars[title]", "")
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", off).AssertRedirectBackWithErrors("circulars.title")
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", section("false")).AssertRedirectBackWithoutErrors()
	client.Get("/circulars").AssertNotFound()
	client.Get(du.Path()).AssertNotFound()
	tokenBrowser(t, client, &bcs).Get("/api/v1/circulars").AssertOK()
}

func TestCircularRemindersArriveOnceAFewDaysBeforeTheDeadline(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	science := client.Create(studentFrom("hsc-science", "Dhaka"))
	business := client.Create(studentFrom("hsc-business", "Dhaka"))
	client.ActingAs(&admin).From("/admin/circulars").
		Post("/admin/circulars", postCircular("DU Ka unit admission", "admission", "2027-01-20T17:00", "hsc-science")).AssertRedirectBackWithoutErrors()

	// Ten days out: nothing yet.
	tick(t, client)
	if n := len(messagesOf(t, client, science.ID)); n != 0 {
		t.Fatalf("reminded %d times ten days before", n)
	}

	// Just inside three days: the science student is told once; the business student never.
	client.TravelTo(dhakaTime(2027, 1, 17, 17, 30))
	tick(t, client)
	tick(t, client)
	got := messagesOf(t, client, science.ID)
	if len(got) != 1 || got[0].Kind != models.NoteNews || got[0].URL == nil || *got[0].URL == "" {
		t.Fatalf("science reminders = %+v", got)
	}
	if n := len(messagesOf(t, client, business.ID)); n != 0 {
		t.Fatalf("business student reminded %d times", n)
	}

	// After the deadline nothing more is sent, even to a student who joins late.
	late := client.Create(studentFrom("hsc-science", "Dhaka"))
	client.TravelTo(dhakaTime(2027, 1, 21, 9, 0))
	tick(t, client)
	if n := len(messagesOf(t, client, late.ID)); n != 0 {
		t.Fatalf("reminded after the deadline")
	}
}
