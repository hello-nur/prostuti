// Package home is the public front page: what Prostuti covers, counted from the database, and a few real questions to try.
package home

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Stats struct {
	Levels    int `json:"levels"`
	Subjects  int `json:"subjects"`
	Chapters  int `json:"chapters"`
	Questions int `json:"questions"`
}

type Name struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

type Level struct {
	Slug      string `json:"slug"`
	Name      Name   `json:"name"`
	Groups    []Name `json:"groups"`
	Subjects  []Name `json:"subjects"`
	Questions int    `json:"questions"`
}

type Sample struct {
	ID          int64    `json:"id"`
	Subject     Name     `json:"subject"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
}

type catalog struct {
	Stats  Stats   `json:"stats"`
	Levels []Level `json:"levels"`
}

func Show(r *web.Request) *web.Response {
	data, err := cache.Remember(r, "home:catalog", 10*time.Minute, load)
	if err != nil {
		return web.Fail(err)
	}
	samples, err := tryQuestions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"stats":   data.Stats,
		"levels":  data.Levels,
		"samples": samples,
	})
}

func load(ctx context.Context) (catalog, error) {
	var out catalog
	var err error
	if out.Stats.Subjects, err = db.Table("subjects").Count(ctx); err != nil {
		return out, err
	}
	if out.Stats.Chapters, err = db.Table("chapters").Count(ctx); err != nil {
		return out, err
	}
	if out.Stats.Questions, err = db.Table("questions").WhereEq("status", models.Published).Count(ctx); err != nil {
		return out, err
	}

	levels, err := model.Query[models.Level]().With("tracks.subjects").OrderBy("sort").Get(ctx)
	if err != nil {
		return out, err
	}
	out.Stats.Levels = len(levels)

	var counts []struct {
		LevelID int64 `db:"level_id"`
		Total   int   `db:"total"`
	}
	err = db.Table("questions").
		Join("subject_track", "subject_track.subject_id", "=", "questions.subject_id").
		Join("tracks", "tracks.id", "=", "subject_track.track_id").
		WhereEq("questions.status", models.Published).
		SelectRaw("tracks.level_id as level_id, count(distinct questions.id) as total").
		GroupBy("tracks.level_id").
		GetInto(ctx, &counts)
	if err != nil {
		return out, err
	}

	for _, l := range levels {
		level := Level{Slug: l.Slug, Name: Name{l.NameEn, l.NameBn}, Groups: []Name{}, Subjects: []Name{}}
		seen := map[int64]bool{}
		for _, t := range slices.SortedFunc(slices.Values(l.Tracks), func(a, b models.Track) int { return cmp.Compare(a.Sort, b.Sort) }) {
			level.Groups = append(level.Groups, Name{t.NameEn, t.NameBn})
			for _, s := range t.Subjects {
				if !seen[s.ID] {
					seen[s.ID] = true
					level.Subjects = append(level.Subjects, Name{s.NameEn, s.NameBn})
				}
			}
		}
		for _, c := range counts {
			if c.LevelID == l.ID {
				level.Questions = c.Total
			}
		}
		out.Levels = append(out.Levels, level)
	}

	return out, nil
}

// tryQuestions picks a few short published MCQs with an explanation, so visitors answer real ones before signing up.
func tryQuestions(ctx context.Context) ([]Sample, error) {
	version := models.StudyVersion(ctx)
	questions, err := models.InVersion(model.Query[models.Question](), version).
		With("subject", "translation").
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WhereEq("status", models.Published).
		WhereEq("type", models.MCQ).
		WhereNotNull("explanation").
		WhereRaw("char_length(stem) between 12 and 110").
		InRandomOrder().
		Limit(6).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	samples := []Sample{}
	for _, q := range questions {
		q = q.In(version)
		if len(q.Options) < 2 || q.Subject == nil || q.Explanation == nil {
			continue
		}
		opts := slices.SortedFunc(slices.Values(q.Options), func(a, b models.QuestionOption) int { return cmp.Compare(a.Position, b.Position) })
		sample := Sample{ID: q.ID, Subject: Name{q.Subject.NameEn, q.Subject.NameBn}, Stem: q.Stem, Correct: -1, Explanation: *q.Explanation}
		for i, o := range opts {
			sample.Options = append(sample.Options, o.Text)
			if o.IsCorrect {
				sample.Correct = i
			}
		}
		if sample.Correct >= 0 {
			samples = append(samples, sample)
		}
	}

	return samples, nil
}
