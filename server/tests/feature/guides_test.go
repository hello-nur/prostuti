package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/guides"
	"app/models"
	"app/tests"
)

func TestAnyoneReadsTheAboutPageAndTheGuides(t *testing.T) {
	client := tests.New(t)
	for _, seed := range []func(context.Context) error{seeders.Guides, seeders.Admission} {
		if err := seed(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	builtIn, err := guides.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	if len(builtIn) < 7 {
		t.Fatalf("only %d guides came with the project", len(builtIn))
	}
	list := client.Get("/guides").AssertOK().AssertSee("/guides/admission/du-a")
	sitemap := client.Get("/sitemap.xml").AssertOK().AssertSee("/guides</loc>").AssertSee("/guides/admission/du-a</loc>")
	for _, g := range builtIn {
		page := client.Get(g.Path()).AssertOK().AssertLink("canonical", "http://localhost"+g.Path())
		sitemap.AssertSee(g.Path() + "</loc>")
		main, _, _ := strings.Cut(page.Body, "<footer")
		if strings.Contains(main, "{site") || strings.Contains(main, "**") {
			t.Errorf("%s shows a sign that should be gone", g.Slug)
		}
		for _, s := range g.Sources.V {
			page.AssertSee(s.Link)
		}
		if g.Practice != "" {
			client.Get(g.Practice).AssertOK()
		}
		if g.Slug != models.AboutGuide {
			list.AssertSee(g.Path())
		}
	}
	client.Get("/about").AssertTitle("প্রস্তুতি সম্পর্কে | Prostuti")
	client.Get("/guides/about").AssertRedirect("/about")
	client.Get("/guides/nothing").AssertNotFound()
	client.Get("/guides/admission/nothing").AssertNotFound()
	client.Get("/guides/admission/du-a").AssertOK().AssertSee("পদার্থবিজ্ঞান").AssertSee("0.25").AssertSee("https://admission.eis.du.ac.bd").AssertDontSee("admissioncircular.bd").AssertSchema("BreadcrumbList")
	client.Get("/guides/admission/kuet").AssertOK().AssertSee("কাটা যায় না")

	client.From("/guides/bcs").Post("/language", url.Values{"_method": {"PUT"}, "language": {"en"}})
	client.Get("/guides/bcs").AssertOK().AssertTitle("BCS exam guide | Prostuti").AssertSee("Facts checked on")
}

func TestAdminsWriteGuidesAndADeployKeepsTheirWords(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := seeders.Guides(ctx); err != nil {
		t.Fatal(err)
	}
	owner := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	form := func(slug string, change url.Values) url.Values {
		values := url.Values{
			"slug": {slug}, "title_bn": {"নতুন গাইড"}, "title_en": {"New guide"}, "description_bn": {"বর্ণনা"}, "description_en": {"Summary"},
			"body_bn": {"## শুরু\n- এক <script>"}, "body_en": {"## Start\n- one"}, "practice": {""}, "checked_on": {"2026-12-30"}, "published": {"true"}, "sort": {"9"},
		}
		for name, value := range change {
			values[name] = value
		}

		return values
	}
	client.ActingAs(&reviewer).From("/admin").Post("/admin/guides", form("new", nil)).AssertForbidden()
	as := client.ActingAs(&owner).From("/admin/guides")
	as.Get("/admin/guides").AssertOK().AssertInertia("Admin/Guides")
	as.Post("/admin/guides", form("bcs", nil)).AssertRedirectBackWithErrors("slug")
	as.Post("/admin/guides", form("Bad address", nil)).AssertRedirectBackWithErrors("slug")
	as.Post("/admin/guides", form("new", url.Values{"practice": {"//evil.example"}})).AssertRedirectBackWithErrors("practice")
	as.Post("/admin/guides", form("new", url.Values{"checked_on": {"2026-13-40"}})).AssertRedirectBackWithErrors("checked_on")
	as.Post("/admin/guides", form("new", url.Values{"sources[0][name]": {"Bad"}, "sources[0][link]": {"javascript:alert(1)"}})).AssertRedirectBackWithErrors("sources")
	as.Post("/admin/guides", form("new", url.Values{"sources[0][name]": {"BPSC"}, "sources[0][link]": {"https://bpsc.gov.bd/"}})).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "guide.created", "user_id": owner.ID})
	visitor := client.NewBrowser()
	visitor.Get("/guides/new").AssertOK().AssertSee("<li>এক &lt;script&gt;</li>").AssertSee("https://bpsc.gov.bd/")

	guide := func(slug string) models.Guide {
		t.Helper()
		g, err := model.Query[models.Guide]().WhereEq("slug", slug).First(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return g
	}
	address := func(slug string) string { return fmt.Sprintf("/admin/guides/%d", guide(slug).ID) }
	as.Put(address("bcs"), form("other", nil)).AssertRedirectBackWithErrors("slug")
	as.Put(address("about"), form("about", url.Values{"published": {"false"}})).AssertRedirectBackWithErrors("published")
	as.Delete(address("bcs")).AssertRedirectBackWithErrors("guide")
	as.Put(address("bcs"), form("bcs", url.Values{"title_bn": {"আমার গাইড"}})).AssertRedirectBackWithoutErrors()
	as.Put(address("bank"), form("bank", url.Values{"published": {"false"}})).AssertRedirectBackWithoutErrors()
	visitor.Get("/guides/bank").AssertNotFound()

	// The project's own words come back only to guides nobody edited.
	if _, err := db.Table("guides").WhereEq("slug", "ssc").Update(ctx, db.Values{"title_bn": "পুরোনো"}); err != nil {
		t.Fatal(err)
	}
	stale := guide("ssc")
	sum, err := guides.Sum(stale)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("guides").WhereEq("id", stale.ID).Update(ctx, db.Values{"file_sum": sum}); err != nil {
		t.Fatal(err)
	}
	if err := seeders.Guides(ctx); err != nil {
		t.Fatal(err)
	}
	if got := guide("bcs").TitleBn; got != "আমার গাইড" {
		t.Errorf("the deploy changed an edited guide to %q", got)
	}
	if guide("bank").Published {
		t.Error("the deploy published a guide an admin had hidden")
	}
	if got := guide("ssc").TitleBn; got == "পুরোনো" {
		t.Error("the deploy left an old text of its own")
	}

	as.Delete(address("new")).AssertRedirectBackWithoutErrors()
	visitor.Get("/guides/new").AssertNotFound()
}

// Records' numbers are letters in the addresses visitors use, but a guide and a unit open by their names.
func TestGuidesOpenByNameOnTheRealSite(t *testing.T) {
	client, _ := sealedClient(t)
	for _, seed := range []func(context.Context) error{seeders.Guides, seeders.Admission} {
		if err := seed(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"/about", "/guides/bcs", "/guides/admission/du-a"} {
		client.Get(path).AssertOK()
	}
	owner := client.Create(factories.SuperAdmin)
	client.ActingAs(&owner).Get("/admin/guides").AssertOK().AssertInertia("Admin/Guides")
	client.ActingAs(&owner).Get("/admin/search").AssertOK().AssertInertia("Admin/Search")
}
