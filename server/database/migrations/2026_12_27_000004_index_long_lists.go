package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// indexLongLists adds the indexes that lists, counts and deletes need once the tables hold tens of thousands of rows.
// PostgreSQL does not index a foreign key by itself.
func indexLongLists(ctx context.Context) error {
	for _, list := range []struct {
		table   string
		columns [][]string
	}{
		{"questions", [][]string{{"subject_id", "status", "type"}, {"topic_id"}, {"created_by"}, {"reviewed_by"}, {"updated_at", "id"}, {"copied_from"}, {"merged_into"}, {"ai_batch_id"}}},
		{"attempt_answers", [][]string{{"question_id"}, {"option_id"}}},
		{"board_questions", [][]string{{"status", "created_at"}, {"user_id"}}},
		{"board_answers", [][]string{{"board_question_id"}, {"teacher_id"}}},
		{"audit_logs", [][]string{{"user_id"}}},
		{"reports", [][]string{{"user_id"}}},
		{"students", [][]string{{"school_id"}}},
		{"review_items", [][]string{{"question_id"}}},
		{"bookmarks", [][]string{{"question_id"}}},
		{"quest_progress", [][]string{{"user_id"}}},
		{"guardian_links", [][]string{{"student_id"}}},
		{"study_group_posts", [][]string{{"question_id"}}},
	} {
		err := schema.Alter(ctx, list.table, func(table *schema.Blueprint) {
			for _, columns := range list.columns {
				table.Index(columns...)
			}
		})
		if err != nil {
			return err
		}
	}

	return nil
}
