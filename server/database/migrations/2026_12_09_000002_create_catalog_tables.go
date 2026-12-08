package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCatalogTables(ctx context.Context) error {
	err := schema.Create(ctx, "levels", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(30).Unique()
		table.String("name_en")
		table.String("name_bn")
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "tracks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("level_id").Constrained().CascadeOnDelete()
		table.String("slug").Length(40).Unique()
		table.String("name_en")
		table.String("name_bn")
		table.Double("negative_mark").Default(0)
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "subjects", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(40).Unique()
		table.String("name_en")
		table.String("name_bn")
		table.String("icon").Length(16).Nullable()
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "subject_track", func(table *schema.Blueprint) {
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.ForeignID("track_id").Constrained().CascadeOnDelete()
		table.Integer("sort").Default(0)

		table.Unique("subject_id", "track_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "chapters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("subject_id").Constrained().CascadeOnDelete()
		table.Integer("number")
		table.String("name")
		table.Timestamps()

		table.Unique("subject_id", "number")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "topics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("chapter_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()

		table.Unique("chapter_id", "name")
	})
}
