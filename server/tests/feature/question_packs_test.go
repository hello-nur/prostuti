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
	"time"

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

	return packFileWithPapers(t, nil, questions...)
}

func packFileWithPapers(t *testing.T, papers []actions.PackPaper, questions ...actions.PackQuestion) webtest.File {
	t.Helper()
	var file bytes.Buffer
	zip := gzip.NewWriter(&file)
	lines := json.NewEncoder(zip)
	if err := lines.Encode(actions.PackHeader{Pack: "open-set", Title: "Open Set", Credit: "By two authors, CC BY-SA 4.0", URL: "https://example.org/set", Papers: papers}); err != nil {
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

	return addPackFile(t, client, packFile(t, questions...))
}

func addPackFile(t *testing.T, client *laraveltest.Client, file webtest.File) models.QuestionPack {
	t.Helper()
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).From("/admin/question-packs").Upload("/admin/question-packs", nil, file).AssertRedirectBackWithoutErrors()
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

func TestAPackBringsBothVersionsOfAQuestion(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	both := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false)
	both.Translation = &actions.PackTranslation{Stem: "How many chambers does a deer's stomach have?", Options: []string{"One", "Four", "Two", "Three"}}
	short := packQuestion("2", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false)
	short.Translation = &actions.PackTranslation{Stem: "Which mosquito carries malaria?", Options: []string{"Aedes"}}

	pack := addPack(t, client, both, short)
	if pack.Added != 2 || pack.Unfit != 0 {
		t.Fatalf("want both questions added, one without its English version, got %+v", pack)
	}
	client.AssertDatabaseMissing("question_translations", db.Values{"stem": short.Translation.Stem})
	client.AssertDatabaseHas("question_translations", db.Values{"language": "en", "stem": both.Translation.Stem})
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

func TestALaterFileExplainsAPacksQuestions(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	one := packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false)
	two := packQuestion("2", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false)
	three := packQuestion("3", "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?", false)
	addPack(t, client, one, two, three)

	one.Explanation = "এর পাকস্থলী চার ভাগে ভাগ করা।"
	two.Doubt = "The right answer is the fourth option."
	// Staff corrected the answer since, so an explanation of the old one must not appear.
	three.Explanation, three.Answer = "ভুল উত্তরের ব্যাখ্যা", 2
	pack := addPack(t, client, one, two, three)
	if pack.Added != 0 || pack.Explained != 1 {
		t.Fatalf("want one question explained and none added, got %+v", pack)
	}
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published", "explanation": one.Explanation})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review", "examiner_note": two.Doubt, "explanation": nil})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "status": "published", "explanation": nil})
}

func TestALaterFileCorrectsAPacksQuestions(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	first := []actions.PackQuestion{
		packQuestion("1", "হরিণের পাকস্থলিতে কয়টি প্রকোষ্ট দেখা যায়? [D.B-19]", false),
		packQuestion("2", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false),
		packQuestion("3", "রক্তের কোন উপাদান জীবানু ভক্ষণ করে দেহকে রক্ষা করে?", false),
		packQuestion("4", "মানবদেহের সবচেয়ে বড় গ্রন্থির নাম কি?", false),
		packQuestion("5", "উদ্ভিদের কোন অংশ থেকে মূলরোম বের হয়?", false),
	}
	addPack(t, client, first...)
	explain := func(n string) {
		if _, err := db.Table("questions").WhereEq("source_note", "Open Set · "+n).Update(client.Context(), db.Values{"explanation": "ব্যাখ্যা"}); err != nil {
			t.Fatal(err)
		}
	}
	explain("1")
	explain("2")
	// Staff approved 3 and reworded 5, so the file leaves them as they are.
	reviewer := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	if _, err := db.Table("questions").WhereEq("source_note", "Open Set · 3").Update(client.Context(), db.Values{"reviewed_by": reviewer.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("questions").WhereEq("source_note", "Open Set · 5").Update(client.Context(), db.Values{"stem": "মূলরোম কোথা থেকে বের হয়?"}); err != nil {
		t.Fatal(err)
	}
	options := func(n string) []models.QuestionOption {
		question, err := model.Query[models.Question]().With("options").WhereEq("source_note", "Open Set · "+n).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return question.Options
	}
	before := options("2")

	later := make([]actions.PackQuestion, len(first))
	for i, q := range first {
		later[i] = packQuestion(q.ID, "ঠিক করা: "+q.Stem, false)
		later[i].Was = &actions.PackWas{Stem: q.Stem, Options: q.Options, Answer: q.Answer}
	}
	later[0].Options[0] = "এক"
	// The site keeps the board exam noted in the text apart from it.
	first[0].Stem = "হরিণের পাকস্থলিতে কয়টি প্রকোষ্ট দেখা যায়?"
	later[1].Answer = 3
	later[3].Doubt = "Its figure is missing."
	pack := addPack(t, client, later...)
	if pack.Added != 0 || pack.Repeats != 5 || pack.Corrected != 3 {
		t.Fatalf("want three questions corrected and none added, got %+v", pack)
	}
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published", "stem": "ঠিক করা: " + first[0].Stem, "explanation": "ব্যাখ্যা"})
	client.AssertDatabaseHas("question_options", db.Values{"text": "এক", "position": 0, "is_correct": false})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "published", "stem": later[1].Stem, "explanation": nil})
	for i, o := range options("2") {
		if o.ID != before[i].ID || o.IsCorrect != (o.Position == 3) {
			t.Fatalf("want the fourth option right and every option to keep its number, got %+v", o)
		}
	}
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "stem": first[2].Stem})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 4", "status": "review", "stem": later[3].Stem, "examiner_note": later[3].Doubt})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 5", "stem": "মূলরোম কোথা থেকে বের হয়?"})

	// The same file once more finds nothing left to correct.
	if again := addPack(t, client, later...); again.Corrected != 0 || again.Added != 0 {
		t.Fatalf("want nothing corrected twice, got %+v", again)
	}
}

func TestAPackPreparesPastPapersThatStayClosedUntilTheirRightsAreAuthorized(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	bcs := func(n string, year int, item string) actions.PackExam {
		return actions.PackExam{Exam: "BCS", Institution: n + " BCS", Year: year, Item: item}
	}
	one := packQuestion("1", "বাংলাদেশের জাতীয় ফুল কোনটি?", false)
	one.Exams = []actions.PackExam{bcs("40th", 2019, "MCQ 2"), bcs("10th", 1989, "MCQ 1")}
	two := packQuestion("2", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false)
	two.Exams = []actions.PackExam{bcs("40th", 2019, "MCQ 1")}
	paper := actions.PackPaper{
		Exam: "BCS", Institution: "40th BCS", Year: 2019, Track: "job-bcs", NameEn: "40th BCS, selected questions",
		NameBn: "৪০তম বিসিএস, বাছাই করা প্রশ্ন", NegativeMark: 0.5, Hash: strings.Repeat("a", 64),
	}
	old := paper
	old.Institution, old.Year, old.NameEn, old.NameBn = "10th BCS", 1989, "10th BCS, selected questions", ""
	file := packFileWithPapers(t, []actions.PackPaper{paper, old}, one, two)
	if pack := addPackFile(t, client, file); pack.Added != 2 {
		t.Fatalf("want both questions, got %+v", pack)
	}
	// The same file again prepares no paper twice.
	addPackFile(t, client, file)
	client.AssertDatabaseCount("question_papers", 2)

	question, err := model.Query[models.Question]().WithQuery("sources", models.ShownSources).
		WhereEq("source_note", "Open Set · 1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(question.Sources) != 2 || *question.Sources[0].Institution != "40th BCS" || *question.Sources[1].Year != 1989 {
		t.Fatalf("want the badges of both exams, got %+v", question.Sources)
	}

	prepared, err := model.Query[models.QuestionPaper]().WhereEq("source_key", "bcs-10th-bcs-1989").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if prepared.RightsStatus != models.PaperRightsPending || prepared.PublishedAt != nil || prepared.TrackID == nil {
		t.Fatalf("want the paper closed until staff decide, got %+v", prepared)
	}
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	at := fmt.Sprintf("/admin/question-papers/%d", prepared.ID)
	form := url.Values{
		"source_key": {prepared.SourceKey}, "exam": {"BCS"}, "institution": {"10th BCS"}, "year": {"1989"}, "whole": {"1"},
		"track_id": {id(*prepared.TrackID)}, "name_en": {*prepared.NameEn}, "negative_mark": {"0.5"},
		"source_url": {prepared.SourceURL}, "source_hash": {prepared.SourceHash}, "rights_basis": {string(models.OpenLicense)},
		"rights_reference": {prepared.RightsReference}, "rights_status": {string(models.PaperRightsAuthorized)},
		"rights_verified_at": {"2027-01-01T12:00"},
	}
	client.ActingAs(&admin).From(at+"/edit").Put(at, form).AssertRedirect(at)
	client.ActingAs(&admin).From(at).Post(at+"/publication", nil).AssertRedirectBackWithoutErrors()
	items, err := actions.PaperItems(client.Context(), prepared.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].QuestionID != question.ID || items[0].Item != "MCQ 1" {
		t.Fatalf("want the question in its place on the paper, got %+v", items)
	}
	open, err := actions.OpenPapers("job-bcs").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 1 || open[0].ID != prepared.ID {
		t.Fatalf("want only the authorized paper open, got %+v", open)
	}

	// One button opens the other paper too. Taking it down leaves the pack's questions in practice.
	prepared, err = model.Query[models.QuestionPaper]().WhereEq("source_key", "bcs-40th-bcs-2019").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	at = fmt.Sprintf("/admin/question-papers/%d", prepared.ID)
	client.ActingAs(&admin).From(at).Post(at+"/publication", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("question_papers", db.Values{"id": prepared.ID, "rights_status": models.PaperNoPermission, "rights_basis": models.RightsUnconfirmed})
	if items, err := actions.PaperItems(client.Context(), prepared.ID); err != nil || len(items) != 2 {
		t.Fatalf("want both questions on the paper, got %+v, %v", items, err)
	}
	client.ActingAs(&admin).From(at).Delete(at + "/publication").AssertRedirectBackWithoutErrors()
	if open, err := actions.OpenPapers("").Count(client.Context()); err != nil || open != 1 {
		t.Fatalf("want one paper open, got %d, %v", open, err)
	}
	if n, err := model.Query[models.Question]().WhereNotNull("pack_id").WhereEq("status", models.Published).Count(client.Context()); err != nil || n != 2 {
		t.Fatalf("want the pack's questions still published, got %d, %v", n, err)
	}
}

func TestAPacksRepeatGetsItsBadgeAndPlaceOnThePaper(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	paper := actions.PackPaper{Exam: "BCS", Institution: "40th BCS", Year: 2019, Track: "job-bcs", NameEn: "40th BCS", Hash: strings.Repeat("a", 64)}
	on := func(q actions.PackQuestion, like, item string) actions.PackQuestion {
		q.Options = packQuestion(like, "", false).Options
		q.Exams = []actions.PackExam{{Exam: "BCS", Institution: "40th BCS", Year: 2019, Item: item}}
		return q
	}
	known := packQuestion("1", "বাংলাদেশের জাতীয় ফুল কোনটি?", false)
	addPack(t, client, known)
	file := packFileWithPapers(t, []actions.PackPaper{paper},
		on(packQuestion("2", "বাংলাদেশের জাতীয় ফুল কোনটি?", false), "1", "MCQ 1"),
		// The same words with another answer are a repeat too, but not surely the paper's question.
		on(packQuestion("3", "বাংলাদেশের জাতীয় ফুল কোনটি?", false), "3", "MCQ 2"),
		on(packQuestion("4", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false), "4", "MCQ 3"),
		// This one repeats a question of the same file, in another place.
		on(packQuestion("5", "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", false), "4", "MCQ 4"),
	)
	if pack := addPackFile(t, client, file); pack.Added != 1 || pack.Repeats != 3 {
		t.Fatalf("want one question added, got %+v", pack)
	}
	addPackFile(t, client, file)
	client.AssertDatabaseCount("question_sources", 2)

	prepared, err := model.Query[models.QuestionPaper]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := actions.WaitingForPapers(client.Context(), []int64{prepared.ID})
	if err != nil || waiting[prepared.ID] != 2 {
		t.Fatalf("want two questions waiting, got %v, %v", waiting, err)
	}
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&admin).Get("/admin/question-papers").AssertOK().AssertSee(`"waiting":2`)
	client.ActingAs(&admin).Get(fmt.Sprintf("/admin/question-papers/%d", prepared.ID)).AssertOK().AssertSee(`"inBank":2`)

	// A file that comes after the rights are authorized fills the paper itself.
	if err := model.Update(client.Context(), &prepared, db.Values{"rights_status": models.PaperRightsAuthorized}); err != nil {
		t.Fatal(err)
	}
	addPackFile(t, client, file)
	items, err := actions.PaperItems(client.Context(), prepared.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Item != "MCQ 1" || items[1].Item != "MCQ 3" {
		t.Fatalf("want both questions in their places, got %+v", items)
	}
	client.ActingAs(&admin).Get("/admin/question-papers").AssertOK().AssertSee(`"waiting":0`)
}

func TestTheAIExplainsQuestionsStudentsMissed(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	stems := map[string]string{"1": "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", "2": "ম্যালেরিয়া পরজীবীর বাহক কোন মশকী বলে ধরা হয়?", "3": "রক্তের কোন উপাদান জীবাণু ভক্ষণ করে দেহকে রক্ষা করে?"}
	addPack(t, client, packQuestion("1", stems["1"], false), packQuestion("2", stems["2"], false), packQuestion("3", stems["3"], false))
	// Nobody missed the third one yet, so the AI is not asked about it.
	for _, n := range []string{"1", "2"} {
		if _, err := db.Table("questions").WhereEq("source_note", "Open Set · "+n).Update(client.Context(), db.Values{"answered_count": 4, "correct_count": 1}); err != nil {
			t.Fatal(err)
		}
	}
	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
		if strings.Contains(string(r.Body), stems["3"]) {
			t.Error("a question nobody missed was sent to the AI")
		}
		var results []any
		for id, answer := range map[string]int{"1": 1, "2": 3} {
			for i := range 2 {
				if strings.Contains(string(r.Body), fmt.Sprintf(`\"i\":%d,\"q\":\"%s`, i, stems[id])) {
					results = append(results, map[string]any{"i": i, "correct": answer, "reason": "কারণ " + id})
				}
			}
		}
		text, _ := json.Marshal(map[string]any{"results": results})

		return groqReply(string(text))
	}))
	poolOn(t, client, func(p *settings.Pool) { p.Subjects = nil })
	client.Attempt(jobs.ExplainPacks{}).AssertSucceeded()
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 1", "status": "published", "explanation": "কারণ 1"})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 2", "status": "review", "explanation": nil})
	client.AssertDatabaseHas("questions", db.Values{"source_note": "Open Set · 3", "status": "published", "explanation": nil})
}

func TestAnImportedQuestionIsMarkedUntilAReviewerApprovesIt(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	addPack(t, client, packQuestion("1", "হরিণের পাকস্থলীতে কয়টি প্রকোষ্ঠ দেখা যায়?", false))
	question, err := model.Query[models.Question]().WhereEq("source_note", "Open Set · 1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	student := client.Create(factories.Student)
	show := func() *webtest.Response {
		attempt := models.Attempt{UserID: student.ID, Mode: models.Practice, Title: "Practice", StartedAt: time.Now(), Total: 1}
		if err := model.Create(client.Context(), &attempt); err != nil {
			t.Fatal(err)
		}
		if err := db.Table("attempt_answers").Insert(client.Context(), db.Values{"attempt_id": attempt.ID, "question_id": question.ID, "position": 0}); err != nil {
			t.Fatal(err)
		}
		return client.ActingAs(&student).Get(fmt.Sprintf("/tests/%d", attempt.ID))
	}
	show().AssertProp("questions.0.unchecked", true)
	reviewer := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	if err := model.Update(client.Context(), &question, db.Values{"reviewed_by": reviewer.ID}); err != nil {
		t.Fatal(err)
	}
	show().AssertProp("questions.0.unchecked", false)
}
