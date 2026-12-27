package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// weekAnswers counts each student's right and wrong answers between two moments. It is the start of every weekly query.
const weekAnswers = `with week as (
		select a.user_id,
			count(*) filter (where aa.is_correct) as correct,
			count(*) filter (where aa.is_correct = false) as wrong
		from attempt_answers aa
		join attempts a on a.id = aa.attempt_id
		where aa.answered_at >= ? and aa.answered_at < ?
		group by a.user_id
	)`

// NextPlace is the place above a student and how many more points take it. It names nobody.
type NextPlace struct {
	Rank int `json:"rank"`
	Gap  int `json:"gap"`
}

// WeekBoard is one week of a group's board, nationwide or in one district.
type WeekBoard struct {
	Ranks   []RankRow
	Mine    *RankRow
	Next    *NextPlace
	Players int
}

// WeeklyBoard ranks students of one group by correct answers in the week that began at start; fewer wrong ones break a tie.
func WeeklyBoard(ctx context.Context, track, district string, userID int64, top int, start time.Time) (WeekBoard, error) {
	type row struct {
		RankRow
		Players int `db:"players"`
	}
	rows, err := db.Select[row](ctx, weekAnswers+`, ranked as (
		select w.user_id, u.name, u.avatar_icon, s.district, cast(w.correct as double precision) as score,
			cast(w.correct as integer) as correct, cast(w.wrong as integer) as wrong, 0 as seconds,
			cast(rank() over (order by w.correct desc, w.wrong asc) as integer) as rank,
			cast(count(*) over () as integer) as players
		from week w
		join users u on u.id = w.user_id
		join students s on s.user_id = w.user_id
		where s.track = ? and u.role = ? and (? = '' or s.district = ?)
	)
	select rank, user_id, name, avatar_icon, district, score, correct, wrong, seconds, players from ranked
	where rank <= ? or user_id = ?
		or rank = (select max(rank) from ranked where rank < (select rank from ranked where user_id = ?))
	order by rank, name`,
		start, start.AddDate(0, 0, 7), track, models.StudentRole, district, district, top, userID, userID)
	if err != nil {
		return WeekBoard{}, err
	}

	board := WeekBoard{Ranks: []RankRow{}}
	for i := range rows {
		board.Players = rows[i].Players
		if rows[i].UserID == userID {
			board.Mine = &rows[i].RankRow
		}
		if rows[i].Rank <= top {
			board.Ranks = append(board.Ranks, rows[i].RankRow)
		}
	}
	if board.Mine != nil {
		for _, r := range rows {
			if r.Rank < board.Mine.Rank {
				board.Next = &NextPlace{Rank: r.Rank, Gap: r.Correct - board.Mine.Correct + 1}
			}
		}
	}

	return board, nil
}

// WeeklyRanks is this week's board as the app reads it: the top rows and the student's own.
func WeeklyRanks(ctx context.Context, track, district string, userID int64, top int) ([]RankRow, *RankRow, error) {
	board, err := WeeklyBoard(ctx, track, district, userID, top, WeekStart(date.Now(ctx)))

	return board.Ranks, board.Mine, err
}

// DistrictRow is one district's line in the race between districts.
type DistrictRow struct {
	Rank     int    `json:"rank"`
	District string `json:"district"`
	Correct  int    `json:"correct"`
	Students int    `json:"students"`
}

// DistrictRace adds up this week's right answers of a group by district: the best few, and the student's own district.
func DistrictRace(ctx context.Context, track, mine string, top int) ([]DistrictRow, error) {
	start := WeekStart(date.Now(ctx))

	return db.Select[DistrictRow](ctx, weekAnswers+`, ranked as (
		select s.district, cast(sum(w.correct) as integer) as correct, cast(count(*) as integer) as students,
			cast(rank() over (order by sum(w.correct) desc) as integer) as rank
		from week w
		join users u on u.id = w.user_id
		join students s on s.user_id = w.user_id
		where s.track = ? and u.role = ? and s.district <> '' and w.correct > 0
		group by s.district
	)
	select rank, district, correct, students from ranked where rank <= ? or district = ? order by rank, district`,
		start, start.AddDate(0, 0, 7), track, models.StudentRole, top, mine)
}

// Racer is one student in Home's race: a place, a face and points, which are XP in a league and right answers nationwide.
type Racer struct {
	Rank       int     `json:"rank"`
	UserID     int64   `json:"user_id"`
	Name       string  `json:"name"`
	Points     int     `json:"points"`
	AvatarIcon *string `json:"avatar_icon"`
}

// WeekRace is Home's look at this week's leaderboard.
type WeekRace struct {
	// Board is the view of the leaderboard page the race comes from: "league" or "national".
	Board   string     `json:"board"`
	TierEn  string     `json:"tier_en"`
	TierBn  string     `json:"tier_bn"`
	Top     []Racer    `json:"top"`
	Mine    *Racer     `json:"mine"`
	Next    *NextPlace `json:"next"`
	Players int        `json:"players"`
	EndsAt  time.Time  `json:"ends_at"`
	// Last is last week's winner, told only while nobody has scored this week.
	Last *Racer `json:"last"`
}

// HomeRace is the race of the student's league once it has as many students as the leaderboard needs and three of them
// earned XP, and the national board before that. Looking does not put the student in a league. It is nil for Class 1–5,
// who see no other children's names.
func HomeRace(ctx context.Context, user *models.User, cfg settings.Settings) (*WeekRace, error) {
	if user.LevelSlug() == YoungLevel || user.TrackSlug() == "" {
		return nil, nil
	}
	start := WeekStart(date.Now(ctx))
	race := &WeekRace{Board: "national", Top: []Racer{}, EndsAt: start.AddDate(0, 0, 7)}

	member, err := model.Query[models.LeagueMember]().WhereEq("user_id", user.ID).WhereEq("week_start", DayOf(start)).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil {
		rows, err := LeagueTable(ctx, member.LeagueID, member.WeekStart)
		if err != nil {
			return nil, err
		}
		if len(rows) >= max(cfg.Portal.LeagueMin, 3) && rows[2].XP > 0 {
			tier := cfg.Leagues.TierName(member.Tier)
			race.Board, race.TierEn, race.TierBn, race.Players = "league", tier.En, tier.Bn, len(rows)
			race.Next = nextInLeague(rows, user.ID)
			for _, r := range rows {
				racer := Racer{Rank: r.Rank, UserID: r.UserID, Name: r.Name, Points: r.XP, AvatarIcon: r.AvatarIcon}
				if r.Rank <= 3 {
					race.Top = append(race.Top, racer)
				}
				if r.UserID == user.ID && r.XP > 0 {
					race.Mine = &racer
				}
			}

			return race, nil
		}
	}

	board, err := WeeklyBoard(ctx, user.TrackSlug(), "", user.ID, 3, start)
	if err != nil {
		return nil, err
	}
	race.Top, race.Next, race.Players = topRacers(board.Ranks), board.Next, board.Players
	if board.Mine != nil {
		mine := racerOf(*board.Mine)
		race.Mine = &mine
	}
	if len(race.Top) == 0 {
		before, err := WeeklyBoard(ctx, user.TrackSlug(), "", user.ID, 1, start.AddDate(0, 0, -7))
		if err != nil {
			return nil, err
		}
		if winners := topRacers(before.Ranks); len(winners) > 0 {
			race.Last = &winners[0]
		}
	}

	return race, nil
}

func racerOf(r RankRow) Racer {
	return Racer{Rank: r.Rank, UserID: r.UserID, Name: r.Name, Points: r.Correct, AvatarIcon: r.AvatarIcon}
}

// topRacers is at most three students, without those who have no right answer yet. Equal ranks can make a list longer.
func topRacers(ranks []RankRow) []Racer {
	top := []Racer{}
	for _, r := range ranks {
		if r.Correct > 0 && len(top) < 3 {
			top = append(top, racerOf(r))
		}
	}

	return top
}

// nextInLeague is the place above a student in their league, or nil for the first one.
func nextInLeague(rows []LeagueRow, userID int64) *NextPlace {
	for i, r := range rows {
		if r.UserID == userID && i > 0 {
			return &NextPlace{Rank: rows[i-1].Rank, Gap: rows[i-1].XP - r.XP + 1}
		}
	}

	return nil
}
