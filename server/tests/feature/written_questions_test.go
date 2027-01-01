package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestWrittenQuestionsAreLoadedOnceAndStaffChangesStay(t *testing.T) {
	client := tests.New(t)
	written, err := seeders.ReadWrittenQuestions()
	if err != nil {
		t.Fatal(err)
	}
	// The bank already has one of the medical questions, typed by staff with other spacing and no exam.
	i := slices.IndexFunc(written, func(q seeders.WrittenQuestion) bool { return len(q.Input.Sources) > 0 })
	past, chapter := written[i].Input, versionedChapter(t, client, written[i].Subject, written[i].Chapter)
	typed := past
	typed.SubjectID, typed.ChapterID, typed.Stem, typed.Sources = chapter.SubjectID, chapter.ID, "  "+past.Stem+" ", nil
	typed.Status, typed.Origin, typed.SourceNote = models.Published, models.FromManual, ""
	staff, err := actions.CreateQuestion(client.Context(), typed)
	if err != nil {
		t.Fatal(err)
	}
	load := func() []models.Question {
		if err := seeders.WrittenQuestions(client.Context()); err != nil {
			t.Fatal(err)
		}
		saved, err := model.Query[models.Question]().With("translation").WhereRaw("(source_note LIKE 'Written by Claude%' OR source_note LIKE 'SSC-BanglaTutor%' OR source_note LIKE 'BanglaMedQA%')").With("sources").OrderBy("id").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return saved
	}
	saved := load()
	if len(saved) != len(written) {
		t.Fatalf("want all %d questions saved, got %d", len(written), len(saved))
	}
	english := map[int64]bool{}
	for _, slug := range []string{"c1_eng", "c2_eng", "c3_eng", "c4_eng", "c5_eng", "c6_eng", "c7_eng", "c8_eng", "ssc_eng1", "hsc_eng1", "eng"} {
		english[versionedChapter(t, client, slug, 1).SubjectID] = true
	}
	for _, q := range saved {
		if q.ID == staff.ID {
			if q.Origin != models.FromManual || len(q.Sources) != len(past.Sources) || *q.Sources[0].Institution != past.Sources[0].Institution {
				t.Fatalf("want the staff's question with the exams it came in, got %+v", q)
			}
			continue
		}
		language := models.BanglaVersion
		if english[q.SubjectID] {
			language = models.EnglishVersion
		}
		if q.Status != models.Published || q.Language != language {
			t.Fatalf("want a published question in %q, got %+v", language, q)
		}
		if credited := strings.Contains(*q.SourceNote, ", CC BY"); credited != (q.Origin == models.FromImport) {
			t.Fatalf("want imported questions, and only those, to name their source, got %s from %q", q.Origin, *q.SourceNote)
		}
	}

	if _, err := db.Table("question_sources").WhereEq("question_id", staff.ID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	saved[0].Stem = "শিক্ষকের বদলানো প্রশ্ন"
	if err := model.Save(client.Context(), &saved[0]); err != nil {
		t.Fatal(err)
	}
	if again := load(); len(again) != len(written) || again[0].Stem != saved[0].Stem {
		t.Fatalf("want nothing added and the staff's words kept, got %d questions, first %q", len(again), again[0].Stem)
	}

	client.AssertDatabaseMissing("question_sources", db.Values{"question_id": staff.ID})

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("creative."+id(versionedChapter(t, client, "ssc_bio", 1).ID), 5)
}
