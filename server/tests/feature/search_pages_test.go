package feature_test

import (
	"fmt"
	"image"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/settings"
	"app/tests"
)

// Most robots do not run JavaScript, so the words must be in what the server sends.
func TestPublicPagesCarryTheirWordsInTheFirstHTML(t *testing.T) {
	client := tests.New(t)
	openLab(t, client, nil)

	for path, words := range map[string]string{
		"/": "একটি ফ্রি পরীক্ষার প্রস্তুতির ওয়েবসাইট", "/try-lab": "৩ডি বিজ্ঞান ল্যাব", "/for-parents": "তিনটি ধাপ", "/for-teachers": "ক্লাস খুলুন",
		"/help": "প্রস্তুতি কী?", "/contact": "যোগাযোগ", "/privacy": "<h2", "/terms": `id="paid-plans"`, "/register": "অ্যাকাউন্ট", "/login": "সাইন ইন",
	} {
		if path == "/help" {
			if err := seeders.Help(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
		page := client.NewBrowser().Get(path).AssertOK().AssertSee(`<html lang="bn"`)
		_, first, found := strings.Cut(page.Body, `<div id="first"`)
		first, _, _ = strings.Cut(first, `data-page="app"`)
		if !found || !strings.Contains(first, "<h1") || !strings.Contains(first, words) {
			t.Errorf("%s: the first HTML does not say %q", path, words)
		}
		page.AssertLink("canonical", "http://localhost"+path).AssertMeta("og:image", "http://localhost/images/share.png")
	}

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/help").AssertOK().AssertDontSee(`id="first"`)
}

func TestTheServerKnowsTheBanglaOfEveryTextItDraws(t *testing.T) {
	call := regexp.MustCompile(`\bp\.T\("((?:[^"\\]|\\.)*)"`)
	found := 0
	for _, path := range []string{
		"home/home.go", "visitorlab/visitorlab.go", "parents/parents.go", "teacherguide/teacherguide.go", "help/help.go",
		"contactmessages/contactmessages.go", "registrations/registrations.go", "sessions/sessions.go",
	} {
		source, err := os.ReadFile("../../handlers/" + path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range call.FindAllStringSubmatch(string(source), -1) {
			found++
			if !publicpage.Known(m[1]) {
				t.Errorf("%s: %q is not in resources/js/lang/bn.ts", path, m[1])
			}
		}
	}
	if found < 30 {
		t.Errorf("found only %d texts", found)
	}
}

func TestASubjectOfManyGroupsHasOneMainAddress(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	subject, err := db.Table("subjects").WhereEq("slug", "ssc_phy").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	business := trackOf(t, client, "ssc-business")
	if err := db.Table("subject_track").Insert(ctx, db.Values{"subject_id": subject, "track_id": business.ID}); err != nil {
		t.Fatal(err)
	}

	main := "/learn/ssc/ssc-science/ssc_phy"
	for _, path := range []string{main, "/learn/ssc/ssc-business/ssc_phy"} {
		client.Get(path).AssertOK().AssertLink("canonical", "http://localhost"+main)
		client.Get(path+"/1").AssertOK().AssertLink("canonical", "http://localhost"+main+"/1").AssertSchema("BreadcrumbList")
	}
	client.Get("/sitemap.xml").AssertOK().AssertSee(main + "/1</loc>").AssertSee("<lastmod>").
		AssertSee("/learn/ssc/ssc-business</loc>").AssertDontSee("/learn/ssc/ssc-business/ssc_phy").AssertSee("/for-parents</loc>")
	client.Get("/learn/ssc/nothing").AssertNotFound().AssertMeta("robots", "noindex")
}

func searchForm(key string, change url.Values) url.Values {
	page := seo.BuiltIn[key]
	form := url.Values{
		"key": {key}, "title_bn": {page.TitleBn}, "title_en": {page.TitleEn}, "description_bn": {page.DescriptionBn},
		"description_en": {page.DescriptionEn}, "intro_bn": {page.IntroBn}, "intro_en": {page.IntroEn},
	}
	for name, value := range change {
		form[name] = value
	}

	return form
}

func TestAdminsWriteTheSearchWordsAndADeployKeepsThem(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	if err := seeders.SearchPages(ctx); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&reviewer).Get("/admin/search").AssertForbidden()
	client.ActingAs(&reviewer).From("/admin").Put("/admin/search", searchForm("learn", nil)).AssertForbidden()
	as := client.ActingAs(&owner).From("/admin/search")
	as.Get("/admin/search").AssertOK().AssertInertia("Admin/Search").AssertProp("pages.0.key", "home").AssertProp("pages.0.edited", false)

	as.Put("/admin/search", searchForm("learn", url.Values{"title_bn": {""}})).AssertRedirectBackWithErrors("title_bn")
	as.Put("/admin/search", searchForm("learn", url.Values{"title_bn": {"{chapter} MCQ"}})).AssertRedirectBackWithErrors("title_bn")
	as.Put("/admin/search", searchForm("nothing", nil)).AssertRedirectBackWithErrors("key")
	as.Put("/admin/search", searchForm("learn", url.Values{"title_bn": {"সব ক্লাসের MCQ | {site}"}, "intro_bn": {"প্রথম।\n\nদ্বিতীয়।"}})).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "search.page_updated", "user_id": owner.ID})
	visitor := client.NewBrowser()
	visitor.Get("/learn").AssertOK().AssertTitle("সব ক্লাসের MCQ | Prostuti").AssertMeta("og:title", "সব ক্লাসের MCQ | Prostuti").AssertSee(">দ্বিতীয়।</p>")

	// The project changes the words of two pages: only the one nobody edited follows.
	older := seo.BuiltIn["help"]
	older.TitleBn = "Older"
	if err := seo.Save(ctx, older, true); err != nil {
		t.Fatal(err)
	}
	if err := seeders.SearchPages(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("search_pages", db.Values{"key": "help", "title_bn": seo.BuiltIn["help"].TitleBn})
	client.AssertDatabaseHas("search_pages", db.Values{"key": "learn", "title_bn": "সব ক্লাসের MCQ | {site}"})

	// Putting the original words back lets the page follow the project again.
	as.Put("/admin/search", searchForm("learn", nil)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("search_pages", db.Values{"key": "learn", "file_sum": seo.Sum(seo.BuiltIn["learn"])})
}

func TestAdminsChooseTheSharePicture(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	client.ActingAs(&reviewer).From("/admin").Post("/admin/search/picture", nil).AssertForbidden()

	as := client.ActingAs(&owner).From("/admin/search")
	as.Upload("/admin/search/picture", nil, picture(t, "picture", 300, 100, 0)).AssertRedirectBackWithErrors("picture")
	as.Upload("/admin/search/picture", nil, picture(t, "picture", 1000, 1000, 0)).AssertRedirectBackWithoutErrors()
	cfg, err := settings.Get(client.Context())
	if err != nil || cfg.Search.Share == "" {
		t.Fatal(cfg.Search, err)
	}
	client.NewBrowser().Get("/learn").AssertOK().AssertSee(cfg.Search.Share)
	as.Post("/admin/search/picture", nil).AssertRedirectBackWithoutErrors()
	client.NewBrowser().Get("/learn").AssertOK().AssertMeta("og:image", "http://localhost/images/share.png")
}

func TestADeployMakesAnOldLargeLogoSmaller(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := storage.Use("public").Put(ctx, "site/old.png", picture(t, "logo", 800, 200, 0).Content); err != nil {
		t.Fatal(err)
	}
	changeSettings(t, client, func(s *settings.Settings) { s.Website.Logo = "site/old.png"; s.Website.LogoDark = "site/gone.png" })
	for range 2 {
		if err := seeders.SiteLogos(ctx); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := settings.Get(ctx)
	if err != nil || cfg.Website.Logo == "site/old.png" || cfg.Website.LogoDark != "site/gone.png" {
		t.Fatal(cfg.Website, err)
	}
	data, err := storage.Use("public").Get(ctx, cfg.Website.Logo)
	if err != nil {
		t.Fatal(err)
	}
	about, _, err := image.DecodeConfig(strings.NewReader(string(data)))
	if err != nil || about.Height > actions.LogoHeight {
		t.Fatal(about, err)
	}
}

func TestAdminsSetWhatRobotsRead(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	rules := func(change url.Values) url.Values {
		form := url.Values{"samples": {"3"}, "min_questions": {"1"}, "google_code": {""}, "bing_code": {""}}
		for name, value := range change {
			form[name] = value
		}

		return form
	}
	client.Get("/robots.txt").AssertOK().AssertSee("User-agent: *\nDisallow: /admin").AssertDontSee("GPTBot")
	client.ActingAs(&reviewer).From("/admin").Put("/admin/search/rules", rules(nil)).AssertForbidden()

	as := client.ActingAs(&owner).From("/admin/search")
	as.Put("/admin/search/rules", rules(url.Values{"samples": {"0"}})).AssertRedirectBackWithErrors("samples")
	as.Put("/admin/search/rules", rules(url.Values{"google_code": {`<script src="abc_DEF-1234567890">`}})).AssertRedirectBackWithErrors("google_code")
	as.Put("/admin/search/rules", rules(url.Values{"blocked[]": {"googlebot"}})).AssertRedirectBackWithErrors("blocked.0")
	as.Put("/admin/search/rules", rules(url.Values{
		"blocked[]": {"openai-training", "claude-search"}, "google_code": {`<meta name="google-site-verification" content="abc_DEF-1234567890" />`},
	})).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "search.rules_updated", "user_id": owner.ID})

	visitor := client.NewBrowser()
	visitor.Get("/robots.txt").AssertOK().AssertSee("User-agent: GPTBot\nDisallow: /\n").AssertSee("User-agent: Claude-SearchBot\nUser-agent: Claude-User\nDisallow: /\n").AssertDontSee("OAI-SearchBot")
	visitor.Get("/").AssertOK().AssertMeta("google-site-verification", "abc_DEF-1234567890")
	visitor.Get("/learn").AssertOK().AssertMetaMissing("google-site-verification")
	chapter := visitor.Get("/learn/ssc/ssc-science/ssc_phy/1").AssertOK().AssertMetaMissing("robots")
	if shown := strings.Count(chapter.Body, "✓ উত্তর"); shown != 3 {
		t.Errorf("the page shows %d questions", shown)
	}

	// A chapter with too little on it stays open, but search engines are not sent there.
	as.Put("/admin/search/rules", rules(url.Values{"min_questions": {"100"}})).AssertRedirectBackWithoutErrors()
	visitor.Get("/learn/ssc/ssc-science/ssc_phy/1").AssertOK().AssertMeta("robots", "noindex")
	visitor.Get("/sitemap.xml").AssertOK().AssertDontSee("/ssc_phy/1</loc>")
}

func TestOnePageCanHaveItsOwnWordsOrBeHidden(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.SuperAdmin)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	page := func(address, title, hidden string) url.Values {
		return url.Values{"address": {address}, "title_bn": {title}, "title_en": {""}, "description_bn": {""}, "description_en": {""}, "hidden": {hidden}}
	}
	const chapter = "/learn/ssc/ssc-science/ssc_phy/1"
	client.ActingAs(&reviewer).From("/admin").Post("/admin/search/overrides", page(chapter, "x", "false")).AssertForbidden()

	as := client.ActingAs(&owner).From("/admin/search")
	for _, address := range []string{"/dashboard", "/admin", "/circulars/Ab3dE5fG-name", "/learn/ssc/ssc-science/nothing/1", "%zz"} {
		as.Post("/admin/search/overrides", page(address, "x", "false")).AssertRedirectBackWithErrors("address")
	}
	as.Post("/admin/search/overrides", page("/", "", "true")).AssertRedirectBackWithErrors("hidden")
	as.Post("/admin/search/overrides", page(chapter, "", "false")).AssertRedirectBackWithErrors("title_bn")

	as.Post("/admin/search/overrides", page("https://prostuti.tech"+chapter+"/?x=1", "ভৌত রাশি | {site}", "false")).AssertRedirectBackWithoutErrors()
	visitor := client.NewBrowser()
	visitor.Get(chapter).AssertOK().AssertTitle("ভৌত রাশি | Prostuti").AssertSee(`name="description"`)
	visitor.Get("/sitemap.xml").AssertOK().AssertSee(chapter + "</loc>")

	as.Post("/admin/search/overrides", page(chapter, "", "true")).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("search_overrides", 1)
	visitor.Get(chapter).AssertOK().AssertMeta("robots", "noindex")
	visitor.Get("/sitemap.xml").AssertOK().AssertDontSee(chapter + "</loc>")

	id, err := db.Table("search_overrides").Value[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	as.Delete(fmt.Sprintf("/admin/search/overrides/%d", id)).AssertRedirectBackWithoutErrors()
	visitor.Get(chapter).AssertOK().AssertMetaMissing("robots")
}
