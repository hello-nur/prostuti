package migrations

import (
	"context"

	"go.laravel.com/db"
)

// numberWrittenPartsFromOne renumbers the parts of creative questions saved from 0, so every part is counted from 1 as
// the answer forms and marking expect. Answers point at parts by ID, so they stay linked.
func numberWrittenPartsFromOne(ctx context.Context) error {
	_, err := db.Exec(ctx, `update cq_parts set part = part + 1
		where question_id in (select question_id from cq_parts where part = 0)`)

	return err
}
