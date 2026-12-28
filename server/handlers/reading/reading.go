// Package reading opens a chapter: our own text, lesson by lesson, or its pages of the NCTB textbook.
package reading

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/catalog"
	"app/models"
)

// neighbour is the chapter before or after this one.
type neighbour struct {
	ID         int64  `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	HasReading bool   `json:"has_reading"`
}

func Show(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	version := models.StudyVersion(r)
	text, err := catalog.Reading(r, chapter.ID, version)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := catalog.SubjectChapters(r, []int64{chapter.SubjectID})
	if err != nil {
		return web.Fail(err)
	}
	if err := catalog.MarkReading(r, *chapter.Subject, chapters); err != nil {
		return web.Fail(err)
	}
	cards, err := catalog.SubjectCards(r, chapter.SubjectID)
	if err != nil {
		return web.Fail(err)
	}
	own := []catalog.SubjectCard{}
	for _, c := range cards {
		if c.ChapterID == chapter.ID {
			own = append(own, c)
		}
	}

	var before, after *neighbour
	questions := 0
	for i, c := range chapters {
		if c.ID != chapter.ID {
			continue
		}
		if c.QuestionsCount != nil {
			questions = *c.QuestionsCount
		}
		if i > 0 {
			before = near(chapters[i-1])
		}
		if i+1 < len(chapters) {
			after = near(chapters[i+1])
		}
	}

	book := chapter.BookPages(*chapter.Subject, version)
	if book != nil {
		if err := catalog.FindCopy(r, *chapter.Subject, &book.Book); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Reading/Show", inertia.Props{
		"chapter":   chapter.In(version),
		"book":      book,
		"text":      text,
		"textFirst": catalog.TextFirst(*chapter.Subject, text, book, version),
		"cards":     own,
		"questions": questions,
		"before":    before,
		"after":     after,
	})
}

func near(c models.Chapter) *neighbour {
	return &neighbour{ID: c.ID, Number: c.Number, Name: c.Name, HasReading: c.HasReading}
}
