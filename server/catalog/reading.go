package catalog

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// MarkReading tells which of the subject's chapters can be read, in either version: from the textbook's pages or from a
// published text.
func MarkReading(ctx context.Context, subject models.Subject, chapters []models.Chapter) error {
	ids := make([]int64, len(chapters))
	for i, c := range chapters {
		ids[i] = c.ID
	}
	with, err := db.Table("chapter_readings").WhereIn("chapter_id", ids).WhereEq("published", true).Distinct().Pluck[int64](ctx, "chapter_id")
	if err != nil {
		return err
	}
	has := map[int64]bool{}
	for _, id := range with {
		has[id] = true
	}
	for i := range chapters {
		chapters[i].HasReading = has[chapters[i].ID] || chapters[i].BookPages(subject, models.BanglaVersion) != nil
	}

	return nil
}

// Reading is the chapter's published text in the given version, or in the other version when only that is ready, or
// nil.
func Reading(ctx context.Context, chapterID int64, version string) (*models.ChapterReading, error) {
	texts, err := model.Query[models.ChapterReading]().WhereEq("chapter_id", chapterID).WhereEq("published", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	var found *models.ChapterReading
	for i, t := range texts {
		if t.Version == version || found == nil {
			found = &texts[i]
		}
	}

	return found, nil
}

// TextFirst reports whether a chapter opens as our own text and not as the textbook's pages. The pages come first only
// when they are in the student's version and the text is not. Either may be nil.
func TextFirst(subject models.Subject, text *models.ChapterReading, pages *models.BookPages, version string) bool {
	if text == nil {
		return false
	}

	return pages == nil || subject.OneVersion || text.Version == version || pages.Version != version
}

// Contents are the subject's chapters as its book lists them, each with the lessons it is divided into. Chapters that hold
// only questions are left out, unless most of the subject cannot be read yet.
func Contents(ctx context.Context, subject models.Subject, version string) ([]ContentsChapter, error) {
	chapters, err := model.Query[models.Chapter]().WhereEq("subject_id", subject.ID).OrderBy("number").Get(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(chapters))
	for i, c := range chapters {
		ids[i] = c.ID
	}
	texts, err := model.Query[models.ChapterReading]().WhereIn("chapter_id", ids).WhereEq("published", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	byChapter := map[int64]*models.ChapterReading{}
	for i, t := range texts {
		if byChapter[t.ChapterID] == nil || t.Version == version {
			byChapter[t.ChapterID] = &texts[i]
		}
	}

	list := make([]ContentsChapter, len(chapters))
	for i, c := range chapters {
		text, pages := byChapter[c.ID], c.BookPages(subject, version)
		list[i] = ContentsChapter{ID: c.ID, Number: c.Number, Name: c.In(version).Name, HasReading: text != nil || pages != nil, Lessons: []string{}}
		if TextFirst(subject, text, pages, version) {
			list[i].Lessons = text.Lessons()
		}
	}
	if ready := slices.DeleteFunc(slices.Clone(list), func(c ContentsChapter) bool { return !c.HasReading }); followsBook(len(ready), len(list)) {
		return ready, nil
	}

	return list, nil
}

// followsBook reports whether a subject's readable chapters are its book's. Once most of them open, one that does not
// holds only questions and is not in the book.
func followsBook(readable, all int) bool {
	return readable > all/2
}

// ContentsSizes counts what Contents lists for each subject, without reading the texts.
func ContentsSizes(ctx context.Context, subjects []models.Subject) (map[int64]int, error) {
	ids := make([]int64, len(subjects))
	for i, s := range subjects {
		ids[i] = s.ID
	}
	chapters, err := model.Query[models.Chapter]().WhereIn("subject_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	written, err := db.Table("chapter_readings").
		WhereRaw("chapter_id in (select id from chapters where subject_id = any(?))", ids).
		WhereEq("published", true).Distinct().Pluck[int64](ctx, "chapter_id")
	if err != nil {
		return nil, err
	}

	sizes := map[int64]int{}
	for _, s := range subjects {
		all, readable := 0, 0
		for _, c := range chapters {
			if c.SubjectID != s.ID {
				continue
			}
			all++
			if slices.Contains(written, c.ID) || c.BookPages(s, models.BanglaVersion) != nil {
				readable++
			}
		}
		sizes[s.ID] = all
		if followsBook(readable, all) {
			sizes[s.ID] = readable
		}
	}

	return sizes, nil
}

// ContentsChapter is one line of a book's table of contents.
type ContentsChapter struct {
	ID         int64  `json:"id"`
	Number     int    `json:"number"`
	Name       string `json:"name"`
	HasReading bool   `json:"has_reading"`
	// Lessons are the names of the parts of our own text; empty while the chapter opens as pages of the textbook.
	Lessons []string `json:"lessons"`
}
