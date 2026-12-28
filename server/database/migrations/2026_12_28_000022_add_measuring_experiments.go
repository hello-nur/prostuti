package migrations

import (
	"context"
	_ "embed"
	"encoding/json"

	"go.laravel.com/db"
)

// measuringContent is the experiments where students read the instruments themselves, with the theory, steps and viva
// questions of each practical.
//
//go:embed data/lab_measuring.json
var measuringContent []byte

func addMeasuringExperiments(ctx context.Context) error {
	var experiments []struct {
		Key     string          `json:"key"`
		Subject string          `json:"subject"`
		Name    json.RawMessage `json:"name"`
		Stages  json.RawMessage `json:"stages"`
		Items   []struct {
			Kind  string          `json:"kind"`
			Key   string          `json:"key"`
			Texts json.RawMessage `json:"texts"`
		} `json:"items"`
	}
	if err := json.Unmarshal(measuringContent, &experiments); err != nil {
		return err
	}
	for _, e := range experiments {
		id, err := db.SelectOne[int64](ctx, `insert into lab_experiments (key, subject, name, stages, sort, created_at, updated_at)
			values (?, ?, cast(? as jsonb), cast(? as jsonb), (select coalesce(max(sort), 0) + 1 from lab_experiments), now(), now())
			returning id`, e.Key, e.Subject, string(e.Name), string(e.Stages))
		if err != nil {
			return err
		}
		for i, item := range e.Items {
			if _, err := db.Exec(ctx, `insert into lab_items (lab_experiment_id, kind, key, texts, look, sort, created_at, updated_at)
				values (?, ?, ?, cast(? as jsonb), '{}', ?, now(), now())`, id, item.Kind, item.Key, string(item.Texts), i); err != nil {
				return err
			}
		}
	}

	return nil
}
