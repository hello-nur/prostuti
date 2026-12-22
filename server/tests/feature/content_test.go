package feature_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestContentManagersBuildANewLevel(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ContentManager))
	reviewer := client.Create(factories.Staff(models.Reviewer))

	client.ActingAs(&reviewer).Get("/admin/syllabus").AssertForbidden()
	client.ActingAs(&reviewer).Post("/admin/levels", url.Values{"slug": {"bcs"}}).AssertForbidden()

	as := client.ActingAs(&manager).From("/admin/syllabus")
	as.Post("/admin/levels", url.Values{"slug": {"bcs"}, "name_en": {"BCS"}, "name_bn": {"বিসিএস"}, "sort": {"5"}}).AssertRedirectBackWithoutErrors()
	as.Post("/admin/levels", url.Values{"slug": {"bcs"}, "name_en": {"BCS again"}, "name_bn": {"বিসিএস"}}).AssertRedirectBackWithErrors("slug")
	level, err := model.Query[models.Level]().WhereEq("slug", "bcs").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as.Post("/admin/subjects", url.Values{"slug": {"bcs_gk"}, "name_en": {"General Knowledge"}, "name_bn": {"সাধারণ জ্ঞান"}}).AssertRedirectBackWithoutErrors()
	gk := subject(t, client, "bcs_gk")
	bangla := subject(t, client, "ban")

	as.Post("/admin/tracks", url.Values{
		"level_id": {id(level.ID)}, "slug": {"bcs-preli"}, "name_en": {"BCS Preliminary"}, "name_bn": {"বিসিএস প্রিলি"},
		"negative_mark": {"0.5"}, "subject_ids[0]": {id(gk.ID)}, "subject_ids[1]": {id(bangla.ID)},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("tracks", db.Values{"slug": "bcs-preli", "level_id": level.ID, "negative_mark": 0.5})
	track, err := model.Query[models.Track]().WhereEq("slug", "bcs-preli").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("subject_track", db.Values{"track_id": track.ID, "subject_id": gk.ID})
	client.AssertDatabaseHas("subject_track", db.Values{"track_id": track.ID, "subject_id": bangla.ID})

	as.Post("/admin/chapters", url.Values{"subject_id": {id(gk.ID)}, "name": {"Bangladesh affairs"}}).AssertRedirectBackWithoutErrors()
	chapter := chapterOf(t, client, "bcs_gk", 1)
	as.Post("/admin/topics", url.Values{"chapter_id": {id(chapter.ID)}, "name": {"Liberation War"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("topics", db.Values{"chapter_id": chapter.ID, "name": "Liberation War"})

	client.AssertDatabaseHas("audit_logs", db.Values{"action": "syllabus.level_added", "user_id": manager.ID})
	client.ActingAs(&manager).Get("/admin/syllabus").AssertOK().AssertInertia("Admin/Syllabus")

	student := client.Create(factories.Student)
	// A student's first changes of group are their own free changes, with no admin needed.
	client.ActingAs(&student).From("/profile/class").Put("/profile/class", url.Values{"track": {"bcs-preli"}}).
		AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "bcs", "track": "bcs-preli"})
}

func TestQuestionsGetAPicture(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	reviewer := client.Create(factories.Staff(models.Reviewer))
	question := firstQuestion(t, client)
	path := fmt.Sprintf("/admin/questions/%d/image", question.ID)

	client.ActingAs(&reviewer).From("/admin").Upload(path, nil, webtest.FakeFile("image", "notes.txt", 1)).AssertRedirectBackWithErrors("image")
	client.ActingAs(&reviewer).From("/admin").Upload(path, nil, webtest.FakeImage("image", "circuit.png", 200, 120)).AssertRedirectBackWithoutErrors()

	saved, err := model.Find[models.Question](client.Context(), question.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ImagePath == nil || !strings.HasPrefix(*saved.ImagePath, "questions/") {
		t.Fatalf("want a stored picture, got %v", saved.ImagePath)
	}
	client.Disk("public").AssertExists(*saved.ImagePath)

	client.ActingAs(&reviewer).From("/admin").Delete(path).AssertRedirectBack()
	client.Disk("public").AssertMissing(*saved.ImagePath)
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "image_path": nil})
}

func TestEditingAQuestionKeepsStudentsAnswers(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_phy", 1)
	q := boardQuestion(t, client, chapter, "Sylhet", 2021)
	loaded, err := model.Query[models.Question]().WithQuery("options", func(b *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
		return b.OrderBy("position")
	}).Find(client.Context(), q.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&reviewer).From("/admin").Put(fmt.Sprintf("/admin/questions/%d", q.ID), url.Values{
		"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)}, "stem": {"Edited stem?"},
		"options[0]": {"uno"}, "options[1]": {"dos"}, "options[2]": {"tres"}, "options[3]": {"cuatro"}, "correct": {"2"},
		"difficulty": {"3"}, "status": {"published"},
		"sources[0][exam]": {"HSC"}, "sources[0][board]": {"Barishal"}, "sources[0][year]": {"2020"},
	}).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("question_options", db.Values{"id": loaded.Options[0].ID, "text": "uno", "is_correct": false})
	client.AssertDatabaseHas("question_options", db.Values{"id": loaded.Options[2].ID, "text": "tres", "is_correct": true})
	client.AssertDatabaseHas("question_sources", db.Values{"question_id": q.ID, "exam": "HSC", "board": "Barishal", "year": 2020})
	client.AssertDatabaseMissing("question_sources", db.Values{"question_id": q.ID, "board": "Sylhet"})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "question.updated", "subject_id": q.ID})
}

func TestQuestionsAreFlaggedWhenAlmostEveryoneGetsThemRightOrWrong(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	easy, hard, fine := questionAt(t, client, 0), questionAt(t, client, 1), questionAt(t, client, 2)
	setCounts(t, client, easy, 40, 39)
	setCounts(t, client, hard, 40, 4)
	setCounts(t, client, fine, 40, 24)

	if err := actions.FlagQuestionStats(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("questions", db.Values{"id": easy.ID, "stats_flag": "too_easy"})
	client.AssertDatabaseHas("questions", db.Values{"id": hard.ID, "stats_flag": "too_hard"})
	client.AssertDatabaseHas("questions", db.Values{"id": fine.ID, "stats_flag": nil})

	client.ActingAs(&reviewer).Get("/admin/questions?flag=too_hard").AssertOK().AssertProp("questions.total", 1)
}

func TestExcelImportsAddPastBoardQuestions(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ContentManager))

	client.ActingAs(&manager).Get("/admin/imports/template").AssertOK().AssertDownload("prostuti-questions.csv")

	sheet := workbook([][]string{
		{"subject", "chapter", "question", "option_a", "option_b", "option_c", "option_d", "answer", "explanation", "difficulty", "exam", "board", "year"},
		{"ssc_phy", "1", "Which unit is used for force?", "Newton", "Joule", "Watt", "Pascal", "A", "", "2", "SSC", "dhaka", "2023"},
		{"ssc_phy", "1", "Which is a scalar quantity?", "Force", "Velocity", "Speed", "Displacement", "C", "", "", "", "", ""},
	})
	client.ActingAs(&manager).From("/admin/imports/new").
		Upload("/admin/imports", url.Values{"publish": {"1"}}, webtest.File{Field: "file", Name: "questions.xlsx", Content: sheet}).
		AssertRedirect("/admin/questions")

	client.AssertDatabaseHas("questions", db.Values{"stem": "Which unit is used for force?", "origin": "board", "status": "published"})
	client.AssertDatabaseHas("questions", db.Values{"stem": "Which is a scalar quantity?", "origin": "import"})
	client.AssertDatabaseHas("question_sources", db.Values{"exam": "SSC", "board": "Dhaka", "year": 2023})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "questions.imported", "user_id": manager.ID})

	bad := workbook([][]string{{"ssc_phy", "1", "Bad board?", "a", "b", "c", "d", "A", "", "", "SSC", "Atlantis", "2023"}})
	client.ActingAs(&manager).From("/admin/imports/new").
		Upload("/admin/imports", nil, webtest.File{Field: "file", Name: "bad.xlsx", Content: bad}).
		AssertRedirect("/admin/imports/new").AssertFlash("importErrors.0.row", 1.0)
}

// workbook builds the smallest .xlsx Excel opens: one sheet of inline strings.
func workbook(rows [][]string) []byte {
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for r, row := range rows {
		fmt.Fprintf(&sheet, `<row r="%d">`, r+1)
		for c, cell := range row {
			if cell == "" {
				continue
			}
			ref := fmt.Sprintf("%c%d", 'A'+c, r+1)
			fmt.Fprintf(&sheet, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, cell)
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml": `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="Questions" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml": sheet.String(),
	}

	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/worksheets/sheet1.xml"} {
		w, _ := archive.Create(name)
		_, _ = w.Write([]byte(files[name]))
	}
	_ = archive.Close()

	return buf.Bytes()
}

func questionAt(t *testing.T, client *laraveltest.Client, offset int) models.Question {
	t.Helper()
	q, err := model.Query[models.Question]().WhereEq("status", models.Published).OrderBy("id").Offset(offset).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return q
}

func setCounts(t *testing.T, client *laraveltest.Client, q models.Question, answered, correct int) {
	t.Helper()
	if err := model.Update(client.Context(), &q, db.Values{"answered_count": answered, "correct_count": correct}); err != nil {
		t.Fatal(err)
	}
}

func TestEverySchoolClassOpensWithTheStarterSet(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/profile/class").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			for class := 1; class <= 8; class++ {
				props.Contains("openTracks", fmt.Sprintf("class-%d", class))
			}
		})

	before, err := model.Query[models.Question]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := seeders.School(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("questions", before)
}

func TestASchoolClassClosesWhileNoneOfItsQuestionsArePublished(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	as := client.ActingAs(&student).From("/profile/class")

	var classSix []int64
	for _, slug := range []string{"c6_ban", "c6_eng", "c6_math", "c6_sci", "c6_bgs", "c6_ict"} {
		classSix = append(classSix, subject(t, client, slug).ID)
	}
	if _, err := db.Table("questions").WhereIn("subject_id", classSix).Update(ctx, db.Values{"status": models.InReview}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&student).Get("/profile/class").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Contains("openTracks", "ssc-science").Contains("openTracks", "class-5").
				Where[[]any]("openTracks", func(open []any) bool {
				for _, slug := range open {
					if slug == "class-6" {
						return false
					}
				}
				return true
			})
		})
	as.Put("/profile/class", url.Values{"track": {"class-6"}}).AssertRedirectBackWithErrors("track")

	bangla := subject(t, client, "c6_ban")
	chapter, err := model.Query[models.Chapter]().WhereEq("subject_id", bangla.ID).WhereEq("number", 1).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = actions.CreateQuestion(ctx, actions.QuestionInput{
		SubjectID: bangla.ID, ChapterID: chapter.ID, Stem: "Who wrote the poem?", Options: []string{"A", "B", "C", "D"},
		Correct: 0, Difficulty: 2, Status: models.Published, Origin: models.FromManual,
	})
	if err != nil {
		t.Fatal(err)
	}

	as.Put("/profile/class", url.Values{"track": {"class-6"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "level": "junior", "track": "class-6"})
}

func TestTheBankAddsOnlyQuestionsTheServerDoesNotHave(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	before, err := model.Query[models.Question]().WhereEq("origin", models.FromBank).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if before < 500 {
		t.Fatalf("the bank seeded %d questions, want the app's full bank including job questions", before)
	}
	total, err := model.Query[models.Question]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := seeders.Bank(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("questions", int(total))
	client.AssertDatabaseHas("tracks", db.Values{"slug": "job-bcs", "negative_mark": 0.5})
}

func TestAuthorizedBoardPaperSeedsIdempotentlyIntoReview(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	student := client.Create(factories.Student)
	chapterOf(t, client, "ssc_phy", 1) // lets the English fixture question reach every student
	seed := seeders.BoardPaperSeed{
		SourceKey: "fixture-ssc-rajshahi-physics-2023",
		Exam:      "SSC", Board: "Rajshahi", Year: 2023, Subject: "ssc_phy",
		PaperCode: "Fixture paper", SourceURL: "https://example.test/authorized-paper.pdf",
		SourceHash: strings.Repeat("a", 64), RightsBasis: models.WrittenPermission,
		RightsReference:  "fixture permission record",
		RightsVerifiedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Questions: []seeders.BoardQuestionSeed{{
			Item: "MCQ 1", Chapter: 1, Type: models.MCQ,
			Stem: "Synthetic fixture question?", Options: []string{"one", "two", "three", "four"}, Correct: 1,
		}},
	}
	invalid := seed
	invalid.RightsBasis = ""
	if err := seeders.SeedBoardPaper(ctx, invalid); err == nil {
		t.Fatal("expected paper seed to require a rights basis")
	}
	client.AssertDatabaseCount("question_papers", 0)
	questionsBefore, err := model.Query[models.Question]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := seeders.SeedBoardPaper(ctx, seed); err != nil {
		t.Fatal(err)
	}
	if err := seeders.SeedBoardPaper(ctx, seed); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("question_papers", 1)
	client.AssertDatabaseCount("questions", int(questionsBefore+1))
	client.AssertDatabaseHas("question_sources", db.Values{"paper_item": "MCQ 1"})

	question, err := model.Query[models.Question]().With("sources").WhereEq("stem", seed.Questions[0].Stem).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if question.Status != models.InReview || question.Origin != models.FromBoard ||
		len(question.Sources) != 1 || question.Sources[0].PaperID == nil || question.Sources[0].PaperItem == nil {
		t.Fatalf("expected a review question linked to its paper, got %+v", question)
	}
	client.ActingAs(&student).Get("/bank?board=Rajshahi").
		AssertProp("questions.total", 0).
		AssertProp("years", []any{})

	if err := model.Update(ctx, &question, db.Values{"status": models.Published}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&student).Get("/bank?board=Rajshahi").
		AssertProp("questions.total", 1).
		AssertProp("years", []any{2023.0})
}
