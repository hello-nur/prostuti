package feature_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/settings"
	"app/tests"
)

func packFile(t *testing.T, questions ...actions.PackQuestion) webtest.File {
	t.Helper()
	var file bytes.Buffer
	zip := gzip.NewWriter(&file)
	lines := json.NewEncoder(zip)
	if err := lines.Encode(actions.PackHeader{Pack: "open-set", Title: "Open Set", Credit: "By two authors, CC BY-SA 4.0", URL: "https://example.org/set"}); err != nil {
		t.Fatal(err)
	}
	for _, q := range questions {
		if err := lines.Encode(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := zip.Close(); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: "file", Name: "open-set.jsonl.gz", Content: file.Bytes()}
}

func packQuestion(id, stem string, check bool) actions.PackQuestion {
	return actions.PackQuestion{ID: id, Subject: "ssc_bio", Chapter: 1, Stem: stem, Options: []string{"প্রথম " + id, "দ্বিতীয় " + id, "তৃতীয় " + id, "চতুর্থ " + id}, Answer: 1, Check: check}
}

func addPack(t *testing.T, client *laraveltest.Client, questions ...actions.PackQuestion) models.QuestionPack {
	t.Helper()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/question-packs").Upload("/admin/question-packs", nil, packFile(t, questions...)).AssertRedirectBackWithoutErrors()
	pack, err := model.Query[models.QuestionPack]().WhereEq("slug", "open-set").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.ImportPack{PackID: pack.ID}).AssertSucceeded()
	if pack, err = model.Find[models.QuestionPack](client.Context(), pack.ID); err != nil {
		t.Fatal(err)
	}

	return pack
}

func TestAPackAddsOnlyQuestionsWeDoNotHave(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	chapter := versionedChapter(t, client, "ssc_bio", 1)
	_, err := actions.CreateQuestion(client.Context(), actions.QuestionInput{
		SubjectID: chapter.SubjectID, ChapterID: chapter.ID, Stem: "জীবকোষের শক্তিঘর নামে পরিচিত অঙ্গাণু কোনটি?",
		Options: []string{"দ্বিতীয় 1", "ক", "খ", "গ"}, Status: models.Hidden, Origin: models.FromManual,
	})
	if err != nil {
		t.Fatal(err)
	}

	odd := packQuestion("4", "এই প্রশ্নের অধ্যায় নেই, তাই এটি বাদ যাবে?", false)
	odd.Chapter = 99
	questions := []actions.PackQuestion{
		packQuestion("1", "জীবকোষের শক্তিঘর  নামে পরিচিত অঙ্গাণু কোনটি", false),
		packQuestion("2", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false),
		packQuestion("3", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", true),
		odd,
	}
	pack := addPack(t, client, questions...)
	if pack.Status != models.BatchDone || pack.Added != 2 || pack.Repeats != 1 || pack.Unfit != 1 || pack.Read != 4 {
		t.Fatalf("want 2 added, 1 repeat of ours and 1 without a chapter, got %+v", pack)
	}
	client.AssertDatabaseHas("questions", db.Values{"pack_id": pack.ID, "stem": questions[1].Stem, "status": "published", "origin": "import", "source_note": "Open Set · 2"})
	client.AssertDatabaseHas("questions", db.Values{"pack_id": pack.ID, "stem": questions[2].Stem, "status": "draft"})

	// The same file again adds nothing, and one with a new question adds that one.
	again := addPack(t, client, append(questions, packQuestion("5", "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", false))...)
	if again.ID != pack.ID || again.Added != 1 || again.Repeats != 3 {
		t.Fatalf("want only the new question added, got %+v", again)
	}
}

func TestAPackIsHiddenAndShownAsOne(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	pack := addPack(t, client,
		packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false),
		packQuestion("2", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false),
		packQuestion("3", "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", true),
	)
	reported := db.Values{"source_note": "Open Set · 2"}
	if _, err := db.Table("questions").WhereEq("source_note", "Open Set · 2").Update(client.Context(), db.Values{"status": models.Hidden}); err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	switchTo := func(hidden bool) {
		client.ActingAs(&admin).From("/admin/question-packs").Put(fmt.Sprintf("/admin/question-packs/%d", pack.ID), url.Values{"hidden": {strconv.FormatBool(hidden)}}).AssertRedirectBackWithoutErrors()
	}
	switchTo(true)
	client.AssertDatabaseMissing("questions", db.Values{"pack_id": pack.ID, "status": "published"})
	// A question added while the pack is hidden stays hidden with it.
	addPack(t, client, packQuestion("4", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কী?", false))
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 4", "status": "hidden"})

	switchTo(false)
	for _, n := range []string{"1", "4"} {
		client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · " + n, "status": "published"})
	}
	reported["status"] = "hidden"
	client.AssertDatabaseHas("questions", reported)
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "status": "draft"})
}

func TestStudentsGetAWaitingQuestionOnceTheAIAgrees(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	stems := map[string]string{"1": "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", "2": "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", "3": "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?"}
	addPack(t, client, packQuestion("1", stems["1"], true), packQuestion("2", stems["2"], true), packQuestion("3", stems["3"], true))

	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		// The questions come in no order: the AI agrees on 1, picks another option for 2 and finds none for 3.
		var results []any
		for id, answer := range map[string]int{"1": 1, "2": 3, "3": -1} {
			for i := range 3 {
				if strings.Contains(string(r.Body), fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, stems[id])) {
					results = append(results, map[string]any{"i": i, "correct": answer})
				}
			}
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return groqReply(string(text))
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	client.Attempt(jobs.CheckPacks{}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review", "examiner_note": "The AI chose another answer: চতুর্থ 2"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "status": "review", "examiner_note": "The AI found no single right option."})
}

func TestOnlyStaffWhoPublishEverywhereAddPacks(t *testing.T) {
	client := tests.New(t)
	one := client.Create(factories.WithRole(models.ContentManagerRole, models.Scope{Subjects: []string{"ssc_bio"}}))
	client.ActingAs(&one).Get("/admin/question-packs").AssertForbidden()
	client.ActingAs(&one).Upload("/admin/question-packs", nil, packFile(t, packQuestion("1", "একটি প্রশ্ন?", false))).AssertForbidden()

	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).Get("/admin/question-packs").AssertOK()
	client.ActingAs(&admin).From("/admin/question-packs").
		Upload("/admin/question-packs", nil, webtest.File{Field: "file", Name: "x.gz", Content: []byte("not zipped")}).AssertRedirectBackWithErrors("file")
}
