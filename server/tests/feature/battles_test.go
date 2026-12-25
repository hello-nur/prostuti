package feature_test

import (
	"fmt"
	"net/url"
	"slices"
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
	"app/settings"
	"app/tests"
)

func openBattle(t *testing.T, client *laraveltest.Client, host *models.User) models.Battle {
	t.Helper()
	chemistry := subject(t, client, "ssc_che")
	client.ActingAs(host).Post("/battles", url.Values{"subject_id": {id(chemistry.ID)}})
	battle, err := model.Query[models.Battle]().WhereEq("host_id", host.ID).Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return battle
}

func battlePath(b models.Battle, rest string) string { return fmt.Sprintf("/battles/%d%s", b.ID, rest) }

func TestABattleGivesEveryPlayerTheSameQuestionsAtTheSameTime(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	host := client.Create(factories.Student)
	guest := client.Create(factories.Student)
	stranger := client.Create(factories.Student)
	battle := openBattle(t, client, &host)

	client.ActingAs(&stranger).Get(battlePath(battle, "")).AssertNotFound()
	client.ActingAs(&host).From(battlePath(battle, "")).Post(battlePath(battle, "/start"), nil).AssertRedirectBackWithErrors("battle")
	client.ActingAs(&guest).From("/battles").Post("/battle-players", url.Values{"code": {"NOPE99"}}).AssertRedirectBackWithErrors("battle")
	client.ActingAs(&guest).Post("/battle-players", url.Values{"code": {strings.ToLower(battle.Code)}}).AssertRedirect(battlePath(battle, ""))
	client.ActingAs(&guest).Post(battlePath(battle, "/start"), nil).AssertNotFound()
	client.ActingAs(&host).From(battlePath(battle, "")).Post(battlePath(battle, "/start"), nil).AssertRedirectBackWithoutErrors()

	// Nobody opens the questions during the countdown, and nobody joins after it began.
	client.ActingAs(&guest).From(battlePath(battle, "")).Post(battlePath(battle, "/attempt"), nil).AssertRedirectBackWithErrors("battle")
	client.ActingAs(&stranger).From("/battles").Post("/battle-players", url.Values{"code": {battle.Code}}).AssertRedirectBackWithErrors("battle")
	client.ActingAs(&guest).Get(battlePath(battle, "")).AssertOK().AssertInertia("Battles/Show").AssertProp("battle.stage", "countdown")

	client.Travel(actions.BattleCountdown)
	client.ActingAs(&host).Post(battlePath(battle, "/attempt"), nil)
	client.Travel(20 * time.Second)
	client.ActingAs(&guest).Post(battlePath(battle, "/attempt"), nil)
	mine, theirs := latestAttempt(t, client, host.ID), latestAttempt(t, client, guest.ID)
	if mine.Mode != models.BattleMode || mine.Total != 10 || !slices.Equal(questionOrder(t, client, mine.ID), questionOrder(t, client, theirs.ID)) {
		t.Fatalf("want the same 10 questions, got %+v", mine)
	}
	if theirs.DeadlineAt == nil || !mine.DeadlineAt.Equal(*theirs.DeadlineAt) {
		t.Fatal("want one deadline for everyone, however late a player opened the sheet")
	}

	answerAll(t, client, &host, mine, true)
	client.ActingAs(&host).Get(fmt.Sprintf("/tests/%d", mine.ID)).AssertOK().AssertPropMissing("questions.0.options.0.is_correct").AssertProp("battle", battle.ID)
	client.ActingAs(&host).Post(fmt.Sprintf("/tests/%d/submission", mine.ID), nil).AssertRedirect(battlePath(battle, ""))
	client.ActingAs(&host).Get(battlePath(battle, "")).AssertProp("battle.stage", "playing").AssertProp("battle.finished", true).
		AssertProp("battle.players.0.correct", nil)

	// The guest is cut off: the sheet is handed in for them when the time is over.
	client.Travel(5 * time.Minute)
	client.ActingAs(&guest).Get(battlePath(battle, "")).AssertProp("battle.stage", "done").
		AssertProp("battle.players.0.user_id", host.ID).AssertProp("battle.players.0.rank", 1).AssertProp("battle.players.0.correct", 10).
		AssertProp("battle.players.1.rank", 2).AssertProp("battle.together", 10)
	client.ActingAs(&host).Get("/battles").AssertOK().AssertInertia("Battles/Index").AssertProp("past.0.id", battle.ID)
	client.ActingAs(&guest).From("/battles").Post(fmt.Sprintf("/users/%d/reports", host.ID), url.Values{"place": {"battle"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&stranger).Post(fmt.Sprintf("/users/%d/reports", host.ID), nil).AssertNotFound()
}

func TestABattleInvitesFriendsAndOnlyStrangersWhoSaidTheyAreReady(t *testing.T) {
	client := tests.New(t)
	host := client.Create(factories.Student)
	friend := client.Create(factories.Student)
	ready := client.Create(factories.Student)
	quiet := client.Create(factories.Student)
	reporter := client.Create(factories.Student)
	older := client.Create(studentOf("hsc", "hsc-science"))
	makeFriends(t, client, &host, &friend)
	for _, u := range []*models.User{&ready, &reporter, &older} {
		client.ActingAs(u).From("/battles").Put("/battle-readiness", url.Values{"ready": {"1"}}).AssertRedirectBackWithoutErrors()
	}
	if err := actions.ReportUser(client.Context(), reporter.ID, &host, "", "battle"); err != nil {
		t.Fatal(err)
	}
	battle := openBattle(t, client, &host)
	invite := func(u models.User) *webtest.Response {
		return client.ActingAs(&host).From(battlePath(battle, "")).Post(battlePath(battle, "/invites"), url.Values{"user_id": {id(u.ID)}})
	}

	page := client.ActingAs(&host).Get(battlePath(battle, "")).AssertOK()
	if n, m := len(page.Prop[[]actions.BattleStudent]("battle.friends")), len(page.Prop[[]actions.BattleStudent]("battle.others")); n != 1 || m != 1 {
		t.Fatalf("want one friend and one ready student to invite, got %d and %d", n, m)
	}
	page.AssertProp("battle.others.0.user_id", ready.ID).
		AssertPropMissing("battle.others.0.phone")
	for _, u := range []models.User{quiet, reporter, older} {
		invite(u).AssertRedirectBackWithErrors("battle")
	}
	invite(friend).AssertRedirectBackWithoutErrors()
	invite(ready).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": ready.ID, "title_en": "Join a quiz battle"})
	client.ActingAs(&ready).Get("/battles").AssertProp("invites.0.id", battle.ID)

	// Someone who said no is not asked again, and a student who stopped being ready is not shown.
	client.ActingAs(&ready).Delete(battlePath(battle, "")).AssertRedirect("/battles")
	invite(ready)
	client.AssertDatabaseHas("battle_players", db.Values{"battle_id": battle.ID, "user_id": ready.ID, "status": "declined"})
	client.ActingAs(&older).From("/battles").Put("/battle-readiness", url.Values{"ready": {"0"}})
	client.AssertDatabaseHas("students", db.Values{"user_id": older.ID, "battle_ready_until": nil})

	// When the host leaves, the battle closes for the friend too.
	client.ActingAs(&host).Delete(battlePath(battle, "")).AssertRedirect("/battles")
	client.ActingAs(&friend).From("/battles").Post("/battle-players", url.Values{"code": {battle.Code}}).AssertRedirectBackWithErrors("battle")
}

func TestClassOneToFiveStudentsBattleOnlyWithFriends(t *testing.T) {
	client := tests.New(t)
	child := client.Create(studentOf("primary", "class-5"))
	friend := client.Create(studentOf("primary", "class-5"))
	other := client.Create(studentOf("primary", "class-5"))
	teen := client.Create(factories.Student)
	makeFriends(t, client, &child, &friend)
	battle, err := actions.CreateBattle(client.Context(), &child, subject(t, client, "c5_math").ID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&other).From("/battles").Put("/battle-readiness", url.Values{"ready": {"1"}}).AssertRedirectBackWithErrors("battle")
	for _, u := range []*models.User{&other, &teen} {
		client.ActingAs(u).From("/battles").Post("/battle-players", url.Values{"code": {battle.Code}}).AssertRedirectBackWithErrors("battle")
	}
	client.ActingAs(&friend).Post("/battle-players", url.Values{"code": {battle.Code}}).AssertRedirect(battlePath(*battle, ""))
	client.ActingAs(&child).Get("/battles").AssertProp("open_invites", false)
}

func TestStaffSetTheBattleRules(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	student := client.Create(factories.Student)
	rules := url.Values{"on": {"1"}, "open_invites": {"0"}, "per_day": {"1"}, "max_players": {"2"}, "questions": {"5"}, "seconds_per_question": {"20"}}

	client.ActingAs(&support).Put("/admin/battles", rules).AssertForbidden()
	client.ActingAs(&admin).From("/admin/study-groups").Put("/admin/battles", url.Values{"max_players": {"99"}, "questions": {"5"}, "seconds_per_question": {"20"}}).AssertRedirectBackWithErrors("max_players")
	client.ActingAs(&admin).From("/admin/study-groups").Put("/admin/battles", rules).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.battles_updated", "user_id": admin.ID})

	battle := openBattle(t, client, &student)
	if battle.MaxPlayers != 2 || battle.Seconds != 100 {
		t.Fatalf("want the saved rules, got %+v", battle)
	}
	for i, full := range []bool{false, true} {
		guest := client.Create(factories.Student)
		res := client.ActingAs(&guest).From("/battles").Post("/battle-players", url.Values{"code": {battle.Code}})
		if full {
			res.AssertRedirectBackWithErrors("battle")
		} else if res.AssertRedirect(battlePath(battle, "")); i > 0 {
			t.Fatal("want one free seat")
		}
	}
	again := url.Values{"subject_id": {id(battle.SubjectID)}}
	client.ActingAs(&student).From("/battles").Post("/battles", again).AssertRedirectBackWithErrors("battle")

	cfg, _ := settings.Get(ctx)
	cfg.Battles.On = false
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	other := client.Create(factories.Student)
	client.ActingAs(&other).From("/battles").Post("/battles", again).AssertRedirectBackWithErrors("battle")
}

func TestTheAppPlaysBattles(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	host := client.Create(factories.Student)
	guest := client.Create(factories.Student)
	client.GetJSON("/api/v1/battles").AssertUnauthorized()
	app, other := tokenBrowser(t, client, &host), tokenBrowser(t, client, &guest)

	chemistry := subject(t, client, "ssc_che")
	app.PostJSON("/api/v1/battles", map[string]any{"subject_id": 0}).AssertUnprocessable()
	app.PostJSON("/api/v1/battles", map[string]any{"subject_id": chemistry.ID}).AssertCreated()
	battle, err := model.Query[models.Battle]().WhereEq("host_id", host.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/battles/%d", battle.ID)
	other.PutJSON("/api/v1/me/battle-ready", map[string]bool{"ready": true}).AssertNoContent()
	app.PostJSON(path+"/invites", map[string]int64{"user_id": guest.ID}).AssertNoContent()
	other.GetJSON("/api/v1/battles").AssertOK().AssertJSONPath("invites.0.id", battle.ID).AssertJSONPath("invites.0.code", battle.Code)
	other.PostJSON("/api/v1/battles/join", map[string]string{"code": battle.Code}).AssertOK()
	app.PostJSON(path+"/start", nil).AssertNoContent()
	client.Travel(actions.BattleCountdown)
	other.PostJSON(path+"/attempt", nil).AssertOK().AssertJSONPath("attempt.mode", "battle").AssertJSONCount("questions", 10)
	app.GetJSON(path).AssertOK().AssertJSONPath("battle.stage", "playing")
}

func studentOf(level, track string) *factory.Factory[models.User] {
	return factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = &level, &track
	}))
}
