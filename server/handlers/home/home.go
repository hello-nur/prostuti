package home

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/trials"
	"app/models"
	"app/settings"
)

// first is the class a new visitor sees until they choose their own.
const first = "ssc"

type Stats struct {
	Subjects  int `json:"subjects"`
	Chapters  int `json:"chapters"`
	Questions int `json:"questions"`
}

// NextExam is the nearest exam of a class, for the countdown.
type NextExam struct {
	Name trials.Name `json:"name"`
	On   string      `json:"on"`
	Days int         `json:"days"`
}

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	classes, err := trials.Classes(r)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := cache.Remember(r, "home:stats", 10*time.Minute, count)
	if err != nil {
		return web.Fail(err)
	}
	exams, err := nextExams(r, classes)
	if err != nil {
		return web.Fail(err)
	}

	chosen := ""
	if len(classes) > 0 {
		chosen = classes[0].Slug
	}
	questions := []trials.Question{}
	state := trials.StateOf(actions.TrialOf(r), cfg.Trial)
	for _, c := range classes {
		if c.Slug != first {
			continue
		}
		chosen = c.Slug
		if cfg.Trial.On && state.Left > 0 {
			if questions, err = trials.Pick(r, c.TrackIDs, actions.TrialQuick, cfg.Trial); err != nil {
				return web.Fail(err)
			}
		}
	}

	return inertia.Render("Home", inertia.Props{
		"stats":     stats,
		"classes":   classes,
		"chosen":    chosen,
		"questions": questions,
		"exams":     exams,
		"trial":     map[string]any{"rules": cfg.Trial, "state": state},
		"learn":     cfg.Public.Learn.On,
		"battles":   cfg.Battles.On,
	})
}

func count(ctx context.Context) (Stats, error) {
	var out Stats
	var err error
	if out.Subjects, err = db.Table("subjects").Count(ctx); err != nil {
		return out, err
	}
	if out.Chapters, err = db.Table("chapters").Count(ctx); err != nil {
		return out, err
	}
	out.Questions, err = db.Table("questions").WhereEq("status", models.Published).Count(ctx)

	return out, err
}

// nextExams finds each class's nearest exam, by the class's slug: the first paper of its routine, or an admission or job
// exam with a date.
func nextExams(ctx context.Context, classes []trials.Class) (map[string]NextExam, error) {
	rows, err := db.Select[struct {
		TrackID int64     `db:"track_id"`
		NameEn  string    `db:"name_en"`
		NameBn  string    `db:"name_bn"`
		On      time.Time `db:"day"`
	}](ctx, `select track_id, paper_name_en as name_en, paper_name_bn as name_bn,
			cast(starts_at + interval '6 hours' as date) as day
		from exam_routines where starts_at > ?
		union all
		select t.id, c.title_en, c.title_bn, c.exam_on from circulars c
			join tracks t on c.tracks @> to_jsonb(cast(t.slug as text))
		where c.published and c.exam_on >= ?
		order by day, name_en`, date.Now(ctx), actions.Today(ctx))
	if err != nil {
		return nil, err
	}
	today := actions.Today(ctx)
	exams := map[string]NextExam{}
	for _, class := range classes {
		tracks := map[int64]bool{}
		for _, id := range class.TrackIDs {
			tracks[id] = true
		}
		for _, row := range rows {
			if tracks[row.TrackID] {
				exams[class.Slug] = NextExam{
					Name: trials.Name{En: row.NameEn, Bn: row.NameBn}, On: row.On.Format(time.DateOnly),
					Days: int(row.On.Sub(today).Hours() / 24),
				}
				break
			}
		}
	}

	return exams, nil
}
