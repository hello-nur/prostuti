package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

const englishPaper = `Dhaka Board 2023 Physics MCQ
1. What is the SI unit of force?
(a) Joule (b) Newton (c) Watt (d) Pascal
Ans: b
2. Which one is a vector quantity?
a) Mass
b) Speed
c) Velocity *
d) Time
Explanation: Velocity has direction.
3. Light travels fastest in
(a) water (b) glass (c) vacuum (d) air

Answer key
3. c`

const banglaPaper = `১। বলের একক কোনটি?
ক. জুল খ. নিউটন গ. ওয়াট ঘ. প্যাসকেল
উত্তর: খ
২। কোনটি ভেক্টর রাশি?
(ক) ভর (খ) দ্রুতি (গ) বেগ (ঘ) সময়
১. গ  ২. গ`

func TestPastPapersAreParsedInBothScripts(t *testing.T) {
	english := actions.ParsePaper(englishPaper)
	if len(english) != 3 {
		t.Fatalf("want 3 questions, got %d: %+v", len(english), english)
	}
	if english[0].Stem != "What is the SI unit of force?" || english[0].Options[1] != "Newton" || english[0].Correct != 1 {
		t.Fatalf("question 1 read wrongly: %+v", english[0])
	}
	if english[1].Options[2] != "Velocity" || english[1].Correct != 2 || english[1].Explanation != "Velocity has direction." {
		t.Fatalf("question 2 read wrongly: %+v", english[1])
	}
	if english[2].Correct != 2 || len(english[2].Problems) != 0 {
		t.Fatalf("question 3 should take its answer from the key: %+v", english[2])
	}

	bangla := actions.ParsePaper(banglaPaper)
	if len(bangla) != 2 || bangla[0].Options[3] != "প্যাসকেল" || bangla[0].Correct != 1 || bangla[1].Options[2] != "বেগ" || bangla[1].Correct != 2 {
		t.Fatalf("Bangla paper read wrongly: %+v", bangla)
	}

	broken := actions.ParsePaper("1. A question with no options\n2. Another (a) one (b) two")
	if len(broken) != 2 || len(broken[0].Problems) == 0 || len(broken[1].Problems) == 0 || len(broken[1].Options) != 4 {
		t.Fatalf("problems should be listed for the reviewer to fix: %+v", broken)
	}
}

func TestReviewersImportAPastPaperThroughAPreview(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	teacher := client.Create(factories.WithRole(models.TeacherRole, models.Scope{}))
	chapter := chapterOf(t, client, "ssc_phy", 2)

	client.ActingAs(&teacher).Get("/admin/paper-imports/new").AssertForbidden()
	client.ActingAs(&manager).Get("/admin/paper-imports/new").AssertOK().AssertInertia("Admin/Questions/PaperImport")

	client.ActingAs(&manager).From("/admin/paper-imports/new").
		Post("/admin/paper-previews", url.Values{"chapter_id": {id(chapter.ID)}, "text": {englishPaper}}).
		AssertRedirect("/admin/paper-imports/new").
		AssertFlash("paper.0.stem", "What is the SI unit of force?").
		AssertFlash("paper.1.correct", 2.0).
		AssertFlash("paper.2.correct", 2.0)
	client.ActingAs(&manager).From("/admin/paper-imports/new").
		Post("/admin/paper-previews", url.Values{"chapter_id": {id(chapter.ID)}, "text": {"no numbered questions here"}}).
		AssertRedirectBackWithErrors("text")

	existing, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: "Which one is a vector quantity?",
		Options: []string{"Mass", "Speed", "Velocity", "Time"}, Correct: 2, Status: models.Published, Origin: models.FromManual,
	})
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).From("/admin/paper-imports/new").
		Post("/admin/paper-previews", url.Values{"chapter_id": {id(chapter.ID)}, "text": {englishPaper}}).
		AssertFlash("paper.1.duplicates.0.id", float64(existing.ID))

	client.ActingAs(&manager).PostJSON("/admin/paper-imports", map[string]any{
		"chapter_id": chapter.ID,
		"source":     map[string]any{"exam": "SSC", "board": "Dhaka", "year": 2023},
		"items": []map[string]any{
			{"stem": "What is the SI unit of force?", "options": []string{"Joule", "Newton", "Watt", "Pascal"}, "correct": 1},
			{"stem": "Which one is a vector quantity?", "merge_into": existing.ID},
			{"stem": "Light travels fastest in", "options": []string{"water", "glass", "vacuum", "air"}, "correct": 2, "explanation": "No matter slows it."},
		},
	}).AssertRedirect("/admin/review")

	imported, err := model.Query[models.Question]().With("sources").WhereEq("stem", "What is the SI unit of force?").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if imported.Status != models.InReview || imported.Origin != models.FromBoard || len(imported.Sources) != 1 ||
		imported.Sources[0].Exam != "SSC" || *imported.Sources[0].Board != "Dhaka" || *imported.Sources[0].Year != 2023 {
		t.Fatalf("want an SSC Dhaka 2023 question in review, got %+v", imported)
	}
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": existing.ID, "exam": "SSC", "board": "Dhaka", "year": 2023})
	client.AssertDatabaseCount("questions", countQuestions(t, client))
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "questions.paper_imported", "user_id": manager.ID})
}

func TestDuplicatesAreMergedOrKept(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))
	chapter := chapterOf(t, client, "ssc_phy", 3)
	make := func(stem string, status models.QuestionStatus) *models.Question {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"1", "2", "3", "4"},
			Status: status, Origin: models.FromManual,
			Sources: []actions.SourceInput{{Exam: "SSC", Board: "Rajshahi", Year: 2021}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	kept := make("What is the unit of electric current in SI?", models.Published)
	twin := make("What is the SI unit of electric current?", models.InReview)
	other := make("What is the unit of electric current in the SI system?", models.InReview)

	edit := fmt.Sprintf("/admin/questions/%d/edit", twin.ID)
	client.ActingAs(&reviewer).Get(edit).AssertOK().AssertProp("duplicates.0.id", kept.ID)
	client.ActingAs(&reviewer).Get("/admin/review").AssertOK().AssertProp("questions.data.0.duplicates.0.id", kept.ID)

	client.ActingAs(&reviewer).From(edit).Post(fmt.Sprintf("/admin/questions/%d/merge", twin.ID), url.Values{"into": {id(kept.ID)}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("questions", db.Values{"id": twin.ID, "status": models.Rejected, "merged_into": kept.ID})

	client.ActingAs(&reviewer).From("/admin/review").Post(fmt.Sprintf("/admin/questions/%d/keep", other.ID), url.Values{"other": {id(kept.ID)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&reviewer).Get(fmt.Sprintf("/admin/questions/%d/edit", other.ID)).AssertOK().AssertProp("duplicates", []any{})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "question.merged", "user_id": reviewer.ID})
}

func TestReviewQueueRespectsScopeAndCreditsTheReviewer(t *testing.T) {
	client := tests.New(t)
	physics := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{Subjects: []string{"ssc_phy"}}))
	phy, chem := chapterOf(t, client, "ssc_phy", 1), chapterOf(t, client, "ssc_che", 1)
	add := func(chapter models.Chapter, stem string) *models.Question {
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"w", "x", "y", "z"},
			Correct: 3, Status: models.InReview, Origin: models.FromImport,
		})
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	first := add(phy, "Oldest physics question waiting?")
	add(chem, "A chemistry question waiting?")
	add(phy, "Newer physics question waiting?")

	client.ActingAs(&physics).Get("/admin/review").AssertOK().
		AssertProp("questions.total", 2).
		AssertProp("questions.data.0.id", first.ID)

	client.ActingAs(&physics).From("/admin/review").Put("/admin/reviewer-credit", url.Values{"show": {"1"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&physics).From("/admin/review").Put("/admin/question-statuses", url.Values{"status": {"published"}, "ids[0]": {id(first.ID)}}).AssertRedirectBackWithoutErrors()
	approved, err := model.Find[models.Question](client.Context(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if approved.ReviewedBy == nil || *approved.ReviewedBy != physics.ID || approved.ReviewedAt == nil {
		t.Fatalf("want the reviewer and time stored, got %+v", approved)
	}

	student := client.Create(factories.Student)
	app := tokenBrowser(t, client, &student)
	app.GetJSON("/api/v1/packs/ssc_phy").AssertOK().AssertSee(`"checked_by":"` + physics.Name + `"`)
}

func TestAMonthlySampleGoesToASecondReviewer(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	second := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	owner := client.Create(factories.SuperAdmin)
	if _, err := db.Table("questions").WhereEq("status", models.Published).Update(client.Context(), db.Values{"reviewed_by": first.ID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&first).From("/admin/quality").Post("/admin/quality", nil).AssertForbidden()
	client.ActingAs(&owner).From("/admin/quality").Post("/admin/quality", nil).AssertRedirectBackWithoutErrors()
	drawn, err := model.Query[models.QualitySample]().Get(client.Context())
	if err != nil || len(drawn) == 0 {
		t.Fatalf("want a sample, got %d (%v)", len(drawn), err)
	}
	again, err := actions.DrawQualitySample(client.Context())
	if err != nil || again != 0 {
		t.Fatalf("a second draw in the same month should add nothing, got %d (%v)", again, err)
	}

	sample := drawn[0]
	path := fmt.Sprintf("/admin/quality/%d", sample.ID)
	client.ActingAs(&first).Get("/admin/quality").AssertOK().AssertProp("pending", []any{})
	client.ActingAs(&first).From("/admin/quality").Put(path, url.Values{"verdict": {"agree"}}).AssertRedirectBackWithErrors("verdict")
	client.ActingAs(&second).From("/admin/quality").Put(path, url.Values{"verdict": {"disagree"}}).AssertRedirectBackWithErrors("note")
	client.ActingAs(&second).From("/admin/quality").Put(path, url.Values{"verdict": {"disagree"}, "note": {"Option C is also right."}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&second).Get("/admin/quality").AssertOK().AssertProp("disagreements.0.id", sample.ID)
	client.AssertDatabaseHas("quality_samples", db.Values{"id": sample.ID, "verdict": "disagree", "second_reviewer_id": second.ID})
}
