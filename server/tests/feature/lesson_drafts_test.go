package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

const lessonFact = "পর্যায় সারণির মৌলগুলো পারমাণবিক সংখ্যা অনুযায়ী সাজানো থাকে।"

func drawing(inside string) string {
	return "<svg viewBox=\"0 0 640 400\">\n<rect width=\"640\" height=\"400\" fill=\"#fff\"/>" + inside + "</svg>"
}

// geminiSays answers with this JSON.
func geminiSays(v any) httpclienttest.Response {
	text, _ := json.Marshal(v)

	return httpclienttest.JSON(map[string]any{
		"candidates":    []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": string(text)}}}}},
		"usageMetadata": map[string]any{"totalTokenCount": 3000},
	})
}

func lessonsSay(title, body string) httpclienttest.Response {
	return geminiSays(map[string]any{"lessons": []any{map[string]any{"title": title, "body": body}}})
}

func stepsSay(svg string) httpclienttest.Response {
	return geminiSays(map[string]any{"lesson": 0, "steps": []any{
		map[string]any{"name": "প্রথম", "text": "মৌল সাজানো হয়।", "svg": svg}, map[string]any{"name": "শেষ", "text": "সারি শেষ হয়।", "svg": svg},
	}})
}

func TestTheAIWritesLessonsAsADraftThatStaffPublish(t *testing.T) {
	client := withReader(t)
	chapter := periodicTable(t, client)
	admin, student := client.Create(factories.SuperAdmin), client.Create(factories.Student)
	path := fmt.Sprintf("/admin/chapters/%d/lesson-draft", chapter.ID)
	http := httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", driveGives(blankBook(12))).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(
			geminiNotes("পর্যায়"), geminiNotes("গ্রুপ"),
			lessonsSay("## পর্যায় সারণি", "## সাজানো\n\n"+lessonFact+"\n\n![ছবি](https://example.com/x.png)"),
			stepsSay(drawing(`<circle cx="9" cy="9" r="5"><animate attributeName="r" values="5;9;5" dur="2s" repeatCount="indefinite"/></circle>`))))

	client.ActingAs(&student).Post(path, nil).AssertForbidden()
	http.AssertNothingSent()
	client.ActingAs(&admin).From("/admin/reading").Post(path, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("lesson_drafts", db.Values{"chapter_id": chapter.ID, "status": "done", "error": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.lessons_requested", "user_id": admin.ID})

	text, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if text.Published || !text.ByAI || text.Version != "bn" {
		t.Fatalf("want an unpublished Bangla draft of the AI, got %+v", text)
	}
	if got := text.Lessons(); len(got) != 1 || got[0] != "পর্যায় সারণি" {
		t.Fatalf("want one lesson, got %q", got)
	}
	if !strings.Contains(text.Body, "### সাজানো") || strings.Contains(text.Body, "example.com") || !strings.Contains(text.Body, "```steps\n# প্রথম\nমৌল সাজানো হয়।\n<svg xmlns=") {
		t.Fatalf("the draft is not in the reader's form:\n%s", text.Body)
	}
	if strings.Contains(text.Facts(), "<svg") {
		t.Fatal("questions would be written from a drawing")
	}

	// Students still get the textbook's pages, until a person publishes the draft.
	read := fmt.Sprintf("/read/%d", chapter.ID)
	client.ActingAs(&student).Get(read).AssertOK().AssertProp("text", nil).AssertProp("textFirst", false)
	client.ActingAs(&student).Get("/books/ssc_che").AssertProp("chapters.3.lessons", []any{})
	// The draft is never written over.
	client.ActingAs(&admin).From("/admin/reading").Post(path, nil).AssertRedirectBackWithErrors("lessons")
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/chapters/%d/reading", chapter.ID), url.Values{"version": {"bn"}, "body": {text.Body}, "published": {"true"}})
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "by_ai": false, "published": true})
	client.ActingAs(&student).Get(read).AssertOK().AssertProp("textFirst", true)
	client.ActingAs(&student).Get("/books/ssc_che").AssertProp("chapters.3.lessons.0", "পর্যায় সারণি")
}

func TestALessonIsKeptWithoutADrawingThatIsNotSafe(t *testing.T) {
	client := withReader(t)
	chapter := periodicTable(t, client)
	admin := client.Create(factories.SuperAdmin)
	bad := stepsSay(drawing(`<script>alert(1)</script>`))
	httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", driveGives(blankBook(12))).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(
			geminiNotes("পর্যায়"), geminiNotes("গ্রুপ"), lessonsSay("পর্যায় সারণি", lessonFact), bad, bad, bad, bad)).
		Respond("*", httpclienttest.Status(500))

	client.ActingAs(&admin).From("/admin/reading").Post(fmt.Sprintf("/admin/chapters/%d/lesson-draft", chapter.ID), nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapter_readings", db.Values{"chapter_id": chapter.ID, "body": "## পর্যায় সারণি\n\n" + lessonFact})
}

func TestStaffSeeWhyTheAICouldNotWriteLessons(t *testing.T) {
	client := withReader(t)
	chapter := periodicTable(t, client)
	admin := client.Create(factories.SuperAdmin)
	httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", httpclienttest.Text("<html>Too many users</html>").WithHeader("Content-Type", "text/html"))
	page := client.ActingAs(&admin).From("/admin/reading")
	page.Post(fmt.Sprintf("/admin/chapters/%d/lesson-draft", chapter.ID), nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("lesson_drafts", db.Values{"chapter_id": chapter.ID, "status": "failed"})
	client.AssertDatabaseMissing("chapter_readings", db.Values{"chapter_id": chapter.ID})

	// A whole subject: every chapter with pages and no text is asked for, one after another.
	client.ActingAs(&admin).From("/admin/reading").Post(fmt.Sprintf("/admin/subjects/%d/lesson-drafts", chapter.SubjectID), nil).AssertRedirectBackWithoutErrors()
	// Chapters 1, 2, 3 and 12 have starter texts.
	client.AssertDatabaseCount("lesson_drafts", 8)
	client.ActingAs(&admin).Get("/admin/reading").AssertOK().AssertProp("canRead", true)
}

func TestABusyAIIsAskedForTheLessonsAgainLater(t *testing.T) {
	client := withReader(t)
	chapter := periodicTable(t, client)
	admin := client.Create(factories.SuperAdmin)
	http := httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", driveGives(blankBook(12))).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(
			httpclienttest.Status(503),
			geminiNotes("পর্যায়"), geminiNotes("গ্রুপ"), lessonsSay("পর্যায় সারণি", lessonFact), stepsSay(drawing("<circle r=\"5\"/>"))))

	client.ActingAs(&admin).From("/admin/reading").Post(fmt.Sprintf("/admin/chapters/%d/lesson-draft", chapter.ID), nil).AssertRedirectBackWithoutErrors()
	// It stops there instead of asking again at once.
	http.AssertSentCount(2)
	client.AssertDatabaseHas("lesson_drafts", db.Values{"chapter_id": chapter.ID, "status": "queued", "tries": 1})

	if err := jobs.QueueLessons(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("lesson_drafts", db.Values{"status": "done", "error": nil})
}

func TestLessonsNeedAKeyForTheReader(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	chapter := versionedChapter(t, client, "ssc_che", 4)
	client.ActingAs(&admin).From("/admin/reading").Post(fmt.Sprintf("/admin/chapters/%d/lesson-draft", chapter.ID), nil).AssertRedirectBackWithErrors("lessons")
	client.AssertDatabaseCount("lesson_drafts", 0)
}
