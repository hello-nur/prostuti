package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/ai"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

func TestTheAIFixesWrongAnswersStaffSendIt(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	stems := map[string]string{
		"1": "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", "2": "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?",
		"3": "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", "4": "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?",
	}
	addPack(t, client, packQuestion("1", stems["1"], false), packQuestion("2", stems["2"], false), packQuestion("3", stems["3"], false), packQuestion("4", stems["4"], false))
	if _, err := db.Table("questions").WhereEq("source_note", "Open Set · 2").Update(client.Context(), db.Values{"explanation": "পুরনো ব্যাখ্যা"}); err != nil {
		t.Fatal(err)
	}
	// The key of each is option 1. The first call and the second say, by question:
	first := map[string]int{"1": 1, "2": 3, "3": 0, "4": 2}
	second := map[string]int{"2": 3, "3": 2, "4": 1}
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		answers := first
		if strings.Contains(string(r.Body), "Then give the reason") {
			answers = second
			if strings.Contains(string(r.Body), stems["1"]) {
				t.Error("a question whose answer the AI agreed with was solved again")
			}
		}
		var results []any
		for id, answer := range answers {
			for i := range 4 {
				if strings.Contains(string(r.Body), fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, stems[id])) {
					results = append(results, map[string]any{"i": i, "correct": answer, "reason": "নতুন ব্যাখ্যা"})
				}
			}
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return groqReply(string(text))
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })

	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	page := client.ActingAs(&admin).From("/admin/answer-checks")
	page.Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"7"}}).AssertRedirectBackWithErrors("count")
	page.Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"50"}}).AssertRedirectBackWithErrors("count")
	page.Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("answer_checks", 4)
	noneLeft := func() {
		t.Helper()
		for _, group := range []string{"doubtful", "missed", "unchecked"} {
			page.Post("/admin/answer-checks", url.Values{"group": {group}, "count": {"50"}}).AssertRedirectBackWithErrors("count")
		}
		client.AssertDatabaseCount("answer_checks", 4)
	}
	noneLeft() // The ones that wait are not sent twice.
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()

	status := func(n, status string) {
		t.Helper()
		client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · " + n, "status": status})
	}
	right := func(n string) string {
		t.Helper()
		text, err := db.Select[string](client.Context(), "select o.text from question_options o join questions q on q.id = o.question_id where q.source_note = ? and o.is_correct", "Open Set · "+n)
		if err != nil || len(text) != 1 {
			t.Fatalf("want one right option, got %v, %v", text, err)
		}
		return text[0]
	}
	// 1: agreed. 2: two calls agree on another. 3: they differ, so a reviewer decides. 4: the second keeps the key.
	status("1", "published")
	status("2", "published")
	status("3", "review")
	status("4", "published")
	if right("1") != "দ্বিতীয় 1" || right("2") != "চতুর্থ 2" || right("3") != "দ্বিতীয় 3" || right("4") != "দ্বিতীয় 4" {
		t.Fatal("want only the second question's answer changed")
	}
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "explanation": "নতুন ব্যাখ্যা"})
	noneLeft() // Nor are the checked ones, whatever came of them.
	page.Get("/admin/answer-checks").AssertProp("counts.fixed", 1).AssertProp("checks.0.old", "দ্বিতীয় 2").AssertProp("checks.0.new", "চতুর্থ 2")

	fixed, err := model.Query[models.AnswerCheck]().WhereEq("result", models.CheckFixed).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	page.Delete(fmt.Sprintf("/admin/answer-checks/%d", fixed.ID)).AssertRedirectBackWithoutErrors()
	if right("2") != "দ্বিতীয় 2" {
		t.Fatal("want the old answer back")
	}
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "explanation": "পুরনো ব্যাখ্যা", "reviewed_by": admin.ID})
	noneLeft()
}

func TestAnswersWaitWhenTheAIFails(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	addPack(t, client, packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false))
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		return httpclienttest.Status(http.StatusBadRequest)
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/answer-checks").Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
	client.Attempt(jobs.CheckAnswers{}).AssertFailed()
	client.AssertDatabaseHas("answer_checks", db.Values{"result": models.CheckWaiting, "tries": 0})
	client.ActingAs(&admin).Get("/admin/answer-checks").AssertProp("queue.state", "waiting").AssertProp("queue.reason", "failed")
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published"})
}

func TestADoubtfulAnswerReachesStudentsOnlyWhenTheAIAgreesTwice(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	one, two := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false), packQuestion("2", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?", false)
	one.Doubt, two.Doubt = "Please check.", "Please check."
	addPack(t, client, one, two)
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		var results []any
		for i := range 2 {
			answer := 1
			if strings.Contains(string(r.Body), "Then give the reason") && strings.Contains(string(r.Body), fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, two.Stem)) {
				answer = -1
			}
			results = append(results, map[string]any{"i": i, "correct": answer, "reason": "কারণ"})
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return groqReply(string(text))
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/answer-checks").Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"100"}}).AssertRedirectBackWithoutErrors()
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review"})
}

func TestOnlyStaffWhoPublishEverywhereFixAnswers(t *testing.T) {
	client := tests.New(t)
	one := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{Subjects: []string{"ssc_bio"}}))
	client.ActingAs(&one).Get("/admin/answer-checks").AssertForbidden()
	client.ActingAs(&one).Post("/admin/answer-checks", url.Values{"group": {"missed"}, "count": {"50"}}).AssertForbidden()
}

func TestThePageTellsWhyTheAnswerQueueDoesNotMove(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	now := time.Date(2026, 12, 28, 12, 3, 0, 0, time.UTC)
	client.TravelTo(now)
	addPack(t, client, packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false))
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		return groqReply(`{"results":[{"i":0,"correct":1}]}`)
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects, p.DailyTokens = nil, 1000 })
	spend := func(tokens int) {
		t.Helper()
		if err := model.Create(client.Context(), &models.AIRequest{Purpose: ai.PackCheck, Provider: "groq", Model: "m", OK: true, Tokens: tokens}); err != nil {
			t.Fatal(err)
		}
	}
	spend(700)
	client.TravelTo(now.Add(time.Hour))
	spend(300)

	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	state := func(state, reason string) *webtest.Response {
		t.Helper()
		return client.ActingAs(&admin).Get("/admin/answer-checks").AssertProp("queue.state", state).AssertProp("queue.reason", reason)
	}
	client.ActingAs(&admin).Get("/admin/answer-checks").AssertProp("queue", nil)
	client.ActingAs(&admin).From("/admin/answer-checks").Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
	state("waiting", "next")

	// The day's tokens are used up: there is room again when the first 700 are a day old.
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	state("waiting", "day").AssertProp("queue.used", 1000).AssertProp("queue.limit", 1000).
		AssertProp("queue.next_at", "2026-12-28T13:10:00Z").AssertProp("queue.free_at", "2026-12-29T12:03:00Z")

	// The worker does not take the retries.
	client.TravelTo(now.Add(70 * time.Minute))
	for range 2 {
		if err := jobs.QueueAnswerChecks(client.Context()); err != nil {
			t.Fatal(err)
		}
		client.TravelTo(now.Add(82 * time.Minute))
	}
	state("stopped", "no_worker")

	// It is back, but nothing starts the retries any more.
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	state("waiting", "day")
	client.TravelTo(now.Add(2 * time.Hour))
	state("stopped", "no_scheduler")

	// The own work of pools leaves the last quarter of the day to the questions staff sent.
	poolOn(t, client, func(p *settings.Pool) { p.Subjects, p.DailyTokens = nil, 1300 })
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.PoolTurn(client.Context(), cfg.Pool); !errors.Is(err, actions.ErrPoolDay) {
		t.Fatalf("want the pools to hold back, got %v", err)
	}
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	client.AssertDatabaseHas("answer_checks", db.Values{"result": models.CheckAgreed})
	client.ActingAs(&admin).Get("/admin/answer-checks").AssertProp("queue", nil)
	if err := actions.PoolTurn(client.Context(), cfg.Pool); err != nil {
		t.Fatalf("want the pools to go on, got %v", err)
	}
}

func TestTheOtherAIStepsInWhenOneCannotAnswer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"GEMINI_API_KEY": "test-gemini-key"}))
	queuetest.New(client)
	doubted := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false)
	doubted.Doubt = "Please check."
	addPack(t, client, doubted, packQuestion("2", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?", false))
	const answers = `{"results":[{"i":0,"correct":1,"reason":"কারণ"}]}`
	groqFull, solvedFirst, geminiDown := false, 0, true
	httpclienttest.New(client).
		Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			if groqFull {
				return httpclienttest.JSON(map[string]any{"error": map[string]any{"message": "Rate limit reached on tokens per day (TPD): Limit 200000, Used 200000. Please try again in 7m16.32s."}}).WithStatus(429)
			}
			if !strings.Contains(string(r.Body), "Then give the reason") {
				solvedFirst++
				groqFull = true
			}
			return groqReply(answers)
		})).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			if geminiDown {
				return httpclienttest.Status(http.StatusServiceUnavailable)
			}
			return httpclienttest.JSON(map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]string{"text": answers}}}}}})
		}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	page := client.ActingAs(&admin).From("/admin/answer-checks")
	page.Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()

	// Groq solves it, then Gemini is down and Groq's day is full. The page says so, and the pools' own work stops.
	client.Attempt(jobs.CheckAnswers{}).AssertFailed()
	page.Get("/admin/answer-checks").AssertProp("queue.reason", "limited").AssertProp("counts.waiting", 1)
	cfg, err := settings.Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.PoolTurn(client.Context(), cfg.Pool); !errors.Is(err, actions.ErrPoolDay) {
		t.Fatalf("want the pools to stop, got %v", err)
	}

	// Once Gemini is back, the question needs only the second call.
	geminiDown = false
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published"})
	if solvedFirst != 1 {
		t.Fatalf("want the first answer kept, got %d first calls", solvedFirst)
	}

	// While Groq's day is full, Gemini solves alone.
	page.Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	client.AssertDatabaseCount("answer_checks", 2)
	page.Get("/admin/answer-checks").AssertProp("queue", nil).AssertProp("counts.agreed", 2)
}
