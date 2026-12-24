package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStudentsSignUpWithGoogleAndPickTheirExam(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID: "g-1", Name: "Rahim Uddin", Email: "rahim@example.com", EmailVerified: true,
	})

	google.Get("/auth/google/callback").AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"email": "rahim@example.com", "provider_id": "g-1", "role": "student"})

	client.Get("/dashboard").AssertRedirect("/profile/class")
	client.Get("/profile").AssertRedirect("/profile/class")
	client.Get("/profile/class").AssertOK().AssertInertia("Profile/Class")

	client.From("/profile/class").Put("/profile/class", url.Values{"track": {"nope"}}).AssertRedirectBackWithErrors("track")
	client.Put("/profile/class", url.Values{"track": {"hsc-science"}}).AssertRedirect("/placement")
	client.Put("/profile", url.Values{"name": {"Rahim"}, "district": {"Dhaka"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"email": "rahim@example.com", "name": "Rahim"})
	client.AssertDatabaseHas("students", db.Values{"level": "hsc", "track": "hsc-science", "district": "Dhaka"})

	client.Get("/dashboard").AssertOK().
		AssertInertia("Dashboard").
		AssertProp("track.slug", "hsc-science").
		AssertProp("subjects.0.slug", "hsc_ban1").AssertProp("subjects.5.slug", "hsc_phy")
}

func TestOwnerEmailsBecomeAdmins(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID: "g-owner", Name: "Owner", Email: "owner@prostuti.test", EmailVerified: true,
	})

	google.Get("/auth/google/callback").AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"email": "owner@prostuti.test", "role": "admin"})
}

func TestBlockedUsersCannotSignIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Student, func(u *models.User) {
		u.Email = new("blocked@example.com")
		u.BlockedAt = new(time.Now())
	})
	google := client.FakeSocial(social.Google, &social.Profile{ID: "g-b", Email: *user.Email, EmailVerified: true})

	google.Get("/auth/google/callback").AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/").AssertOK().AssertInertia("Home")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("devLogin", false)
}

func TestPracticeRevealsEachAnswerAfterItIsGiven(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Student)
	physics := subject(t, client, "ssc_phy")

	res := client.ActingAs(&user).Post("/tests", url.Values{
		"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"},
	})
	attempt := latestAttempt(t, client, user.ID)
	res.AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))

	page := client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK().AssertInertia("Attempts/Show")
	page.AssertPropMissing("questions.0.options.0.is_correct").AssertPropMissing("questions.0.explanation")

	first := page.Prop[int64]("questions.0.id")
	wrong, right := options(t, client, first)

	client.ActingAs(&user).Put(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, first), url.Values{"option_id": {id(wrong)}}).
		AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))
	client.ActingAs(&user).From(fmt.Sprintf("/tests/%d", attempt.ID)).Put(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, first), url.Values{"option_id": {id(right)}}).
		AssertRedirectBackWithErrors("option_id")

	client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID)).
		AssertProp("questions.0.is_correct", false).
		AssertProp("questions.0.chosen", wrong).
		AssertPropMissing("questions.1.is_correct")

	client.AssertDatabaseHas("attempts", db.Values{"id": attempt.ID, "wrong": 1, "correct": 0})
	client.AssertDatabaseHas("questions", db.Values{"id": first, "answered_count": 1, "correct_count": 0})
}

func TestMockTestsHideKeysUntilSubmittedAndUseNegativeMarking(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Student)
	chemistry := subject(t, client, "ssc_che")

	client.ActingAs(&user).Post("/tests", url.Values{
		"mode": {"mock"}, "subject_ids[0]": {id(chemistry.ID)}, "count": {"10"}, "minutes": {"10"}, "negative": {"true"},
	})
	attempt := latestAttempt(t, client, user.ID)
	if attempt.NegativeMark != 0.25 || attempt.DeadlineAt == nil {
		t.Fatalf("want 0.25 negative mark and a deadline, got %v %v", attempt.NegativeMark, attempt.DeadlineAt)
	}

	page := client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID))
	q1, q2, q3 := page.Prop[int64]("questions.0.id"), page.Prop[int64]("questions.1.id"), page.Prop[int64]("questions.2.id")
	_, right1 := options(t, client, q1)
	wrong2, _ := options(t, client, q2)
	wrong3, right3 := options(t, client, q3)

	answer := func(q, o int64) {
		client.ActingAs(&user).Put(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, q), url.Values{"option_id": {id(o)}})
	}
	answer(q1, right1)
	answer(q2, wrong2)
	answer(q3, wrong3)
	answer(q3, right3)

	client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID)).
		AssertPropMissing("questions.0.is_correct").
		AssertProp("questions.2.chosen", right3)

	client.ActingAs(&user).Post(fmt.Sprintf("/tests/%d/submission", attempt.ID), nil).AssertRedirect(fmt.Sprintf("/tests/%d", attempt.ID))
	client.AssertDatabaseHas("attempts", db.Values{"id": attempt.ID, "correct": 2, "wrong": 1, "score": 1.75})

	client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID)).
		AssertProp("questions.0.is_correct", true).
		AssertProp("questions.1.is_correct", false)

	client.ActingAs(&user).Put(fmt.Sprintf("/tests/%d/answers/%d", attempt.ID, q2), url.Values{"option_id": {id(wrong2)}})
	client.AssertDatabaseHas("attempts", db.Values{"id": attempt.ID, "wrong": 1})
}

func TestExpiredMockTestsAreSubmittedAutomatically(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Student)
	physics := subject(t, client, "ssc_phy")

	client.ActingAs(&user).Post("/tests", url.Values{"mode": {"mock"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"}, "minutes": {"5"}})
	attempt := latestAttempt(t, client, user.ID)

	client.Travel(6 * time.Minute)
	client.ActingAs(&user).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertOK()

	finished, err := model.Find[models.Attempt](client.Context(), attempt.ID)
	if err != nil || finished.SubmittedAt == nil {
		t.Fatalf("want the expired attempt submitted, got %v %v", finished.SubmittedAt, err)
	}
}

func TestStudentsCannotSeeOtherStudentsTests(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.Student)
	other := client.Create(factories.Student)
	physics := subject(t, client, "ssc_phy")

	client.ActingAs(&owner).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(physics.ID)}, "count": {"5"}})
	attempt := latestAttempt(t, client, owner.ID)

	client.ActingAs(&other).Get(fmt.Sprintf("/tests/%d", attempt.ID)).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/tests/%d/submission", attempt.ID), nil).AssertNotFound()
}

func TestTestsNeedValidSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.Student)

	client.ActingAs(&user).From("/tests/new").Post("/tests", url.Values{"mode": {"mock"}, "subject_ids[0]": {"999999"}, "count": {"2"}}).
		AssertRedirectBackWithErrors("subject_ids.0", "count", "minutes")
}

func TestThreeReportsHideAQuestion(t *testing.T) {
	client := tests.New(t)
	question, err := model.Query[models.Question]().WhereEq("status", models.Published).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for range 3 {
		user := client.Create(factories.Student)
		client.ActingAs(&user).From("/dashboard").Post("/reports", url.Values{"question_id": {id(question.ID)}, "reason": {"wrong_answer"}}).
			AssertRedirectBackWithoutErrors()
	}

	client.AssertDatabaseCount("reports", 3)
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "status": "hidden", "report_count": 3})
}

func subject(t *testing.T, client interface{ Context() context.Context }, slug string) models.Subject {
	t.Helper()
	s, err := model.Query[models.Subject]().WhereEq("slug", slug).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func latestAttempt(t *testing.T, client interface{ Context() context.Context }, userID int64) models.Attempt {
	t.Helper()
	a, err := model.Query[models.Attempt]().WhereEq("user_id", userID).Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return a
}

func options(t *testing.T, client interface{ Context() context.Context }, questionID int64) (wrong, right int64) {
	t.Helper()
	opts, err := model.Query[models.QuestionOption]().WhereEq("question_id", questionID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range opts {
		if o.IsCorrect {
			right = o.ID
		} else if wrong == 0 {
			wrong = o.ID
		}
	}

	return wrong, right
}

func id(n int64) string {
	return strconv.FormatInt(n, 10)
}
