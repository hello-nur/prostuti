package feature_test

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

// TestRealAIWritesCheckedQuestions calls the real AI providers. It runs only when REAL_GROQ_KEY or REAL_GEMINI_KEY is set.
func TestRealAIWritesCheckedQuestions(t *testing.T) {
	groq, gemini := os.Getenv("REAL_GROQ_KEY"), os.Getenv("REAL_GEMINI_KEY")
	if groq == "" && gemini == "" {
		t.Skip("set REAL_GROQ_KEY or REAL_GEMINI_KEY to run against the real AI")
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": gemini}))
	reviewer := client.Create(factories.Staff(models.Reviewer))

	for _, c := range []struct {
		subject  string
		chapter  int
		language string
	}{{"ssc_phy", 2, "en"}, {"hsc_bio", 2, "bn"}} {
		chapter := chapterOf(t, client, c.subject, c.chapter)
		saved, err := jobs.GenerateDrafts{ChapterID: chapter.ID, Count: 5, Difficulty: 3, Language: c.language, UserID: &reviewer.ID}.Run(client.Context())
		if err != nil {
			t.Fatalf("%s: %v", c.subject, err)
		}
		if saved < 3 {
			t.Errorf("%s: want at least 3 checked questions, got %d", c.subject, saved)
		}

		drafts, err := model.Query[models.Question]().
			WhereEq("chapter_id", chapter.ID).WhereEq("origin", models.FromAI).
			WithQuery("options", byPosition).Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s chapter %d (%s): %d saved", c.subject, c.chapter, chapter.Name, saved)
		for _, q := range drafts {
			t.Logf("  Q: %s", q.Stem)
			for _, o := range q.Options {
				mark := " "
				if o.IsCorrect {
					mark = "✓"
				}
				t.Logf("     %s %s", mark, o.Text)
			}
		}
	}

	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range requests {
		status := "ok"
		if !r.OK {
			status = *r.Error
		}
		t.Logf("AI call: %s %s %s %dms %s", r.Purpose, r.Provider, r.Model, r.Millis, status)
	}
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

// TestRealAIFillsBiologyPools writes a trial of pool questions with the real AI and prints each with its key, and what
// they cost, so a person can judge them.
func TestRealAIFillsBiologyPools(t *testing.T) {
	groq, gemini := os.Getenv("REAL_GROQ_KEY"), os.Getenv("REAL_GEMINI_KEY")
	if groq == "" && gemini == "" {
		t.Skip("set REAL_GROQ_KEY or REAL_GEMINI_KEY to run against the real AI")
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_API_KEY": groq, "GEMINI_API_KEY": gemini}))
	for _, o := range []struct {
		chapter int
		kind    models.QuestionType
		count   int
	}{{2, models.MCQ, 8}, {4, models.MCQ, 8}, {2, models.CQ, 2}} {
		writeAndPrint(t, client, versionedChapter(t, client, "ssc_bio", o.chapter), o.kind, o.count)
	}
}

// writeAndPrint fills one batch and prints each question with its key, and what the batch cost.
func writeAndPrint(t *testing.T, client *laraveltest.Client, chapter models.Chapter, kind models.QuestionType, count int) {
	t.Helper()
	ctx := client.Context()
	batch := models.AIBatch{ChapterID: chapter.ID, Type: kind, Count: count, Difficulty: 3, Language: "bn", Status: models.BatchQueued}
	if err := model.Create(ctx, &batch); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.FillPool{BatchID: batch.ID}).AssertSucceeded()
	batch, err := model.Query[models.AIBatch]().With("requests").Find(ctx, batch.ID)
	if err != nil {
		t.Fatal(err)
	}
	tokens := logRequests(t, batch.Requests)
	t.Logf("POOL chapter %d %s: %d of %d saved, %d tokens", chapter.Number, kind, batch.Saved, batch.Count, tokens)
	if batch.Saved == 0 {
		t.Errorf("chapter %d %s: nothing was saved", chapter.Number, kind)
	}
	questions, err := model.Query[models.Question]().WhereEq("ai_batch_id", batch.ID).WithQuery("options", byPosition).
		With("parts").OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range questions {
		t.Logf("Q%d (difficulty %d): %s", q.ID, q.Difficulty, q.Stem)
		for _, opt := range q.Options {
			mark := " "
			if opt.IsCorrect {
				mark = "✓"
			}
			t.Logf("   %s %s", mark, opt.Text)
		}
		for _, p := range q.Parts {
			t.Logf("   %d. %s\n      → %s", p.Part, p.Prompt, *p.ModelAnswer)
		}
		if q.Explanation != nil {
			t.Logf("   = %s", *q.Explanation)
		}
	}
}

// logRequests prints each AI call and returns the tokens they used together.
func logRequests(t *testing.T, requests []models.AIRequest) int {
	t.Helper()
	tokens := 0
	for _, r := range requests {
		tokens += r.Tokens
		problem := ""
		if r.Error != nil {
			problem = *r.Error
		}
		t.Logf("AI call: %s %s %s %dms %d tokens %s", r.Purpose, r.Provider, r.Model, r.Millis, r.Tokens, problem)
	}

	return tokens
}

// TestRealAIReadsTheBook only reads SSC Chemistry chapter 4, which costs nothing of Groq's limit a day.
func TestRealAIReadsTheBook(t *testing.T) {
	client := realReader(t)
	readChapter(t, client)
}

// TestRealAIWritesFromTheBook reads the same chapter, writes questions from the notes and prints them with their cost.
func TestRealAIWritesFromTheBook(t *testing.T) {
	client := realReader(t)
	chapter := readChapter(t, client)
	writeAndPrint(t, client, chapter, models.MCQ, 16)
	writeAndPrint(t, client, chapter, models.CQ, 2)
}

func realReader(t *testing.T) *laraveltest.Client {
	t.Helper()
	gemini := os.Getenv("REAL_GEMINI_KEY")
	if gemini == "" {
		t.Skip("set REAL_GEMINI_KEY to read a book with the real AI")
	}

	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"GROQ_API_KEY": os.Getenv("REAL_GROQ_KEY"), "GEMINI_API_KEY": gemini,
		"GEMINI_READING_MODELS": os.Getenv("GEMINI_READING_MODELS"), "BOOKS_DIR": t.TempDir(),
	}))
}

// readChapter has the real AI read SSC Chemistry chapter 4 in the textbook on Google Drive. It prints the cost and a few
// of the facts, not all the notes.
func readChapter(t *testing.T, client *laraveltest.Client) models.Chapter {
	t.Helper()
	ctx := client.Context()
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, versionedChapter(t, client, "ssc_che", 4).ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.QueueReading(ctx, chapter); err != nil {
		t.Fatal(err)
	}
	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("READING took %d tokens", logRequests(t, requests))
	note := noteOf(t, client, chapter)
	if note.Status != models.BatchDone {
		t.Fatalf("pages %d to %d were not read: read up to %d: %s", note.FromPage, note.ToPage, note.ReadTo, *note.Error)
	}
	t.Logf("BOOK pages %d to %d: %d letters of notes in %d topics", note.FromPage, note.ToPage, len([]rune(note.Body)), strings.Count(note.Body, "## "))
	facts := strings.FieldsFunc(note.Body, func(r rune) bool { return r == '\n' })
	for i := 0; i < len(facts); i += max(1, len(facts)/15) {
		t.Logf("NOTE %d of %d: %s", i+1, len(facts), facts[i])
	}

	return chapter
}

// kitchenFacts is a note such as the reader makes of a chapter, so that the test needs no textbook: Google Drive does not
// always give one out.
const kitchenFacts = `## খাবার লবণ

সমুদ্রের পানিতে সবচেয়ে বেশি পরিমাণে যে লবণ দ্রবীভূত থাকে তা হলো সোডিয়াম ক্লোরাইড (NaCl)।
উপকূলের চাষিরা জমির চারপাশে মাটির বাঁধ দিয়ে লবণের মাঠ তৈরি করেন।
জোয়ারের সময় সমুদ্রের লোনা পানি মাঠে ঢোকানো হয় এবং পরে মুখ বন্ধ করে পানি আটকে রাখা হয়।
সূর্যের তাপে মাঠের পানি বাষ্প হয়ে উড়ে যায় আর মাটির ওপর কাঁচা লবণ পড়ে থাকে।
কাঁচা লবণে বালি, কাদা এবং ক্যালসিয়াম ও ম্যাগনেসিয়ামের ক্লোরাইড মিশে থাকে।

কাঁচা লবণ পানিতে গুলে ছেঁকে নিলে বালি ও কাদা ছাঁকনিতে আলাদা হয়ে যায়।
ছাঁকা দ্রবণকে তাপ দিয়ে ঘন করলে বিশুদ্ধ লবণের দানা কেলাস হয়ে আলাদা হয়।
ম্যাগনেসিয়াম ক্লোরাইড বাতাস থেকে পানি টানে বলে অবিশুদ্ধ লবণ বর্ষাকালে ভিজে যায়।
খাবার লবণে আয়োডিনের যৌগ মেশানো হয়, কারণ আয়োডিনের অভাবে গলগণ্ড রোগ হয়।

## বেকিং সোডা

বেকিং সোডার রাসায়নিক নাম সোডিয়াম হাইড্রোজেন কার্বনেট এবং সংকেত NaHCO₃।
লবণের সম্পৃক্ত দ্রবণে অ্যামোনিয়া ও কার্বন ডাইঅক্সাইড চালনা করলে সোডিয়াম হাইড্রোজেন কার্বনেট তৈরি হয়: NaCl + NH₃ + CO₂ + H₂O → NaHCO₃ + NH₄Cl।
তাপ দিলে বেকিং সোডা ভেঙে সোডিয়াম কার্বনেট, কার্বন ডাইঅক্সাইড ও পানি হয়: 2NaHCO₃ → Na₂CO₃ + CO₂ + H₂O।
কেক সেঁকার সময় উৎপন্ন কার্বন ডাইঅক্সাইড গ্যাস কেকের ভেতরে বুদ্বুদ তৈরি করে, তাই কেক ফুলে ওঠে।
বেকিং পাউডার হলো বেকিং সোডা ও টারটারিক অ্যাসিডের শুকনো মিশ্রণ।

পানি যোগ করলে বেকিং পাউডারের অ্যাসিড ও সোডা বিক্রিয়া করে কার্বন ডাইঅক্সাইড ছাড়ে।
বেকিং সোডা ক্ষারধর্মী বলে পাকস্থলীর বাড়তি অ্যাসিড প্রশমিত করতে অ্যান্টাসিড হিসেবে কাজ করে: NaHCO₃ + HCl → NaCl + CO₂ + H₂O।

## ভিনেগার ও কোমল পানীয়

ভিনেগার হলো পানিতে ইথানয়িক অ্যাসিডের (CH₃COOH) ৪% থেকে ১০% দ্রবণ।
ইথানয়িক অ্যাসিড দুর্বল অ্যাসিড, এটি পানিতে আংশিক আয়নিত হয়।
ভিনেগারের হাইড্রোজেন আয়ন ব্যাকটেরিয়ার প্রোটিন নষ্ট করে, তাই আচার ও মাছ-মাংস অনেক দিন ভালো থাকে।
কোমল পানীয়তে উচ্চ চাপে কার্বন ডাইঅক্সাইড গ্যাস পানিতে দ্রবীভূত করা হয়।
বোতলের মুখ খুললে চাপ কমে যায়, গ্যাসের দ্রাব্যতা কমে এবং কার্বন ডাইঅক্সাইড বুদ্বুদ হয়ে বেরিয়ে আসে।
`

// TestRealAIWritesLessons has the real AI write a chapter's lessons from its notes, and prints the draft with its
// drawings, to judge how good they are.
func TestRealAIWritesLessons(t *testing.T) {
	client := realReader(t)
	ctx := client.Context()
	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, versionedChapter(t, client, "ssc_che", 12).ID)
	if err != nil {
		t.Fatal(err)
	}
	// The AI never writes over the starter text.
	if _, err := db.Table("chapter_readings").WhereEq("chapter_id", chapter.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	pages := chapter.QuestionPages(*chapter.Subject)
	note := models.ChapterNote{ChapterID: chapter.ID, BookURL: pages.URL, FromPage: pages.From, ToPage: pages.To, ReadTo: pages.To, Status: models.BatchDone, Body: kitchenFacts}
	if err := model.Create(ctx, &note); err != nil {
		t.Fatal(err)
	}
	draft := models.LessonDraft{ChapterID: chapter.ID, Status: models.BatchQueued}
	if err := model.Create(ctx, &draft); err != nil {
		t.Fatal(err)
	}
	// A busy AI leaves the chapter waiting, and then it is asked again.
	for range 4 {
		if err := jobs.QueueLessons(ctx); err != nil {
			t.Fatal(err)
		}
		if draft, err = model.Find[models.LessonDraft](ctx, draft.ID); err != nil {
			t.Fatal(err)
		}
		if draft.Status != models.BatchQueued {
			break
		}
	}
	requests, err := model.Query[models.AIRequest]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("LESSONS took %d tokens", logRequests(t, requests))
	if draft.Status != models.BatchDone {
		t.Fatalf("no lessons: %s %s", draft.Status, *draft.Error)
	}
	text, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapter.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("LESSONS %q, %d drawings\nBEGIN DRAFT\n%s\nEND DRAFT", text.Lessons(), strings.Count(text.Body, "<svg"), text.Body)
}
