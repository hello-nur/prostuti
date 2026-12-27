package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addClaude keeps the students' own Claude keys and the price of each request to it.
func addClaude(ctx context.Context) error {
	err := schema.Alter(ctx, "ai_requests", func(table *schema.Blueprint) {
		table.BigInteger("micros").Default(0)
		// "ielts-speaking-transcribe" and purposes that end in "_own_key" did not fit in 20 letters.
		table.String("purpose").Length(60).Change()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "ai_keys", func(table *schema.Blueprint) {
		table.Text("claude_key").Nullable()
	})
}
