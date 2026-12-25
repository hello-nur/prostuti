package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

const boardPage = `<table>
<tr><td>২০২৭ সালের এসএসসি পরীক্ষার সময়সূচি</td><td><a href="/a.pdf">PDF</a></td><td>20-12-2026</td></tr>
<tr><td>২০২৭ সালের এইচএসসি পরীক্ষার ফরম পূরণ</td><td><a href="/b.pdf">PDF</a></td><td>21-12-2026</td></tr>
<tr><td>সকল শিক্ষার্থীর বৃত্তি সংক্রান্ত বিজ্ঞপ্তি</td><td><a href="/c.pdf">PDF</a></td><td>19-12-2026</td></tr>
<tr><td>প্রফেসর এর অনাপত্তি (NOC)</td><td><a href="/d.pdf">PDF</a></td><td>21-12-2026</td></tr>
<tr><td>২০২২ সালের এসএসসি পরীক্ষার পুরোনো বিজ্ঞপ্তি</td><td><a href="/e.pdf">PDF</a></td><td>21-12-2022</td></tr></table>`

// oneSource leaves only one source, on a page of the test's own.
func oneSource(t *testing.T, client *laraveltest.Client) models.OfficialSource {
	t.Helper()
	ctx := client.Context()
	if _, err := db.Table("official_sources").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	source := models.OfficialSource{NameEn: "Test Board", NameBn: "টেস্ট বোর্ড", URL: "https://test.gov.bd/notices", Collect: true, Active: true}
	if err := model.Create(ctx, &source); err != nil {
		t.Fatal(err)
	}

	return source
}

func TestOfficialNoticesReachTheStudentsTheyAreFor(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2026, 12, 23, 12, 0))
	oneSource(t, client)
	httpclienttest.New(client).Respond("test.gov.bd/*", httpclienttest.Text(boardPage))
	for range 2 {
		if err := actions.CollectOfficial(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if n, _ := model.Query[models.OfficialItem]().Count(client.Context()); n != 3 {
		t.Fatalf("want 3 items kept once each, got %d", n)
	}

	student := client.Create(studentFrom("ssc-science", "Dhaka"))
	as := client.ActingAs(&student)
	as.Get("/official").AssertOK().AssertInertia("Official").AssertProp("items.total", 1).
		AssertProp("items.data.0.link", "https://test.gov.bd/c.pdf").AssertProp("counts.routine", 1).AssertProp("counts.question", 0)
	as.Get("/official?kind=routine").AssertOK().AssertProp("items.data.0.link", "https://test.gov.bd/a.pdf").
		AssertProp("items.data.0.source.name_en", "Test Board")
	as.Get("/official?levels=all").AssertOK().AssertProp("items.total", 2)
}

func TestASourceThatCannotBeReadSaysWhy(t *testing.T) {
	client := tests.New(t)
	source := oneSource(t, client)
	httpclienttest.New(client).Respond("test.gov.bd/*", httpclienttest.Text("<title>Verifying you are not a robot</title>"))
	added, err := actions.CheckOfficialSource(client.Context(), &source)
	if err != nil || added != 0 || source.Problem == nil {
		t.Fatalf("want a problem and nothing added, got %d, %v, %v", added, source.Problem, err)
	}
}

func TestMarkingGuidesStayHiddenUntilStaffShowThem(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2026, 12, 23, 12, 0))
	source := oneSource(t, client)
	if err := model.Update(client.Context(), &source, db.Values{"hide_guides": true}); err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(client).Respond("test.gov.bd/*", httpclienttest.Text(`<table>
<tr><td>HSC 2026 Sociology 2nd paper Rubrics</td><td><a href="/g.pdf">PDF</a></td><td>20-12-2026</td></tr>
<tr><td>এইচএসসি ২০২৬ বাংলা নমুনা উত্তর</td><td><a href="/h.pdf">PDF</a></td><td>20-12-2026</td></tr>
<tr><td>এইচএসসি ২০২৬ নমুনা প্রশ্ন</td><td><a href="/q.pdf">PDF</a></td><td>20-12-2026</td></tr></table>`))
	if added, err := actions.CheckOfficialSource(client.Context(), &source); err != nil || added != 3 {
		t.Fatalf("want 3 items, got %d (%v)", added, err)
	}
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	client.ActingAs(&student).Get("/official?kind=question").AssertProp("items.total", 1).
		AssertProp("items.data.0.link", "https://test.gov.bd/q.pdf")

	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	client.ActingAs(&manager).From("/admin/official").Put("/admin/official/sources/"+strconv.FormatInt(source.ID, 10), url.Values{
		"name_en": {source.NameEn}, "name_bn": {source.NameBn}, "url": {source.URL}, "collect": {"1"}, "active": {"1"}, "hide_guides": {"0"},
	}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/official?kind=question").AssertProp("items.total", 3)
}

func TestStudentsFindPastBoardPapersWithTheirSource(t *testing.T) {
	client := tests.New(t)
	oneSource(t, client)
	for range 2 {
		if err := seeders.PaperLinks(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	all, err := actions.PaperLinks(client.Context(), "", "")
	if err != nil || len(all) != 256 {
		t.Fatalf("want 256 links kept once each, got %d (%v)", len(all), err)
	}
	for _, p := range all {
		if len(p.MCQBoards.V)+len(p.CQBoards.V) == 0 {
			t.Errorf("%s %s %d has no boards", p.Level, p.SubjectEn, p.Year)
		}
	}

	science := client.Create(studentFrom("ssc-science", "Dhaka"))
	client.ActingAs(&science).Get("/official").AssertOK().AssertProp("counts.question", 69).AssertProp("papers", []any{})
	client.ActingAs(&science).Get("/official?kind=question").AssertOK().AssertProp("papers.68.year", 2020).AssertPropMissing("papers.69").
		AssertProp("papers.0.source_name", "Satt Academy").AssertProp("papers.0.year", 2026)
	client.ActingAs(&science).Get("/official?kind=question&levels=all").AssertProp("papers.255.year", 2020)

	paper := all[0]
	path := "/admin/official/papers/" + strconv.FormatInt(paper.ID, 10)
	form := url.Values{
		"level": {paper.Level}, "subject_en": {paper.SubjectEn}, "subject_bn": {paper.SubjectBn}, "year": {strconv.Itoa(paper.Year)},
		"mcq_boards[]": {"Dhaka"}, "source_name": {"Satt Academy"}, "link": {paper.Link}, "hidden": {"1"},
	}
	client.ActingAs(&science).Put(path, form).AssertForbidden()
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	as := client.ActingAs(&manager).From("/admin/official")
	as.Post("/admin/official/papers", form).AssertInvalid("link")
	as.Put(path, form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "paper_link.updated"})
	if left, _ := actions.PaperLinks(client.Context(), "", ""); len(left) != 255 {
		t.Fatalf("want the hidden papers gone, got %d", len(left))
	}
	form.Del("mcq_boards[]")
	as.Put(path, form).AssertInvalid("mcq_boards")
}

func TestStaffManageOfficialSources(t *testing.T) {
	client := tests.New(t)
	source := oneSource(t, client)
	httpclienttest.New(client).Respond("test.gov.bd/*", httpclienttest.Text(boardPage))
	client.TravelTo(dhakaTime(2026, 12, 23, 12, 0))
	student := client.Create(studentFrom("hsc-science", "Dhaka"))
	client.ActingAs(&student).Get("/admin/official").AssertForbidden()

	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	as := client.ActingAs(&manager).From("/admin/official")
	as.Post("/admin/official/sources", url.Values{"name_en": {"X"}, "name_bn": {"এক্স"}, "url": {"http://127.0.0.1/admin"}, "collect": {"1"}}).
		AssertInvalid("url")
	as.Post("/admin/official/sources", url.Values{"name_en": {"Sylhet"}, "name_bn": {"সিলেট"}, "url": {"https://sylhetboard.gov.bd/n"}, "active": {"1"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "official_source.created"})

	as.Post("/admin/official/sources/"+strconv.FormatInt(source.ID, 10)+"/check", url.Values{}).AssertRedirectBackWithoutErrors()
	item, err := model.Query[models.OfficialItem]().WhereEq("kind", "notice").WhereRaw("levels @> '[\"hsc\"]'").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/official").AssertProp("items.total", 2)
	as.Put("/admin/official/items/"+strconv.FormatInt(item.ID, 10), url.Values{"hidden": {"1"}, "kind": {"notice"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get("/official").AssertProp("items.total", 1)
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "official_item.updated"})
	as.Get("/admin/official").AssertOK().AssertInertia("Admin/Official").AssertProp("items.total", 3)
}
