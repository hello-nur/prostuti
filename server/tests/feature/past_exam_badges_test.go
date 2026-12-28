package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAQuestionTellsWhichExamItCameIn(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	add := func(stem string, origin models.Origin, sources ...actions.SourceInput) *models.Question {
		t.Helper()
		q, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			Type: models.MCQ, SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: stem, Options: []string{"one", "two", "three", "four"},
			Difficulty: 2, Status: models.Published, Origin: origin, Sources: sources,
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := model.Create(client.Context(), &models.Bookmark{UserID: student.ID, QuestionID: q.ID}); err != nil {
			t.Fatal(err)
		}
		return q
	}
	ru := add("Which one came in Rajshahi?", models.FromManual,
		actions.SourceInput{Exam: "Admission", Institution: "University of Rajshahi", Unit: "A", Year: 2021}, actions.SourceInput{Exam: "BCS", Year: 2019})
	ai := add("Which one did the AI write?", models.FromAI, actions.SourceInput{Exam: "Admission", Institution: "RU", Year: 2021})
	vague := add("Which one names no exam in full?", models.FromManual, actions.SourceInput{Exam: "Admission", Year: 2021}, actions.SourceInput{Exam: "SSC", Board: "Dhaka"})

	// The bookmarks list the newest first.
	client.ActingAs(&student).Get("/bookmarks").AssertOK().
		AssertProp("bookmarks.data.0.stem", vague.Stem).AssertProp("bookmarks.data.0.past_exams", []any{}).
		AssertProp("bookmarks.data.1.stem", ai.Stem).AssertProp("bookmarks.data.1.past_exams", []any{}).
		AssertProp("bookmarks.data.2.past_exams.0.institution", "RU").AssertProp("bookmarks.data.2.past_exams.0.unit", "A").
		AssertProp("bookmarks.data.2.past_exams.0.year", 2021).AssertProp("bookmarks.data.2.past_exams.1.exam", "BCS")

	// The app keeps the badge with its offline questions, and hears of a change to the exams alone.
	type pack struct {
		Version   string `json:"version"`
		Questions []struct {
			ID      int64             `json:"id"`
			Sources []models.PastExam `json:"sources"`
		} `json:"questions"`
	}
	got := client.GetJSON("/api/v1/packs/ssc_phy").AssertOK().JSON[pack]()
	badges := map[int64][]string{}
	for _, q := range got.Questions {
		for _, s := range q.Sources {
			badges[q.ID] = append(badges[q.ID], s.Badge())
		}
	}
	if b := badges[ru.ID]; len(b) != 2 || b[0] != "RU-2021 · A unit" || b[1] != "BCS-2019" {
		t.Errorf("want RU-2021 · A unit and BCS-2019, got %q", b)
	}
	if badges[ai.ID] != nil || badges[vague.ID] != nil {
		t.Errorf("want no badge on a question by the AI or from an unknown exam, got %q and %q", badges[ai.ID], badges[vague.ID])
	}
	if err := model.Create(client.Context(), &models.QuestionSource{QuestionID: vague.ID, Exam: "Admission", Institution: new("DU"), Year: new(2020)}); err != nil {
		t.Fatal(err)
	}
	if now := client.GetJSON("/api/v1/packs/ssc_phy").JSON[pack](); now.Version == got.Version {
		t.Error("want a new version of the pack once a question gets an exam")
	}
}

func TestAPacksBoardNotesBecomeItsSources(t *testing.T) {
	client := tests.New(t)
	noted, plain := packQuestion("1", "কোন সম্পর্কটি সঠিক?[R.B-21, D.B-15]", false), packQuestion("2", "নিচের মান কত? [R=8.31]", false)
	addPack(t, client, noted, plain)

	q, err := model.Query[models.Question]().WhereEq("stem", "কোন সম্পর্কটি সঠিক?").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": q.ID, "exam": "SSC", "board": "Rajshahi", "year": 2021})
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": q.ID, "exam": "SSC", "board": "Dhaka", "year": 2015})
	client.AssertDatabaseHas("questions", db.Values{"stem": plain.Stem})
}

func TestBoardNotesAreReadOnlyInFull(t *testing.T) {
	for stem, want := range map[string]string{
		"Which is right?[Ch.B-19]": "Which is right?",
		"Which is right? [X.B-19]": "Which is right? [X.B-19]",
		"[D.B-19]":                 "[D.B-19]",
		"Which [D.B-19] is right?": "Which [D.B-19] is right?",
	} {
		got, sources := models.CutBoardTags("hsc_phy", stem)
		if got != want || (len(sources) > 0) != (got != stem) {
			t.Errorf("%q became %q with %d sources, want %q", stem, got, len(sources), want)
		}
	}
	if got, sources := models.CutBoardTags("ban", "Which?[D.B-19]"); got != "Which?[D.B-19]" || sources != nil {
		t.Errorf("want the note kept when the exam is unknown, got %q and %v", got, sources)
	}
}

func TestSpreadsheetsBringAUniversityAndItsUnit(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ContentManager))
	sheet := workbook([][]string{
		{"ssc_phy", "1", "Which one came in admission?", "a", "b", "c", "d", "A", "", "2", "Admission", "", "2021", "", "RU", "A"},
	})
	client.ActingAs(&manager).From("/admin/imports/new").
		Upload("/admin/imports", url.Values{}, webtest.File{Field: "file", Name: "questions.xlsx", Content: sheet}).AssertRedirect("/admin/questions")
	client.AssertDatabaseHas("question_sources", db.Values{"exam": "Admission", "institution": "RU", "unit": "A", "year": 2021})
}
