package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWithoutTheirOwnKeyAStudentSendsNothingToAI(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	student := client.Create(factories.Student)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	fake := httpclienttest.New(client).Respond("api.groq.com/*", groqReply(`{"reply":"Hello."}`))
	as := client.ActingAs(&student)
	for _, page := range []string{"/tutor", "/ai-practice", "/snap", "/ielts/writing"} {
		as.Get(page).AssertOK().AssertProp("aiState", "needs_key")
	}
	as.From("/ai-practice").Post("/ai-practice", url.Values{"chapter_id": {id(chapter.ID)}, "count": {"5"}, "difficulty": {"3"}, "language": {"en"}}).
		AssertRedirectBackWithErrors("chapter_id")
	as.From("/tests/new").Post("/tests", url.Values{
		"mode": {"mock"}, "source": {"ai"}, "ai_chapter_ids[0]": {id(chapter.ID)}, "count": {"5"}, "difficulty": {"3"}, "ai_language": {"en"},
	}).AssertRedirectBackWithErrors("ai_chapter_ids")
	as.From("/snap").Upload("/snap", url.Values{"language": {"bn"}}, webtest.FakeImage("photo", "page.png", 300, 200)).AssertRedirectBackWithErrors("photo")
	as.Post("/tutor/chats", url.Values{}).AssertRedirectContains("/tutor?chat=")
	chat := latestTutorChat(t, client, student.ID)
	as.From("/tutor").Post(fmt.Sprintf("/tutor/chats/%s/messages", chat.UUID), url.Values{"message": {"Hi"}}).AssertRedirectBackWithErrors("message")
	tokenBrowser(t, client, &student).PostJSON("/api/v1/ai/tutor", map[string]string{"message": "Hi"}).AssertStatus(429)

	// A question for the board goes to people instead.
	as.Get("/ask").AssertOK().AssertProp("board.ai", false).AssertProp("board.needs_key", true)
	as.From("/ask").Post("/ask", url.Values{"subject_id": {id(chapter.SubjectID)}, "body": {"Why does ice float on water in winter?"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("board_questions", db.Values{"user_id": student.ID, "status": models.BoardPending, "ai_status": nil})

	// A key for a service that does not take students' keys does not count either, and another student's key is only theirs.
	gemini := crypt.NewEncrypted("AIzaOld")
	if err := model.Create(client.Context(), &models.AIKey{UserID: student.ID, GeminiKey: &gemini}); err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.Student)
	giveKey(t, client, other.ID)
	as.Get("/tutor").AssertOK().AssertProp("aiState", "needs_key")
	fake.AssertNothingSent()

	client.ActingAs(&other).Get("/tutor").AssertOK().AssertProp("aiState", "on").AssertProp("ownKey", true)
	askForSet(client, &other, chapter, "5", "3")
	if len(fake.Sent()) == 0 {
		t.Fatal("want the other student's set written")
	}
	for _, r := range fake.Sent() {
		if !r.HasHeader("Authorization", "Bearer gsk_own") {
			t.Fatal("want only the student's own key used")
		}
	}
}

func TestAStudentSavesAKeyOnlyForAServiceThatTakesThem(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	gemini := crypt.NewEncrypted("AIzaOld1234")
	if err := model.Create(client.Context(), &models.AIKey{UserID: student.ID, GeminiKey: &gemini}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&student).From("/profile")
	as.Put("/profile/ai-keys", url.Values{"gemini_key": {"AIzaNew"}}).AssertRedirectBackWithErrors("gemini_key")
	as.Put("/profile/ai-keys", url.Values{"groq_key": {"gsk_mine"}}).AssertRedirectBackWithoutErrors()
	as.Get("/profile").AssertOK().AssertProp("aiKeys.groq", "…mine").AssertProp("aiKeys.gemini", "…1234").AssertProp("aiState", "on")
	as.Delete("/profile/ai-keys/gemini").AssertRedirectBackWithoutErrors()
	as.Get("/profile").AssertProp("aiKeys.gemini", nil).AssertProp("aiKeys.groq", "…mine")
}

func TestAStudentLeavesTheirRequestsAndIsToldWhenTheyAreReady(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	student, other := client.Create(factories.Student), client.Create(factories.Student)
	giveKey(t, client, student.ID)
	giveKey(t, client, other.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	queuetest.New(client)
	httpclienttest.New(client).Respond("api.groq.com/*", snapReply(0))
	ctx := client.Context()

	askForSet(client, &other, chapter, "5", "3")
	askForSet(client, &student, chapter, "8", "4")
	set := latestAttempt(t, client, student.ID)
	// Made a moment apart, as real requests are.
	if _, err := db.Table("attempts").WhereEq("user_id", other.ID).Update(ctx, db.Values{"created_at": time.Now().Add(-5 * time.Second)}); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&student)
	as.Upload("/snap", url.Values{"language": {"en"}}, webtest.FakeImage("photo", "page.png", 300, 200)).AssertRedirectContains("/snap/")
	snap, err := model.Query[models.Snap]().WhereEq("user_id", student.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Any page knows two requests are on their way, and the queue tells the place and the time left of each.
	as.Get("/dashboard").AssertOK().AssertProp("aiPending", 2)
	as.GetJSON("/ai-queue").AssertOK().AssertJSONCount("tasks", 2).AssertJSONCount("done", 0).
		AssertJSONPath("tasks.0.kind", "set").AssertJSONPath("tasks.0.url", "/tests/"+id(set.ID)).AssertJSONPath("tasks.0.ahead", 1.0).
		AssertJSONPath("tasks.0.count", 8.0).AssertJSONPath("tasks.0.started", false).
		AssertJSONPath("tasks.1.kind", "snap").AssertJSONPath("tasks.1.url", "/snap/"+id(snap.ID))
	as.Get("/snap/"+id(snap.ID)).AssertOK().AssertProp("wait.started", false).AssertProp("problem", "")

	// The photo is done while the student is elsewhere.
	if err := actions.SolveSnap(ctx, snap.ID); err != nil {
		t.Fatal(err)
	}
	note := db.Values{"user_id": student.ID, "kind": models.NoteAI, "url": "/snap/" + id(snap.ID), "read_at": nil}
	client.AssertDatabaseHas("inbox_messages", note)
	as.GetJSON("/ai-queue").AssertOK().AssertJSONCount("tasks", 1).AssertJSONPath("done.0.url", "/snap/"+id(snap.ID))
	client.ActingAs(&other).GetJSON("/ai-queue").AssertOK().AssertJSONCount("tasks", 1).AssertJSONCount("done", 0)

	// Opening it counts as reading the message.
	as.Get("/snap/"+id(snap.ID)).AssertOK().AssertProp("wait", nil).AssertProp("snap.status", "done")
	client.AssertDatabaseMissing("inbox_messages", note)
	as.GetJSON("/ai-queue").AssertJSONCount("done", 0)

	// A set that fails says so too, with what the student can do about it.
	if err := actions.CloseAISet(ctx, set.ID, fmt.Errorf("groq m: status 401: Invalid API Key")); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": student.ID, "url": "/tests/" + id(set.ID), "title_en": "The AI could not make your questions"})
	as.Get("/tests/"+id(set.ID)).AssertOK().AssertProp("problem", "key")
	as.Get("/dashboard").AssertProp("aiPending", 0)
}

func TestAPhotoWhoseJobWasLostStopsWaiting(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	queuetest.New(client)
	as := client.ActingAs(&student)
	as.Upload("/snap", url.Values{"language": {"en"}}, webtest.FakeImage("photo", "page.png", 300, 200)).AssertRedirectContains("/snap/")
	if _, err := db.Table("snaps").WhereEq("user_id", student.ID).
		Update(client.Context(), db.Values{"created_at": time.Now().Add(-actions.SetLongest - time.Minute)}); err != nil {
		t.Fatal(err)
	}
	snap, err := model.Query[models.Snap]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	as.Get("/dashboard").AssertProp("aiPending", 0)
	as.Get("/snap/" + id(snap.ID)).AssertOK()
	as.Get("/snap/"+id(snap.ID)).AssertOK().AssertProp("snap.status", "failed").AssertProp("problem", "other")
}
