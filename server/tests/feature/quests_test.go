package feature_test

import (
	"bytes"
	"fmt"
	"image/png"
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

func TestAdminsBuildQuestsAndBadges(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	physics := subject(t, client, "ssc_phy")

	badge := url.Values{"name_en": {"Sharp shooter"}, "name_bn": {"নিখুঁত"}, "icon": {"🎯"}}
	client.ActingAs(&reviewer).From("/admin/quests").Post("/admin/badges", badge).AssertForbidden()
	as := client.ActingAs(&admin).From("/admin/quests")
	as.Post("/admin/badges", badge).AssertRedirectBackWithoutErrors()
	made, err := model.Query[models.Badge]().WhereEq("name_en", "Sharp shooter").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	quest := url.Values{"title_en": {"Ten physics answers"}, "title_bn": {"পদার্থবিজ্ঞানের ১০টি উত্তর"}, "goal": {"answers"}, "target": {"10"},
		"subject_id": {id(physics.ID)}, "period": {"day"}, "xp": {"25"}, "badge_id": {id(made.ID)}, "active": {"true"}}
	as.Post("/admin/quests", quest).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("quests", db.Values{"title_en": "Ten physics answers", "subject_id": physics.ID, "badge_id": made.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "quest.created", "user_id": admin.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "badge.created", "user_id": admin.ID})

	bad := url.Values{"title_en": {"x"}, "title_bn": {"x"}, "goal": {"dance"}, "target": {"0"}, "period": {"year"}}
	as.Post("/admin/quests", bad).AssertRedirectBackWithErrors("goal", "target", "period")
	client.ActingAs(&admin).Get("/admin/quests").AssertOK().AssertInertia("Admin/Quests").AssertProp("quests.data.0.title_en", "Ten physics answers")
}

func TestQuestsCountStudyEventsAndPayOnce(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.Student)
	chemistry := subject(t, client, "ssc_che")
	badge := models.Badge{NameEn: "Chemist", NameBn: "রসায়নবিদ", Icon: "⚗"}
	if err := model.Create(ctx, &badge); err != nil {
		t.Fatal(err)
	}
	daily := models.Quest{TitleEn: "Answer 5", TitleBn: "৫টি উত্তর", Goal: models.GoalAnswers, Target: 5, Period: models.PeriodDay, XP: 30, BadgeID: &badge.ID, Active: true}
	mocks := models.Quest{TitleEn: "Two mocks", TitleBn: "দুটি মডেল টেস্ট", Goal: models.GoalMocks, Target: 2, Period: models.PeriodWeek, XP: 50, Active: true}
	paused := models.Quest{TitleEn: "Paused", TitleBn: "বন্ধ", Goal: models.GoalAnswers, Target: 1, Period: models.PeriodDay, XP: 99}
	for _, q := range []*models.Quest{&daily, &mocks, &paused} {
		if err := model.Create(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Table("quests").WhereEq("id", paused.ID).Update(ctx, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(chemistry.ID)}, "count": {"10"}})
	practice := latestAttempt(t, client, user.ID)
	answerAll(t, client, &user, practice, false)

	client.AssertDatabaseHas("quest_progress", db.Values{"quest_id": daily.ID, "user_id": user.ID, "progress": 5})
	client.AssertDatabaseHas("xp_events", db.Values{"user_id": user.ID, "kind": models.XPQuest, "points": 30})
	client.AssertDatabaseHas("user_badges", db.Values{"user_id": user.ID, "badge_id": badge.ID})
	client.AssertDatabaseMissing("quest_progress", db.Values{"quest_id": paused.ID})

	page := client.ActingAs(&user).Get("/quests").AssertOK().AssertInertia("Quests").
		AssertProp("quests.0.title_en", "Answer 5").
		AssertProp("quests.0.progress", 5).
		AssertProp("quests.1.progress", 0).
		AssertProp("badges.0.badge.name_en", "Chemist").
		AssertProp("cards.0.kind", actions.CardBadge)
	cardURL := page.Prop[string]("cards.0.url")

	// Mocks count once submitted.
	for range 2 {
		client.ActingAs(&user).Post("/tests", url.Values{"mode": {"mock"}, "subject_ids[0]": {id(chemistry.ID)}, "count": {"10"}, "minutes": {"10"}})
		mock := latestAttempt(t, client, user.ID)
		client.ActingAs(&user).Post(fmt.Sprintf("/tests/%d/submission", mock.ID), nil)
	}
	client.AssertDatabaseHas("quest_progress", db.Values{"quest_id": mocks.ID, "user_id": user.ID, "progress": 2})

	// Checking again pays nothing more; a new day starts the daily quest again, but the badge is never given twice.
	if _, err := actions.CheckQuests(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if n, _ := model.Query[models.XPEvent]().WhereEq("user_id", user.ID).WhereEq("kind", models.XPQuest).Count(ctx); n != 2 {
		t.Fatalf("want the daily and the weekly quest paid once each, got %d", n)
	}
	client.TravelTo(client.Now().AddDate(0, 0, 1))
	client.ActingAs(&user).Post("/tests", url.Values{"mode": {"practice"}, "subject_ids[0]": {id(chemistry.ID)}, "count": {"10"}})
	answerAll(t, client, &user, latestAttempt(t, client, user.ID), true)
	ctx = client.Context()
	if n, _ := model.Query[models.XPEvent]().WhereEq("user_id", user.ID).WhereEq("kind", models.XPQuest).Count(ctx); n != 3 {
		t.Fatalf("want the daily quest paid again on a new day, got %d", n)
	}
	if n, _ := model.Query[models.UserBadge]().WhereEq("user_id", user.ID).Count(ctx); n != 1 {
		t.Fatalf("want the badge awarded once, got %d", n)
	}
	tokenBrowser(t, client, &user).GetJSON("/api/v1/quests").AssertOK().AssertJSONPath("badges.0.badge.name_en", "Chemist")

	// The share card opens without signing in, but not with a changed link.
	res := client.Get(cardURL).AssertOK().AssertHeader("Content-Type", "image/png")
	img, err := png.Decode(bytes.NewReader([]byte(res.Body)))
	if err != nil || img.Bounds().Dx() != 1080 {
		t.Fatalf("want a 1080 px PNG, got %v", err)
	}
	client.Get(cardURL + "x").AssertForbidden()
	client.Get(fmt.Sprintf("/cards/%d/badge/%d", user.ID, badge.ID)).AssertForbidden()
}

func TestStreakAndMasteryQuestsAndCards(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.Student)
	seasonEnd := client.Now().AddDate(0, 1, 0)
	streak := models.Quest{TitleEn: "Week streak", TitleBn: "এক সপ্তাহ", Goal: models.GoalStreak, Target: 7, Period: models.PeriodSeason, XP: 70, Active: true, EndsOn: &seasonEnd}
	if err := model.Create(ctx, &streak); err != nil {
		t.Fatal(err)
	}
	for i := 7; i >= 1; i-- {
		if err := actions.RecordActiveDay(ctx, user.ID, actions.Today(ctx).AddDate(0, 0, -i)); err != nil {
			t.Fatal(err)
		}
	}
	states, err := actions.CheckQuests(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if states[0].Completed == nil {
		t.Fatalf("want the streak quest done, got %+v", states[0])
	}
	cards, err := actions.ShareCardsOf(ctx, user.ID)
	if err != nil || len(cards) != 1 || cards[0].TitleEn != "7-day streak" {
		t.Fatalf("want a 7-day streak card, got %+v (%v)", cards, err)
	}
	if _, _, ok, _ := actions.ShareCardText(ctx, user.ID, actions.CardStreak, 30); ok {
		t.Fatal("want no card for a streak the student never reached")
	}
	if _, _, ok, _ := actions.ShareCardText(ctx, user.ID, actions.CardMastered, 1); ok {
		t.Fatal("want no card for a chapter the student has not mastered")
	}

	// Seasons that ended no longer show.
	client.TravelTo(seasonEnd.Add(48 * time.Hour))
	if states, _ := actions.CheckQuests(client.Context(), user.ID); len(states) != 0 {
		t.Fatalf("want the ended season hidden, got %d quests", len(states))
	}
}
