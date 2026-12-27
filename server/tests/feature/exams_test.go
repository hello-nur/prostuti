package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestExamManagersBuildAndPublishAnExam(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ExamManager))
	teacher := client.Create(factories.Staff(models.Teacher))
	physics := subject(t, client, "ssc_phy")
	track := trackOf(t, client, "ssc-science")

	client.ActingAs(&teacher).Get("/admin/exams").AssertForbidden()
	client.ActingAs(&manager).Get("/admin/exams").AssertOK().AssertInertia("Admin/Exams/Index")

	client.ActingAs(&manager).From("/admin/exams/create").Post("/admin/exams", url.Values{
		"title": {"Live exam"}, "kind": {"live"}, "duration_minutes": {"30"},
	}).AssertRedirectBackWithErrors("starts_at", "ends_at")
	client.ActingAs(&manager).From("/admin/exams/create").Post("/admin/exams", url.Values{
		"title": {"Live exam"}, "kind": {"live"}, "duration_minutes": {"30"},
		"starts_at": {"2026-12-20T10:00"}, "ends_at": {"2026-12-20T10:10"},
	}).AssertRedirectBackWithErrors("ends_at")

	client.ActingAs(&manager).Post("/admin/exams", url.Values{
		"title": {"SSC Physics weekly"}, "kind": {"live"}, "track_id": {id(track.ID)}, "duration_minutes": {"20"},
		"negative_mark": {"0.25"}, "starts_at": {"2026-12-20T10:00"}, "ends_at": {"2026-12-20T11:00"},
	})
	exam := examNamed(t, client, "SSC Physics weekly")
	if exam.Status != models.ExamDraft || exam.StartsAt.In(actions.Dhaka).Hour() != 10 {
		t.Fatalf("want a draft starting 10:00 Dhaka time, got %s at %v", exam.Status, exam.StartsAt)
	}
	path := fmt.Sprintf("/admin/exams/%d", exam.ID)

	publish := url.Values{
		"title": {exam.Title}, "kind": {"live"}, "track_id": {id(track.ID)}, "duration_minutes": {"20"},
		"negative_mark": {"0.25"}, "starts_at": {"2026-12-20T10:00"}, "ends_at": {"2026-12-20T11:00"}, "status": {"published"},
	}
	client.ActingAs(&manager).From(path+"/edit").Put(path, publish).AssertRedirectBackWithErrors("status")

	client.ActingAs(&manager).From(path+"/edit").Post(path+"/questions", url.Values{
		"subject_ids[0]": {id(physics.ID)}, "count": {"5"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("exam_questions", 5)
	client.ActingAs(&manager).From(path+"/edit").Post(path+"/questions", url.Values{
		"subject_ids[0]": {id(physics.ID)}, "count": {"3"},
	})
	client.AssertDatabaseCount("exam_questions", 8)

	client.ActingAs(&manager).Get(path+"/edit?search=a").AssertOK().AssertInertia("Admin/Exams/Edit").AssertProp("questions.7.position", 7)

	item, err := model.Query[models.ExamQuestion]().WhereEq("exam_id", exam.ID).OrderBy("position").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).From(path+"/edit").Put(fmt.Sprintf("%s/questions/%d", path, item.QuestionID), url.Values{"position": {"7"}})
	client.AssertDatabaseHas("exam_questions", db.Values{"exam_id": exam.ID, "question_id": item.QuestionID, "position": 7})
	client.ActingAs(&manager).From(path + "/edit").Delete(fmt.Sprintf("%s/questions/%d", path, item.QuestionID))
	client.AssertDatabaseCount("exam_questions", 7)

	client.ActingAs(&manager).From(path+"/edit").Put(path, publish).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("exams", db.Values{"id": exam.ID, "status": "published"})
	client.AssertDatabaseHas("notices", db.Values{"title": "SSC Physics weekly", "level": "ssc"})
}

func TestExamManagersFilterExamsByStageAndViewDetails(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ExamManager))
	teacher := client.Create(factories.Staff(models.Teacher))
	track := trackOf(t, client, "ssc-science")
	now := time.Date(2026, 12, 22, 4, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	createExam := func(title, description string, kind models.ExamKind, status models.ExamStatus, starts, ends *time.Time) models.Exam {
		t.Helper()
		exam := models.Exam{
			Title: title, Description: &description, Kind: kind, TrackID: &track.ID,
			DurationMinutes: 30, Status: status, StartsAt: starts, EndsAt: ends,
		}
		if err := model.Create(client.Context(), &exam); err != nil {
			t.Fatal(err)
		}
		return exam
	}

	waitingStart, waitingEnd := now.Add(time.Hour), now.Add(2*time.Hour)
	runningStart, runningEnd := now.Add(-time.Hour), now.Add(time.Hour)
	completedStart, completedEnd := now.Add(-2*time.Hour), now.Add(-time.Hour)
	waiting := createExam("SSC science weekly", "", models.LiveExam, models.ExamPublished, &waitingStart, &waitingEnd)
	running := createExam("SSC physics practice", "Mechanics review", models.LiveExam, models.ExamPublished, &runningStart, &runningEnd)
	completed := createExam("SSC chemistry review", "", models.LiveExam, models.ExamPublished, &completedStart, &completedEnd)
	open := createExam("SSC model test", "", models.MockExam, models.ExamPublished, nil, nil)
	createExam("Draft exam", "", models.LiveExam, models.ExamDraft, &waitingStart, &waitingEnd)

	as := client.ActingAs(&manager)
	as.Get("/admin/exams?status=waiting").
		AssertOK().
		AssertInertia("Admin/Exams/Index").
		AssertProp("filters.status", "waiting").
		AssertProp("exams.total", 1).
		AssertProp("exams.data.0.id", waiting.ID)
	as.Get("/admin/exams?status=running&search=Mechanics&kind=live&track_id="+id(track.ID)).
		AssertOK().
		AssertProp("filters.search", "Mechanics").
		AssertProp("exams.total", 1).
		AssertProp("exams.data.0.id", running.ID)
	as.Get("/admin/exams?status=completed").
		AssertOK().
		AssertProp("exams.data.0.id", completed.ID)
	as.Get("/admin/exams?status=open").
		AssertOK().
		AssertProp("exams.data.0.id", open.ID)

	path := fmt.Sprintf("/admin/exams/%d", running.ID)
	as.Get(path).
		AssertOK().
		AssertInertia("Admin/Exams/Show").
		AssertProp("exam.title", running.Title).
		AssertProp("exam.questions_count", 0).
		AssertProp("sittings", 0)
	client.ActingAs(&teacher).Get(path).AssertForbidden()
}

func TestStudentsSitALiveExamAndSeeRanksAfterItEnds(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(-time.Hour))
	exam := liveExam(t, client, start, start.Add(time.Hour), 5)

	first := client.Create(factories.Student)
	second := client.Create(factories.Student)
	hsc := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = new("hsc"), new("hsc-science")
	})))
	path := fmt.Sprintf("/exams/%d", exam.ID)

	client.ActingAs(&first).Get("/exams").AssertOK().AssertInertia("Exams/Index").AssertProp("live.0.state", "upcoming")
	client.ActingAs(&first).Get("/dashboard").AssertOK().AssertProp("live.id", exam.ID)
	client.ActingAs(&hsc).Get("/dashboard").AssertOK().AssertProp("live", nil)
	client.ActingAs(&hsc).Get("/exams").AssertOK().
		AssertProp("live.0.id", exam.ID).
		AssertProp("live.0.eligible", false).
		AssertProp("live.0.track.level.name_en", "SSC")
	client.ActingAs(&hsc).Get(path).AssertOK().
		AssertProp("eligible", false).
		AssertProp("exam.track.level.name_en", "SSC")
	client.ActingAs(&hsc).Post(path+"/sitting", nil).AssertNotFound()
	client.AssertDatabaseCount("attempts", 0)

	client.ActingAs(&first).From(path).Post(path+"/sitting", nil).AssertRedirect(path)
	client.AssertDatabaseCount("attempts", 0)

	client.TravelTo(start.Add(50 * time.Minute))
	client.ActingAs(&first).Post(path+"/sitting", nil)
	sitting := latestAttempt(t, client, first.ID)
	if sitting.Mode != models.ExamMode || sitting.Total != 5 || sitting.DeadlineAt == nil || !sitting.DeadlineAt.Equal(start.Add(time.Hour)) {
		t.Fatalf("want a 5-question sitting that ends with the exam, got %+v", sitting)
	}
	client.ActingAs(&first).Post(path+"/sitting", nil).AssertRedirect(fmt.Sprintf("/tests/%d", sitting.ID))
	client.AssertDatabaseCount("attempts", 1)

	answerAll(t, client, &first, sitting, true)
	client.ActingAs(&first).Post(fmt.Sprintf("/tests/%d/submission", sitting.ID), nil)
	client.ActingAs(&first).Get(fmt.Sprintf("/tests/%d", sitting.ID)).AssertOK().
		AssertProp("exam.results_open", false).AssertProp("attempt.score", 0).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Missing("questions.0.explanation").Missing("questions.0.options.0.is_correct").Etc()
		})

	client.ActingAs(&second).Post(path+"/sitting", nil)
	other := latestAttempt(t, client, second.ID)
	answerAll(t, client, &second, other, false)
	client.ActingAs(&second).Post(fmt.Sprintf("/tests/%d/submission", other.ID), nil)

	client.ActingAs(&first).Get(path).AssertOK().AssertProp("state", "live").AssertProp("ranks", nil)

	client.TravelTo(start.Add(61 * time.Minute))
	// Answers open when the exam ends; ranks wait for an exam manager to publish the merit list.
	client.ActingAs(&first).Get(path).AssertOK().AssertProp("state", "ended").AssertProp("ranks", nil).AssertProp("merit_open", false)
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	client.ActingAs(&manager).From("/admin/exams").Post(fmt.Sprintf("/admin/exams/%d/merit", exam.ID), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&first).Get(path).AssertOK().AssertProp("state", "ended").
		AssertProp("ranks.0.user_id", first.ID).AssertProp("ranks.0.rank", 1).
		AssertProp("ranks.1.user_id", second.ID).AssertProp("mine.correct", 5)
	client.ActingAs(&hsc).Get(path).AssertOK().AssertProp("eligible", false).AssertProp("ranks", nil)
	client.ActingAs(&first).Get(fmt.Sprintf("/tests/%d", sitting.ID)).AssertOK().
		AssertProp("exam.results_open", true).AssertProp("attempt.score", 5)
	client.ActingAs(&first).Get(path + "?district=Sylhet").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("ranks", 0).Etc()
	})

	client.ActingAs(&second).From(path).Post(path+"/sitting", nil)
	client.AssertDatabaseCount("attempts", 2)
}

func TestTheWeeklyLeaderboardCountsCorrectAnswersSinceSaturday(t *testing.T) {
	client := tests.New(t)
	monday := time.Date(2026, 12, 14, 6, 0, 0, 0, time.UTC)
	client.TravelTo(monday)
	if got := actions.WeekStart(monday); !got.Equal(time.Date(2026, 12, 12, 0, 0, 0, 0, actions.Dhaka)) {
		t.Fatalf("want the week to start on Saturday 12 December, got %v", got)
	}

	dhaka := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) { s.District = new("Dhaka") })))
	sylhet := client.Create(factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) { s.District = new("Sylhet") })))
	physics := subject(t, client, "ssc_phy")

	for _, user := range []*models.User{&dhaka, &sylhet} {
		client.ActingAs(user).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"}})
	}
	answerAll(t, client, &dhaka, latestAttempt(t, client, dhaka.ID), true)
	practice := latestAttempt(t, client, sylhet.ID)
	answerAll(t, client, &sylhet, practice, false)

	client.ActingAs(&sylhet).Get("/leaderboard").AssertOK().AssertInertia("Leaderboard").
		AssertProp("ranks.0.user_id", dhaka.ID).AssertProp("ranks.0.correct", 5).
		AssertProp("mine.rank", 2).AssertProp("players", 2).
		AssertProp("next.rank", 1).AssertProp("next.gap", 6).
		AssertProp("race.0.district", "Dhaka").AssertProp("race.0.correct", 5).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("race", 1).Etc() })
	client.ActingAs(&sylhet).Get("/leaderboard?district=Sylhet").AssertOK().AssertProp("ranks.0.user_id", sylhet.ID)

	// Home shows the same race: only students with a right answer stand in it.
	client.ActingAs(&sylhet).Get("/dashboard").AssertOK().AssertProp("race.board", "national").
		AssertProp("race.top.0.points", 5).AssertProp("race.mine.rank", 2).AssertProp("race.last", nil).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("race.top", 1).Etc() })

	client.TravelTo(monday.Add(6 * 24 * time.Hour))
	client.ActingAs(&sylhet).Get("/leaderboard").AssertOK().AssertProp("mine", nil).
		AssertProp("ranks", []any{}).AssertProp("last_week.0.user_id", dhaka.ID)
	client.ActingAs(&sylhet).Get("/dashboard").AssertOK().AssertProp("race.top", []any{}).AssertProp("race.last.user_id", dhaka.ID)

	child := client.Create(studentIn("primary", "class-3"))
	client.ActingAs(&child).Get("/dashboard").AssertOK().AssertProp("race", nil)
	client.ActingAs(&child).Get("/leaderboard").AssertOK().AssertProp("young", true).AssertProp("last_week", []any{})
}

func TestNoticesReachTheirLevelAndClearTheBell(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ExamManager))
	student := client.Create(factories.Student)

	client.ActingAs(&manager).Post("/admin/notices", url.Values{"title": {"For everyone"}, "body": {"Hello"}, "publish": {"1"}})
	client.ActingAs(&manager).Post("/admin/notices", url.Values{"title": {"HSC only"}, "body": {"Routine"}, "level": {"hsc"}, "publish": {"1"}})
	client.ActingAs(&manager).Post("/admin/notices", url.Values{"title": {"Draft"}, "body": {"Not yet"}})
	client.ActingAs(&manager).From("/admin/notices").Post("/admin/notices", url.Values{"title": {"Bad"}, "body": {"x"}, "level": {"nope"}}).
		AssertRedirectBackWithErrors("level")

	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("auth.user.unread_notices", 1)
	client.ActingAs(&student).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("unread_notices", float64(1))
	client.ActingAs(&student).Get("/notices").AssertOK().AssertInertia("Notices").
		AssertProp("notices.total", 1).AssertProp("notices.data.0.title", "For everyone")
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("auth.user.unread_notices", 0)
}

func TestResultsAreReadFromAPDFAndSearchedByRoll(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ExamManager))
	student := client.Create(factories.Student)

	client.ActingAs(&manager).Post("/admin/results", url.Values{
		"title": {"46th BCS preliminary"}, "kind": {"bpsc"}, "official_url": {"https://bpsc.gov.bd/"},
		"result_date": {"2026-12-30"}, "announce": {"1"},
	})
	source, err := model.Query[models.ResultSource]().WhereEq("title", "46th BCS preliminary").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("notices", db.Values{"title": "46th BCS preliminary: result date announced"})
	path := fmt.Sprintf("/admin/results/%d", source.ID)

	client.ActingAs(&manager).From(path+"/edit").
		Upload(path+"/rolls", nil, webtest.File{Field: "pdf", Name: "result.pdf", Content: resultPDF("Roll 100234 100567 Page 2 2026 100234")}).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("result_rolls", 2)
	client.AssertDatabaseHas("result_sources", db.Values{"id": source.ID, "rolls_count": 2})
	client.ActingAs(&manager).Get(path+"/edit").AssertOK().AssertProp("sample.0", "100234").AssertProp("sample.1", "100567")

	client.ActingAs(&manager).From(path+"/edit").Post(path+"/rolls", url.Values{"rolls": {"১২৩৪৫৬, 223344\n998877"}})
	client.AssertDatabaseCount("result_rolls", 3)

	client.ActingAs(&student).Get("/results").AssertOK().AssertInertia("Results/Index").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("sources.data", 0).Etc()
	})

	form := url.Values{"title": {source.Title}, "kind": {"bpsc"}, "official_url": {"https://bpsc.gov.bd/"}, "status": {"published"}}
	client.ActingAs(&manager).From(path+"/edit").Put(path, form).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("notices", db.Values{"title": "46th BCS preliminary", "link": "/results"})

	check := fmt.Sprintf("/results/%d/checks", source.ID)
	client.ActingAs(&student).From("/results").Post(check, url.Values{"roll": {"123456"}}).AssertRedirect("/results")
	client.ActingAs(&student).From("/results").Post(check, url.Values{"roll": {"555555"}})
	client.ActingAs(&student).From("/results").Post(check, url.Values{"roll": {"12ab"}}).AssertRedirectBackWithErrors("roll")
	client.AssertDatabaseHas("saved_results", db.Values{"user_id": student.ID, "roll": "123456", "outcome": "passed"})
	client.AssertDatabaseHas("saved_results", db.Values{"user_id": student.ID, "roll": "555555", "outcome": "not_found"})

	client.ActingAs(&student).Post("/my-results", url.Values{"title": {"SSC 2026, Dhaka board"}, "roll": {"112233"}, "outcome": {"GPA 5.00"}})
	client.ActingAs(&student).Get("/results").AssertOK().AssertProp("saved.0.outcome", "GPA 5.00").AssertProp("sms_number", "16140")

	other := client.Create(factories.Student)
	saved, err := model.Query[models.SavedResult]().WhereEq("user_id", student.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&other).Delete(fmt.Sprintf("/my-results/%d", saved.ID)).AssertNotFound()
	client.ActingAs(&student).Delete(fmt.Sprintf("/my-results/%d", saved.ID))
	client.AssertDatabaseCount("saved_results", 2)
}

func TestTheAppTakesExamsChecksResultsAndSyncs(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(10 * time.Minute))
	exam := liveExam(t, client, start, start.Add(time.Hour), 3)
	student := client.Create(factories.Student)
	token, err := actions.IssueToken(client.Context(), &student, "test phone")
	if err != nil {
		t.Fatal(err)
	}
	app := client.NewBrowser().WithToken(token)

	app.GetJSON("/api/v1/live").AssertOK().AssertJSONPath("exams.0.state", "live")
	app.PostJSON(fmt.Sprintf("/api/v1/exams/%d/start", exam.ID), nil).AssertCreated().AssertJSONPath("attempt.total", 3)
	app.GetJSON(fmt.Sprintf("/api/v1/exams/%d/leaderboard", exam.ID)).AssertOK().AssertJSONPath("open", false)
	app.GetJSON("/api/v1/leaderboard").AssertOK()
	app.GetJSON("/api/v1/notices").AssertOK()

	pack := app.GetJSON("/api/v1/packs/ssc_phy").AssertOK()
	type packReply struct {
		Version   string `json:"version"`
		Questions []struct {
			ID     int64 `json:"id"`
			Answer int   `json:"answer"`
		} `json:"questions"`
	}
	got := pack.JSON[packReply]()
	if got.Version == "" || len(got.Questions) == 0 {
		t.Fatal("want a versioned pack with questions")
	}
	app.GetJSON("/api/v1/packs/ssc_phy?version="+got.Version).AssertOK().AssertJSONPath("up_to_date", true)

	answers := []map[string]any{
		{"question_id": got.Questions[0].ID, "choice": got.Questions[0].Answer, "answered_at": start.Format(time.RFC3339)},
		{"question_id": got.Questions[1].ID, "choice": (got.Questions[1].Answer + 1) % 4},
	}
	batch := map[string]any{
		"ref":       "offline-1",
		"answers":   answers,
		"bookmarks": []map[string]any{{"question_id": got.Questions[0].ID, "note": "revise"}},
	}
	app.PostJSON("/api/v1/sync", batch).AssertOK().AssertJSONPath("answers_recorded", 2).AssertJSONPath("bookmarks.0.note", "revise")
	app.PostJSON("/api/v1/sync", batch).AssertOK().AssertJSONPath("answers_recorded", 0)
	client.AssertDatabaseHas("attempts", db.Values{"user_id": student.ID, "client_ref": "offline-1", "correct": 1, "wrong": 1})

	source := models.ResultSource{Title: "Bank job MCQ", Kind: models.JobResult, Status: models.ExamPublished}
	if err := model.Create(client.Context(), &source); err != nil {
		t.Fatal(err)
	}
	if err := actions.SetRolls(client.Context(), &source, []string{"20001"}); err != nil {
		t.Fatal(err)
	}
	app.GetJSON("/api/v1/results").AssertOK().AssertJSONPath("results.0.searchable", true)
	app.GetJSON(fmt.Sprintf("/api/v1/results/%d/roll/20001", source.ID)).AssertOK().AssertJSONPath("passed", true)
	app.GetJSON(fmt.Sprintf("/api/v1/results/%d/roll/abc", source.ID)).AssertUnprocessable()
	app.GetJSON("/api/v1/me/results").AssertOK().AssertJSONPath("results.0.roll", "20001")
}

func TestStaffPageCountsEachContributorsQuestions(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Staff(models.Admin))
	teacher := client.Create(factories.Staff(models.Teacher))
	chapter := chapterOf(t, client, "ssc_phy", 1)

	client.ActingAs(&teacher).Post("/admin/questions", url.Values{
		"subject_id": {id(chapter.SubjectID)}, "chapter_id": {id(chapter.ID)},
		"stem":       {"Which unit measures time in SI?"},
		"options[0]": {"second"}, "options[1]": {"metre"}, "options[2]": {"kilogram"}, "options[3]": {"ampere"},
		"correct": {"0"}, "difficulty": {"2"}, "status": {"review"},
	})

	client.ActingAs(&admin).Get("/admin/staff?role=teacher").AssertOK().
		AssertProp("staff.data.0.work.written", 1).AssertProp("staff.data.0.work.in_review", 1)
}

func TestPrivacyAndTermsArePublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/privacy").AssertOK().AssertInertia("Legal/Privacy")
	client.Get("/terms").AssertOK().AssertInertia("Legal/Terms")
}

func TestRollsComeFromNumbersOfFiveToTenDigits(t *testing.T) {
	got := strings.Join(actions.Rolls("Roll: 12345, 2026, ৯৮৭৬৫, 12345678901, 55555 12345"), " ")
	if got != "12345 98765 55555" {
		t.Fatalf("got %q", got)
	}
}

func liveExam(t *testing.T, client interface{ Context() context.Context }, starts, ends time.Time, count int) models.Exam {
	t.Helper()
	ctx := client.Context()
	track := trackOf(t, client, "ssc-science")
	physics := subject(t, client, "ssc_phy")

	exam := models.Exam{
		Title: "Weekly physics", Kind: models.LiveExam, TrackID: &track.ID, DurationMinutes: 30,
		StartsAt: &starts, EndsAt: &ends, Status: models.ExamPublished,
	}
	if err := model.Create(ctx, &exam); err != nil {
		t.Fatal(err)
	}
	ids, err := actions.PickExamQuestions(ctx, &exam, []int64{physics.ID}, nil, 0, count)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.SetExamQuestions(ctx, &exam, ids); err != nil {
		t.Fatal(err)
	}

	return exam
}

func answerAll(t *testing.T, client *laraveltest.Client, user *models.User, attempt models.Attempt, right bool) {
	t.Helper()
	answers, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range answers {
		wrong, correct := options(t, client, a.QuestionID)
		choice := wrong
		if right {
			choice = correct
		}
		client.ActingAs(user).Put(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, a.QuestionID), url.Values{"option_id": {id(choice)}})
	}
}

func trackOf(t *testing.T, client interface{ Context() context.Context }, slug string) models.Track {
	t.Helper()
	track, err := model.Query[models.Track]().WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return track
}

func examNamed(t *testing.T, client interface{ Context() context.Context }, title string) models.Exam {
	t.Helper()
	exam, err := model.Query[models.Exam]().WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return exam
}

// resultPDF is a one-page PDF with text, like the ones the public service commission publishes.
func resultPDF(text string) []byte {
	stream := fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}

	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, o := range objects {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)

	return []byte(b.String())
}

func TestTheAppsBrowserPreviewMayCallTheAPI(t *testing.T) {
	client := tests.New(t)

	preflight := httptest.NewRequest(http.MethodOptions, "/api/v1/me", nil)
	preflight.Header.Set("Origin", "http://localhost:5500")
	preflight.Header.Set("Access-Control-Request-Method", "GET")
	preflight.Header.Set("Access-Control-Request-Headers", "authorization")
	res := client.Do(preflight)
	if res.Status >= 300 || res.Header.Get("Access-Control-Allow-Origin") == "" {
		t.Fatalf("preflight answered %d with headers %v", res.Status, res.Header)
	}

	page := httptest.NewRequest(http.MethodGet, "/login", nil)
	page.Header.Set("Origin", "http://localhost:5500")
	if got := client.Do(page).Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("web pages should not allow other origins, got %q", got)
	}
}

func TestExamManagersPublishAndHideAnExamWithOneButton(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.Staff(models.ExamManager))
	teacher := client.Create(factories.Staff(models.Teacher))
	student := client.Create(factories.User.HasOne("student", factories.StudentProfile))
	physics := subject(t, client, "ssc_phy")
	track := trackOf(t, client, "ssc-science")
	now := time.Date(2026, 12, 25, 6, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	starts, ends := now.Add(time.Hour), now.Add(2*time.Hour)
	exam := models.Exam{
		Title: "One button exam", Kind: models.LiveExam, TrackID: &track.ID, DurationMinutes: 30,
		Status: models.ExamDraft, StartsAt: &starts, EndsAt: &ends,
	}
	if err := model.Create(client.Context(), &exam); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/admin/exams/%d", exam.ID)
	publication := path + "/publication"
	page := fmt.Sprintf("/exams/%d", exam.ID)

	client.ActingAs(&teacher).Post(publication, nil).AssertForbidden()
	client.ActingAs(&manager).From(path+"/edit").Post(publication, nil).AssertRedirectBackWithErrors("publish")
	client.ActingAs(&manager).From(path+"/edit").Post(path+"/questions", url.Values{
		"subject_ids[0]": {id(physics.ID)}, "count": {"2"},
	})

	client.TravelTo(ends)
	client.ActingAs(&manager).From(path+"/edit").Post(publication, nil).AssertRedirectBackWithErrors("publish")
	client.TravelTo(now)
	client.ActingAs(&student).Get(page).AssertNotFound()

	client.ActingAs(&manager).From(path+"/edit").Post(publication, nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(page).AssertOK()
	client.AssertDatabaseHas("notices", db.Values{"link": page, "level": "ssc", "published_at": now})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "exam.updated", "subject_id": exam.ID})

	client.ActingAs(&manager).From(path + "/edit").Delete(publication).AssertRedirectBackWithoutErrors()
	client.ActingAs(&student).Get(page).AssertNotFound()
	client.AssertDatabaseHas("notices", db.Values{"link": page, "published_at": nil})

	client.ActingAs(&manager).From(path+"/edit").Post(publication, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("notices", 1)
	client.ActingAs(&manager).Get(path+"/edit").AssertOK().
		AssertProp("exam.track.level.slug", "ssc").
		AssertProp("questions.0.subject_id", physics.ID)
}
