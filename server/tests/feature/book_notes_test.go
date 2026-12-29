package feature_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

// blankBook is a PDF with this many empty pages.
func blankBook(pages int) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	var kids []string
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", ""}
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", i+3))
		objects = append(objects, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 300] /Resources << >> >>")
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", pages, strings.Join(kids, " "))
	at := make([]int, len(objects))
	for i, o := range objects {
		at[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	start := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range at {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, start)

	return out.Bytes()
}

// driveGives answers with the whole book, as Google Drive does for its last part.
func driveGives(book []byte) httpclienttest.Response {
	return httpclienttest.Text("").WithStatus(206).WithBody(book).WithHeader("Content-Type", "application/octet-stream").
		WithHeader("Content-Range", fmt.Sprintf("bytes 0-%d/%d", len(book)-1, len(book)))
}

// geminiNotes answers with facts about a topic, long enough to ask questions from.
func geminiNotes(topic string) httpclienttest.Response {
	facts := make([]string, 12)
	for i := range facts {
		facts[i] = fmt.Sprintf("%s সম্পর্কে %d নম্বর তথ্যটি হলো পর্যায় সারণির মৌলগুলো পারমাণবিক সংখ্যা অনুযায়ী সাজানো থাকে।", topic, i+1)
	}
	text, _ := json.Marshal(map[string]any{"sections": []any{map[string]any{"title": topic, "facts": facts}}})

	return httpclienttest.JSON(map[string]any{
		"candidates":    []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": string(text)}}}}},
		"usageMetadata": map[string]any{"totalTokenCount": 9000},
	})
}

func withReader(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"GEMINI_API_KEY": "test-gemini-key", "BOOKS_DIR": t.TempDir()}), laraveltest.FakeDisk("local"))
}

// periodicTable is SSC Chemistry chapter 4, placed on pages 3 to 10 of a small book.
// The subject's starter texts are taken away, so that the AI has something to write.
func periodicTable(t *testing.T, client interface{ Context() context.Context }) models.Chapter {
	t.Helper()
	chapter := versionedChapter(t, client, "ssc_che", 4)
	if _, err := model.Query[models.ChapterReading]().WhereRaw("chapter_id IN (SELECT id FROM chapters WHERE subject_id = ?)", chapter.SubjectID).Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &chapter, db.Values{"book_bn_from": 3, "book_bn_to": 10}); err != nil {
		t.Fatal(err)
	}
	chapter, err := model.Query[models.Chapter]().With("subject").Find(client.Context(), chapter.ID)
	if err != nil {
		t.Fatal(err)
	}

	return chapter
}

func noteOf(t *testing.T, client interface{ Context() context.Context }, chapter models.Chapter) models.ChapterNote {
	t.Helper()
	note, err := model.Query[models.ChapterNote]().WhereEq("chapter_id", chapter.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return note
}

func TestQuestionsAreWrittenFromTheChaptersOwnBookPages(t *testing.T) {
	client := withReader(t)
	ctx := client.Context()
	chapter := periodicTable(t, client)
	statements := "পর্যায় সারণি সম্পর্কে—\ni. মৌল আছে\nii. পর্যায় আছে\niii. গ্রুপ নেই\nনিচের কোনটি সঠিক?"
	proof := "পর্যায় সম্পর্কে 1 নম্বর তথ্যটি হলো পর্যায় সারণির মৌলগুলো পারমাণবিক সংখ্যা অনুযায়ী সাজানো থাকে।"
	question, _ := json.Marshal(map[string]any{"questions": []any{map[string]any{"bn": side(statements, statementsBn...), "answer": 0, "difficulty": 3, "source": proof}}})
	http := httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", driveGives(blankBook(12))).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(geminiNotes("পর্যায়"), geminiNotes("গ্রুপ"))).
		Respond("api.groq.com/*", httpclienttest.NewSequence(
			groqReply(string(question)), groqReply(`{"results":[{"i":0,"correct":0,"ok":true}]}`)))

	// The queue runs at once in tests, so the pages are read here: 3 to 8, then 9 and 10.
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	note := noteOf(t, client, chapter)
	if note.Status != models.BatchDone || note.ReadTo != 10 || !strings.Contains(note.Body, "## পর্যায়") || !strings.Contains(note.Body, "## গ্রুপ") {
		t.Fatalf("want notes from both parts of the chapter, got %+v (%v)", note, note.Error)
	}
	http.AssertSentCount(3)

	batch := models.AIBatch{ChapterID: chapter.ID, Type: models.MCQ, Count: 1, Difficulty: 3, Language: "bn", Status: models.BatchQueued}
	if err := model.Create(ctx, &batch); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.FillPool{BatchID: batch.ID}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"ai_batch_id": batch.ID, "chapter_id": chapter.ID, "stem": statements})
	http.AssertSent(func(r *httpclienttest.Request) bool {
		return strings.Contains(r.URL, "groq") && strings.Contains(fmt.Sprint(r.Data()), proof)
	})
}

func TestAReadingThatWasCutOffGoesOnFromThere(t *testing.T) {
	client := withReader(t)
	ctx := client.Context()
	chapter := periodicTable(t, client)
	http := httpclienttest.New(client).
		Respond("drive.usercontent.google.com/*", driveGives(blankBook(12))).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(geminiNotes("পর্যায়"), httpclienttest.Status(500), geminiNotes("গ্রুপ")))
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	if note := noteOf(t, client, chapter); note.Status != models.BatchFailed || note.ReadTo != 8 || note.Error == nil {
		t.Fatalf("want a failed reading that kept its first part, got %+v", note)
	}
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	if note := noteOf(t, client, chapter); note.Status != models.BatchDone || strings.Count(note.Body, "## ") != 2 {
		t.Fatalf("want the reading finished, got %+v (%v)", note, note.Error)
	}
	// The book is downloaded once and each page read once, apart from the failed call.
	http.AssertSentCount(4)
}

func TestOurOwnCopyOfTheBookIsReadBeforeGoogleDrive(t *testing.T) {
	client := withReader(t)
	ctx := client.Context()
	chapter := periodicTable(t, client)
	if err := storage.Put(ctx, chapter.Subject.BookCopy("bn"), blankBook(12)); err != nil {
		t.Fatal(err)
	}
	http := httpclienttest.New(client).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.NewSequence(geminiNotes("পর্যায়"), geminiNotes("গ্রুপ")))
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	if note := noteOf(t, client, chapter); note.Status != models.BatchDone {
		t.Fatalf("want the copy read, got %+v (%v)", note, note.Error)
	}
	http.AssertNotSent(func(r *httpclienttest.Request) bool { return strings.Contains(r.URL, "drive.usercontent") })
}

func TestABookThatGoogleDriveRefusesIsTriedAgainLater(t *testing.T) {
	client := withReader(t)
	ctx := client.Context()
	chapter := periodicTable(t, client)
	httpclienttest.New(client).Respond("drive.usercontent.google.com/*", httpclienttest.Text("<html>Too many users have viewed this file</html>").WithHeader("Content-Type", "text/html"))
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	if note := noteOf(t, client, chapter); note.Status != models.BatchFailed || !strings.Contains(*note.Error, "Google Drive") {
		t.Fatalf("want the refusal kept as the reason, got %+v", note)
	}

	// The scheduler goes on with another chapter meanwhile.
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = []string{"ssc_che"} })
	next, err := actions.NextBookChapter(ctx)
	if err != nil || next == nil || next.ID == chapter.ID {
		t.Fatalf("want another chapter next, got %+v (%v)", next, err)
	}
}

func TestTheSchedulerReadsOneChapterAtATime(t *testing.T) {
	client := withReader(t)
	ctx := client.Context()
	queued := queuetest.New(client)
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = []string{"ssc_che"} })
	for range 3 {
		if err := jobs.TopUpPools(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(queued.Pushed[jobs.ReadBook]()); n != 1 {
		t.Fatalf("want one chapter ordered, got %d", n)
	}
	client.AssertDatabaseCount("chapter_notes", 1)
}

func TestNoBookIsReadWithoutAGeminiKey(t *testing.T) {
	client := tests.New(t)
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = []string{"ssc_che"} })
	if err := jobs.TopUpPools(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("chapter_notes", 0)
}

func TestStaffHaveAChapterReadAndNewPagesForgetTheOldNotes(t *testing.T) {
	client := withReader(t)
	queuetest.New(client)
	chapter := periodicTable(t, client)
	path := fmt.Sprintf("/admin/question-pools/%d/book", chapter.ID)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	client.ActingAs(&reviewer).Post(path, nil).AssertForbidden()

	admin := client.Create(factories.SuperAdmin)
	client.ActingAs(&admin).From("/admin/question-pools").Post(path, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("chapter_notes", db.Values{"chapter_id": chapter.ID, "status": "queued", "from_page": 3, "to_page": 10})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "ai.book_reading_requested"})

	pages := fmt.Sprintf("/admin/subjects/%d/pages", chapter.SubjectID)
	client.ActingAs(&admin).From(pages).PutJSON(pages, map[string]any{"chapters": []any{map[string]any{"id": chapter.ID, "bn_from": 4, "bn_to": 11}}})
	client.AssertDatabaseMissing("chapter_notes", db.Values{"chapter_id": chapter.ID})

	noBookPages(t, client, chapter.SubjectID)
	client.ActingAs(&admin).From("/admin/question-pools").Post(path, nil).AssertRedirectBackWithErrors("book")
}
