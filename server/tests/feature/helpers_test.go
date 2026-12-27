package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// answerIn has asker post a question and helper comment on it, and gives both posts' ids.
func answerIn(t *testing.T, client *laraveltest.Client, group *models.StudyGroup, asker, helper *models.User) (question, comment int64) {
	t.Helper()
	page := groupPath(group, "")
	client.ActingAs(asker).From(page).Post(groupPath(group, "/posts"), url.Values{"body": {"How do I add vectors?"}}).AssertRedirectBackWithoutErrors()
	question = latestPost(t, client).ID
	client.ActingAs(helper).From(page).Post(groupPath(group, "/posts"), url.Values{"body": {"Put them head to tail"}, "parent_id": {id(question)}}).AssertRedirectBackWithoutErrors()

	return question, latestPost(t, client).ID
}

func pick(client *laraveltest.Client, group *models.StudyGroup, asker *models.User, question, comment int64) {
	client.ActingAs(asker).From(groupPath(group, "")).Put(groupPath(group, "/posts/%d/answer", question), url.Values{"comment_id": {id(comment)}}).AssertRedirectBackWithoutErrors()
}

func TestAnAnswerPickedAsBestEarnsXPOnce(t *testing.T) {
	client := tests.New(t)
	allowTyping(t, client)
	asker, helper, second := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student)
	group := groupOf(t, client, &asker, &helper, &second)
	helps := func(u *models.User) int {
		t.Helper()
		xp, err := db.SelectOne[int](client.Context(), `select cast(coalesce(sum(points), 0) as integer) from xp_events where user_id = ? and kind = 'help'`, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return xp
	}

	question, comment := answerIn(t, client, group, &asker, &helper)
	pick(client, group, &asker, question, comment)
	pick(client, group, &asker, question, comment)
	if got := helps(&helper); got != 5 {
		t.Fatalf("got %d XP, want 5", got)
	}
	client.AssertDatabaseHas("inbox_messages", db.Values{"user_id": helper.ID, "title_en": "Your answer helped: +5 XP"})

	// Moving the mark to someone else's comment does not pay twice for one question.
	client.ActingAs(&second).From(groupPath(group, "")).Post(groupPath(group, "/posts"), url.Values{"body": {"Or use a parallelogram"}, "parent_id": {id(question)}}).AssertRedirectBackWithoutErrors()
	pick(client, group, &asker, question, latestPost(t, client).ID)
	if got := helps(&second); got != 0 {
		t.Fatalf("got %d XP for a question that already paid", got)
	}

	// The same two students again today, and an own comment, pay nothing.
	question, comment = answerIn(t, client, group, &asker, &helper)
	pick(client, group, &asker, question, comment)
	question, comment = answerIn(t, client, group, &asker, &asker)
	pick(client, group, &asker, question, comment)
	if helps(&helper) != 5 || helps(&asker) != 0 {
		t.Fatalf("got %d and %d XP", helps(&helper), helps(&asker))
	}

	// Another asker pays, until the daily limit.
	question, comment = answerIn(t, client, group, &second, &helper)
	changeGroups(t, client, func(s *settings.Settings) { s.Plans.Helpers.PerDay = 1 })
	pick(client, group, &second, question, comment)
	if got := helps(&helper); got != 5 {
		t.Fatalf("got %d XP over the daily limit", got)
	}
	changeGroups(t, client, func(s *settings.Settings) { s.Plans.Helpers.PerDay = 5 })
	pick(client, group, &second, question, comment)
	if got := helps(&helper); got != 10 {
		t.Fatalf("got %d XP, want 10", got)
	}
	client.ActingAs(&helper).Get("/plus").AssertOK().AssertProp("helpers.mine", 2)
}

func TestTheBestHelpersOfTheWeekGetFreePlusDays(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2027, 1, 8, 18, 15, 0, 0, time.UTC)) // A quarter past midnight on Saturday in Bangladesh.
	ctx := client.Context()
	first, second, few, young := client.Create(factories.Student), client.Create(factories.Student), client.Create(factories.Student), client.Create(studentOf("primary", "class-5"))
	changeGroups(t, client, func(s *settings.Settings) { s.Plans.Helpers.WeeklyTop = 2 })
	last := actions.LeagueWeek(date.Now(ctx)).AddDate(0, 0, -3)
	for user, n := range map[int64]int{first.ID: 7, second.ID: 5, few.ID: 4, young.ID: 9} {
		for i := range n {
			if err := actions.AwardXP(ctx, user, models.XPHelp, fmt.Sprintf("help:%d%d:1", user, i), 5, last); err != nil {
				t.Fatal(err)
			}
		}
	}
	for range 2 {
		if err := actions.RewardHelpers(ctx); err != nil {
			t.Fatal(err)
		}
	}
	client.AssertDatabaseCount("plan_days", 2)
	for _, u := range []models.User{first, second} {
		client.AssertDatabaseHas("plan_days", db.Values{"user_id": u.ID, "days": 7, "source": "helper"})
		if fresh := reload(t, client, u); !fresh.IsPremium(date.Now(ctx).AddDate(0, 0, 6)) || fresh.IsPremium(date.Now(ctx).AddDate(0, 0, 8)) {
			t.Fatalf("got Plus until %v", fresh.PremiumUntil)
		}
		n, err := model.Query[models.UserBadge]().WhereEq("user_id", u.ID).Count(ctx)
		if err != nil || n != 1 {
			t.Fatalf("got %d badges (%v)", n, err)
		}
	}
}
