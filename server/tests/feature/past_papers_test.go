package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/portal"
	"app/tests"
)

// paperForm is a past paper as staff fill it in, with its rights already authorized.
func paperForm(exam, board string, year int, subjectID int64) url.Values {
	return url.Values{
		"exam": {exam}, "board": {board}, "year": {fmt.Sprint(year)}, "subject_id": {id(subjectID)},
		"source_url": {"https://example.test/paper.pdf"}, "source_hash": {strings.Repeat("c", 64)},
		"rights_basis": {string(models.WrittenPermission)}, "rights_reference": {"letter 12"},
		"rights_status": {string(models.PaperRightsAuthorized)}, "rights_verified_at": {"2026-12-22T12:00"},
	}
}

func addPaper(t *testing.T, client *laraveltest.Client, admin models.User, form url.Values) models.QuestionPaper {
	t.Helper()
	client.ActingAs(&admin).From("/admin/question-papers/create").Post("/admin/question-papers", form).
		AssertRedirectContains("/admin/question-papers/")
	paper, err := model.Query[models.QuestionPaper]().With("subject").OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return paper
}

// onPaper adds a published question to the paper; the right answer is always the first option.
func onPaper(t *testing.T, client *laraveltest.Client, paper models.QuestionPaper, chapter models.Chapter, kind models.QuestionType, item string) models.Question {
	t.Helper()
	in := actions.QuestionInput{
		Type: kind, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: "Paper question " + item,
		Options: []string{"one", "two", "three", "four"}, Status: models.Published, Origin: models.FromBoard,
		Sources: []actions.SourceInput{actions.PaperSource(paper, item)},
	}
	if kind == models.CQ {
		in.Options = nil
		in.Parts = []actions.PartInput{{Prompt: "a"}, {Prompt: "b"}, {Prompt: "c"}, {Prompt: "d"}}
	}
	q, err := actions.CreateQuestion(client.Context(), in)
	if err != nil {
		t.Fatal(err)
	}

	return *q
}

func TestStudentsChooseReadAndSitAWholePastPaper(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(dhakaTime(2027, 1, 10, 12, 0))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 1)
	form := paperForm("SSC", "Dhaka", 2024, chapter.SubjectID)
	form.Set("duration_minutes", "30")
	form.Set("negative_mark", "0.5")
	paper := addPaper(t, client, admin, form)
	path, admins := fmt.Sprintf("/papers/%d", paper.ID), fmt.Sprintf("/admin/question-papers/%d", paper.ID)

	// Nothing opens before the paper has an approved question and is published.
	client.ActingAs(&admin).From(admins).Post(admins+"/publication", url.Values{}).AssertRedirectBackWithErrors("paper")
	written := onPaper(t, client, paper, chapter, models.CQ, "CQ 1")
	tenth := onPaper(t, client, paper, chapter, models.MCQ, "MCQ 10")
	second := onPaper(t, client, paper, chapter, models.MCQ, "MCQ 2")
	client.ActingAs(&student).Get(path).AssertNotFound()
	client.ActingAs(&student).Get("/papers").AssertOK().AssertInertia("Papers/Index").AssertProp("total", 0)
	client.ActingAs(&admin).From(admins).Post(admins+"/publication", url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "question_paper.published", "user_id": admin.ID})

	other := addPaper(t, client, admin, paperForm("SSC", "Rajshahi", 2023, chapter.SubjectID))
	onPaper(t, client, other, chapter, models.MCQ, "1")
	client.ActingAs(&admin).From(admins).Post(fmt.Sprintf("/admin/question-papers/%d/publication", other.ID), url.Values{}).AssertRedirectBackWithoutErrors()

	client.ActingAs(&student).Get("/papers").AssertProp("total", 2).
		AssertProp("papers.0.title_en", "SSC "+paper.Subject.NameEn+", Dhaka Board 2024").
		AssertProp("papers.0.counts.mcq", 2).AssertProp("papers.0.counts.written", 1).AssertProp("papers.0.minutes", 30).
		AssertProp("years", []any{2024.0, 2023.0}).AssertProp("places", []any{"Dhaka", "Rajshahi"})
	client.ActingAs(&student).Get("/papers?exam=SSC&place=Rajshahi").AssertProp("total", 1).
		AssertProp("papers.0.id", other.ID).AssertProp("years", []any{2023.0})
	client.ActingAs(&student).Get("/papers?exam=HSC").AssertProp("total", 0)

	// The paper keeps its own order: multiple choice by number, then the written questions.
	client.ActingAs(&student).Get(path).AssertOK().AssertInertia("Papers/Show").
		AssertProp("questions.0.id", second.ID).AssertProp("questions.1.id", tenth.ID).AssertProp("questions.2.id", written.ID).
		AssertProp("questions.0.item", "MCQ 2").AssertProp("timed", 2).AssertProp("unfinished.mock", false)

	client.ActingAs(&student).From(path).Post(path+"/attempts", url.Values{"mode": {"exam"}}).AssertRedirectBackWithErrors("mode")
	client.ActingAs(&student).From(path).Post(path+"/attempts", url.Values{"mode": {"mock"}}).AssertRedirectContains("/tests/")
	// Starting again goes back to the unfinished test.
	client.ActingAs(&student).From(path).Post(path+"/attempts", url.Values{"mode": {"mock"}}).AssertRedirectContains("/tests/")
	client.AssertDatabaseCount("attempts", 1)
	attempt, err := model.Query[models.Attempt]().WithQuery("answers", func(q *model.Builder[models.AttemptAnswer]) *model.Builder[models.AttemptAnswer] {
		return q.OrderBy("position")
	}).WhereEq("paper_id", paper.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Mode != models.Mock || attempt.Total != 2 || *attempt.DurationSeconds != 1800 || attempt.NegativeMark != 0.5 ||
		attempt.Answers[0].QuestionID != second.ID || attempt.Answers[1].QuestionID != tenth.ID {
		t.Fatalf("timed sitting = %+v", attempt)
	}
	for i, answer := range attempt.Answers {
		options, err := model.Query[models.QuestionOption]().WhereEq("question_id", answer.QuestionID).OrderBy("position").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		// The first is answered rightly and the second wrongly.
		if _, err := actions.Answer(client.Context(), &attempt, answer.QuestionID, options[i].ID); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", attempt.ID), url.Values{})
	client.ActingAs(&student).Get("/papers").AssertProp("papers.0.best.score", 0.5).AssertProp("papers.0.best.total", 2)
	client.ActingAs(&student).Get(path).AssertProp("attempts.0.id", attempt.ID).AssertProp("unfinished.mock", false)

	client.ActingAs(&student).From(path).Post(path+"/attempts", url.Values{"mode": {"practice"}}).AssertRedirectContains("/tests/")
	client.ActingAs(&student).Get(path).AssertProp("unfinished.practice", true)

	// Hiding the paper, or losing the rights, closes it at once.
	client.ActingAs(&admin).From(admins).Delete(admins + "/publication").AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(path).AssertNotFound()
	client.ActingAs(&admin).From(admins).Post(admins+"/publication", url.Values{}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(path).AssertOK()
	if err := model.Update(client.Context(), &paper, db.Values{"rights_status": models.PaperRightsDenied}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get(path).AssertNotFound()
	client.ActingAs(&student).Post(path+"/attempts", url.Values{"mode": {"practice"}}).AssertNotFound()
}

func TestPapersAcrossSubjectsBelongToAGroup(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))
	physics, chemistry := chapterOf(t, client, "ssc_phy", 1), chapterOf(t, client, "ssc_che", 1)
	track, err := model.Query[models.Track]().WhereEq("slug", "hsc-science").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := paperForm("Admission", "", 2023, 0)
	form.Set("whole", "true")
	form.Set("track_id", id(track.ID))
	client.ActingAs(&admin).From("/admin/question-papers/create").Post("/admin/question-papers", form).AssertRedirectBackWithErrors("institution")
	form.Set("institution", "University of Dhaka")
	form.Set("unit", "A")
	paper := addPaper(t, client, admin, form)
	if paper.SubjectID != nil || paper.SourceKey != "admission-university-of-dhaka-a-2023" {
		t.Fatalf("whole paper = %+v", paper)
	}
	page := fmt.Sprintf("/admin/question-papers/%d", paper.ID)
	client.ActingAs(&reviewer).Get(page).AssertNotFound()

	// One import fills the whole paper, each question in its own subject and chapter.
	item := func(number int, stem string, chapter int64) map[string]any {
		return map[string]any{"number": number, "stem": stem, "options": []string{"a", "b", "c", "d"}, "correct": 0, "chapter_id": chapter}
	}
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/paper-imports/new?paper_id=%d", paper.ID)).AssertOK().AssertProp("paper.id", paper.ID)
	client.ActingAs(&admin).PostJSON("/admin/paper-imports", map[string]any{
		"chapter_id": physics.ID, "paper_id": paper.ID, "source": map[string]any{"exam": "SSC"},
		"items": []map[string]any{item(1, "A physics question?", 0), item(2, "A chemistry question?", chemistry.ID)},
	}).AssertRedirect(page)
	client.AssertDatabaseHas("question_sources", db.Values{"paper_id": paper.ID, "paper_item": "MCQ 2", "exam": "Admission", "institution": "University of Dhaka", "unit": "A"})
	client.AssertDatabaseHas("questions", db.Values{"stem": "A chemistry question?", "subject_id": chemistry.SubjectID, "status": models.InReview})
	// A number that is taken saves nothing.
	client.ActingAs(&admin).From("/admin/paper-imports/new").Post("/admin/paper-imports", url.Values{
		"chapter_id": {id(physics.ID)}, "paper_id": {id(paper.ID)}, "source[exam]": {"SSC"},
		"items[0][number]": {"3"}, "items[0][stem]": {"New one?"}, "items[0][correct]": {"0"},
		"items[0][options][0]": {"a"}, "items[0][options][1]": {"b"}, "items[0][options][2]": {"c"}, "items[0][options][3]": {"d"},
		"items[1][number]": {"2"}, "items[1][stem]": {"Taken one?"}, "items[1][correct]": {"0"},
		"items[1][options][0]": {"a"}, "items[1][options][1]": {"b"}, "items[1][options][2]": {"c"}, "items[1][options][3]": {"d"},
	}).AssertRedirectBackWithErrors("items")
	client.AssertDatabaseMissing("questions", db.Values{"stem": "New one?"})

	if _, err := db.Table("questions").WhereLike("stem", "A %question?", true).Update(client.Context(), db.Values{"status": models.Published}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From(page).Post(page+"/publication", url.Values{}).AssertRedirectBackWithoutErrors()

	// It shows for its group, for others only when they ask for every group, and the menu follows.
	client.ActingAs(&student).Get("/papers").AssertProp("total", 0)
	client.ActingAs(&student).Get("/papers?groups=all").AssertProp("total", 1).AssertProp("papers.0.title_en", "Admission, University of Dhaka, A unit 2023")
	for slug, hidden := range map[string]bool{"hsc-science": false, "ssc-science": true} {
		list, err := portal.Hidden(client.Context(), slug)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(list, "/papers") != hidden {
			t.Fatalf("%s: want hidden = %v, got %v", slug, hidden, list)
		}
	}
}

func TestStaffPlaceQuestionsOnAPaper(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	physics, chemistry := chapterOf(t, client, "ssc_phy", 1), chapterOf(t, client, "ssc_che", 1)
	paper := addPaper(t, client, admin, paperForm("SSC", "Dhaka", 2022, physics.SubjectID))
	page := fmt.Sprintf("/admin/question-papers/%d", paper.ID)
	first := onPaper(t, client, paper, physics, models.MCQ, "MCQ 1")
	make := func(chapter models.Chapter, stem string) models.Question {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"1", "2", "3", "4"},
			Status: models.Published, Origin: models.FromManual,
		})
		if err != nil {
			t.Fatal(err)
		}
		return *q
	}
	known, foreign := make(physics, "Already in the bank?"), make(chemistry, "Of another subject?")

	as := client.ActingAs(&admin).From(page)
	add := func(q int64, item string) *webtest.Response {
		return as.Post(page+"/questions", url.Values{"question_id": {id(q)}, "item": {item}})
	}
	add(0, "MCQ 2").AssertRedirectBackWithErrors("question_id")
	add(foreign.ID, "MCQ 2").AssertRedirectBackWithErrors("item")
	add(known.ID, "MCQ 1").AssertRedirectBackWithErrors("item")
	add(known.ID, "MCQ 2").AssertRedirectBackWithoutErrors()
	add(known.ID, "MCQ 3").AssertRedirectBackWithErrors("item")

	source, err := model.Query[models.QuestionSource]().WhereEq("question_id", known.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	place := fmt.Sprintf("%s/questions/%d", page, source.ID)
	as.Put(place, url.Values{"item": {"MCQ 1"}}).AssertRedirectBackWithErrors("item")
	as.Put(place, url.Values{"item": {"MCQ 5"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": known.ID, "paper_item": "MCQ 5"})

	// Merging a duplicate hands its place on the paper to the question that stays.
	twin := make(physics, "The question that stays?")
	if err := actions.Merge(client.Context(), &first, &twin); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": twin.ID, "paper_id": paper.ID, "paper_item": "MCQ 1"})

	as.Delete(place).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("question_sources", db.Values{"question_id": known.ID})
	client.AssertDatabaseHas("questions", db.Values{"id": known.ID})
}

func TestPaperItemsSortLikeThePaper(t *testing.T) {
	items := []string{"CQ 2", "MCQ 10", "3", "CQ 1", "MCQ 2", "১"}
	slices.SortFunc(items, actions.ComparePaperItems)
	if want := []string{"১", "MCQ 2", "3", "MCQ 10", "CQ 1", "CQ 2"}; !slices.Equal(items, want) {
		t.Fatalf("order = %q, want %q", items, want)
	}
}

func TestStudentsPickABoardPaperByExamSubjectAndYear(t *testing.T) {
	client := tests.New(t)
	hidden := func(track string) bool {
		t.Helper()
		list, err := portal.Hidden(client.Context(), track)
		if err != nil {
			t.Fatal(err)
		}
		return slices.Contains(list, "/papers")
	}
	// The menu is remembered for a minute, so each check asks for a group that nobody asked for yet.
	if !hidden("ssc-humanities") {
		t.Fatal("want no menu page while there is nothing to open")
	}
	if err := seeders.PaperLinks(client.Context()); err != nil {
		t.Fatal(err)
	}
	if hidden("ssc-science") || hidden("hsc-business") || !hidden("job-bcs") {
		t.Fatal("want the menu page for SSC and HSC groups only")
	}

	// A student starts with their own exam and group, and can look at the other exam.
	science := client.Create(studentFrom("ssc-science", "Dhaka"))
	client.ActingAs(&science).Get("/papers").AssertOK().AssertProp("filters.level", "ssc").AssertProp("total", 0).
		AssertProp("links.0.year", 2026).AssertProp("links.68.year", 2020).AssertPropMissing("links.69")
	client.ActingAs(&science).Get("/papers?level=hsc").AssertProp("filters.level", "hsc").AssertProp("links.0.level", "hsc").
		AssertProp("links.137.level", "hsc").AssertPropMissing("links.138")
	client.ActingAs(&science).Get("/papers?level=nonsense").AssertProp("filters.level", "ssc")

	// A link that staff hide is gone at once.
	if _, err := db.Table("paper_links").WhereEq("level", "ssc").Update(client.Context(), db.Values{"hidden": true}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&science).Get("/papers").AssertProp("links", []any{})
	if !hidden("ssc-business") {
		t.Fatal("want no menu page once every link is hidden")
	}
}
