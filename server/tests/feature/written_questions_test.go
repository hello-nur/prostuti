package feature_test

import (
	"testing"

	"go.laravel.com/model"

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
	load := func() []models.Question {
		if err := seeders.WrittenQuestions(client.Context()); err != nil {
			t.Fatal(err)
		}
		saved, err := model.Query[models.Question]().With("translation").WhereLike("source_note", "Written by Claude%", true).OrderBy("id").Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return saved
	}
	saved := load()
	if len(saved) != len(written) {
		t.Fatalf("want all %d questions saved, got %d", len(written), len(saved))
	}
	for _, q := range saved {
		if q.Status != models.Published || q.Language != "bn" || q.Translation == nil {
			t.Fatalf("want a published question in both versions, got %+v", q)
		}
	}

	saved[0].Stem = "শিক্ষকের বদলানো প্রশ্ন"
	if err := model.Save(client.Context(), &saved[0]); err != nil {
		t.Fatal(err)
	}
	if again := load(); len(again) != len(written) || again[0].Stem != saved[0].Stem {
		t.Fatalf("want nothing added and the staff's words kept, got %d questions, first %q", len(again), again[0].Stem)
	}

	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("creative."+id(saved[0].ChapterID), 5)
}
