package feature_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

func poolOn(t *testing.T, client *laraveltest.Client, change func(p *settings.Pool)) {
	t.Helper()
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Pool.Subjects = []string{"ssc_bio"}
	change(&cfg.Pool)
	if err := settings.Save(client.Context(), cfg, nil); err != nil {
		t.Fatal(err)
	}
}

// poolBatch runs one pool batch against an AI that gives these answers in turn.
func poolBatch(t *testing.T, client *laraveltest.Client, kind models.QuestionType, count int, answers ...any) models.AIBatch {
	t.Helper()
	replies := make([]httpclienttest.Answer, len(answers))
	for i, a := range answers {
		text, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		replies[i] = groqReply(string(text))
	}
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(replies...).WhenEmpty(httpclienttest.Status(503)))
	batch := models.AIBatch{ChapterID: versionedChapter(t, client, "ssc_bio", 1).ID, Type: kind, Count: count, Difficulty: 3, Language: "bn", Status: models.BatchQueued}
	if err := model.Create(client.Context(), &batch); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.FillPool{BatchID: batch.ID}).AssertSucceeded()
	batch, err := model.Find[models.AIBatch](client.Context(), batch.ID)
	if err != nil {
		t.Fatal(err)
	}

	return batch
}

// proof takes sentences from the saved text of Biology chapter 1, as the AI must for each question.
func proof(t *testing.T, client *laraveltest.Client, n int) string {
	t.Helper()
	text, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", versionedChapter(t, client, "ssc_bio", 1).ID).WhereEq("version", "bn").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return string([]rune(text.Body)[n*60 : n*60+60])
}

func side(stem string, options ...string) map[string]any {
	return map[string]any{"stem": stem, "options": options, "explanation": stem}
}

// The options of a multi-statement question keep their order, so the examiner's index is known.
var (
	statementsBn = []string{"i ও ii", "i ও iii", "ii ও iii", "i, ii ও iii"}
	statementsEn = []string{"i and ii", "i and iii", "ii and iii", "i, ii and iii"}
)

func TestAPoolQuestionIsSavedInBanglaOnceASecondAIAgrees(t *testing.T) {
	client := tests.New(t)
	bn, en := "ভাইরাসের ক্ষেত্রে—\ni. এটি অকোষীয়\nii. এতে নিউক্লিক এসিড আছে\niii. এটি নিজে খাদ্য তৈরি করে\nনিচের কোনটি সঠিক?", "About a virus:\ni. it has no cell\nii. it has nucleic acid\niii. it makes its own food\nWhich is correct?"
	wrong := "ছত্রাকের কোষপ্রাচীর সম্পর্কে—\ni. কাইটিন থাকে\nii. সেলুলোজ থাকে\niii. প্রোটিন নেই\nনিচের কোনটি সঠিক?"
	invented := "প্রমাণ ছাড়া একটি প্রশ্ন—\ni. এক\nii. দুই\niii. তিন\nনিচের কোনটি সঠিক?"
	batch := poolBatch(t, client, models.MCQ, 2,
		map[string]any{"questions": []any{
			map[string]any{"bn": side(wrong, statementsBn...), "en": side("About fungi:\ni. a\nii. b\niii. c\nWhich is correct?", statementsEn...), "answer": 1, "difficulty": 3, "source": proof(t, client, 0)},
			map[string]any{"bn": side(bn, statementsBn...), "en": side(en, statementsEn...), "answer": 0, "difficulty": 4, "source": proof(t, client, 1)},
			map[string]any{"bn": side(invented, statementsBn...), "en": side(en, statementsEn...), "answer": 0, "source": "এই বাক্যটি বইয়ের কোথাও লেখা নেই, বানানো।"},
			map[string]any{"bn": side("Not Bangla?", statementsBn...), "en": side(en, statementsEn...), "answer": 0},
		}},
		map[string]any{"results": []any{
			map[string]any{"i": 0, "correct": 0, "ok": true},
			map[string]any{"i": 1, "correct": 0, "ok": true},
		}},
	)
	if batch.Status != models.BatchDone || batch.Saved != 1 {
		t.Fatalf("want one question saved, got %+v", batch)
	}
	q, err := model.Query[models.Question]().With("translation").WhereEq("ai_batch_id", batch.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if q.Stem != bn || q.Language != "bn" || q.Status != models.InReview || q.Difficulty != 4 || q.Translation != nil {
		t.Fatalf("want the confirmed question in Bangla, waiting for review, got %+v", q)
	}
	client.AssertDatabaseMissing("questions", db.Values{"stem": wrong})
	client.AssertDatabaseMissing("questions", db.Values{"stem": invented})
}

func TestAPoolWritesCreativeQuestionsAndCanPublishThem(t *testing.T) {
	client := tests.New(t)
	poolOn(t, client, func(p *settings.Pool) { p.Publish = true })
	parts := func(prompt string) []any {
		var out []any
		for i := range 4 {
			out = append(out, map[string]any{"prompt": fmt.Sprintf("%s %d", prompt, i+1), "model_answer": prompt})
		}
		return out
	}
	batch := poolBatch(t, client, models.CQ, 1,
		map[string]any{"questions": []any{map[string]any{
			"bn": map[string]any{"stem": "রিনা পুকুর থেকে একটি শৈবাল তুলে আনল।", "parts": parts("প্রশ্ন")},
			"en": map[string]any{"stem": "Rina took an alga from a pond.", "parts": parts("Question")}, "difficulty": 3,
		}}},
		map[string]any{"results": []any{map[string]any{"i": 0, "problem": "", "ok": true}}},
	)
	if batch.Saved != 1 {
		t.Fatalf("want the creative question saved, got %+v", batch)
	}
	client.AssertDatabaseHas("questions", db.Values{"ai_batch_id": batch.ID, "type": "cq", "status": "published"})
	student := client.Create(factories.Student)
	client.ActingAs(&student).Get("/subjects/ssc_bio").AssertOK().AssertProp("creative."+id(batch.ChapterID), 1)
}

func TestPoolsFillOnlySubjectsSwitchedOnAndNeverTwiceAtOnce(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	if err := jobs.TopUpPools(client.Context()); err != nil {
		t.Fatal(err)
	}
	queued.AssertNothingPushed()

	poolOn(t, client, func(p *settings.Pool) { p.MCQ, p.CQ, p.Ahead = 10, 0, 0 })
	for range 4 {
		// Only two are ordered while others wait, so students' own work never stands behind a long line.
		for range 2 {
			if err := jobs.TopUpPools(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
		waiting := model.Query[models.AIBatch]().WhereEq("status", models.BatchQueued)
		if n, err := waiting.Count(client.Context()); err != nil || n > 2 {
			t.Fatalf("want at most 2 orders waiting, got %d (%v)", n, err)
		}
		// These chapters failed, so they are left alone for six hours.
		if _, err := waiting.Update(client.Context(), db.Values{"status": models.BatchFailed}); err != nil {
			t.Fatal(err)
		}
	}
	batches, err := model.Query[models.AIBatch]().With("chapter").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bio := subject(t, client, "ssc_bio")
	seen := map[int64]bool{}
	for _, b := range batches {
		if b.Chapter.SubjectID != bio.ID || seen[b.ChapterID] {
			t.Errorf("chapter %d of subject %d was ordered wrongly", b.ChapterID, b.Chapter.SubjectID)
		}
		seen[b.ChapterID] = true
	}
	if len(batches) != 7 {
		t.Errorf("want one order for each of the 7 chapters with a saved text, got %d", len(batches))
	}
}

func TestPoolsWriteForSubjectsWithStudentsFirst(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	poolOn(t, client, func(p *settings.Pool) {
		p.Subjects, p.MCQ, p.CQ, p.Ahead = []string{"ssc_bio", "ssc_phy"}, 600, 0, 0
	})
	// Physics has no saved text, so its first chapter gets one here.
	first := versionedChapter(t, client, "ssc_phy", 1)
	if err := model.Create(client.Context(), &models.ChapterReading{ChapterID: first.ID, Version: "bn", Body: "ভৌত রাশি ও পরিমাপ"}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Student) // SSC Science, which has both subjects
	// Whichever subject the students do not have waits, whatever its chapters hold.
	for _, c := range []struct{ with, without string }{{"ssc_bio", "ssc_phy"}, {"ssc_phy", "ssc_bio"}} {
		with, without := subject(t, client, c.with), subject(t, client, c.without)
		if _, err := db.Exec(client.Context(), `create temporary table if not exists kept as select * from subject_track`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(client.Context(), "delete from subject_track where subject_id = ?", without.ID); err != nil {
			t.Fatal(err)
		}
		orders, err := actions.PlanPools(client.Context(), 1)
		if err != nil || len(orders) != 1 {
			t.Fatalf("want one order, got %v (%v)", orders, err)
		}
		chapter, err := model.Find[models.Chapter](client.Context(), orders[0].ChapterID)
		if err != nil {
			t.Fatal(err)
		}
		if chapter.SubjectID != with.ID {
			t.Errorf("want a chapter of %s first, got one of subject %d", c.with, chapter.SubjectID)
		}
		if _, err := db.Exec(client.Context(), "insert into subject_track select * from kept where subject_id = ?", without.ID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAChapterGrowsAheadOfItsKeenestStudent(t *testing.T) {
	p := settings.Pool{MCQ: 40, Ahead: 20, Most: 100}
	for seen, want := range map[int]int{0: 40, 20: 40, 35: 55, 95: 100} {
		if got := actions.PoolGoal(p, seen); got != want {
			t.Errorf("after %d seen: want a goal of %d, got %d", seen, want, got)
		}
	}
}

func TestPracticeSetsDoNotRepeatWhileNewQuestionsAreLeft(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	for i := range 12 {
		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{SubjectID: chapter.SubjectID, ChapterID: chapter.ID,
			Stem: fmt.Sprintf("প্রশ্ন নম্বর %d কোনটি?", i), Options: []string{"ক১", "খ১", "গ১", "ঘ১"}, Difficulty: 2 + i%3, Status: models.Published, Origin: models.FromAI})
		if err != nil {
			t.Fatal(err)
		}
	}
	set := func(mode models.AttemptMode) []int64 {
		t.Helper()
		attempt, err := actions.StartAttempt(ctx, &student, actions.NewAttempt{Mode: mode, SubjectIDs: []int64{chapter.SubjectID}, ChapterIDs: []int64{chapter.ID}, Count: 5})
		if err != nil {
			t.Fatal(err)
		}
		ids, err := db.Table("attempt_answers").WhereEq("attempt_id", attempt.ID).OrderBy("position").Pluck[int64](ctx, "question_id")
		if err != nil || len(ids) != 5 {
			t.Fatalf("want 5 questions, got %v (%v)", ids, err)
		}
		return ids
	}
	// 15 questions make three sets with nothing in common, whether practice or test.
	first := set(models.Practice)
	met := slices.Concat(first, set(models.Mock), set(models.Practice))
	slices.Sort(met)
	if n := len(slices.Compact(met)); n != 15 {
		t.Fatalf("want 15 different questions in three sets, got %d", n)
	}
	// The fourth can only repeat, and takes the set met longest ago.
	fourth := set(models.Practice)
	slices.Sort(first)
	slices.Sort(fourth)
	if !slices.Equal(first, fourth) {
		t.Fatalf("want the first set %v again, got %v", first, fourth)
	}
}

func TestPracticeBringsBackDueMistakesButATestDoesNot(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	bio := subject(t, client, "ssc_bio")
	missed, err := actions.PublishedMCQs().WhereEq("subject_id", bio.ID).OrderBy("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	past := actions.Today(ctx).AddDate(0, 0, -2)
	if _, err := actions.Reviewed(ctx, student.ID, missed.ID, false, past); err != nil {
		t.Fatal(err)
	}
	old := models.Attempt{UserID: student.ID, Mode: models.Practice, Title: "Old", StartedAt: past, Total: 1}
	if err := model.Create(ctx, &old); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("attempt_answers").Insert(ctx, db.Values{"attempt_id": old.ID, "question_id": missed.ID, "position": 0, "is_correct": false}); err != nil {
		t.Fatal(err)
	}
	for mode, want := range map[models.AttemptMode]bool{models.Practice: true, models.Mock: false} {
		attempt, err := actions.StartAttempt(ctx, &student, actions.NewAttempt{Mode: mode, SubjectIDs: []int64{bio.ID}, Count: 10})
		if err != nil {
			t.Fatal(err)
		}
		has, err := db.Table("attempt_answers").WhereEq("attempt_id", attempt.ID).WhereEq("question_id", missed.ID).Exists(ctx)
		if err != nil || has != want {
			t.Errorf("%s: want the due mistake in it to be %v, got %v (%v)", mode, want, has, err)
		}
	}
}

func TestAnAITestStartsItsClockWhenTheQuestionsAreReady(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	giveKey(t, client, student.ID)
	chapter := chapterOf(t, client, "ssc_phy", 2)
	stems := []string{"What does a speedometer show?", "Which quantity has a direction?", "How far does light go in a year?", "Why does a dropped ball speed up?", "When is a body at rest?"}
	var questions, verdicts []string
	for i, s := range stems {
		questions = append(questions, fmt.Sprintf(`{"q":%q,"options":["A%d","B%d","C%d","D%d"],"answer":0}`, s, i, i, i, i))
		verdicts = append(verdicts, fmt.Sprintf(`{"i":%d,"correct":0,"subject_ok":true}`, i))
	}
	list := func(items []string) string {
		b, _ := json.Marshal(items)
		var raw []string
		_ = json.Unmarshal(b, &raw)
		out := ""
		for i, s := range raw {
			if i > 0 {
				out += ","
			}
			out += s
		}
		return "[" + out + "]"
	}
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(`{"questions":`+list(questions)+`}`), groqReply(`{"results":`+list(verdicts)+`}`),
	).WhenEmpty(httpclienttest.Status(503)))
	client.ActingAs(&student).From("/subjects/ssc_phy").Post("/tests", url.Values{
		"mode": {"mock"}, "source": {"ai"}, "ai_chapter_ids[0]": {id(chapter.ID)}, "ai_language": {"en"}, "count": {"5"}, "difficulty": {"3"}, "minutes": {"5"},
	}).AssertRedirectContains("/tests/")
	attempt := latestAttempt(t, client, student.ID)
	if attempt.Mode != models.Mock || attempt.Total != 5 || attempt.DeadlineAt == nil || attempt.DeadlineAt.Sub(attempt.StartedAt) != 5*time.Minute {
		t.Fatalf("want a ready five-minute test, got %+v", attempt)
	}
	used, err := actions.AIPracticeUsed(client.Context(), student.ID)
	if err != nil || used != 1 {
		t.Fatalf("an AI test counts against the daily limit: got %d (%v)", used, err)
	}
}

func TestOnlyAISettingsStaffRunQuestionPools(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	client.ActingAs(&reviewer).Get("/admin/question-pools").AssertForbidden()

	admin := client.Create(factories.SuperAdmin)
	client.ActingAs(&admin).Get("/admin/question-pools").AssertOK().AssertInertia("Admin/QuestionPools").AssertProp("pool.mcq", 40)
	client.ActingAs(&admin).From("/admin/question-pools").PutJSON("/admin/question-pools", map[string]any{
		"subjects": []string{"ssc_bio", "no_such"}, "mcq": 50, "cq": 4, "ahead": 20, "most": 200, "publish": true, "monthly_tokens": 1000,
	})
	cfg, err := settings.Get(client.Context())
	if err != nil || !slices.Equal(cfg.Pool.Subjects, []string{"ssc_bio"}) || cfg.Pool.MCQ != 50 || !cfg.Pool.Publish {
		t.Fatalf("want the pool settings saved, got %+v (%v)", cfg.Pool, err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.question_pools_updated"})
}

func TestStaffFollowTheAIsWorkWithoutReloadingTheStock(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.SuperAdmin)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	page := client.ActingAs(&admin).Get("/admin/question-pools").AssertOK()
	page.AssertProp("work", []any{})

	now := date.Now(ctx)
	note := models.ChapterNote{ChapterID: chapter.ID, BookURL: "x", FromPage: 11, ToPage: 24, ReadTo: 16, Status: models.BatchRunning}
	older := models.AIBatch{ChapterID: chapter.ID, Type: models.MCQ, Count: 12, Difficulty: 3, Language: "bn", Status: models.BatchDone, Saved: 12}
	newer := models.AIBatch{ChapterID: chapter.ID, Type: models.MCQ, UserID: &admin.ID, Count: 12, Difficulty: 3, Language: "bn", Status: models.BatchRunning, Saved: 5}
	lost := models.AIBatch{ChapterID: chapter.ID, Type: models.CQ, Count: 2, Difficulty: 3, Language: "bn", Status: models.BatchRunning, CreatedAt: now.Add(-3 * time.Hour)}
	if err := model.Create(ctx, &note); err != nil {
		t.Fatal(err)
	}
	for _, b := range []*models.AIBatch{&older, &newer, &lost} {
		if err := model.Create(ctx, b); err != nil {
			t.Fatal(err)
		}
	}

	page = page.ReloadOnly("work", "batches")
	page.AssertPropMissing("subjects")
	work, err := actions.PoolWorkToday(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, w := range work {
		got[w.Kind] = fmt.Sprintf("%s %d of %d", w.Status, w.Done, w.Total)
	}
	want := map[string]string{"book": "running 6 of 14", "mcq": "running 5 of 12", "cq": "failed 0 of 2"}
	if !maps.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}
