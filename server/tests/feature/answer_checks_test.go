package feature_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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
	"app/database/migrations"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

// bothAIs is a site with a Groq and a Gemini key, whose requests answer gets with the name of the AI.
func bothAIs(t *testing.T, answer func(ai, body string) string) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"GEMINI_API_KEY": "test-gemini-key"}))
	httpclienttest.New(client).
		Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			return groqReply(answer("groq", string(r.Body)))
		})).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			return geminiText(answer("gemini", string(r.Body)))
		}))

	return client
}

func geminiText(text string) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]string{"text": text}}}}}})
}

func TestTheAIFixesWrongAnswersStaffSendIt(t *testing.T) {
	var stems map[string]string
	// The key of each is option 1. The first AI and the second say, by question:
	first := map[string]int{"1": 1, "2": 3, "3": 0, "4": 2}
	second := map[string]int{"2": 3, "3": 2, "4": 1}
	client := bothAIs(t, func(name, body string) string {
		answers := first
		if name == "gemini" {
			answers = second
			if strings.Contains(body, stems["1"]) {
				t.Error("a question whose answer the AI agreed with was solved again")
			}
		}
		var results []any
		for id, answer := range answers {
			for i := range 4 {
				if strings.Contains(body, fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, stems[id])) {
					results = append(results, map[string]any{"i": i, "correct": answer, "reason": "নতুন ব্যাখ্যা"})
				}
			}
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return string(text)
	})
	queuetest.New(client)
	stems = map[string]string{
		"1": "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", "2": "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?",
		"3": "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", "4": "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?",
	}
	addPack(t, client, packQuestion("1", stems["1"], false), packQuestion("2", stems["2"], false), packQuestion("3", stems["3"], false), packQuestion("4", stems["4"], false))
	if _, err := db.Table("questions").WhereEq("source_note", "Open Set · 2").Update(client.Context(), db.Values{"explanation": "পুরনো ব্যাখ্যা"}); err != nil {
		t.Fatal(err)
	}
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

func TestADoubtfulAnswerReachesStudentsOnlyWhenTwoAIsAgree(t *testing.T) {
	one, two := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false), packQuestion("2", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?", false)
	one.Doubt, two.Doubt = "Please check.", "Please check."
	client := bothAIs(t, func(name, body string) string {
		var results []any
		for i := range 2 {
			answer := 1
			if name == "gemini" && strings.Contains(body, fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, two.Stem)) {
				answer = -1
			}
			results = append(results, map[string]any{"i": i, "correct": answer, "reason": "কারণ"})
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return string(text)
	})
	queuetest.New(client)
	addPack(t, client, one, two)
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/answer-checks").Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"100"}}).AssertRedirectBackWithoutErrors()
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review"})
}

func TestOnlyAPersonChangesAnAnswerInBanglaOrWhereOneAIChecks(t *testing.T) {
	const other = `{"results":[{"i":0,"correct":3,"reason":"কারণ"}]}`
	check := func(t *testing.T, client *laraveltest.Client, subject string) {
		t.Helper()
		queuetest.New(client)
		addPack(t, client, packQuestion("1", "'প্রকৃষ্ট' শব্দের যথাযথ উচ্চারণ কোনটি?", false))
		if _, err := db.Exec(client.Context(), "update questions set subject_id = (select id from subjects where slug = ?) where source_note = 'Open Set · 1'", subject); err != nil {
			t.Fatal(err)
		}
		poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
		admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
		client.ActingAs(&admin).From("/admin/answer-checks").Post("/admin/answer-checks", url.Values{"group": {"unchecked"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
		client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
		client.AssertDatabaseHas("answer_checks", db.Values{"result": models.CheckUnsure})
		client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "review"})
		client.AssertDatabaseHas("question_options", db.Values{"text": "দ্বিতীয় 1", "is_correct": true})
	}
	t.Run("Bangla", func(t *testing.T) {
		check(t, bothAIs(t, func(string, string) string { return other }), "ban")
	})
	t.Run("one AI", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{"GROQ_MODELS": "openai/gpt-oss-120b"}))
		httpclienttest.New(client).Respond("api.groq.com/*", groqReply(other))
		check(t, client, "ssc_bio")
	})
}

func TestAnswersOneAISettledAreCheckedAgain(t *testing.T) {
	client := tests.New(t)
	addPack(t, client, packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false), packQuestion("2", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?", false),
		packQuestion("3", "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", false))
	exec := func(sql string) {
		t.Helper()
		if _, err := db.Exec(client.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	// 1 was changed, 2 was confirmed, and staff took back the change of 3.
	exec(`insert into answer_checks (question_id, result, old_option_id, new_option_id, old_explanation, created_at, updated_at)
		select q.id, case right(q.source_note, 1) when '1' then 'fixed' when '2' then 'agreed' else 'undone' end,
			case when q.source_note like '%1' then (select id from question_options where question_id = q.id and is_correct) end,
			case when q.source_note like '%1' then (select max(id) from question_options where question_id = q.id) end, 'পুরনো', now(), now() from questions q where q.source_note like 'Open Set%'`)
	exec(`update question_options o set is_correct = (o.id = c.new_option_id) from answer_checks c where c.question_id = o.question_id and c.result = 'fixed'`)

	for _, m := range migrations.All {
		if m.Name == "2026_12_28_000020_check_answers_by_two_ais" {
			if err := m.Run(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
	client.AssertDatabaseHas("question_options", db.Values{"text": "দ্বিতীয় 1", "is_correct": true})
	client.AssertDatabaseHas("question_options", db.Values{"text": "চতুর্থ 1", "is_correct": false})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "review", "explanation": "পুরনো"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "status": "published"})
	waiting, err := model.Query[models.AnswerCheck]().WhereEq("result", models.CheckWaiting).Count(client.Context())
	if err != nil || waiting != 2 {
		t.Fatalf("want 2 in the queue, got %d (%v)", waiting, err)
	}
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
	groqAsked, qwenDown := 0, true
	httpclienttest.New(client).
		Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			if strings.Contains(string(r.Body), "qwen/") && !groqFull {
				if qwenDown {
					return httpclienttest.Status(http.StatusServiceUnavailable)
				}
				return groqReply(answers)
			}
			groqAsked++
			if groqFull {
				return httpclienttest.JSON(map[string]any{"error": map[string]any{"message": "Rate limit reached on tokens per day (TPD): Limit 200000, Used 200000. Please try again in 7m16.32s."}}).WithStatus(429)
			}
			if !strings.Contains(string(r.Body), "Then give the reason") {
				solvedFirst++
			}
			return groqReply(answers)
		})).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			if geminiDown {
				return httpclienttest.Status(http.StatusServiceUnavailable)
			}
			return geminiText(answers)
		}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	page := client.ActingAs(&admin).From("/admin/answer-checks")
	page.Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()

	// OpenAI's model at Groq solves it, and Gemini and Qwen are down. The first one does not give the second opinion on its own
	// answer, so the question waits.
	client.Attempt(jobs.CheckAnswers{}).AssertFailed()
	page.Get("/admin/answer-checks").AssertProp("queue.reason", "busy").AssertProp("counts.waiting", 1)
	if groqAsked != 1 {
		t.Fatalf("want one request to Groq, got %d", groqAsked)
	}

	// Once Groq's day is full, the pools' own work stops.
	groqFull = true
	if err := model.Create(client.Context(), &models.AIRequest{Purpose: ai.PackCheck, Provider: "groq", Model: "m", Error: new("Rate limit reached on tokens per day (TPD)")}); err != nil {
		t.Fatal(err)
	}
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

func TestQwenGivesTheSecondOpinionWhenGeminiIsBusy(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"GEMINI_API_KEY": "test-gemini-key"}))
	queue := queuetest.New(client)
	doubted := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false)
	doubted.Doubt = "Please check."
	addPack(t, client, doubted)
	var asked []string
	httpclienttest.New(client).
		Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			body, err := r.JSON[struct {
				Model string `json:"model"`
			}]()
			if err != nil {
				t.Error(err)
			}
			asked = append(asked, body.Model)
			return groqReply(`{"results":[{"i":0,"correct":3,"reason":"কারণ"}]}`)
		})).
		Respond("generativelanguage.googleapis.com/*", httpclienttest.Status(http.StatusServiceUnavailable))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	page := client.ActingAs(&admin).From("/admin/answer-checks")
	page.Post("/admin/answer-checks", url.Values{"group": {"doubtful"}, "count": {"50"}}).AssertRedirectBackWithoutErrors()
	client.Attempt(jobs.CheckAnswers{}).AssertSucceeded()
	if !slices.Equal(asked, []string{"openai/gpt-oss-120b", "qwen/qwen3.8-27b"}) {
		t.Fatalf("got %v", asked)
	}
	page.Get("/admin/answer-checks").AssertProp("counts.fixed", 1).AssertProp("checks.0.now", "চতুর্থ 1").AssertProp("checks.0.live", true)

	// A person corrects it in the editor: the page shows the answer it has now.
	if _, err := db.Exec(client.Context(), "update question_options set is_correct = (text = 'দ্বিতীয় 1') where question_id = (select question_id from answer_checks)"); err != nil {
		t.Fatal(err)
	}
	page.Get("/admin/answer-checks").AssertProp("checks.0.new", "চতুর্থ 1").AssertProp("checks.0.now", "দ্বিতীয় 1")

	// Try now starts the worker only while something waits.
	page.Put("/admin/answer-checks", url.Values{}).AssertRedirectBackWithoutErrors()
	queue.AssertPushedTimes[jobs.CheckAnswers](1)
	if _, err := db.Exec(client.Context(), "update answer_checks set result = 'waiting'"); err != nil {
		t.Fatal(err)
	}
	page.Put("/admin/answer-checks", url.Values{}).AssertRedirectBackWithoutErrors()
	queue.AssertPushedTimes[jobs.CheckAnswers](2)
	staff := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{Subjects: []string{"ssc_bio"}}))
	client.ActingAs(&staff).Put("/admin/answer-checks", url.Values{}).AssertForbidden()
}
