package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func latestTutorChat(t *testing.T, client *laraveltest.Client, userID int64) models.TutorChat {
	t.Helper()
	chat, err := model.Query[models.TutorChat]().WhereEq("user_id", userID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return chat
}

func TestStudentsKeepTutorChatsBySubjectAndBookmarkThem(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	fake := httpclienttest.New(client)
	fake.Respond("api.groq.com/*", groqReply(`{"reply":"A vector has size and direction."}`))
	as := client.ActingAs(&student).From("/tutor")

	as.Post("/tutor/chats", url.Values{"subject": {"nonsense"}}).AssertRedirectBackWithErrors("subject")
	as.Post("/tutor/chats", url.Values{"subject": {"ssc_phy"}, "topic": {"Vectors"}}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	if chat.Title != "Physics — Vectors" || chat.Subject == nil || *chat.Subject != "ssc_phy" {
		t.Fatalf("want a Physics — Vectors chat, got %+v", chat)
	}

	as.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"What is a vector?"}}).AssertRedirectBackWithoutErrors()
	// The tutor is told what the chat is about.
	fake.AssertSent(func(r *httpclienttest.Request) bool {
		return strings.Contains(string(r.Body), "This chat is about Physics — Vectors")
	})
	client.AssertDatabaseHas("tutor_chats", db.Values{"id": chat.ID, "title": "Physics — Vectors"})

	answer, err := model.Query[models.TutorMessage]().WhereEq("chat_id", chat.ID).WhereEq("role", "assistant").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.Put(fmt.Sprintf("/tutor/chats/%s", chat.UUID), url.Values{"bookmarked": {"true"}}).AssertRedirectBackWithoutErrors()
	as.Put(fmt.Sprintf("/tutor/messages/%d", answer.ID), url.Values{"bookmarked": {"true"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_chats", db.Values{"id": chat.ID, "bookmarked": true})
	client.AssertDatabaseHas("tutor_messages", db.Values{"id": answer.ID, "bookmarked": true})

	// A second, general chat lists below the bookmarked one.
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	as.Get("/tutor").AssertOK().
		AssertInertia("Tutor/Index").
		AssertProp("chats.0.uuid", chat.UUID).
		AssertProp("chats.0.messages", 2).
		AssertProp("saved", 1)
	as.Get("/tutor/saved").AssertOK().
		AssertInertia("Tutor/Saved").
		AssertProp("answers.data.0.question", "What is a vector?").
		AssertProp("answers.data.0.answer", "A vector has size and direction.").
		AssertProp("answers.data.0.chat_title", "পদার্থবিজ্ঞান — Vectors")

	as.Put(fmt.Sprintf("/tutor/chats/%s", chat.UUID), url.Values{"title": {"Vectors revision"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tutor_chats", db.Values{"id": chat.ID, "title": "Vectors revision"})

	// Another student can neither open, change nor write to the chat.
	them := client.ActingAs(&other)
	them.Get(fmt.Sprintf("/tutor?chat=%s", chat.UUID)).AssertNotFound()
	them.Put(fmt.Sprintf("/tutor/chats/%s", chat.UUID), url.Values{"bookmarked": {"false"}}).AssertNotFound()
	them.Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"Hi"}}).AssertNotFound()
	them.Put(fmt.Sprintf("/tutor/messages/%d", answer.ID), url.Values{"bookmarked": {"false"}}).AssertNotFound()
	them.Delete(fmt.Sprintf("/tutor/chats/%s", chat.UUID)).AssertNotFound()
	client.AssertDatabaseHas("tutor_chats", db.Values{"id": chat.ID, "bookmarked": true})
}

func TestStudentsUseTheirOwnAIKeyForTheTutor(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	fake := httpclienttest.New(client)
	fake.Respond("api.groq.com/*", groqReply(`{"reply":"Here is the answer."}`))
	as := client.ActingAs(&student).From("/profile")

	cfg := settings.Defaults()
	cfg.ShareSiteAI = true
	cfg.TutorPerDay = 1
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}

	as.Put("/profile/ai-keys", url.Values{"groq_key": {""}}).AssertRedirectBackWithErrors("groq_key")
	as.Put("/profile/ai-keys", url.Values{"groq_key": {"AIzaSyWrongBox"}}).AssertRedirectBackWithErrors("groq_key")
	as.Put("/profile/ai-keys", url.Values{"groq_key": {"gsk_student1234"}}).AssertRedirectBackWithoutErrors()

	saved, err := db.Select[string](client.Context(), "select groq_key from ai_keys where user_id = ?", student.ID)
	if err != nil || len(saved) != 1 || strings.Contains(saved[0], "gsk_student1234") {
		t.Fatalf("want the key stored encrypted, got %q (%v)", saved, err)
	}
	as.Get("/profile").AssertOK().AssertProp("aiKeys.groq", "…1234").AssertProp("aiKeys.gemini", nil)
	as.Post("/profile/ai-keys/test", url.Values{}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("ai_requests", db.Values{"purpose": "key_test_own_key", "ok": true})

	// On their own key the student goes past the shared daily limit, and the site's budget is not charged.
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	ask := fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID)
	as.Post(ask, url.Values{"message": {"First question"}}).AssertRedirectBackWithoutErrors()
	as.Post(ask, url.Values{"message": {"Second question"}}).AssertRedirectBackWithoutErrors()
	fake.AssertSent(func(r *httpclienttest.Request) bool { return r.HasHeader("Authorization", "Bearer gsk_student1234") })
	client.AssertDatabaseHas("ai_requests", db.Values{"purpose": "tutor_own_key", "tokens": 0})
	client.AssertDatabaseMissing("ai_requests", db.Values{"purpose": "tutor"})
	as.Get("/tutor").AssertOK().AssertProp("ownKey", true).AssertProp("limit", 0)

	// Without it the shared tutor's daily limit applies again.
	as.Delete("/profile/ai-keys/groq").AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("ai_keys", db.Values{"user_id": student.ID})
	as.Post(ask, url.Values{"message": {"Third question"}}).AssertRedirectBackWithErrors("message")
}

func TestTheAppTutorAPIKeepsItsShape(t *testing.T) {
	client := tests.New(t)
	shareSiteAI(t, client)
	student := client.Create(factories.Student)
	httpclienttest.New(client).Respond("api.groq.com/*", groqReply(`{"reply":"Photosynthesis makes food from light."}`))
	app := tokenBrowser(t, client, &student)

	app.GetJSON("/api/v1/ai/tutor").AssertOK().AssertJSONPath("messages", []any{})
	app.PostJSON("/api/v1/ai/tutor", map[string]string{"message": "What is photosynthesis?"}).
		AssertOK().
		AssertJSONPath("reply.role", "assistant").
		AssertJSONPath("reply.content", "Photosynthesis makes food from light.")
	app.GetJSON("/api/v1/ai/tutor").AssertOK().
		AssertJSONPath("messages.0.content", "What is photosynthesis?").
		AssertJSONPath("messages.1.role", "assistant")
	client.AssertDatabaseCount("tutor_chats", 1)
}
