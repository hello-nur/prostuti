package actions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SearchSchools finds schools by English or Bangla name or EIIN, in one district when given.
func SearchSchools(ctx context.Context, q, district string) ([]models.School, error) {
	query := model.Query[models.School]().OrderBy("name_en").Limit(20)
	if q = strings.TrimSpace(q); q != "" {
		like := "%" + q + "%"
		query = query.WhereRaw("(name_en ilike ? or name_bn ilike ? or eiin = ?)", like, like, q)
	}
	if district != "" {
		query = query.WhereEq("district", district)
	}

	return query.Get(ctx)
}

// SchoolRank is one school's place this week: its average XP per student who earned any, so small schools can win.
type SchoolRank struct {
	Rank     int     `json:"rank"`
	SchoolID int64   `json:"school_id"`
	NameEn   string  `json:"name_en"`
	NameBn   string  `json:"name_bn"`
	District string  `json:"district"`
	Active   int     `json:"active"`
	AvgXP    float64 `json:"avg_xp"`
}

// weekXP sums each active student's XP this week; Class 1–5 students are left out of every public ranking.
const weekXP = `select s.user_id, s.school_id, s.track, cast(sum(x.points) as integer) as xp
	from xp_events x join students s on s.user_id = x.user_id join users u on u.id = s.user_id
	where x.day >= ? and x.day < ? and coalesce(s.level, '') <> ? and u.blocked_at is null
	group by s.user_id, s.school_id, s.track having sum(x.points) > 0`

// SchoolRanks ranks schools with at least minActive active students by average XP this week. It returns the top and
// the school asked about, wherever it stands.
func SchoolRanks(ctx context.Context, now time.Time, minActive, top int, mine int64) ([]SchoolRank, *SchoolRank, error) {
	week := LeagueWeek(now)
	rows, err := db.Select[SchoolRank](ctx, `with active as (`+weekXP+`), ranked as (
			select sc.id as school_id, sc.name_en, sc.name_bn, sc.district, cast(count(*) as integer) as active,
				round(avg(a.xp)::numeric, 1)::double precision as avg_xp
			from active a join schools sc on sc.id = a.school_id
			group by sc.id having count(*) >= ?
		)
		select cast(rank() over (order by avg_xp desc, active desc) as integer) as rank, * from ranked
		order by rank, name_en`, week, week.AddDate(0, 0, 7), YoungLevel, max(minActive, 1))
	if err != nil {
		return nil, nil, err
	}
	var me *SchoolRank
	out := []SchoolRank{}
	for _, r := range rows {
		if r.SchoolID == mine {
			row := r
			me = &row
		}
		if r.Rank <= top {
			out = append(out, r)
		}
	}

	return out, me, nil
}

// ClassRank is one group's average inside a school: the class battle.
type ClassRank struct {
	Track  string  `json:"track"`
	NameEn string  `json:"name_en"`
	NameBn string  `json:"name_bn"`
	Active int     `json:"active"`
	AvgXP  float64 `json:"avg_xp"`
}

// ClassBattle ranks the groups of one school by average XP this week.
func ClassBattle(ctx context.Context, schoolID int64) ([]ClassRank, error) {
	week := LeagueWeek(date.Now(ctx))

	return db.Select[ClassRank](ctx, `with active as (`+weekXP+`)
		select a.track, l.name_en || ' ' || t.name_en as name_en, l.name_bn || ' ' || t.name_bn as name_bn,
			cast(count(*) as integer) as active, round(avg(a.xp)::numeric, 1)::double precision as avg_xp
		from active a join tracks t on t.slug = a.track join levels l on l.id = t.level_id
		where a.school_id = ? group by a.track, l.name_en, t.name_en, l.name_bn, t.name_bn order by avg_xp desc`,
		week, week.AddDate(0, 0, 7), YoungLevel, schoolID)
}

// MergeSchools moves every student of a duplicate school to the one kept, then removes the duplicate.
func MergeSchools(ctx context.Context, from, into int64) (int64, error) {
	var moved int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		n, err := db.Table("students").WhereEq("school_id", from).Update(ctx, db.Values{"school_id": into})
		if err != nil {
			return err
		}
		moved = n
		_, err = db.Table("schools").WhereEq("id", from).Delete(ctx)
		return err
	})

	return moved, err
}
