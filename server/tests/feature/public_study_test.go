package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/booktext"
	"app/database/factories"
	"app/models"
	"app/settings"
)

func TestAnyoneReadsTheFirstLessonsOfAPublishedChapter(t *testing.T) {
	// The real addresses, where a chapter's number in the syllabus is not turned into letters.
	client, _ := sealedClient(t)
	ctx := client.Context()
	const chapter = "/learn/ssc/ssc-science/ssc_bio/1"
	body, err := db.Table("chapter_readings").WhereEq("chapter_id", versionedChapter(t, client, "ssc_bio", 1).ID).
		WhereEq("version", "bn").Value[string](ctx, "body")
	if err != nil {
		t.Fatal(err)
	}
	all := booktext.Lessons(body)
	if len(all) < 5 || all[0].Name != "" {
		t.Fatalf("the chapter has %d parts", len(all))
	}

	client.Get(chapter).AssertOK().AssertSee(`href="` + chapter + `/lesson"`)
	client.Get("/sitemap.xml").AssertOK().AssertSee(chapter + "/lesson</loc>")
	page := client.Get(chapter+"/lesson").AssertOK().AssertLink("canonical", "http://localhost"+chapter+"/lesson").AssertSchema("BreadcrumbList").
		AssertSee("<h2>" + all[1].Name + "</h2>").AssertSee("<h2>" + all[2].Name + "</h2>").AssertSee(string(all[2].HTML())).
		AssertDontSee("<h2>" + all[3].Name + "</h2>").AssertSee(all[3].Name + "</li>").AssertSee(`<ol start="3"`).AssertSee(`href="/register"`)
	if strings.Contains(page.Body, string(all[3].HTML())) {
		t.Error("the third lesson is open to everyone")
	}
	client.Get("/learn/ssc/ssc-science/ssc_bio/2/lesson").AssertNotFound()
	client.Get("/learn/ssc/ssc-science/ssc_bio/2").AssertOK().AssertDontSee("ssc_bio/2/lesson")
	client.From(chapter+"/lesson").Post("/language", url.Values{"_method": {"PUT"}, "language": {"en"}})
	client.Get(chapter + "/lesson").AssertOK().AssertSee(`<article lang="en"`)

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get(chapter + "/lesson").AssertOK().AssertInertia("Learn")

	changeSettings(t, client, func(s *settings.Settings) { s.Search.FreeLessons = 0 })
	visitor := client.NewBrowser()
	visitor.Get(chapter + "/lesson").AssertNotFound()
	visitor.Get(chapter).AssertOK().AssertDontSee(chapter + "/lesson")
	visitor.Get("/sitemap.xml").AssertOK().AssertDontSee("/lesson</loc>")
}

func TestAnyoneReadsAPastPaperWeMayPublish(t *testing.T) {
	client, _ := sealedClient(t)
	ctx := client.Context()
	client.Get("/past-papers").AssertOK().AssertSee("noindex")
	client.Get("/sitemap.xml").AssertOK().AssertDontSee("/past-papers")

	chapter := chapterOf(t, client, "ssc_phy", 1)
	paper := models.QuestionPaper{
		SourceKey: "test", Exam: "SSC", Board: str("Dhaka"), Year: intRef(2024), SubjectID: &chapter.SubjectID, SourceURL: "https://example.test/p.pdf",
		SourceHash: strings.Repeat("c", 64), RightsBasis: models.WrittenPermission, RightsReference: "letter 12", RightsStatus: models.PaperRightsAuthorized,
	}
	if err := model.Create(ctx, &paper); err != nil {
		t.Fatal(err)
	}
	mcq := onPaper(t, client, paper, chapter, models.MCQ, "MCQ 1")
	onPaper(t, client, paper, chapter, models.CQ, "CQ 1")
	draft := onPaper(t, client, paper, chapter, models.MCQ, "MCQ 2")
	if _, err := db.Table("questions").WhereEq("id", draft.ID).Update(ctx, db.Values{"status": models.Draft}); err != nil {
		t.Fatal(err)
	}
	path := "/past-papers/" + strconv.FormatInt(paper.ID, 10) + "-ssc-physics-dhaka-board-2024"
	client.Get(path).AssertNotFound() // Not published yet.

	set := func(values db.Values) {
		t.Helper()
		if _, err := db.Table("question_papers").WhereEq("id", paper.ID).Update(ctx, values); err != nil {
			t.Fatal(err)
		}
	}
	set(db.Values{"published_at": paper.CreatedAt})
	client.Get(path).AssertOK().AssertLink("canonical", "http://localhost"+path).AssertTitle("এসএসসি পদার্থবিজ্ঞান, ঢাকা বোর্ড 2024 প্রশ্ন ও উত্তর | Prostuti").
		AssertSee(mcq.Stem).AssertSee("✓ উত্তর").AssertSee("Paper question CQ 1").AssertDontSee(draft.Stem).AssertDontSee("noindex")
	client.Get("/past-papers/" + strconv.FormatInt(paper.ID, 10)).AssertRedirect(path)
	client.Get("/past-papers").AssertOK().AssertSee(path).AssertSee("2টি প্রশ্ন").AssertDontSee("noindex")
	client.Get("/learn").AssertOK().AssertSee(`href="/past-papers"`)
	client.Get("/learn/ssc/ssc-science").AssertOK().AssertSee(path)
	client.Get("/sitemap.xml").AssertOK().AssertSee("/past-papers</loc>").AssertSee(path + "</loc>")

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get(path).AssertOK().AssertInertia("Learn")

	// Without the right to publish it, nobody sees it.
	set(db.Values{"rights_status": models.PaperRightsPending})
	client.Get(path).AssertNotFound()
	client.Get("/past-papers").AssertOK().AssertDontSee(path)
	set(db.Values{"rights_status": models.PaperRightsAuthorized})
	changeSettings(t, client, func(s *settings.Settings) { s.Public.Papers.On = false })
	client.Get(path).AssertNotFound()
	client.Get("/past-papers").AssertNotFound()
	client.Get("/learn").AssertOK().AssertDontSee("/past-papers")
	if sizes, err := actions.PaperSizes(ctx); err != nil || sizes[paper.ID] != 2 {
		t.Errorf("the paper has %d questions, %v", sizes[paper.ID], err)
	}
}
