// Package admincomingsoon lists the subjects that students see as "Coming soon", with what each one still needs.
package admincomingsoon

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
	"app/settings"
)

// What a subject needs next before its first question reaches students.
const (
	needsChapters  = "chapters"
	needsReview    = "review"
	needsTranslate = "translate"
	needsEnglish   = "english"
	needsPages     = "pages"
	needsAI        = "ai"
	needsNothing   = "writing"
)

type group struct {
	Level   string `json:"level"`
	LevelBn string `json:"level_bn"`
	Track   string `json:"track"`
}

type row struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	// Groups are the open classes and groups that have the subject, in the order students see them.
	Groups   []group `json:"groups"`
	Chapters int     `json:"chapters"`
	// Sourced counts the chapters that the AI can write from: they have textbook pages or a chapter text.
	Sourced  int `json:"sourced"`
	Students int `json:"students"`
	Waiting  int `json:"waiting"`
	// Other counts the published questions that only the other version's students see.
	Other int    `json:"other"`
	Need  string `json:"need"`
}

type list struct {
	Version string `json:"version"`
	// Total counts every subject of the open groups that have this version.
	Total    int   `json:"total"`
	Subjects []row `json:"subjects"`
}

type stock struct {
	SubjectID int64 `db:"subject_id"`
	Published int   `db:"published"`
	Waiting   int   `db:"waiting"`
	Any       int   `db:"anywhere"`
}

func Index(r *web.Request) *web.Response {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsView)
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.WhereEq("active", true).OrderBy("sort").WithQuery("subjects", func(q *model.Builder[models.Subject]) *model.Builder[models.Subject] {
				return actions.InSubjectScope(q, "subjects.id", scopes, everywhere).OrderBy("subject_track.sort")
			})
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	lists := make([]list, len(models.StudyVersions))
	for i, version := range models.StudyVersions {
		if lists[i], err = comingSoon(r, levels, version, cfg.Pool); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Admin/ComingSoon", inertia.Props{"lists": lists})
}

// comingSoon finds the subjects without a question that students of the version can practise, by the same count as their
// home page. A subject that several groups share is listed once.
func comingSoon(ctx context.Context, levels []models.Level, version string, pool settings.Pool) (list, error) {
	out := list{Version: version, Subjects: []row{}}
	stocks, err := subjectStocks(ctx, version)
	if err != nil {
		return out, err
	}

	subjects := map[int64]models.Subject{}
	groups := map[int64][]group{}
	order := []int64{}
	for _, l := range levels {
		if version == models.EnglishVersion && !models.LevelHasEnglish(l.Slug) {
			continue
		}
		for _, t := range l.Tracks {
			for _, s := range t.Subjects {
				if _, seen := subjects[s.ID]; !seen {
					subjects[s.ID] = s
					order = append(order, s.ID)
				}
				groups[s.ID] = append(groups[s.ID], group{l.NameEn, l.NameBn, t.NameEn})
			}
		}
	}
	out.Total = len(order)
	order = slices.DeleteFunc(order, func(id int64) bool { return stocks[id].Published > 0 })

	slugs := make([]string, len(order))
	for i, id := range order {
		slugs[i] = subjects[id].Slug
	}
	chapters, err := actions.PoolChapters(ctx, slugs, pool)
	if err != nil {
		return out, err
	}
	bySubject := map[string][]actions.PoolChapter{}
	for _, c := range chapters {
		bySubject[c.Subject] = append(bySubject[c.Subject], c)
	}

	for _, id := range order {
		s, n := subjects[id], stocks[id]
		item := row{
			ID: s.ID, Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Groups: groups[id],
			Chapters: len(bySubject[s.Slug]), Waiting: n.Waiting, Other: n.Any,
		}
		for _, c := range bySubject[s.Slug] {
			item.Students = c.Students
			if c.Text || c.Pages {
				item.Sourced++
			}
		}
		item.Need = need(item, version == models.BanglaVersion || s.OneVersion, slices.Contains(pool.Subjects, s.Slug))
		out.Subjects = append(out.Subjects, item)
	}

	return out, nil
}

// need is the next step for a subject. The AI writes only in Bangla, or in the one language a subject has.
func need(s row, aiWrites, aiOn bool) string {
	switch {
	case s.Waiting > 0:
		return needsReview
	case s.Chapters == 0:
		return needsChapters
	case s.Other > 0:
		return needsTranslate
	case !aiWrites:
		return needsEnglish
	case s.Sourced == 0:
		return needsPages
	case !aiOn:
		return needsAI
	}

	return needsNothing
}

func subjectStocks(ctx context.Context, version string) (map[int64]stock, error) {
	rows, err := db.Select[stock](ctx, `select q.subject_id,
			count(*) filter (where q.status = ? and v.sees) as published,
			count(*) filter (where q.status = ? and v.sees) as waiting,
			count(*) filter (where q.status = ?) as anywhere
		from questions q cross join lateral (select `+models.VersionSQL("q")+` as sees) v
		where q.type = ? group by q.subject_id`,
		models.Published, models.InReview, models.Published, version, models.MCQ)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]stock, len(rows))
	for _, s := range rows {
		out[s.SubjectID] = s
	}

	return out, nil
}
