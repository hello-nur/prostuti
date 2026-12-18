package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func fairExam(t *testing.T, client *laraveltest.Client, start time.Time, count int, change db.Values) models.Exam {
	t.Helper()
	exam := liveExam(t, client, start, start.Add(time.Hour), count)
	if err := model.Update(client.Context(), &exam, change); err != nil {
		t.Fatal(err)
	}

	return exam
}

func sittingOrder(t *testing.T, client *laraveltest.Client, attemptID int64) ([]int64, [][]int64) {
	t.Helper()
	answers, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attemptID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	questions := make([]int64, len(answers))
	options := make([][]int64, len(answers))
	for i, a := range answers {
		questions[i] = a.QuestionID
		if a.OptionOrder != nil {
			options[i] = a.OptionOrder.V
		}
	}

	return questions, options
}

func TestShuffledExamsGiveEachStudentTheirOwnOrderButMarkTheSame(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(5 * time.Minute))
	exam := fairExam(t, client, start, 12, db.Values{"shuffle_questions": true, "shuffle_options": true})
	path := fmt.Sprintf("/exams/%d", exam.ID)

	first := client.Create(factories.Student)
	second := client.Create(factories.Student)
	client.ActingAs(&first).Post(path+"/sitting", nil)
	client.ActingAs(&second).Post(path+"/sitting", nil)
	a, b := latestAttempt(t, client, first.ID), latestAttempt(t, client, second.ID)

	qa, oa := sittingOrder(t, client, a.ID)
	qb, ob := sittingOrder(t, client, b.ID)
	if slices.Equal(qa, qb) && slices.EqualFunc(oa, ob, slices.Equal) {
		t.Fatal("two students got the same question and option order")
	}
	sortedA, sortedB := slices.Sorted(slices.Values(qa)), slices.Sorted(slices.Values(qb))
	if !slices.Equal(sortedA, sortedB) || len(oa[0]) != 4 {
		t.Fatal("both students must get the same questions, each with all four options")
	}

	// The sheet shows the questions and options in the student's own order.
	sheet := client.ActingAs(&first).Get(fmt.Sprintf("/tests/%d", a.ID)).AssertOK().AssertProp("questions.0.id", qa[0])
	for i, option := range oa[0] {
		sheet.AssertProp(fmt.Sprintf("questions.0.options.%d.id", i), option)
	}

	answerAll(t, client, &first, a, true)
	answerAll(t, client, &second, b, true)
	client.ActingAs(&first).Post(fmt.Sprintf("/tests/%d/submission", a.ID), nil)
	client.ActingAs(&second).Post(fmt.Sprintf("/tests/%d/submission", b.ID), nil)
	client.AssertDatabaseHas("attempts", db.Values{"id": a.ID, "correct": 12, "wrong": 0})
	client.AssertDatabaseHas("attempts", db.Values{"id": b.ID, "correct": 12, "wrong": 0})
}

func TestLateStudentsCannotBeginAfterTheEntryWindow(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	exam := fairExam(t, client, start, 3, db.Values{"entry_minutes": 10})
	path := fmt.Sprintf("/exams/%d", exam.ID)
	early := client.Create(factories.Student)
	late := client.Create(factories.Student)

	client.TravelTo(start.Add(9 * time.Minute))
	client.ActingAs(&early).Post(path+"/sitting", nil)
	client.AssertDatabaseHas("attempts", db.Values{"user_id": early.ID, "exam_id": exam.ID})

	client.TravelTo(start.Add(11 * time.Minute))
	client.ActingAs(&late).From(path).Post(path+"/sitting", nil).AssertRedirect(path)
	client.AssertDatabaseMissing("attempts", db.Values{"user_id": late.ID})
	// A student who already began goes back to their sitting.
	sitting := latestAttempt(t, client, early.ID)
	client.ActingAs(&early).Post(path+"/sitting", nil).AssertRedirect(fmt.Sprintf("/tests/%d", sitting.ID))

	token, err := actions.IssueToken(client.Context(), &late, "phone")
	if err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().WithToken(token).PostJSON(fmt.Sprintf("/api/v1/exams/%d/start", exam.ID), nil).
		AssertStatus(409).AssertJSONPath("code", "late_entry")
}

func TestASecondDeviceMustTakeOverAndEndsTheFirst(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(time.Minute))
	exam := fairExam(t, client, start, 3, db.Values{"one_device": true})
	student := client.Create(factories.Student)
	phone := tokenBrowser(t, client, &student)
	tablet := tokenBrowser(t, client, &student)
	startPath := fmt.Sprintf("/api/v1/exams/%d/start", exam.ID)

	phone.PostJSON(startPath, nil).AssertCreated()
	attemptID := latestAttempt(t, client, student.ID).ID
	order, _ := sittingOrder(t, client, attemptID)
	questionID := order[0]
	wrong, right := options(t, client, questionID)
	answer := fmt.Sprintf("/api/v1/attempts/%d/answers/%d", attemptID, questionID)

	tablet.PostJSON(startPath, nil).AssertStatus(409).AssertJSONPath("code", "other_device")
	tablet.PutJSON(answer, map[string]int64{"option_id": wrong}).AssertStatus(409).AssertJSONPath("code", "other_device")
	client.AssertDatabaseHas("attempt_answers", db.Values{"attempt_id": attemptID, "question_id": questionID, "option_id": nil})

	tablet.PostJSON(startPath, map[string]bool{"take_over": true}).AssertCreated().AssertJSONPath("attempt.id", float64(attemptID))
	phone.PutJSON(answer, map[string]int64{"option_id": wrong}).AssertStatus(409).AssertJSONPath("code", "other_device")
	phone.PostJSON(fmt.Sprintf("/api/v1/attempts/%d/submission", attemptID), nil).AssertStatus(409)
	tablet.PutJSON(answer, map[string]int64{"option_id": right}).AssertOK()
	client.AssertDatabaseCount("attempts", 1)

	// Without one-device, any device of the student may answer.
	free := fairExam(t, client, start, 2, db.Values{"title": "Open exam"})
	phone.PostJSON(fmt.Sprintf("/api/v1/exams/%d/start", free.ID), nil).AssertCreated()
	tablet.PostJSON(fmt.Sprintf("/api/v1/exams/%d/start", free.ID), nil).AssertCreated()
}

func TestExitsAreCountedAndShownToExamManagers(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(time.Minute))
	exam := fairExam(t, client, start, 3, db.Values{})
	student := client.Create(factories.Student)
	other := client.Create(factories.Student)
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	path := fmt.Sprintf("/exams/%d", exam.ID)

	client.ActingAs(&student).Post(path+"/sitting", nil)
	sitting := latestAttempt(t, client, student.ID)
	client.ActingAs(&student).From(fmt.Sprintf("/tests/%d", sitting.ID)).Post(fmt.Sprintf("/tests/%d/exits", sitting.ID), nil)
	phone := tokenBrowser(t, client, &student)
	phone.PostJSON(fmt.Sprintf("/api/v1/attempts/%d/exits", sitting.ID), nil).AssertNoContent()
	client.ActingAs(&other).Post(fmt.Sprintf("/tests/%d/exits", sitting.ID), nil).AssertNotFound()
	client.AssertDatabaseHas("attempts", db.Values{"id": sitting.ID, "exits": 2})

	client.ActingAs(&manager).Get(fmt.Sprintf("/admin/exams/%d/edit", exam.ID)).AssertOK().
		AssertProp("results.0.user_id", student.ID).
		AssertProp("results.0.exits", 2)

	// Leaving after the sitting is finished does not count.
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", sitting.ID), nil)
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/exits", sitting.ID), nil)
	client.AssertDatabaseHas("attempts", db.Values{"id": sitting.ID, "exits": 2})
}

func TestTheMeritListIsHiddenUntilPublishedAndThenFrozen(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(time.Minute))
	exam := fairExam(t, client, start, 3, db.Values{})
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	first := client.Create(factories.Student)
	second := client.Create(factories.Student)
	path := fmt.Sprintf("/exams/%d", exam.ID)
	merit := fmt.Sprintf("/admin/exams/%d/merit", exam.ID)

	for _, s := range []struct {
		user  *models.User
		right bool
	}{{&first, false}, {&second, true}} {
		client.ActingAs(s.user).Post(path+"/sitting", nil)
		sitting := latestAttempt(t, client, s.user.ID)
		answerAll(t, client, s.user, sitting, s.right)
		client.ActingAs(s.user).Post(fmt.Sprintf("/tests/%d/submission", sitting.ID), nil)
	}

	client.ActingAs(&manager).From("/admin/exams").Post(merit, nil).AssertRedirectBackWithErrors("merit")

	client.TravelTo(start.Add(2 * time.Hour))
	app := tokenBrowser(t, client, &first)
	app.GetJSON(fmt.Sprintf("/api/v1/exams/%d/leaderboard", exam.ID)).AssertOK().AssertJSONPath("open", false)
	client.ActingAs(&first).Get(path).AssertOK().AssertProp("ranks", nil)

	client.ActingAs(&manager).From("/admin/exams").Post(merit, nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "exam.merit_published", "subject_id": exam.ID})
	client.AssertDatabaseCount("exam_merits", 2)
	app.GetJSON(fmt.Sprintf("/api/v1/exams/%d/leaderboard", exam.ID)).AssertOK().
		AssertJSONPath("open", true).
		AssertJSONPath("ranks.0.user_id", float64(second.ID)).
		AssertJSONPath("mine.rank", float64(2))

	// Published means frozen: a later change to a sitting does not move the list, and it cannot be published again.
	if _, err := db.Exec(client.Context(), "update attempts set score = 100 where user_id = ?", first.ID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&first).Get(path).AssertOK().AssertProp("ranks.0.user_id", second.ID).AssertProp("mine.rank", 2)
	client.ActingAs(&manager).From("/admin/exams").Post(merit, nil).AssertRedirectBackWithErrors("merit")
}

func TestExamManagersSetFairPlayOnTheExamForm(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.WithRole(models.ExamManagerRole, models.Scope{}))
	client.ActingAs(&manager).Post("/admin/exams", url.Values{
		"title": {"Fair exam"}, "kind": {"live"}, "duration_minutes": {"20"},
		"starts_at": {"2026-12-20T10:00"}, "ends_at": {"2026-12-20T11:00"},
		"shuffle_questions": {"true"}, "shuffle_options": {"true"}, "entry_minutes": {"15"}, "one_device": {"true"},
	})
	exam := examNamed(t, client, "Fair exam")
	if !exam.ShuffleQuestions || !exam.ShuffleOptions || !exam.OneDevice || exam.EntryMinutes == nil || *exam.EntryMinutes != 15 {
		t.Fatalf("want every fair-play setting saved, got %+v", exam)
	}

	path := fmt.Sprintf("/admin/exams/%d", exam.ID)
	client.ActingAs(&manager).From(path+"/edit").Put(path, url.Values{
		"title": {"Fair exam"}, "kind": {"live"}, "duration_minutes": {"20"}, "status": {"draft"},
		"starts_at": {"2026-12-20T10:00"}, "ends_at": {"2026-12-20T11:00"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("exams", db.Values{"id": exam.ID, "shuffle_questions": false, "one_device": false, "entry_minutes": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "exam.updated", "subject_id": exam.ID})
}

func tokenBrowser(t *testing.T, client *laraveltest.Client, user *models.User) *laraveltest.Client {
	t.Helper()
	token, err := actions.IssueToken(client.Context(), user, "phone")
	if err != nil {
		t.Fatal(err)
	}

	return client.NewBrowser().WithToken(token)
}
