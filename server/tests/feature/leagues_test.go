package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/settings"
	"app/tests"
)

// A Wednesday in Bangladesh; that week began on Saturday 2027-01-09.
var midWeek = time.Date(2027, 1, 13, 6, 0, 0, 0, time.UTC)

func studentIn(level, track string) *factory.Factory[models.User] {
	return factories.User.HasOne("student", factories.StudentProfile.State(func(_ *factory.Faker, s *models.Student) {
		s.Level, s.Track = new(level), new(track)
	}))
}

func earn(t *testing.T, ctx context.Context, userID int64, points int, ref string) {
	t.Helper()
	if err := actions.AwardXP(ctx, userID, models.XPCorrect, ref, points, actions.Today(ctx)); err != nil {
		t.Fatal(err)
	}
}

func membership(t *testing.T, ctx context.Context, userID int64, week time.Time) models.LeagueMember {
	t.Helper()
	m, err := model.Query[models.LeagueMember]().WhereEq("user_id", userID).WhereEq("week_start", week).First(ctx)
	if err != nil {
		t.Fatalf("no league for user %d in week %s: %v", userID, week.Format(time.DateOnly), err)
	}

	return m
}

func TestStudentsJoinALeagueOfTheirGroupWhenTheyEarnXP(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(midWeek)
	ctx := client.Context()
	cfg, _ := settings.Get(ctx)
	cfg.Leagues.Size = 3
	cfg.Portal.LeagueMin = 3
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}

	science := make([]models.User, 4)
	for i := range science {
		science[i] = client.Create(factories.Student)
		earn(t, ctx, science[i].ID, 10*(i+1), fmt.Sprint("a", i))
	}
	business := client.Create(studentIn("ssc", "ssc-business"))
	earn(t, ctx, business.ID, 5, "b")
	child := client.Create(studentIn("primary", "class-3"))
	earn(t, ctx, child.ID, 50, "c")

	week := actions.LeagueWeek(midWeek)
	first := membership(t, ctx, science[0].ID, week)
	if membership(t, ctx, science[2].ID, week).LeagueID != first.LeagueID {
		t.Fatal("want the first three science students in one league")
	}
	if membership(t, ctx, science[3].ID, week).LeagueID == first.LeagueID {
		t.Fatal("want the fourth science student in a new league once the first is full")
	}
	if membership(t, ctx, business.ID, week).LeagueID == first.LeagueID {
		t.Fatal("want business students in their own league")
	}
	client.AssertDatabaseMissing("league_members", db.Values{"user_id": child.ID})

	client.ActingAs(&science[0]).Get("/leaderboard").AssertOK().AssertInertia("Leaderboard").
		AssertProp("filters.view", "league").
		AssertProp("league.members", 3).
		AssertProp("league.mine.rank", 3).
		AssertProp("league.tier_en", "Bronze").
		AssertProp("league.rows.0.user_id", science[2].ID)
	client.ActingAs(&science[0]).Get("/leaderboard?view=national").AssertOK().AssertProp("filters.view", "national")
	client.ActingAs(&child).Get("/leaderboard").AssertOK().AssertProp("league", nil).AssertProp("ranks", []any{})

	tokenBrowser(t, client, &science[1]).GetJSON("/api/v1/league").AssertOK().
		AssertJSONPath("league.mine.xp", 20).
		AssertJSONPath("league.mine.rank", 2)
	tokenBrowser(t, client, &child).GetJSON("/api/v1/league").AssertOK().AssertJSONPath("league", nil)
}

func TestTheWeekCloseMovesTheTopUpAndTheBottomDownQuietly(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(midWeek)
	ctx := client.Context()
	cfg, _ := settings.Get(ctx)
	cfg.Leagues.Size, cfg.Leagues.Promote, cfg.Leagues.Demote = 10, 2, 2
	cfg.Portal.LeagueMin = 1
	if err := settings.Save(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}

	students := make([]models.User, 6)
	for i := range students {
		students[i] = client.Create(factories.Student)
		earn(t, ctx, students[i].ID, 60-10*i, fmt.Sprint("w", i))
	}
	// A student in the league who earned nothing all week.
	idle := client.Create(factories.Student)
	if _, err := actions.JoinLeague(ctx, idle.ID); err != nil {
		t.Fatal(err)
	}
	week := actions.LeagueWeek(midWeek)

	// Students 0–5 earned 60..10 XP; the idle student earned none. Put everyone a tier up so a move down shows.
	if _, err := db.Table("leagues").WhereEq("week_start", week).Update(ctx, db.Values{"tier": 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("league_members").WhereEq("week_start", week).Update(ctx, db.Values{"tier": 1}); err != nil {
		t.Fatal(err)
	}

	client.TravelTo(midWeek.AddDate(0, 0, 3)) // Saturday
	if err := actions.CloseLeagueWeeks(client.Context()); err != nil {
		t.Fatal(err)
	}
	ctx = client.Context()
	want := map[int64]string{
		students[0].ID: models.MovedUp, students[1].ID: models.MovedUp,
		students[2].ID: models.Stayed, students[3].ID: models.Stayed, students[4].ID: models.Stayed,
		students[5].ID: models.MovedDown, idle.ID: models.MovedDown,
	}
	for userID, outcome := range want {
		m := membership(t, ctx, userID, week)
		if m.Outcome == nil || *m.Outcome != outcome {
			t.Fatalf("user %d: want %s, got %v", userID, outcome, m.Outcome)
		}
	}
	if m := membership(t, ctx, students[0].ID, week); m.XPWeek != 60 || m.Rank == nil || *m.Rank != 1 {
		t.Fatalf("want the week's XP and rank saved, got %+v", m)
	}

	next := week.AddDate(0, 0, 7)
	if m := membership(t, ctx, students[0].ID, next); m.Tier != 2 {
		t.Fatalf("want the winner placed a tier up, got %d", m.Tier)
	}
	if m := membership(t, ctx, students[5].ID, next); m.Tier != 0 {
		t.Fatalf("want the last active student placed a tier down, got %d", m.Tier)
	}
	client.AssertDatabaseMissing("league_members", db.Values{"user_id": idle.ID, "week_start": next})

	// The winner sees the move up; the student who moved down sees no announcement.
	client.ActingAs(&students[0]).Get("/leaderboard").AssertOK().AssertProp("league.last_week.tier_en", "Gold")
	client.ActingAs(&students[5]).Get("/leaderboard").AssertOK().AssertProp("league.last_week", nil)

	// The idle student rejoins at their lower tier once they come back.
	earn(t, ctx, idle.ID, 5, "back")
	if m := membership(t, ctx, idle.ID, next); m.Tier != 0 {
		t.Fatalf("want the returning student in the lower tier, got %d", m.Tier)
	}

	// Closing again changes nothing.
	if err := actions.CloseLeagueWeeks(ctx); err != nil {
		t.Fatal(err)
	}
	if n, _ := model.Query[models.LeagueMember]().WhereEq("week_start", next).Count(ctx); n != 7 {
		t.Fatalf("want the six active students and the returning one in next week's leagues, got %d", n)
	}
}

func TestTheBottomOfALeagueIsNeverListed(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(midWeek)
	ctx := client.Context()
	students := make([]models.User, 8)
	for i := range students {
		students[i] = client.Create(factories.Student)
		earn(t, ctx, students[i].ID, 80-5*i, fmt.Sprint("x", i))
	}

	// Eight students, five move down by default: the board lists the top seven (the promotion zone) and the student.
	page := client.ActingAs(&students[7]).Get("/leaderboard").AssertOK().AssertProp("league.mine.rank", 8).
		AssertProp("league.percentile", 100)
	page.AssertProp("league.rows.6.rank", 7).AssertProp("league.rows.7.user_id", students[7].ID)
	client.ActingAs(&students[0]).Get("/leaderboard").AssertOK().AssertProp("league.percentile", 13)
	tokenBrowser(t, client, &students[0]).GetJSON("/api/v1/league").AssertOK().AssertJSONCount("league.rows", 7)
}

func TestAdminsSetLeagueRules(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.WithRole(models.AdminRole, models.Scope{}))
	reviewer := client.Create(factories.WithRole(models.ReviewerRole, models.Scope{}))
	form := url.Values{"size": {"20"}, "promote": {"5"}, "demote": {"3"},
		"tiers[0][en]": {"Seed"}, "tiers[0][bn]": {"বীজ"}, "tiers[1][en]": {"Tree"}, "tiers[1][bn]": {"গাছ"}}

	client.ActingAs(&reviewer).From("/admin/leagues").Put("/admin/leagues", form).AssertForbidden()
	client.ActingAs(&admin).Get("/admin/leagues").AssertOK().AssertInertia("Admin/Leagues").AssertProp("leagues.size", 30)
	as := client.ActingAs(&admin).From("/admin/leagues")
	as.Put("/admin/leagues", form).AssertRedirectBackWithoutErrors()
	cfg, _ := settings.Get(client.Context())
	if cfg.Leagues.Size != 20 || len(cfg.Leagues.Tiers) != 2 || cfg.Leagues.Tiers[1].Bn != "গাছ" {
		t.Fatalf("want league rules saved, got %+v", cfg.Leagues)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "settings.leagues_updated", "user_id": admin.ID})

	bad := url.Values{"size": {"10"}, "promote": {"8"}, "demote": {"5"}, "tiers[0][en]": {"Seed"}, "tiers[0][bn]": {"বীজ"}}
	as.Put("/admin/leagues", bad).AssertRedirectBackWithErrors("promote")
}
