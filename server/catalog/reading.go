package catalog

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// MarkReading tells which of the chapters have a published text to read, in either version.
func MarkReading(ctx context.Context, chapters []models.Chapter) error {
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
		chapters[i].HasReading = has[chapters[i].ID]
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
