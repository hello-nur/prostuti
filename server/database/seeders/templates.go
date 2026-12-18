package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// bcs50 is the 50th BCS preliminary: 200 marks in 2 hours, with 0.5 cut for each wrong answer.
var bcs50 = []struct {
	subject string
	count   int
}{
	{"job_ban", 30}, {"job_eng", 30}, {"job_bd", 25}, {"job_int", 25}, {"job_geo", 10},
	{"job_sci", 15}, {"job_ict", 15}, {"job_math", 20}, {"job_mental", 15}, {"job_ethics", 15},
}

// Templates adds the ready-made mock templates that are missing. It never changes one an admin edited.
func Templates(ctx context.Context) error {
	track, err := model.Query[models.Track]().WhereEq("slug", "job-bcs").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	parts := make([]models.TemplatePart, 0, len(bcs50))
	for _, p := range bcs50 {
		subject, err := model.Query[models.Subject]().WhereEq("slug", p.subject).First(ctx)
		if err != nil {
			return fmt.Errorf("bcs template subject %s: %w", p.subject, err)
		}
		parts = append(parts, models.TemplatePart{SubjectID: subject.ID, Count: p.count})
	}

	_, _, err = model.FirstOrCreate[models.MockTemplate](ctx,
		db.Values{"slug": "bcs-50-preliminary"},
		db.Values{
			"track_id": track.ID, "name_en": "BCS preliminary (50th BCS pattern)", "name_bn": "বিসিএস প্রিলিমিনারি (৫০তম বিসিএসের ধরন)",
			"duration_minutes": 120, "negative_mark": 0.5, "distribution": db.JSON[[]models.TemplatePart]{V: parts}, "active": true,
		},
	)

	return err
}
