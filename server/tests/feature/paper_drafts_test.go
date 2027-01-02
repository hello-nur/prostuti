package feature_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// preparedPaper is a prepared paper's file, with some of its details changed.
func preparedPaper(t *testing.T, changes map[string]any) webtest.File {
	t.Helper()
	question := func(item, subject, doubt string) map[string]any {
		return map[string]any{
			"item": item, "subject": subject, "chapter": 1, "stem": "Prepared " + item, "options": []string{"one", "two", "three", "four"},
			"correct": 2, "explanation": "Because of three.", "doubt": doubt,
		}
	}
	paper := map[string]any{
		"source_key": "admission-gst-c-2024-25", "exam": "Admission", "year": 2025, "institution": "GST", "unit": "C", "track": "gst-bus",
		"name_en": "GST C Unit 2024-25", "duration_minutes": 60, "negative_mark": 0.25, "source_url": "https://example.test/scan",
		"source_hash": strings.Repeat("d", 64), "rights_reference": "A photo of the paper. No permission on record.",
		"questions": []any{question("MCQ 1", "hsc_acc", ""), question("MCQ 2", "ban", "Two options may be right.")},
	}
	maps.Copy(paper, changes)
	content, err := json.Marshal(paper)
	if err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: "file", Name: "paper.json", Content: content}
}

func TestAPreparedPaperWaitsForItsReuseRights(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapterOf(t, client, "hsc_acc", 1)
	chapterOf(t, client, "ban", 1)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	upload := func(changes map[string]any) *webtest.Response {
		return client.ActingAs(&admin).From("/admin/question-papers").Upload("/admin/paper-drafts", nil, preparedPaper(t, changes))
	}
	bank := func() int {
		t.Helper()
		n, err := model.Query[models.Question]().WhereLike("stem", "Prepared %", true).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return int(n)
	}

	upload(nil).AssertRedirectContains("/admin/question-papers/")
	paper, err := model.Query[models.QuestionPaper]().WhereEq("source_key", "admission-gst-c-2024-25").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if paper.RightsStatus != models.PaperRightsPending || paper.RightsBasis != models.RightsUnconfirmed || paper.TrackID == nil || paper.PublishedAt != nil {
		t.Fatalf("the paper was saved as %+v", paper)
	}
	page := fmt.Sprintf("/admin/question-papers/%d", paper.ID)
	client.ActingAs(&admin).Get(page).AssertOK().AssertSee("Prepared MCQ 2").AssertSee("Two options may be right.")

	client.ActingAs(&admin).Get("/admin/question-papers").AssertOK().AssertSee(`"waiting":2`)

	// Nothing reaches the bank or the public while nobody has settled the rights.
	client.ActingAs(&admin).From(page).Put(page+"/draft", nil).AssertRedirectBackWithErrors("paper")
	client.Get("/past-papers").AssertOK().AssertDontSee("GST C Unit")
	if bank() != 0 {
		t.Fatal("questions reached the bank without authorized rights")
	}

	// The same file with a correction replaces the waiting questions, and no second paper is made.
	upload(map[string]any{"questions": []any{
		map[string]any{"item": "MCQ 1", "subject": "hsc_acc", "chapter": 1, "stem": "Prepared one, corrected", "options": []string{"a", "b", "c", "d"}, "correct": 0, "explanation": "a"},
		map[string]any{"item": "MCQ 2", "subject": "ban", "chapter": 1, "stem": "Prepared two", "options": []string{"a", "b", "c", "d"}, "correct": 3, "explanation": "d", "doubt": "Look again."},
	}}).AssertRedirectContains(page[:len("/admin/question-papers/")])
	if n, err := model.Query[models.QuestionPaper]().Count(ctx); err != nil || n != 1 {
		t.Fatalf("there are %d papers, %v", n, err)
	}

	// Rights that nobody confirmed cannot be authorized.
	form := url.Values{
		"source_key": {paper.SourceKey}, "exam": {"Admission"}, "year": {"2025"}, "whole": {"true"}, "track_id": {id(*paper.TrackID)},
		"institution": {"GST"}, "unit": {"C"}, "source_url": {paper.SourceURL}, "source_hash": {paper.SourceHash},
		"rights_basis": {string(models.RightsUnconfirmed)}, "rights_reference": {"none"},
		"rights_status": {string(models.PaperRightsAuthorized)}, "rights_verified_at": {"2027-01-02T12:00"},
	}
	client.ActingAs(&admin).From(page+"/edit").Put(page, form).AssertRedirectBackWithErrors("rights_basis")
	form.Set("rights_basis", string(models.WrittenPermission))
	client.ActingAs(&admin).From(page+"/edit").Put(page, form).AssertRedirectContains("/admin/question-papers/")

	client.ActingAs(&admin).From(page).Put(page+"/draft", nil).AssertRedirectBackWithoutErrors()
	questions, err := model.Query[models.Question]().With("options", "sources").WhereLike("stem", "Prepared %", true).OrderBy("id").Get(ctx)
	if err != nil || len(questions) != 2 {
		t.Fatalf("got %d questions, %v", len(questions), err)
	}
	first, second := questions[0], questions[1]
	if first.Status != models.InReview || first.Origin != models.FromBoard || first.Stem != "Prepared one, corrected" || first.ExaminerNote != nil ||
		second.ExaminerNote == nil || *second.ExaminerNote != "Look again." || second.CorrectOption().Text != "d" {
		t.Fatalf("the questions were added as %+v and %+v", first, second)
	}
	if s := second.Sources[0]; *s.PaperItem != "MCQ 2" || *s.PaperID != paper.ID || *s.Institution != "GST" || *s.Year != 2025 {
		t.Fatalf("the source is %+v", s)
	}

	// The draft is used up: it cannot be added twice, and its file is refused.
	client.ActingAs(&admin).From(page).Put(page+"/draft", nil).AssertNotFound()
	upload(nil).AssertRedirectBackWithErrors("file")
	if left, err := db.Table("paper_drafts").Count(ctx); err != nil || left != 0 || bank() != 2 {
		t.Fatalf("%d drafts left, %d questions, %v", left, bank(), err)
	}
}

func TestAPreparedPaperIsCheckedWhole(t *testing.T) {
	client := tests.New(t)
	chapterOf(t, client, "hsc_acc", 1)
	chapterOf(t, client, "ban", 1)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	one := client.Create(factories.WithRole(models.AdminRole, models.Scope{Subjects: []string{"hsc_acc"}}))
	bad := func(question map[string]any) map[string]any {
		q := map[string]any{"item": "MCQ 1", "subject": "ban", "chapter": 1, "stem": "s", "options": []string{"a", "b", "c", "d"}, "correct": 0}
		maps.Copy(q, question)

		return map[string]any{"questions": []any{q}}
	}
	for name, changes := range map[string]map[string]any{
		"no source":       {"source_url": "a friend"},
		"no reference":    {"rights_reference": " "},
		"no university":   {"institution": ""},
		"no questions":    {"questions": []any{}},
		"unknown chapter": bad(map[string]any{"chapter": 900}),
		"no right option": bad(map[string]any{"correct": 7}),
		"no place":        bad(map[string]any{"item": ""}),
	} {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(&admin).From("/admin/question-papers").Upload("/admin/paper-drafts", nil, preparedPaper(t, changes)).AssertRedirectBackWithErrors("file")
		})
	}
	// A paper across several subjects is for staff of every subject.
	client.ActingAs(&one).Upload("/admin/paper-drafts", nil, preparedPaper(t, nil)).AssertForbidden()
	if n, err := model.Query[models.QuestionPaper]().Count(client.Context()); err != nil || n != 0 {
		t.Fatalf("%d papers were saved, %v", n, err)
	}
}

func TestOneButtonPublishesAPreparedPaperAndTakesItDown(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	chapterOf(t, client, "hsc_acc", 1)
	chapterOf(t, client, "ban", 1)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	one := client.Create(factories.WithRole(models.AdminRole, models.Scope{Subjects: []string{"hsc_acc"}}))
	student := client.Create(factories.Student)
	client.ActingAs(&admin).From("/admin/question-papers").Upload("/admin/paper-drafts", nil, preparedPaper(t, nil))
	paper, err := model.Query[models.QuestionPaper]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	list := "/admin/question-papers"
	publication := fmt.Sprintf("%s/%d/publication", list, paper.ID)
	set := func(values db.Values) {
		t.Helper()
		if _, err := db.Table("question_papers").WhereEq("id", paper.ID).Update(ctx, values); err != nil {
			t.Fatal(err)
		}
	}
	status := func(item string, want models.QuestionStatus) {
		t.Helper()
		client.AssertDatabaseHas("questions", db.Values{"stem": "Prepared " + item, "status": want})
	}

	client.ActingAs(&one).Post(publication, nil).AssertNotFound()
	client.ActingAs(&student).Post(publication, nil).AssertForbidden()
	set(db.Values{"rights_status": models.PaperRightsDenied})
	client.ActingAs(&admin).From(list).Post(publication, nil).AssertRedirectBackWithErrors("paper")
	set(db.Values{"rights_status": models.PaperRightsPending})
	client.AssertDatabaseMissing("questions", db.Values{"stem": "Prepared MCQ 1"})

	client.ActingAs(&admin).Get(list).AssertOK().AssertProp("papers.data.0.can_publish", true)
	client.ActingAs(&admin).From(list).Post(publication, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("question_papers", db.Values{
		"id": paper.ID, "rights_status": models.PaperNoPermission, "rights_basis": models.RightsUnconfirmed, "rights_reference": paper.RightsReference,
	})
	status("MCQ 1", models.Published)
	status("MCQ 2", models.InReview) // Its answer is in doubt.
	client.AssertDatabaseMissing("questions", db.Values{"reviewed_by": admin.ID})
	client.AssertDatabaseCount("paper_drafts", 0)

	page := fmt.Sprintf("/papers/%d", paper.ID)
	client.ActingAs(&student).Get(page).AssertOK().AssertProp("questions.0.item", "MCQ 1").AssertProp("source.site", "example.test")
	opened, err := model.Find[models.QuestionPaper](ctx, paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(actions.PaperPath(opened)).AssertOK().AssertSee("Prepared MCQ 1").AssertDontSee("Prepared MCQ 2").AssertSee(`href="https://example.test/scan"`)

	// Its details can be corrected without the rights being settled again.
	form := url.Values{
		"source_key": {paper.SourceKey}, "exam": {"Admission"}, "year": {"2025"}, "whole": {"true"}, "track_id": {id(*paper.TrackID)},
		"institution": {"GST"}, "unit": {"C"}, "name_en": {"GST C, corrected"}, "source_url": {paper.SourceURL}, "source_hash": {paper.SourceHash},
		"rights_basis": {string(models.WrittenPermission)}, "rights_reference": {"none"}, "rights_status": {string(models.PaperNoPermission)},
	}
	client.ActingAs(&admin).Put(fmt.Sprintf("%s/%d", list, paper.ID), form).AssertRedirectContains(list)
	client.AssertDatabaseHas("question_papers", db.Values{"id": paper.ID, "name_en": "GST C, corrected", "rights_basis": models.RightsUnconfirmed})

	client.ActingAs(&admin).From(list).Delete(publication).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(page).AssertNotFound()
	status("MCQ 1", models.Hidden)
	client.ActingAs(&admin).From(list).Post(publication, nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(page).AssertOK()
	status("MCQ 1", models.Published)
	status("MCQ 2", models.InReview)
}
