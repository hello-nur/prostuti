package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWrongAnswersComeBackAfterGrowingGaps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	fillSubject(t, client, "ssc_phy", 1)
	student := client.Create(factories.Student)
	q, err := actions.PublishedMCQs().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	item := func() models.ReviewItem {
		t.Helper()
		it, err := model.Query[models.ReviewItem]().WhereEq("user_id", student.ID).WhereEq("question_id", q.ID).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return it
	}
	answer := func(on time.Time, correct bool) bool {
		t.Helper()
		reviewed, err := actions.Reviewed(ctx, student.ID, q.ID, correct, on)
		if err != nil {
			t.Fatal(err)
		}
		return reviewed
	}

	answer(day, false)
	if it := item(); it.Step != 1 || !it.DueOn.Equal(day.AddDate(0, 0, 1)) {
		t.Fatalf("want step 1 due the next day, got %+v", it)
	}
	if answer(day, true) {
		t.Fatal("a right answer before the item is due is not a review")
	}

	// Right on each due day: gaps of 3, 7 and 21 days, then learnt.
	on := day.AddDate(0, 0, 1)
	for step, gap := range []int{3, 7, 21} {
		if !answer(on, true) {
			t.Fatalf("want a review on %s", on.Format(time.DateOnly))
		}
		on = on.AddDate(0, 0, gap)
		if it := item(); it.Step != step+2 || !it.DueOn.Equal(on) {
			t.Fatalf("want step %d due %s, got %+v", step+2, on.Format(time.DateOnly), it)
		}
	}
	answer(on, true)
	if it := item(); it.DoneAt == nil {
		t.Fatalf("want the item learnt after the last step, got %+v", it)
	}
	if got := xpTotal(t, client, student.ID, models.XPReview); got != 4*3 {
		t.Fatalf("want 3 XP for each of 4 reviews, got %d", got)
	}

	// Wrong again starts over.
	answer(on.AddDate(0, 0, 5), false)
	if it := item(); it.Step != 1 || it.DoneAt != nil {
		t.Fatalf("want the item back at step 1, got %+v", it)
	}
}

func TestMockAndExamMistakesAreScheduledAndListedWhenDue(t *testing.T) {
	client := tests.New(t)
	start := time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	client.TravelTo(start.Add(-time.Hour))
	fillSubject(t, client, "ssc_che", 20)
	student := client.Create(factories.Student)
	chem := subject(t, client, "ssc_che")

	client.ActingAs(&student).Post("/tests", url.Values{"mode": {"mock"}, "subject_ids[0]": {id(chem.ID)}, "count": {"5"}, "minutes": {"10"}})
	mock := latestAttempt(t, client, student.ID)
	answerAll(t, client, &student, mock, false)
	if n, _ := model.Query[models.ReviewItem]().WhereEq("user_id", student.ID).Count(client.Context()); n != 0 {
		t.Fatalf("mock answers count only once it is submitted, got %d items", n)
	}
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", mock.ID), nil)
	client.AssertDatabaseCount("review_items", 5)
	client.AssertDatabaseHas("review_items", db.Values{"user_id": student.ID, "step": 1, "due_on": time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)})

	// An exam that runs for three days: its mistakes count from the day it ends.
	exam := liveExam(t, client, start, start.Add(72*time.Hour), 5)
	client.TravelTo(start.Add(time.Minute))
	path := fmt.Sprintf("/exams/%d", exam.ID)
	client.ActingAs(&student).Post(path+"/sitting", nil)
	sitting := latestAttempt(t, client, student.ID)
	answerAll(t, client, &student, sitting, false)
	client.ActingAs(&student).Post(fmt.Sprintf("/tests/%d/submission", sitting.ID), nil)
	examDue, err := db.Select[int](client.Context(), `select cast(count(*) as integer) from review_items ri join exam_questions eq on eq.question_id = ri.question_id
		where ri.user_id = ? and eq.exam_id = ? and ri.due_on = ?`, student.ID, exam.ID, time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if examDue[0] != 5 {
		t.Fatalf("want the exam's 5 mistakes due the day after it ends, got %d", examDue[0])
	}

	client.ActingAs(&student).Get("/mistakes").AssertOK().AssertInertia("Mistakes").AssertProp("due", []any{})
	client.TravelTo(start.Add(24 * time.Hour))
	client.ActingAs(&student).Get("/mistakes").AssertOK().AssertProp("due.4.step", 1).AssertProp("upcoming.0.day", "2026-12-24")
	client.ActingAs(&student).Get("/dashboard").AssertOK().AssertProp("due", 5)

	client.ActingAs(&student).Post("/mistakes", nil)
	review := latestAttempt(t, client, student.ID)
	if review.Mode != models.Practice || review.Total != 5 {
		t.Fatalf("want a 5-question review set, got %s with %d", review.Mode, review.Total)
	}
	answerAll(t, client, &student, review, true)
	client.AssertDatabaseHas("review_items", db.Values{"user_id": student.ID, "step": 2, "due_on": time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)})
	if got := xpTotal(t, client, student.ID, models.XPReview); got != 15 {
		t.Fatalf("want 3 XP for each of 5 reviews, got %d", got)
	}
}

func TestAdminsSetTheReviewGaps(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	form := url.Values{
		"daily_count": {"10"}, "review_share": {"50"}, "xp_correct": {"2"}, "xp_review": {"3"},
		"xp_daily": {"20"}, "xp_mock": {"30"}, "freeze_after": {"7"}, "max_freezes": {"1"}, "practised_after": {"10"}, "strong_score": {"70"},
		"mastered_score": {"80"}, "mastery_answers": {"10"}, "mastery_days": {"2"}, "decay_after_days": {"21"}, "decay_per_week": {"5"}, "xp_level": {"15"},
		"review_steps[0]": {"2"}, "review_steps[1]": {"1"},
	}
	client.ActingAs(&admin).From("/admin/study-settings").Put("/admin/study-settings", form).AssertRedirectBackWithErrors("review_steps")
	form.Set("review_steps[1]", "5")
	client.ActingAs(&admin).From("/admin/study-settings").Put("/admin/study-settings", form).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/study-settings").AssertProp("study.review_steps", []any{float64(2), float64(5)})

	student := client.Create(factories.Student)
	tokenBrowser(t, client, &student).GetJSON("/api/v1/daily").AssertOK().AssertJSONPath("review_steps.1", 5)
}
