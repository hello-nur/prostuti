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
	// Subject is the subject whose chapters are open on the page.
	Subject int64 `json:"subject"`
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
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	NameEn     string `json:"name_en"`
	NameBn     string `json:"name_bn"`
	Curriculum string `json:"curriculum"`
	stock
	count
}

// stock is how many of the chapters have enough questions.
type stock struct {
	Chapters int `json:"chapters"`
	Full     int `json:"full"`
}

func (s *stock) add(o stock) {
	s.Chapters += o.Chapters
	s.Full += o.Full
}

type trackRow struct {
	ID     int64  `json:"id"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
	Active bool   `json:"active"`
	Gaps   int    `json:"gaps"`
	// CanOpen is whether a hidden group may be opened: it has no gaps, or students had it before.
	CanOpen  bool         `json:"can_open"`
	Subjects []subjectRow `json:"subjects"`
}

type levelRow struct {
	ID     int64      `json:"id"`
	NameEn string     `json:"name_en"`
	NameBn string     `json:"name_bn"`
	Tracks []trackRow `json:"tracks"`
	stock
}

// Index sends the chapters of one subject only, the one that is open: there are far too many to send them all.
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
	open := []chapterRow{}
	for _, s := range subjects {
		row := subjectRow{ID: s.ID, Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn, Curriculum: s.Curriculum}
		for _, c := range s.Chapters {
			n := counts[c.ID]
			if s.ID == filters.Subject {
				open = append(open, chapterRow{ID: c.ID, Number: c.Number, Name: c.Name, Curriculum: c.Curriculum, count: n})
			}
			row.Chapters++
			if n.Published >= cfg.CoverageTarget {
				row.Full++
			}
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
	opened, err := actions.TracksOpenedBefore(r)
	if err != nil {
		return web.Fail(err)
	}
	tree := []levelRow{}
	all, counted := stock{}, map[int64]bool{}
	for _, l := range levels {
		level := levelRow{ID: l.ID, NameEn: l.NameEn, NameBn: l.NameBn, Tracks: []trackRow{}}
		inLevel := map[int64]bool{}
		for _, t := range l.Tracks {
			track := trackRow{ID: t.ID, NameEn: t.NameEn, NameBn: t.NameBn, Active: t.Active, Gaps: gaps[t.ID],
				CanOpen: gaps[t.ID] == 0 || opened[t.ID], Subjects: []subjectRow{}}
			for _, s := range t.Subjects {
				if row, ok := rows[s.ID]; ok && row.Chapters > 0 {
					track.Subjects = append(track.Subjects, row)
					// Groups share subjects, which count once.
					if !inLevel[s.ID] {
						inLevel[s.ID] = true
						level.add(row.stock)
					}
					if !counted[s.ID] {
						counted[s.ID] = true
						all.add(row.stock)
					}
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
		"total":     all,
		"chapters":  open,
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
