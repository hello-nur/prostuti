// Package adminpreview lets staff preview books and subjects by class/group, as students see them.
package adminpreview

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

type trackRow struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	NameEn string `json:"name_en"`
	NameBn string `json:"name_bn"`
}

type levelRow struct {
	Slug   string     `json:"slug"`
	NameEn string     `json:"name_en"`
	NameBn string     `json:"name_bn"`
	Tracks []trackRow `json:"tracks"`
}

type shelfRow struct {
	Slug     string        `json:"slug"`
	NameEn   string        `json:"name_en"`
	NameBn   string        `json:"name_bn"`
	Icon     *string       `json:"icon"`
	Books    []models.Book `json:"books"`
	Chapters int           `json:"chapters"`
}

type chapterRow struct {
	ID         int64  `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	HasReading bool   `json:"has_reading"`
	Questions  int    `json:"questions"`
	Importance int    `json:"importance"`
}

type groupQuery struct {
	Group string `json:"group"`
}

// Index shows all books for the selected group/class with a filter bar.
func Index(r *web.Request) *web.Response {
	levels, err := model.Query[models.Level]().
		WithQuery("tracks", func(q *model.Builder[models.Track]) *model.Builder[models.Track] {
			return q.OrderBy("sort")
		}).
		OrderBy("sort").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	levelRows := make([]levelRow, 0, len(levels))
	for _, lv := range levels {
		tracks := make([]trackRow, len(lv.Tracks))
		for i, t := range lv.Tracks {
			tracks[i] = trackRow{ID: t.ID, Slug: t.Slug, NameEn: t.NameEn, NameBn: t.NameBn}
		}
		levelRows = append(levelRows, levelRow{Slug: lv.Slug, NameEn: lv.NameEn, NameBn: lv.NameBn, Tracks: tracks})
	}

	q, err := r.Query[groupQuery]()
	if err != nil {
		return web.Fail(err)
	}
	group := q.Group

	// Default to first track.
	if group == "" {
		for _, lv := range levels {
			if len(lv.Tracks) > 0 {
				group = lv.Tracks[0].Slug
				break
			}
		}
	}

	var selectedTrack *trackRow
	shelves := []shelfRow{}

	if group != "" {
		track, subjects, err := catalog.TrackSubjects(r, group)
		if err != nil {
			return web.Fail(err)
		}
		if track != nil {
			t := trackRow{ID: track.ID, Slug: track.Slug, NameEn: track.NameEn, NameBn: track.NameBn}
			selectedTrack = &t
		}
		if len(subjects) > 0 {
			sizes, err := catalog.ContentsSizes(r, subjects)
			if err != nil {
				return web.Fail(err)
			}
			for _, s := range subjects {
				books := s.Books(models.BanglaVersion)
				if len(books) == 0 {
					continue
				}
				shelves = append(shelves, shelfRow{
					Slug: s.Slug, NameEn: s.NameEn, NameBn: s.NameBn,
					Icon: s.Icon, Books: books, Chapters: sizes[s.ID],
				})
			}
		}
	}

	return inertia.Render("Admin/Preview/Books", inertia.Props{
		"levels":  levelRows,
		"group":   group,
		"track":   selectedTrack,
		"shelves": shelves,
	})
}

// Show opens one subject's chapters as a book, so staff can see what a student reads.
func Show(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := catalog.Contents(r, subject, models.BanglaVersion)
	if err != nil {
		return web.Fail(err)
	}

	q, err := r.Query[groupQuery]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Preview/Book", inertia.Props{
		"subject":  subject,
		"books":    subject.Books(models.BanglaVersion),
		"chapters": chapters,
		"group":    q.Group,
	})
}

type neighbourRow struct {
	ID         int64  `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	HasReading bool   `json:"has_reading"`
}

// Chapter opens one chapter as a student reads it: its own text lesson by lesson, or its pages of the NCTB textbook.
func Chapter(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	version := models.BanglaVersion
	text, err := catalog.Reading(r, chapter.ID, version)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := catalog.SubjectChaptersIn(r, version, []int64{chapter.SubjectID}, false)
	if err != nil {
		return web.Fail(err)
	}
	if err := catalog.MarkReading(r, *chapter.Subject, chapters); err != nil {
		return web.Fail(err)
	}

	var before, after *neighbourRow
	for i, c := range chapters {
		if c.ID != chapter.ID {
			continue
		}
		if i > 0 {
			before = neighbour(chapters[i-1])
		}
		if i+1 < len(chapters) {
			after = neighbour(chapters[i+1])
		}
	}

	book := chapter.BookPages(*chapter.Subject, version)
	if book != nil {
		if err := catalog.FindCopy(r, *chapter.Subject, &book.Book); err != nil {
			return web.Fail(err)
		}
	}

	q, err := r.Query[groupQuery]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Preview/Chapter", inertia.Props{
		"chapter":   chapter.In(version),
		"book":      book,
		"text":      text,
		"textFirst": catalog.TextFirst(*chapter.Subject, text, book, version),
		"before":    before,
		"after":     after,
		"group":     q.Group,
	})
}

func neighbour(c models.Chapter) *neighbourRow {
	return &neighbourRow{ID: c.ID, Number: c.Number, Name: c.Name, HasReading: c.HasReading}
}

// SubjectDetail shows one subject's chapters in a read-only subject view.
func SubjectDetail(r *web.Request) *web.Response {
	subject, err := model.FromRouteBy[models.Subject](r, "subject", "slug")
	if err != nil {
		return web.Fail(err)
	}

	chapters, err := catalog.SubjectChaptersIn(r, models.BanglaVersion, []int64{subject.ID}, false)
	if err != nil {
		return web.Fail(err)
	}
	if err := catalog.MarkReading(r, subject, chapters); err != nil {
		return web.Fail(err)
	}

	rows := make([]chapterRow, len(chapters))
	for i, c := range chapters {
		q := 0
		if c.QuestionsCount != nil {
			q = *c.QuestionsCount
		}
		rows[i] = chapterRow{
			ID: c.ID, Number: c.Number, Name: c.Name,
			HasReading: c.HasReading, Questions: q, Importance: c.Importance,
		}
	}

	gq, err := r.Query[groupQuery]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Preview/Subject", inertia.Props{
		"subject":  subject,
		"chapters": rows,
		"group":    gq.Group,
	})
}
