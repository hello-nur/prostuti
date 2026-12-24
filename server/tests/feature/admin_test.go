package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/database/seeders"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestStudentsCannotOpenTheAdminPanel(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/admin").AssertForbidden()
	client.ActingAs(&student).Get("/admin/questions").AssertForbidden()
	client.Get("/admin").AssertRedirect("/login")
}

func TestTeachersWriteQuestionsThatWaitForReview(t *testing.T) {
	client := tests.New(t)
	teacher := client.Create(factories.Staff(models.Teacher))
	chapter := chapterOf(t, client, "ssc_phy", 1)

	client.ActingAs(&teacher).Get("/admin").AssertOK().AssertInertia("Admin/Dashboard")
	client.ActingAs(&teacher).Get("/admin/reports").AssertForbidden()
	client.ActingAs(&teacher).Get("/admin/students").AssertForbidden()
	client.ActingAs(&teacher).Get("/admin/staff").AssertForbidden()

	client.ActingAs(&teacher).From("/admin/questions/create").Post("/admin/questions", url.Values{
		"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)},
		"stem":       {"Which unit measures length in SI?"},
		"options[0]": {"metre"}, "options[1]": {"second"}, "options[2]": {"kilogram"}, "options[3]": {"ampere"},
		"correct": {"0"}, "difficulty": {"2"}, "status": {"published"},
	})

	q, err := model.Query[models.Question]().WhereEq("stem", "Which unit measures length in SI?").With("options").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if q.Status != models.InReview || *q.CreatedBy != teacher.ID || !q.Options[0].IsCorrect {
		t.Fatalf("want a teacher's question in review with option A correct, got %s", q.Status)
	}

	client.ActingAs(&teacher).Get("/admin/questions").AssertOK().AssertProp("questions.total", 1)
}

func TestCreativeQuestionsHaveThreeOrFourParts(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_math", 1)
	form := func(parts int) url.Values {
		v := url.Values{"type": {"cq"}, "subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)}, "stem": {"x + y = 5"},
			"difficulty": {"3"}, "status": {"published"}}
		for i := range parts {
			v.Set(fmt.Sprintf("parts[%d][prompt]", i), "Find x.")
			v.Set(fmt.Sprintf("parts[%d][marks]", i), "4")
		}
		return v
	}

	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", form(2)).AssertRedirectBackWithErrors("parts")
	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", form(3))

	q, err := model.Query[models.Question]().WhereEq("stem", "x + y = 5").With("parts").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Parts) != 3 {
		t.Errorf("want 3 parts, got %d", len(q.Parts))
	}
}

func TestQuestionsNeedFourOptionsAndAMatchingChapter(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	physics := chapterOf(t, client, "ssc_phy", 1)
	biology := chapterOf(t, client, "ssc_bio", 1)

	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", url.Values{
		"subject_id": {id(physics.SubjectID)}, "chapter_id": {id(physics.ID)}, "stem": {"Q?"},
		"options[0]": {"a"}, "options[1]": {"b"}, "correct": {"0"}, "difficulty": {"3"}, "status": {"published"},
	}).AssertRedirectBackWithErrors("options")

	client.ActingAs(&reviewer).From("/admin/questions/create").Post("/admin/questions", url.Values{
		"subject_id": {id(physics.SubjectID)}, "chapter_id": {id(biology.ID)}, "stem": {"Q?"},
		"options[0]": {"a"}, "options[1]": {"b"}, "options[2]": {"c"}, "options[3]": {"d"},
		"correct": {"1"}, "difficulty": {"3"}, "status": {"published"},
	}).AssertRedirectBackWithErrors("chapter_id")
}

func TestReviewersPublishAndFixReportedQuestions(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	question, err := model.Query[models.Question]().WhereEq("status", models.Published).With("options").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for range 3 {
		student := client.Create(factories.Student)
		client.ActingAs(&student).From("/dashboard").Post("/reports", url.Values{"question_id": {id(question.ID)}, "reason": {"unclear"}})
	}
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "status": "hidden"})

	client.ActingAs(&reviewer).Get("/admin/reports").AssertOK().AssertProp("reports.total", 3)

	client.ActingAs(&reviewer).From("/admin/reports").Put(fmt.Sprintf("/admin/questions/%d", question.ID), url.Values{
		"subject_id": {id(question.SubjectID)}, "chapter_id": {id(question.ChapterID)},
		"stem":       {question.Stem + " (fixed)"},
		"options[0]": {question.Options[0].Text}, "options[1]": {question.Options[1].Text},
		"options[2]": {question.Options[2].Text}, "options[3]": {question.Options[3].Text},
		"correct": {"0"}, "difficulty": {"3"}, "status": {"hidden"},
	}).AssertRedirectBackWithoutErrors()

	client.ActingAs(&reviewer).From("/admin/reports").PutJSON("/admin/question-statuses", map[string]any{
		"status": "published", "ids": []int64{question.ID},
	})
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "status": "published", "report_count": 0, "reviewed_by": reviewer.ID})
	client.AssertDatabaseMissing("reports", db.Values{"question_id": question.ID, "status": "open"})
}

func TestAdminsManageUsersButCannotDemoteThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	student := client.Create(factories.Student)

	client.ActingAs(&admin).From("/admin/students").Put(fmt.Sprintf("/admin/students/%d", student.ID), url.Values{"role": {"teacher"}}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": student.ID, "role": "teacher"})
	client.AssertDatabaseHas("students", db.Values{"user_id": student.ID, "track": "ssc-science"})

	// Now a teacher, they are managed from the staff list.
	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/students/%d", student.ID), url.Values{"role": {"teacher"}}).AssertNotFound()
	client.ActingAs(&admin).From("/admin/staff").Put(fmt.Sprintf("/admin/staff/%d", student.ID), url.Values{"role": {"teacher"}, "blocked": {"true"}})
	client.AssertDatabaseMissing("users", db.Values{"id": student.ID, "blocked_at": nil})

	client.ActingAs(&admin).From("/admin/staff").Put(fmt.Sprintf("/admin/staff/%d", admin.ID), url.Values{"role": {"student"}}).
		AssertRedirectBackWithErrors("role")
}

func TestCSVImportChecksEveryRowFirst(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ContentManager))
	before := countQuestions(t, client)

	bad := "subject,chapter,question,option_a,option_b,option_c,option_d,answer\n" +
		"ssc_phy,1,Good row?,a,b,c,d,A\n" +
		"ssc_phy,99,No such chapter?,a,b,c,d,B\n" +
		"ssc_phy,1,Bad answer?,a,b,c,d,E\n"
	client.ActingAs(&manager).From("/admin/imports/new").
		Upload("/admin/imports", nil, webtest.File{Field: "file", Name: "q.csv", Content: []byte(bad)}).
		AssertRedirect("/admin/imports/new")
	if countQuestions(t, client) != before {
		t.Fatal("a file with bad rows must import nothing")
	}

	good := "\ufeffsubject,chapter,question,option_a,option_b,option_c,option_d,answer,explanation,difficulty\n" +
		"ssc_phy,1,\"Which is a base quantity?\",Length,Speed,Force,Work,A,\"Length is one of seven base quantities.\",2\n" +
		"hsc_bio,2,কোষের শক্তিঘর কোনটি?,রাইবোসোম,মাইটোকন্ড্রিয়া,গলজি বস্তু,লাইসোসোম,2,,\n"
	client.ActingAs(&manager).From("/admin/imports/new").
		Upload("/admin/imports", url.Values{"publish": {"1"}}, webtest.File{Field: "file", Name: "q.csv", Content: []byte(good)}).
		AssertRedirect("/admin/questions")

	client.AssertDatabaseHas("questions", db.Values{"stem": "Which is a base quantity?", "status": "published", "origin": "import", "difficulty": 2})
	client.AssertDatabaseHas("questions", db.Values{"stem": "কোষের শক্তিঘর কোনটি?", "language": "bn"})
	if countQuestions(t, client) != before+2 {
		t.Fatal("want 2 imported questions")
	}
}

func TestAIDraftsKeepOnlyQuestionsTheExaminerConfirms(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	chapter := chapterOf(t, client, "ssc_phy", 2)

	writer := `{"questions":[` +
		`{"q":"A car covers 100 m in 20 s. What is its average speed?","options":["5 m/s","2 m/s","20 m/s","50 m/s"],"answer":0,"answer_text":"5 m/s","explanation":"100 ÷ 20 = 5 m/s."},` +
		`{"q":"Which quantity has both magnitude and direction?","options":["Speed","Velocity","Distance","Time"],"answer":1,"answer_text":"Velocity","explanation":"Velocity is a vector."},` +
		`{"q":"Broken: answer text not in options","options":["a","b","c","d"],"answer":0,"answer_text":"z"}]}`
	examiner := `{"results":[{"i":0,"correct":0,"subject_ok":true},{"i":1,"correct":2,"subject_ok":true}]}`

	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		groqReply(writer), groqReply(examiner),
	).WhenEmpty(httpclienttest.Status(503)))

	saved, err := jobs.GenerateDrafts{ChapterID: chapter.ID, Count: 1, Difficulty: 3, Language: "en", UserID: &reviewer.ID}.Run(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved != 1 {
		t.Fatalf("want 1 saved draft, got %d", saved)
	}

	client.AssertDatabaseHas("questions", db.Values{
		"stem": "A car covers 100 m in 20 s. What is its average speed?", "status": "review", "origin": "ai", "created_by": reviewer.ID,
	})
	client.AssertDatabaseMissing("questions", db.Values{"stem": "Which quantity has both magnitude and direction?"})
	client.AssertDatabaseHas("ai_requests", db.Values{"purpose": "write", "ok": true})
	client.AssertDatabaseHas("ai_requests", db.Values{"purpose": "examine", "ok": true})
}

func groqReply(content string) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{
		"choices": []map[string]any{{"message": map[string]string{"content": content}}},
	})
}

// chapterOf finds a chapter and marks its subject as the same in both versions, so a test can write questions in either
// language and every student sees them. Tests of the versions themselves use versionedChapter.
func chapterOf(t *testing.T, client interface{ Context() context.Context }, subject string, number int) models.Chapter {
	t.Helper()
	s, err := model.Query[models.Subject]().WhereEq("slug", subject).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	c, err := model.Query[models.Chapter]().WhereEq("subject_id", s.ID).WhereEq("number", number).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &s, db.Values{"one_version": true}); err != nil {
		t.Fatal(err)
	}

	return c
}

func countQuestions(t *testing.T, client interface{ Context() context.Context }) int {
	t.Helper()
	n, err := model.Query[models.Question]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func TestReseedingKeepsAdminEditsToTheSyllabus(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	chapter := chapterOf(t, client, "ssc_phy", 1)

	client.ActingAs(&admin).From("/admin/syllabus").Put(fmt.Sprintf("/admin/chapters/%d", chapter.ID), url.Values{"name": {"Renamed by admin"}}).
		AssertRedirectBackWithoutErrors()
	if err := seeders.Catalog(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("chapters", db.Values{"id": chapter.ID, "name": "Renamed by admin"})
}

func TestASubjectAddedToTheSyllabusJoinsTheGroupsThatExist(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	slugs := func(track string) []string {
		t.Helper()
		list, err := db.Select[string](ctx, `select s.slug from subject_track st join subjects s on s.id = st.subject_id
			join tracks t on t.id = st.track_id where t.slug = ? order by st.sort`, track)
		if err != nil {
			t.Fatal(err)
		}

		return list
	}
	science, business := slugs("ssc-science"), slugs("ssc-business")

	// As it was before the subject came: science follows the syllabus, and staff gave business a subject of their own.
	own := subject(t, client, "ssc_eng1")
	if err := model.Update(ctx, &own, db.Values{"slug": "own"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `delete from subject_track where subject_id = ? and track_id in (select id from tracks where slug = 'ssc-science')`, own.ID); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := seeders.Catalog(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if got := slugs("ssc-science"); !slices.Equal(got, science) {
		t.Errorf("science: got %v, want %v", got, science)
	}
	business[slices.Index(business, "ssc_eng1")] = "own"
	if got := slugs("ssc-business"); !slices.Equal(got, append(business, "ssc_eng1")) {
		t.Errorf("business: got %v", got)
	}
}

func TestAIWaitsOutShortRateLimits(t *testing.T) {
	client := tests.New(t)
	chapter := chapterOf(t, client, "ssc_che", 1)

	writer := `{"questions":[{"q":"Which particle has a negative charge?","options":["Electron","Proton","Neutron","Nucleus"],"answer":0,"answer_text":"Electron"}]}`
	examiner := `{"results":[{"i":0,"correct":0,"subject_ok":true}]}`
	limited := httpclienttest.JSON(map[string]any{"error": map[string]string{"message": "Rate limit reached. Please try again in 20ms."}}).WithStatus(429)

	httpclienttest.New(client).Respond("api.groq.com/*", httpclienttest.NewSequence(
		limited, groqReply(writer), limited, groqReply(examiner),
	))

	saved, err := jobs.GenerateDrafts{ChapterID: chapter.ID, Count: 1, Difficulty: 3, Language: "en"}.Run(client.Context())
	if err != nil || saved != 1 {
		t.Fatalf("want 1 saved after waiting out the rate limit, got %d, %v", saved, err)
	}
}

func TestTheOverviewCountsOnlyStudents(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	admin := client.Create(factories.Staff(models.Admin).HasOne("student", factories.StudentProfile))
	physics := subject(t, client, "ssc_phy")

	for _, user := range []*models.User{&student, &admin} {
		client.ActingAs(user).Post("/tests", url.Values{
			"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"},
		}).AssertRedirect(fmt.Sprintf("/tests/%d", latestAttempt(t, client, user.ID).ID))
	}

	client.ActingAs(&admin).Get("/admin").AssertOK().
		AssertProp("stats.students", 1).
		AssertProp("stats.new_students", 1).
		AssertProp("stats.active_today", 1).
		AssertProp("stats.tests_today", 2)
}

func TestTheAdminHeaderShowsWhatIsWaiting(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.Staff(models.Reviewer))
	teacher := client.Create(factories.Staff(models.Teacher))

	client.ActingAs(&reviewer).Get("/admin").AssertOK().AssertInertiaMatches(func(p *webtest.JSON) {
		p.Count("alerts", 0).Etc()
	})

	waiting, sentBack, reported := questionAt(t, client, 0), questionAt(t, client, 1), questionAt(t, client, 2)
	if err := model.Update(client.Context(), &waiting, db.Values{"status": models.InReview}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &sentBack, db.Values{"status": models.Rejected, "created_by": teacher.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.Report{QuestionID: reported.ID, Reason: "typo"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&reviewer).Get("/admin/questions").AssertOK().
		AssertProp("alerts.0.label", "Questions waiting for review").AssertProp("alerts.0.count", 1).
		AssertProp("alerts.1.label", "Open reports from students").AssertProp("alerts.1.count", 1).
		AssertInertiaMatches(func(p *webtest.JSON) { p.Count("alerts", 2).Etc() })
	client.ActingAs(&teacher).Get("/admin").AssertOK().
		AssertProp("alerts.0.label", "Your questions sent back").AssertProp("alerts.0.href", "/admin/questions?status=rejected")
}
