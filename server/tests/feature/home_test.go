package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/handlers/trials"
	"app/look"
	"app/models"
	"app/settings"
	"app/tests"
)

type tryRound struct {
	Questions []trials.Question `json:"questions"`
	State     trials.State      `json:"state"`
}

func startRound(t *testing.T, client *laraveltest.Client, query string) tryRound {
	t.Helper()

	return client.Get("/try?" + query).AssertOK().JSON[tryRound]()
}

// finishRound answers every question, the first ones right and the rest wrong.
func finishRound(t *testing.T, client *laraveltest.Client, round tryRound, right int) trials.State {
	t.Helper()
	answers := []actions.TrialAnswer{}
	for i, q := range round.Questions {
		pick := q.Correct
		if i >= right {
			pick = (q.Correct + 1) % len(q.Options)
		}
		answers = append(answers, actions.TrialAnswer{QuestionID: q.ID, OptionID: q.Options[pick].ID})
	}

	return client.PostJSON("/try", map[string]any{"answers": answers}).AssertOK().JSON[tryRound]().State
}

func TestTheFrontPageCountsTheBankAndOffersRealQuestions(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/").AssertOK().AssertInertia("Home").AssertProp("chosen", "ssc")
	if got := res.Prop[int]("stats.questions"); got == 0 {
		t.Fatal("the front page counted no published questions")
	}
	if len(res.Prop[[]any]("classes")) == 0 {
		t.Fatal("the front page offered no classes")
	}
	questions := res.Prop[[]trials.Question]("questions")
	if len(questions) != 5 {
		t.Fatalf("got %d questions to try, want 5", len(questions))
	}
	for _, q := range questions {
		if q.Explanation == "" || len(q.Options) < 2 {
			t.Fatalf("a question is missing its explanation or options: %v", q)
		}
	}
}

// The links must lead somewhere: admins can close each of these pages.
func TestTheFrontPageLinksToThePagesOpenWithoutAnAccount(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	if err := seeders.Guides(ctx); err != nil {
		t.Fatal(err)
	}
	words := func() string {
		_, first, _ := strings.Cut(client.NewBrowser().Get("/").AssertOK().Body, `<main`)
		first, _, _ = strings.Cut(first, `</main>`)

		return first
	}

	client.Get("/").AssertOK().AssertProp("open.papers", true).AssertProp("open.medical", true).AssertProp("open.jobs", true)
	for _, path := range []string{"/past-papers", "/guides/medical", "/jobs", "/guides"} {
		if !strings.Contains(words(), `href="`+path+`"`) {
			t.Errorf("the first HTML does not link to %s", path)
		}
		client.Get(path).AssertOK()
	}

	if _, err := db.Table("guides").WhereEq("slug", "medical").Update(ctx, db.Values{"published": false}); err != nil {
		t.Fatal(err)
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Public.Papers.On, cfg.Public.Circulars.On = false, false
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertOK().AssertProp("open.papers", false).AssertProp("open.medical", false).AssertProp("open.jobs", false)
	if first := words(); strings.Contains(first, "/past-papers") || strings.Contains(first, "/guides/medical") || strings.Contains(first, `"/jobs"`) {
		t.Error("the first HTML links to a closed page")
	}
}

func TestSignedInStudentsCanOpenTheFrontPage(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)

	client.ActingAs(&student).Get("/").AssertOK().AssertInertia("Home")
}

// The picture is the largest thing on the screen, so the browser must ask for the right one, and only that, before the
// scripts.
func TestTheFrontPageAsksForItsPictureFirst(t *testing.T) {
	client := tests.New(t)

	page := client.Get("/").AssertOK()
	picture := strings.Index(page.Body, `<link rel="preload" as="image" href="/images/home/desk/tall-day.webp" media="(max-width: 63.99rem) and (prefers-color-scheme: light)"`)
	if script := strings.Index(page.Body, "resources/js/app.tsx"); picture < 0 || script >= 0 && script < picture {
		t.Error("the picture is not asked for before the scripts")
	}
	page.AssertSee("tall-night.webp\" media=\"(max-width: 63.99rem) and (prefers-color-scheme: dark)")

	student := client.Create(factories.Student, func(u *models.User) { u.Theme = new(look.Dark) })
	client.ActingAs(&student).Get("/").AssertOK().
		AssertSee(`href="/images/home/desk/tall-night.webp" media="(max-width: 63.99rem)"`).AssertDontSee(`tall-day.webp`)
	client.ActingAs(&student).Get("/help").AssertOK().AssertDontSee(`as="image"`)
}

// Rounds come from a sample that is some minutes old.
func TestAQuestionTakenDownLeavesTheRoundsAtOnce(t *testing.T) {
	client := tests.New(t)
	if got := len(startRound(t, client, "class=ssc&mode=quick").Questions); got != 5 {
		t.Fatalf("got %d questions, want 5", got)
	}
	if _, err := db.Table("questions").Update(client.Context(), db.Values{"status": models.Draft}); err != nil {
		t.Fatal(err)
	}
	if got := len(startRound(t, client, "class=ssc&mode=quick").Questions); got != 0 {
		t.Errorf("got %d questions that were taken down", got)
	}
}

func TestVisitorsPlayAFewRoundsADay(t *testing.T) {
	client := tests.New(t)

	round := startRound(t, client, "class=ssc&mode=quick")
	if len(round.Questions) != 5 || round.State.Left != 3 {
		t.Fatalf("got %d questions and %d rounds", len(round.Questions), round.State.Left)
	}
	if state := finishRound(t, client, round, 3); state.Left != 2 || state.Right != 3 || state.Answered != 5 {
		t.Fatalf("got %+v after the first round", state)
	}
	if sprint := startRound(t, client, "class=ssc&mode=sprint"); len(sprint.Questions) != 10 {
		t.Fatalf("got %d questions for a sprint", len(sprint.Questions))
	}
	finishRound(t, client, startRound(t, client, "class=ssc"), 0)
	finishRound(t, client, startRound(t, client, "class=ssc"), 0)
	if over := startRound(t, client, "class=ssc"); over.State.Left != 0 || len(over.Questions) != 0 {
		t.Fatalf("got a fourth round: %+v", over.State)
	}
	// An answer sent after the limit is not kept.
	if state := finishRound(t, client, round, 5); state.Right != 3 {
		t.Fatalf("got %d right answers after the limit", state.Right)
	}
	client.Get("/try?class=no-such-class").AssertNotFound()
}

func TestAVisitorsAnswersMoveIntoTheirNewAccount(t *testing.T) {
	client := tests.New(t)
	finishRound(t, client, startRound(t, client, "class=ssc"), 3)

	client.Get("/register").AssertOK().AssertProp("waiting", 3)
	client.Post("/register", url.Values{"name": {"Rahim Uddin"}, "phone": {"01712345678"}, "password": {"long-enough-1"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("attempts", db.Values{"mode": "practice", "total": 5, "correct": 3, "wrong": 2})
	client.AssertDatabaseCount("attempts", 1)
	xp, err := db.SelectOne[int](client.Context(), `select cast(sum(points) as integer) from xp_events where kind = 'correct'`)
	if err != nil {
		t.Fatal(err)
	}
	if want := 3 * settings.DefaultStudy().XPCorrect; xp != want {
		t.Fatalf("got %d XP, want %d", xp, want)
	}
}

func TestAnswersFromTheFrontPageDoNotEnterAnAccountInUse(t *testing.T) {
	client := tests.New(t)
	student := client.Create(factories.Student)
	finishRound(t, client, startRound(t, client, "class=ssc"), 5)

	client.Post("/login", url.Values{"login": {*student.Email}, "password": {"password"}}).AssertRedirect("/dashboard")
	client.AssertDatabaseCount("attempts", 0)
}

func TestAdminsSetOrStopPracticeWithoutAnAccount(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.SuperAdmin)
	form := func(on, rounds string) url.Values {
		values := url.Values{
			"trial[on]": {on}, "trial[rounds]": {rounds}, "trial[questions]": {"4"}, "trial[sprint_questions]": {"8"}, "trial[sprint_seconds]": {"45"},
		}
		for _, page := range []string{"learn", "routines", "circulars"} {
			values.Set(page+"[on]", "true")
			values.Set(page+"[title]", "Title")
			values.Set(page+"[description]", "Description")
		}

		return values
	}
	page := "/admin/public-pages"
	client.ActingAs(&admin).From(page).Put(page, form("true", "0")).AssertRedirectBackWithErrors("trial.rounds")
	client.ActingAs(&admin).From(page).Put(page, form("true", "1")).AssertRedirectBackWithoutErrors()
	if round := startRound(t, client, "class=ssc"); len(round.Questions) != 4 || round.State.Left != 1 {
		t.Fatalf("got %d questions and %d rounds", len(round.Questions), round.State.Left)
	}
	client.ActingAs(&admin).From(page).Put(page, form("false", "1")).AssertRedirectBackWithoutErrors()
	client.Get("/try?class=ssc").AssertNotFound()
	client.PostJSON("/try", map[string]any{"answers": []actions.TrialAnswer{{QuestionID: 1, OptionID: 1}}}).AssertNotFound()
	if left := client.Get("/").AssertOK().Prop[[]any]("questions"); len(left) != 0 {
		t.Fatal("the front page still offers questions")
	}
}
