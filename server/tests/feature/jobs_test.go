package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestJobCircularsAreListedByCategoryAndStatusWithASearch(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	category := func(slug string) string {
		c, err := model.Query[models.JobCategory]().WhereEq("slug", slug).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return id(c.ID)
	}
	as := client.ActingAs(&admin).From("/admin/circulars")
	post := func(title, slug, opens, deadline string, more url.Values) {
		t.Helper()
		v := postCircular(title, "job", deadline)
		v.Set("apply_from", opens)
		v.Set("job_category_id", category(slug))
		for key, values := range more {
			v[key] = values
		}
		as.Post("/admin/circulars", v).AssertRedirectBackWithoutErrors()
	}
	post("Water board posts", "ministry", "2027-01-01", "2027-01-12T17:00", url.Values{
		"posts[0][name]": {"Work Assistant"}, "posts[0][places]": {"1468"}, "posts[0][needs]": {"HSC pass"},
		"posts[1][name]": {"Office Assistant"}, "posts[1][places]": {"284"},
		"how_to_apply": {"Open the portal.\n\n Pay the fee. "}, "apply_link": {"https://jobs.example.gov.bd/"}, "fee": {"100 taka"},
	})
	post("Bank officer", "bank", "2027-01-01", "2027-01-30T17:00", url.Values{"vacancies": {"50"}})
	post("Railway guard", "railway", "2027-01-15", "2027-02-15T17:00", nil)
	post("Old bank job", "bank", "2026-12-01", "2027-01-05T17:00", nil)
	as.Post("/admin/circulars", postCircular("DU Ka unit", "admission", "2027-02-01T17:00")).AssertRedirectBackWithoutErrors()

	visitor := client.NewBrowser()
	visitor.From("/jobs").Put("/language", url.Values{"language": {"en"}})

	open := visitor.Get("/jobs").AssertOK().AssertSee("Water board posts").AssertSee("1,752").AssertSee("2 days left").AssertSee("12 January 2027").
		AssertSee("Bank officer").AssertDontSee("Railway guard").AssertDontSee("Old bank job").AssertDontSee("DU Ka unit")
	if strings.Index(open.Body, "Water board posts") > strings.Index(open.Body, "Bank officer") {
		t.Error("the circular closing soonest is not first")
	}
	visitor.Get("/jobs?category=bank").AssertOK().AssertSee("Bank officer").AssertDontSee("Water board posts")
	visitor.Get("/jobs?status=upcoming").AssertOK().AssertSee("Railway guard").AssertSee("Opens in 5 days").AssertDontSee("Bank officer")
	visitor.Get("/jobs?status=closed").AssertOK().AssertSee("Old bank job").AssertDontSee("Bank officer")
	visitor.Get("/jobs?status=all").AssertOK().AssertSee("Old bank job").AssertSee("Railway guard").AssertSee("Water board posts")
	// The search reads the names of the posts too, and a % is only a %.
	visitor.Get("/jobs?q=office+assistant").AssertOK().AssertSee("Water board posts").AssertDontSee("Bank officer")
	visitor.Get("/jobs?q=%25").AssertOK().AssertDontSee("Water board posts").AssertSee("No job circulars here right now.")

	water, err := model.Query[models.Circular]().WhereEq("title_en", "Water board posts").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	visitor.Get(water.Path()).AssertOK().AssertSee("Work Assistant").AssertSee("1,468 posts").AssertSee("HSC pass").AssertSee("100 taka").
		AssertSee(">Pay the fee.</li>").AssertSee(`href="https://jobs.example.gov.bd/"`).AssertSee(`href="https://example.gov.bd/circular"`).
		AssertSee("/jobs?category=ministry").AssertSee("/learn/jobs/job-govt")

	// Visitors read Bangla unless they choose English.
	client.NewBrowser().Get("/jobs").AssertOK().AssertSee("১২ জানুয়ারি ২০২৭").AssertSee("২ দিন বাকি").AssertSee("১,৭৫২")

	client.Get("/sitemap.xml").AssertOK().AssertSee("/jobs</loc>")
	off := url.Values{"learn[on]": {"true"}, "routines[on]": {"true"}, "circulars[on]": {"false"}}
	client.ActingAs(&admin).From("/admin/public-pages").Put("/admin/public-pages", off).AssertRedirectBackWithoutErrors()
	client.Get("/jobs").AssertNotFound()
}

func TestAJobCircularForNoGroupIsForJobSeekersOnly(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	pupil := client.Create(studentFrom("hsc-science", "Dhaka"))
	bcs := client.Create(studentFrom("job-bcs", "Dhaka"))
	client.ActingAs(&admin).From("/admin/circulars").Post("/admin/circulars", postCircular("Any job", "job", "2027-01-12T17:00")).AssertRedirectBackWithoutErrors()

	tokenBrowser(t, client, &pupil).Get("/api/v1/circulars").AssertOK().AssertDontSee("Any job")
	tokenBrowser(t, client, &bcs).Get("/api/v1/circulars").AssertOK().AssertSee("Any job")
	tick(t, client)
	if n := len(messagesOf(t, client, pupil.ID)); n != 0 {
		t.Errorf("a pupil was reminded of a job %d times", n)
	}
	if n := len(messagesOf(t, client, bcs.ID)); n != 1 {
		t.Errorf("a job seeker was reminded %d times, want once", n)
	}
}

func TestStaffKeepTheJobCategories(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	form := url.Values{"name_en": {"Health jobs"}, "name_bn": {"স্বাস্থ্য"}, "track": {"job-govt"}, "sort": {"5"}}

	client.ActingAs(&reviewer).From("/admin/circulars").Post("/admin/job-categories", form).AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/circulars")
	as.Post("/admin/job-categories", url.Values{"name_en": {""}, "track": {"no-such"}}).AssertRedirectBackWithErrors("name_en", "name_bn", "track")
	as.Post("/admin/job-categories", form).AssertRedirectBackWithoutErrors()
	health, err := model.Query[models.JobCategory]().WhereEq("slug", "health-jobs").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	v := postCircular("Nurse", "job", "2099-01-12T17:00")
	v.Set("job_category_id", id(health.ID))
	v.Set("posts[0][name]", "")
	v.Set("posts[0][places]", "3")
	as.Post("/admin/circulars", v).AssertRedirectBackWithErrors("posts.0.name")
	v.Set("posts[0][name]", "Senior nurse")
	as.Post("/admin/circulars", v).AssertRedirectBackWithoutErrors()

	form.Set("name_en", "Health")
	as.Put("/admin/job-categories/"+id(health.ID), form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("job_categories", map[string]any{"slug": "health-jobs", "name_en": "Health"})
	as.Delete("/admin/job-categories/" + id(health.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("circulars", map[string]any{"title_en": "Nurse", "job_category_id": nil, "vacancies": 3})
	for _, action := range []string{"created", "updated", "deleted"} {
		client.AssertDatabaseHas("audit_logs", map[string]any{"action": "job_category." + action, "user_id": admin.ID})
	}
}
