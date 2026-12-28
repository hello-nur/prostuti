package migrations

import (
	"context"
	_ "embed"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// labContent is the first set of experiments. Every pair of substances has a result, so nothing is ever guessed.
//
//go:embed data/lab.json
var labContent []byte

// createLab adds the 3D lab: its experiments, the substances, mixtures and parts in them, and the practices students finish.
func createLab(ctx context.Context) error {
	err := schema.Create(ctx, "lab_experiments", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(40).Unique()
		table.String("subject").Length(20)
		// Name and the texts of an item hold [English, Bangla].
		table.JSONB("name")
		// Stages are ssc, hsc and adm, for who sees the experiment.
		table.JSONB("stages")
		table.Boolean("on").Default(true)
		table.Integer("sort").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "lab_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("lab_experiment_id").Constrained().CascadeOnDelete()
		// Kind is substance, mixture or part. A mixture's key is its two substances, such as water+oxygen.
		table.String("kind").Length(12)
		table.String("key").Length(60)
		table.String("formula").Length(200).Nullable()
		table.JSONB("texts")
		// Look is what the 3D picture plays, which only a new version of the lab changes.
		table.JSONB("look")
		table.Boolean("ssc").Default(true)
		table.Boolean("featured").Default(false)
		table.Boolean("on").Default(true)
		table.ForeignID("checked_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("checked_at").Nullable()
		table.Integer("sort").Default(0)
		table.Timestamps()
		table.Unique("lab_experiment_id", "key")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "lab_tries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// Ref is made where the practice was done, so that sending it twice counts once.
		table.String("ref").Length(40)
		table.String("subject").Length(20)
		table.String("experiment").Length(40)
		table.Date("day")
		table.Timestamp("created_at").UseCurrent()
		table.Unique("user_id", "ref")
		table.Index("user_id", "day")
	})
	if err != nil {
		return err
	}
	if err := addLabContent(ctx); err != nil {
		return err
	}

	return grant(ctx, "lab.manage", "admin")
}

func addLabContent(ctx context.Context) error {
	var experiments []struct {
		Key     string          `json:"key"`
		Subject string          `json:"subject"`
		Name    json.RawMessage `json:"name"`
		Stages  json.RawMessage `json:"stages"`
		Items   []struct {
			Kind     string          `json:"kind"`
			Key      string          `json:"key"`
			Formula  *string         `json:"formula"`
			Texts    json.RawMessage `json:"texts"`
			Look     json.RawMessage `json:"look"`
			SSC      bool            `json:"ssc"`
			Featured bool            `json:"featured"`
		} `json:"items"`
	}
	if err := json.Unmarshal(labContent, &experiments); err != nil {
		return err
	}
	for i, e := range experiments {
		id, err := db.SelectOne[int64](ctx, `insert into lab_experiments (key, subject, name, stages, sort, created_at, updated_at)
			values (?, ?, cast(? as jsonb), cast(? as jsonb), ?, now(), now()) returning id`, e.Key, e.Subject, string(e.Name), string(e.Stages), i)
		if err != nil {
			return err
		}
		for j, item := range e.Items {
			if _, err := db.Exec(ctx, `insert into lab_items (lab_experiment_id, kind, key, formula, texts, look, ssc, featured, sort, created_at, updated_at)
				values (?, ?, ?, ?, cast(? as jsonb), cast(? as jsonb), ?, ?, ?, now(), now())`,
				id, item.Kind, item.Key, item.Formula, string(item.Texts), string(item.Look), item.SSC, item.Featured, j); err != nil {
				return err
			}
		}
	}

	return nil
}
