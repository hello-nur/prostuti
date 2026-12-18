package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createConceptCardsTable gives each topic a short card to read before practising it: the idea in Bangla and English,
// an optional picture and the key formula.
func createConceptCardsTable(ctx context.Context) error {
	return schema.Create(ctx, "concept_cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("topic_id").Unique().Constrained().CascadeOnDelete()
		table.Text("body_en")
		table.Text("body_bn")
		table.String("formula").Length(500).Nullable()
		table.String("image_path").Nullable()
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
}
