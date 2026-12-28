package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLegalTexts keeps every version of the privacy policy and the terms of use that admins save.
func createLegalTexts(ctx context.Context) error {
	return schema.Create(ctx, "legal_texts", func(table *schema.Blueprint) {
		table.ID()
		// Page is privacy or terms.
		table.String("page").Length(20)
		table.Text("body_en")
		// BodyBn is empty until someone writes the Bangla; the English shows in its place.
		table.Text("body_bn").Default("")
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Index("page", "id")
	})
}
