package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

//go:embed data/routines.json
var routinesJSON []byte

// routineAdded marks a group whose routine for an exam was added, so a later deploy never brings back what staff removed.
const routineAdded = "routine.seeded"

type routineSeed struct {
	Exam       string `json:"exam"`
	Link       string `json:"link"`
	SourceName string `json:"source_name"`
	SourceLink string `json:"source_link"`
	Papers     []struct {
		Starts string   `json:"starts"`
		En     string   `json:"en"`
		Bn     string   `json:"bn"`
		Tracks []string `json:"tracks"`
	} `json:"papers"`
}

// ExamRoutines adds the published board exam dates with where they came from, once for each group. A group whose papers
// staff have already typed for those weeks keeps theirs.
func ExamRoutines(ctx context.Context) error {
	var seeds []routineSeed
	if err := json.Unmarshal(routinesJSON, &seeds); err != nil {
		return fmt.Errorf("read routine seeds: %w", err)
	}
	for _, seed := range seeds {
		papers := map[string][]models.ExamRoutine{}
		for _, p := range seed.Papers {
			starts, err := time.ParseInLocation("2006-01-02T15:04", p.Starts, actions.Dhaka)
			if err != nil {
				return fmt.Errorf("%s, %s: %w", seed.Exam, p.En, err)
			}
			for _, track := range p.Tracks {
				papers[track] = append(papers[track], models.ExamRoutine{
					PaperNameEn: p.En, PaperNameBn: p.Bn, StartsAt: starts,
					Link: &seed.Link, SourceName: &seed.SourceName, SourceLink: &seed.SourceLink,
				})
			}
		}
		for slug, list := range papers {
			if err := db.Transaction(ctx, func(ctx context.Context) error { return seedRoutine(ctx, seed.Exam, slug, list) }); err != nil {
				return fmt.Errorf("%s routine for %s: %w", seed.Exam, slug, err)
			}
		}
	}

	return nil
}

// seedRoutine adds one group's papers, which are in the order they are held.
func seedRoutine(ctx context.Context, exam, slug string, papers []models.ExamRoutine) error {
	track, err := model.Query[models.Track]().WhereEq("slug", slug).First(ctx)
	if err != nil {
		return err
	}
	done, err := model.Query[models.AuditLog]().WhereEq("action", routineAdded).WhereEq("subject_id", track.ID).
		WhereRaw("changes->>'exam' = ?", exam).Exists(ctx)
	if err != nil || done {
		return err
	}
	typed, err := model.Query[models.ExamRoutine]().WhereEq("track_id", track.ID).
		WhereRaw("starts_at between ? and ?", papers[0].StartsAt.AddDate(0, 0, -14), papers[len(papers)-1].StartsAt.AddDate(0, 0, 14)).Exists(ctx)
	if err != nil {
		return err
	}
	added := 0
	if !typed {
		for i := range papers {
			papers[i].TrackID = track.ID
			if err := model.Create(ctx, &papers[i]); err != nil {
				return err
			}
			added++
		}
	}
	subject := "track"

	return model.Create(ctx, &models.AuditLog{
		Action: routineAdded, SubjectType: &subject, SubjectID: &track.ID,
		Changes: &db.JSON[map[string]any]{V: map[string]any{"exam": exam, "papers": added}},
	})
}
