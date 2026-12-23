package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// YoungLevel is Class 1–5. Its students never appear on public rankings: no leagues, no names on boards.
const YoungLevel = "primary"

// LeagueWeek is the Saturday that starts the week holding now, as a date column stores it.
func LeagueWeek(now time.Time) time.Time {
	return DayOf(WeekStart(now))
}

// InLeagues reports whether a student of this level and group races in weekly leagues.
func InLeagues(level, track string) bool {
	return level != "" && track != "" && level != YoungLevel
}

// NextTier is the tier a student starts a week in: last membership's tier moved by its outcome, or the first tier.
func NextTier(ctx context.Context, userID int64, week time.Time, tiers int) (int, error) {
	last, err := model.Query[models.LeagueMember]().WhereEq("user_id", userID).WhereLt("week_start", week).
		OrderByDesc("week_start").First(ctx)
	if db.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	tier := last.Tier
	if last.Outcome != nil {
		switch *last.Outcome {
		case models.MovedUp:
			tier++
		case models.MovedDown:
			tier--
		}
	}

	return max(0, min(tier, tiers-1)), nil
}

// JoinLeague puts a student in this week's league for their group and tier, filling the oldest league with room first.
// Students join when they first earn XP in a week, so a quiet week leaves them out until they come back.
func JoinLeague(ctx context.Context, userID int64) (*models.LeagueMember, error) {
	student, err := model.Query[models.Student]().WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	level, track := ptr(student.Level), ptr(student.Track)
	if !InLeagues(level, track) {
		return nil, nil
	}

	week := LeagueWeek(date.Now(ctx))
	mine, err := model.Query[models.LeagueMember]().WhereEq("user_id", userID).WhereEq("week_start", week).First(ctx)
	if err == nil {
		return &mine, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	tier, err := NextTier(ctx, userID, week, len(cfg.Leagues.Tiers))
	if err != nil {
		return nil, err
	}
	league, err := openLeague(ctx, week, level, track, tier, cfg.Leagues.Size)
	if err != nil {
		return nil, err
	}

	if _, err := db.Table("league_members").InsertOrIgnore(ctx, db.Values{
		"league_id": league.ID, "user_id": userID, "week_start": week, "tier": tier, "created_at": date.Now(ctx), "updated_at": date.Now(ctx),
	}); err != nil {
		return nil, fmt.Errorf("join league: %w", err)
	}
	mine, err = model.Query[models.LeagueMember]().WhereEq("user_id", userID).WhereEq("week_start", week).First(ctx)

	return &mine, err
}

func openLeague(ctx context.Context, week time.Time, level, track string, tier, size int) (models.League, error) {
	league, err := model.Query[models.League]().WhereEq("week_start", week).WhereEq("level", level).WhereEq("track", track).
		WhereEq("tier", tier).WhereRaw("(select count(*) from league_members m where m.league_id = leagues.id) < ?", max(size, 2)).
		OrderBy("id").First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return league, err
	}
	league = models.League{Tier: tier, WeekStart: week, Level: level, Track: track}

	return league, model.Create(ctx, &league)
}

// LeagueRow is one student's line in a league table.
type LeagueRow struct {
	Rank   int    `json:"rank"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	XP     int    `json:"xp"`
	// AvatarIcon is the drawn picture the student picked, or nil.
	AvatarIcon *string `json:"avatar_icon"`
}

// LeagueTable ranks a league's members by XP earned since the week began; ties go to whoever joined first.
func LeagueTable(ctx context.Context, leagueID int64, week time.Time) ([]LeagueRow, error) {
	return db.Select[LeagueRow](ctx, `select cast(row_number() over (order by coalesce(sum(x.points), 0) desc, m.id) as integer) as rank,
			m.user_id, u.name, cast(coalesce(sum(x.points), 0) as integer) as xp, u.avatar_icon
		from league_members m
		join users u on u.id = m.user_id
		left join xp_events x on x.user_id = m.user_id and x.day >= ? and x.day < ?
		where m.league_id = ?
		group by m.id, m.user_id, u.name, u.avatar_icon
		order by rank`, week, week.AddDate(0, 0, 7), leagueID)
}

// WeekTop is the best three of the student's league this week, for Home. It is empty until the league has as many
// students as the leaderboard needs and three of them earned XP. Looking does not put the student in a league.
func WeekTop(ctx context.Context, userID int64, least int) ([]LeagueRow, error) {
	mine, err := model.Query[models.LeagueMember]().WhereEq("user_id", userID).WhereEq("week_start", LeagueWeek(date.Now(ctx))).First(ctx)
	if db.IsNotFound(err) {
		return []LeagueRow{}, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := LeagueTable(ctx, mine.LeagueID, mine.WeekStart)
	if err != nil {
		return nil, err
	}
	if len(rows) < max(least, 3) || rows[2].XP == 0 {
		return []LeagueRow{}, nil
	}

	return rows[:3], nil
}

// Standing is what a student sees of their league: the upper part of the table and their own line, never the bottom.
type Standing struct {
	League     models.League `json:"league"`
	TierEn     string        `json:"tier_en"`
	TierBn     string        `json:"tier_bn"`
	TopTier    bool          `json:"top_tier"`
	EndsAt     time.Time     `json:"ends_at"`
	Rows       []LeagueRow   `json:"rows"`
	Mine       LeagueRow     `json:"mine"`
	Members    int           `json:"members"`
	Promote    int           `json:"promote"`
	Percentile int           `json:"percentile"`
	Best       int           `json:"best"`
	LastWeek   *MovedUpTo    `json:"last_week"`
}

// MovedUpTo is last week's promotion, celebrated once on the new league. Moving down is never announced.
type MovedUpTo struct {
	TierEn string `json:"tier_en"`
	TierBn string `json:"tier_bn"`
	Rank   *int   `json:"rank"`
}

// LeagueStanding is the student's league this week, joining one if they can. It is nil for Class 1–5 and students
// without a group.
func LeagueStanding(ctx context.Context, user *models.User) (*Standing, error) {
	member, err := JoinLeague(ctx, user.ID)
	if err != nil || member == nil {
		return nil, err
	}
	league, err := model.Find[models.League](ctx, member.LeagueID)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := LeagueTable(ctx, league.ID, league.WeekStart)
	if err != nil {
		return nil, err
	}

	rules := cfg.Leagues
	name := rules.TierName(league.Tier)
	s := &Standing{
		League: league, TierEn: name.En, TierBn: name.Bn, TopTier: league.Tier >= len(rules.Tiers)-1,
		EndsAt: WeekStart(date.Now(ctx)).AddDate(0, 0, 7), Members: len(rows), Promote: rules.Promote, Rows: []LeagueRow{},
	}
	shown := max(len(rows)-rules.Demote, rules.Promote)
	for _, row := range rows {
		if row.UserID == user.ID {
			s.Mine = row
		}
		if row.Rank <= shown || row.UserID == user.ID {
			s.Rows = append(s.Rows, row)
		}
	}
	if s.Members > 0 {
		// "Top N%": the share of the league at or above the student's place.
		s.Percentile = max(1, (s.Mine.Rank*100+s.Members-1)/s.Members)
	}

	best, err := model.Query[models.LeagueMember]().WhereEq("user_id", user.ID).Max[*int64](ctx, "xp_week")
	if err != nil {
		return nil, err
	}
	s.Best = s.Mine.XP
	if best != nil {
		s.Best = max(s.Best, int(*best))
	}

	last, err := model.Query[models.LeagueMember]().WhereEq("user_id", user.ID).WhereLt("week_start", league.WeekStart).
		OrderByDesc("week_start").First(ctx)
	if err == nil && last.Outcome != nil && *last.Outcome == models.MovedUp {
		up := rules.TierName(league.Tier)
		s.LastWeek = &MovedUpTo{TierEn: up.En, TierBn: up.Bn, Rank: last.Rank}
	} else if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	return s, nil
}

// CloseLeagueWeeks runs early each Saturday in Bangladesh. It ranks every league of weeks that ended, moves the top up and
// the bottom down (and everyone who earned nothing down, quietly), then builds this week's leagues for students who were
// active, so friends from last week's league are spread over new ones of about the same size.
func CloseLeagueWeeks(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	rules := cfg.Leagues
	week := LeagueWeek(date.Now(ctx))

	open, err := model.Query[models.League]().WhereLt("week_start", week).
		WhereIn("id", db.Table("league_members").WhereNull("outcome").Select("league_id")).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	type mover struct {
		userID     int64
		level, trk string
		tier       int
	}
	var active []mover
	for _, league := range open {
		rows, err := LeagueTable(ctx, league.ID, league.WeekStart)
		if err != nil {
			return err
		}
		for _, row := range rows {
			outcome := LeagueOutcome(row.Rank, len(rows), row.XP, league.Tier, rules)
			if _, err := db.Table("league_members").WhereEq("league_id", league.ID).WhereEq("user_id", row.UserID).Update(ctx, db.Values{
				"xp_week": row.XP, "rank": row.Rank, "outcome": outcome, "updated_at": date.Now(ctx),
			}); err != nil {
				return fmt.Errorf("close league %d: %w", league.ID, err)
			}
			if row.XP > 0 && league.WeekStart.Equal(week.AddDate(0, 0, -7)) {
				tier := league.Tier
				switch outcome {
				case models.MovedUp:
					tier++
				case models.MovedDown:
					tier--
				}
				active = append(active, mover{row.UserID, league.Level, league.Track, max(0, min(tier, len(rules.Tiers)-1))})
			}
		}
	}

	groups := map[string][]mover{}
	var keys []string
	for _, m := range active {
		k := fmt.Sprintf("%s|%s|%d", m.level, m.trk, m.tier)
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], m)
	}
	slices.Sort(keys)
	for _, k := range keys {
		list := groups[k]
		count := (len(list) + max(rules.Size, 2) - 1) / max(rules.Size, 2)
		leagues := make([]models.League, count)
		for i := range leagues {
			leagues[i] = models.League{Tier: list[0].tier, WeekStart: week, Level: list[0].level, Track: list[0].trk}
			if err := model.Create(ctx, &leagues[i]); err != nil {
				return err
			}
		}
		for i, m := range list {
			if _, err := db.Table("league_members").InsertOrIgnore(ctx, db.Values{
				"league_id": leagues[i%count].ID, "user_id": m.userID, "week_start": week, "tier": m.tier,
				"created_at": date.Now(ctx), "updated_at": date.Now(ctx),
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

// LeagueOutcome moves the top Promote of a league up and the bottom Demote down. A student who earned no XP all week moves
// down too. The two zones never overlap in a small league, and the first and top tiers have nowhere further to go.
func LeagueOutcome(rank, members, xp, tier int, rules settings.Leagues) string {
	switch {
	case xp > 0 && rank <= rules.Promote && tier < len(rules.Tiers)-1:
		return models.MovedUp
	case tier > 0 && (xp == 0 || rank > max(members-rules.Demote, rules.Promote)):
		return models.MovedDown
	default:
		return models.Stayed
	}
}

func ptr(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
