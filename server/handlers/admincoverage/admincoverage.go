// Package admincoverage shows how many questions each chapter has, so the content team sees where questions are missing.
package admincoverage

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
	"app/settings"
)

type Filters struct {
	Curriculum string `json:"curriculum"`
}

type count struct {
	Published int `json:"published"`
	Review    int `json:"review"`
}

type chapterRow struct {
	ID         int64  `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	Curriculum string `json:"curriculum"`
	count
}

type subjectRow struct {
	ID         int64        `json:"id"`
	Slug       string       `json:"slug"`
	NameEn     string       `json:"name_en"`
	NameBn     string       `json:"name_bn"`
	Curriculum string       `json:"curriculum"`
	Chapters   []chapterRow `json:"chapters"`
	count
}

type trackRow struct {
	ID       int64        `json:"id"`
	NameEn   string       `json:"name_en"`
	NameBn   string       `json:"name_bn"`
	Active   bool         `json:"active"`
	Gaps     int          `json:"gaps"`
	Subjects []subjectRow `json:"subjects"`
}

type levelRow struct {
	ID     int64      `json:"id"`
	NameEn string     `json:"name_en"`
	NameBn string     `json:"name_bn"`
	Tracks []trackRow `json:"tracks"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	scopes, everywhere := access.Scopes(permissions.QuestionsView)

	subjectsQuery := model.Query[models.Subject]().
		WithQuery("chapters", func(q *model.Builder[models.Chapter]) *model.Builder[models.Chapter] {
			if filters.Curriculum != "" {
				q = q.WhereEq("curriculum", filters.Curriculum)
			}
			return q.OrderBy("number")
		})
	subjects, err := actions.InSubjectScope(subjectsQuery, "id", scopes, everywhere).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := chapterCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := map[int64]subjectRow{}
	for _, s := range subjects {
		row := subjectRow{ID: s.ID, Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Curriculum: s.Curriculum, Chapters: []chapterRow{}}
		for _, c := range s.Chapters {
			n := counts[c.ID]
			row.Chapters = append(row.Chapters, chapterRow{ID: c.ID, Number: c.Number, Name: c.Name, Curriculum: c.Curriculum, count: n})
			row.Published += n.Published
			row.Review += n.Review
		}
		rows[s.ID] = row
	}

	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.OrderBy("sort").WithQuery("subjects", func(q *model.Builder[models.Subject]) *model.Builder[models.Subject] {
				return q.OrderBy("subject_track.sort")
			})
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gaps, err := actions.TrackGaps(r, cfg.CoverageTarget)
	if err != nil {
		return web.Fail(err)
	}
	tree := []levelRow{}
	for _, l := range levels {
		level := levelRow{ID: l.ID, NameEn: l.NameEn, NameBn: l.NameBn, Tracks: []trackRow{}}
		for _, t := range l.Tracks {
			track := trackRow{ID: t.ID, NameEn: t.NameEn, NameBn: t.NameBn, Active: t.Active, Gaps: gaps[t.ID], Subjects: []subjectRow{}}
			for _, s := range t.Subjects {
				if row, ok := rows[s.ID]; ok && len(row.Chapters) > 0 {
					track.Subjects = append(track.Subjects, row)
				}
			}
			if len(track.Subjects) > 0 {
				level.Tracks = append(level.Tracks, track)
			}
		}
		if len(level.Tracks) > 0 {
			tree = append(tree, level)
		}
	}

	user := models.CurrentUser(r)
	return inertia.Render("Admin/Coverage", inertia.Props{
		"canSwitch": user.Can(r, permissions.SyllabusEdit, models.Anywhere),
		"levels":    tree,
		"target":    cfg.CoverageTarget,
		"curricula": cfg.Curricula,
		"filters":   filters,
	})
}

// chapterCounts counts each chapter's published and in-review questions.
func chapterCounts(r *web.Request) (map[int64]count, error) {
	rows, err := db.Select[struct {
		ChapterID int64 `db:"chapter_id"`
		Published int   `db:"published"`
		Review    int   `db:"review"`
	}](r, `select chapter_id,
			count(*) filter (where status = ?) as published,
			count(*) filter (where status = ?) as review
		from questions group by chapter_id`, models.Published, models.InReview)
	if err != nil {
		return nil, err
	}

	out := make(map[int64]count, len(rows))
	for _, row := range rows {
		out[row.ChapterID] = count{Published: row.Published, Review: row.Review}
	}

	return out, nil
}
