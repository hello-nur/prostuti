package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// moveBoardTagsToSources records the board exams that imported questions noted in their text, such as [D.B-19], so
// students see them as a badge.
func moveBoardTagsToSources(ctx context.Context) error {
	rows, err := db.Select[struct {
		ID      int64  `db:"id"`
		Stem    string `db:"stem"`
		Subject string `db:"subject"`
	}](ctx, `select q.id, q.stem, s.slug as subject from questions q join subjects s on s.id = q.subject_id
		where q.origin = 'import' and q.stem like '%.B-%]%'`)
	if err != nil {
		return err
	}
	for _, row := range rows {
		stem, sources := models.CutBoardTags(row.Subject, row.Stem)
		if len(sources) == 0 {
			continue
		}
		if _, err := db.Table("questions").WhereEq("id", row.ID).Update(ctx, db.Values{"stem": stem, "updated_at": date.Now(ctx)}); err != nil {
			return fmt.Errorf("clean question %d: %w", row.ID, err)
		}
		for _, s := range sources {
			_, err := db.Exec(ctx, `insert into question_sources (question_id, exam, board, year) select ?, ?, ?, ?
				where not exists (select 1 from question_sources where question_id = ? and exam = ? and board = ? and year = ?)`,
				row.ID, s.Exam, *s.Board, *s.Year, row.ID, s.Exam, *s.Board, *s.Year)
			if err != nil {
				return fmt.Errorf("add the source of question %d: %w", row.ID, err)
			}
		}
	}

	return nil
}
