package feature_test

import (
	"context"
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

// topicWithQuestions adds a topic to the chapter with n published questions in it.
func topicWithQuestions(t *testing.T, client interface{ Context() context.Context }, chapter models.Chapter, name string, n int) models.Topic {
	t.Helper()
	topic := models.Topic{ChapterID: chapter.ID, Name: name}
	if err := model.Create(client.Context(), &topic); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		_, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
			SubjectID: chapter.SubjectID, ChapterID: chapter.ID, TopicID: &topic.ID, Stem: fmt.Sprintf("%s question %d?", name, i),
			Options: []string{"a", "b", "c", "d"}, Status: models.Published, Origin: models.FromManual,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	return topic
}

func TestContentManagersWriteConceptCards(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	topic := topicWithQuestions(t, client, chapterOf(t, client, "ssc_phy", 2), "Velocity", 0)
	path := fmt.Sprintf("/admin/topics/%d/card", topic.ID)
	card := url.Values{"body_en": {"Velocity is speed in a direction."}, "body_bn": {"বেগ হলো নির্দিষ্ট দিকে দ্রুতি।"}, "formula": {`v = \frac{s}{t}`}}

	client.ActingAs(&reviewer).From("/admin/syllabus").Post(path, card).AssertForbidden()
	client.ActingAs(&manager).From("/admin/syllabus").Post(path, url.Values{"body_en": {"Only English"}}).AssertRedirectBackWithErrors("body_bn")
	client.ActingAs(&manager).From("/admin/syllabus").Post(path, card).AssertRedirectBackWithoutErrors()
	card.Set("body_en", "Velocity is displacement per second.")
	client.ActingAs(&manager).From("/admin/syllabus").Post(path, card).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseCount("concept_cards", 1)
	client.AssertDatabaseHas("concept_cards", db.Values{"topic_id": topic.ID, "body_en": "Velocity is displacement per second.", "updated_by": manager.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.card_saved", "user_id": manager.ID})
	client.ActingAs(&manager).Get("/admin/syllabus").AssertOK().AssertInertia("Admin/Syllabus")

	client.ActingAs(&manager).From("/admin/syllabus").Delete(path).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("concept_cards", 0)
}

func TestTheCardOpensBeforeATopicsFirstPracticeAndComesInPacks(t *testing.T) {
	client := tests.New(t)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	topic := topicWithQuestions(t, client, chapter, "Acceleration", 5)
	err := db.Table("concept_cards").Insert(client.Context(), db.Values{
		"topic_id": topic.ID, "body_en": "Acceleration is change of velocity per second.", "body_bn": "ত্বরণ হলো বেগের পরিবর্তনের হার।",
		"formula": "a = (v - u)/t", "created_at": client.Now(), "updated_at": client.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	start := url.Values{"mode": {"practice"}, "subject_ids[0]": {id(chapter.SubjectID)}, "topic_ids[0]": {id(topic.ID)}, "count": {"5"}}

	client.ActingAs(&student).Post("/tests", start)
	first := latestAttempt(t, client, student.ID)
	client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", first.ID)).AssertOK().
		AssertProp("cards.0.topic_id", topic.ID).
		AssertProp("fresh.0", topic.ID)

	answerAll(t, client, &student, first, true)
	client.ActingAs(&student).Post("/tests", start)
	second := latestAttempt(t, client, student.ID)
	client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", second.ID)).AssertOK().
		AssertProp("cards.0.topic_id", topic.ID).
		AssertProp("fresh", []any{})

	client.ActingAs(&student).Get("/subjects/ssc_phy").AssertOK().AssertProp("cards.0.topic", "Acceleration")

	app := tokenBrowser(t, client, &student)
	app.GetJSON("/api/v1/packs/ssc_phy").AssertOK().
		AssertJSONPath("cards.0.topic", "Acceleration").
		AssertJSONPath("cards.0.chapter", float64(2)).
		AssertJSONPath("cards.0.formula", "a = (v - u)/t")
}
