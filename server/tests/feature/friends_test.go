package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

func withPhone(phone string) *factory.Factory[models.User] {
	return factories.Student.State(func(_ *factory.Faker, u *models.User) { u.Phone = new(phone) })
}

func TestFriendsAddEachOtherByCodeAndSeeOnlyNames(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	rahim := client.Create(withPhone("01711000001"))
	karim := client.Create(withPhone("01711000002"))
	code, err := actions.FriendCode(ctx, karim.ID)
	if err != nil || len(code) != 6 {
		t.Fatalf("want a six-letter code, got %q (%v)", code, err)
	}
	if again, _ := actions.FriendCode(ctx, karim.ID); again != code {
		t.Fatal("want the friend code to stay the same")
	}

	client.ActingAs(&rahim).From("/friends").Post("/friends", url.Values{"code": {"NOPE99"}}).AssertRedirectBackWithErrors("code")
	rahimCode, _ := actions.FriendCode(ctx, rahim.ID)
	client.ActingAs(&rahim).From("/friends").Post("/friends", url.Values{"code": {rahimCode}}).AssertRedirectBackWithErrors("code")
	client.ActingAs(&rahim).From("/friends").Post("/friends", url.Values{"code": {strings.ToLower(code)}}).AssertRedirectBackWithoutErrors()

	page := client.ActingAs(&karim).Get("/friends").AssertOK().AssertInertia("Friends").AssertProp("requests.0.name", rahim.Name)
	request := page.Prop[int64]("requests.0.friendship_id")
	client.ActingAs(&karim).From("/friends").Put(fmt.Sprintf("/friends/%d", request), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&rahim).Get("/friends").AssertOK().AssertProp("friends.0.name", karim.Name).AssertPropMissing("friends.0.phone")

	app := tokenBrowser(t, client, &rahim)
	body := app.GetJSON("/api/v1/friends").AssertOK().AssertJSONPath("friends.0.name", karim.Name).Body
	if strings.Contains(body, "01711000002") || strings.Contains(body, *karim.Email) {
		t.Fatal("want no phone number or email in the friends list")
	}

	// Contact matching finds only students who agreed, and returns names only.
	nadia := client.Create(withPhone("+8801711000003"))
	shy := client.Create(withPhone("01711000004"))
	tokenBrowser(t, client, &nadia).PutJSON("/api/v1/me/findable", map[string]bool{"findable": true}).AssertNoContent()
	found := app.PostJSON("/api/v1/friend-matches", map[string][]string{"phones": {"01711-000003", "01711000004", "123"}}).AssertOK().
		AssertJSONCount("students", 1).AssertJSONPath("students.0.user_id", nadia.ID).Body
	if strings.Contains(found, "01711000003") {
		t.Fatal("want no phone number in contact matches")
	}
	_ = shy
}

func TestChallengesGiveBothFriendsTheSameQuestionsAndHideScoresUntilBothFinish(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	rahim := client.Create(factories.Student)
	karim := client.Create(factories.Student)
	stranger := client.Create(factories.Student)
	chemistry := subject(t, client, "ssc_che")
	makeFriends(t, client, &rahim, &karim)

	client.ActingAs(&rahim).From("/friends").Post("/challenges", url.Values{"friend_id": {id(stranger.ID)}, "subject_id": {id(chemistry.ID)}}).
		AssertRedirectBackWithErrors("friend_id")
	client.ActingAs(&rahim).Post("/challenges", url.Values{"friend_id": {id(karim.ID)}, "subject_id": {id(chemistry.ID)}})
	mine := latestAttempt(t, client, rahim.ID)
	if mine.Mode != models.ChallengeMode || mine.Total != 10 {
		t.Fatalf("want a 10-question challenge, got %s %d", mine.Mode, mine.Total)
	}
	challenge, err := model.Query[models.Challenge]().WhereEq("from_id", rahim.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	answerAll(t, client, &rahim, mine, true)
	if done := latestAttempt(t, client, rahim.ID); done.SubmittedAt == nil {
		t.Fatal("want the challenge finished once every question is answered")
	}
	client.ActingAs(&rahim).Get("/friends").AssertOK().AssertProp("challenges.0.done", false).AssertProp("challenges.0.mine.correct", nil)

	// The stranger cannot play it; Karim gets the very same questions in the same order.
	tokenBrowser(t, client, &stranger).PostJSON(fmt.Sprintf("/api/v1/challenges/%d/attempt", challenge.ID), nil).AssertNotFound()
	app := tokenBrowser(t, client, &karim)
	app.PostJSON(fmt.Sprintf("/api/v1/challenges/%d/attempt", challenge.ID), nil).AssertOK()
	theirs := latestAttempt(t, client, karim.ID)
	if !slices.Equal(questionOrder(t, client, mine.ID), questionOrder(t, client, theirs.ID)) {
		t.Fatal("want identical questions in the same order")
	}
	app.GetJSON(fmt.Sprintf("/api/v1/challenges/%d", challenge.ID)).AssertOK().
		AssertJSONPath("challenge.done", false).AssertJSONPath("challenge.theirs.correct", nil)

	answerAll(t, client, &karim, theirs, false)
	app.GetJSON(fmt.Sprintf("/api/v1/challenges/%d", challenge.ID)).AssertOK().
		AssertJSONPath("challenge.done", true).
		AssertJSONPath("challenge.mine.correct", 0).
		AssertJSONPath("challenge.theirs.correct", 10).
		AssertJSONPath("challenge.theirs.name", rahim.Name)

	// The daily limit comes from settings.
	cfg, _ := settings.Get(ctx)
	cfg.Community.ChallengesPerDay = 1
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&rahim).From("/friends").Post("/challenges", url.Values{"friend_id": {id(karim.ID)}, "subject_id": {id(chemistry.ID)}}).
		AssertRedirectBackWithErrors("friend_id")
}

func TestStudyGroupsShareAWeeklyGoalAndStaffRemoveReportedOnes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.Student)
	friend := client.Create(factories.Student)
	late := client.Create(factories.Student)
	cfg, _ := settings.Get(ctx)
	cfg.Community.GroupSize = 2
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/friends").Post("/groups", url.Values{"name": {"Physics gang"}, "weekly_goal": {"100"}}).AssertRedirectContains("/groups/")
	group, err := model.Query[models.StudyGroup]().WhereEq("name", "Physics gang").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&friend).From("/friends").Post("/group-members", url.Values{"code": {strings.ToLower(group.InviteCode)}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&owner).From("/friends").Put(fmt.Sprintf("/groups/%d/requests/%d", group.ID, friend.ID), nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&late).From("/friends").Post("/group-members", url.Values{"code": {group.InviteCode}}).AssertRedirectBackWithErrors("code")

	earn(t, ctx, owner.ID, 30, "g1")
	earn(t, ctx, friend.ID, 45, "g2")
	client.ActingAs(&friend).Get("/friends").AssertOK().
		AssertProp("groups.0.week_xp", 75).
		AssertProp("groups.0.members.1", friend.Name)

	client.ActingAs(&late).From("/friends").Post(fmt.Sprintf("/groups/%d/reports", group.ID), nil).AssertNotFound()
	client.ActingAs(&friend).From("/friends").Post(fmt.Sprintf("/groups/%d/reports", group.ID), url.Values{"reason": {"rude name"}}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&friend).From("/friends").Post(fmt.Sprintf("/groups/%d/reports", group.ID), nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("study_groups", db.Values{"id": group.ID, "reports": 1})

	support := client.Create(factories.WithRole(models.SupportRole, models.Scope{}))
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	client.ActingAs(&support).Delete(fmt.Sprintf("/admin/study-groups/%d", group.ID)).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/study-groups").AssertOK().AssertInertia("Admin/StudyGroups").
		AssertProp("groups.data.0.reports", 1).AssertProp("groups.data.0.reasons", "rude name")
	client.ActingAs(&admin).From("/admin/study-groups").Put("/admin/community", url.Values{"challenges_per_day": {"3"}, "group_size": {"15"}, "school_min_active": {"3"}}).
		AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/study-groups").Delete(fmt.Sprintf("/admin/study-groups/%d", group.ID)).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseMissing("study_groups", db.Values{"id": group.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "study_group.removed", "user_id": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.community_updated", "user_id": admin.ID})
}

func makeFriends(t *testing.T, client interface{ Context() context.Context }, a, b *models.User) {
	t.Helper()
	code, err := actions.FriendCode(client.Context(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.AddFriend(client.Context(), a.ID, code); err != nil {
		t.Fatal(err)
	}
	other, _ := actions.FriendCode(client.Context(), a.ID)
	if accepted, err := actions.AddFriend(client.Context(), b.ID, other); err != nil || !accepted {
		t.Fatalf("want the request accepted, got %v (%v)", accepted, err)
	}
}

func questionOrder(t *testing.T, client interface{ Context() context.Context }, attemptID int64) []int64 {
	t.Helper()
	ids, err := db.Table("attempt_answers").WhereEq("attempt_id", attemptID).OrderBy("position").Pluck[int64](client.Context(), "question_id")
	if err != nil {
		t.Fatal(err)
	}

	return ids
}
