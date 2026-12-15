package seeders

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "catalog", Run: Catalog, WithoutEvents: true},
	{Name: "bank", Run: Bank, WithoutEvents: true},
}

//go:embed data/catalog.json
var catalogJSON []byte

//go:embed data/questions.json
var questionsJSON []byte

type catalogFile struct {
	Levels []struct {
		Slug   string `json:"slug"`
		NameEn string `json:"name_en"`
		NameBn string `json:"name_bn"`
		Tracks []struct {
			Slug         string   `json:"slug"`
			NameEn       string   `json:"name_en"`
			NameBn       string   `json:"name_bn"`
			NegativeMark float64  `json:"negative_mark"`
			Subjects     []string `json:"subjects"`
		} `json:"tracks"`
	} `json:"levels"`
	Subjects []struct {
		Slug     string   `json:"slug"`
		NameEn   string   `json:"name_en"`
		NameBn   string   `json:"name_bn"`
		Icon     string   `json:"icon"`
		Chapters []string `json:"chapters"`
	} `json:"subjects"`
}

type bankQuestion struct {
	Subject     string   `json:"subject"`
	Chapter     int      `json:"chapter"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
}

// Catalog adds any missing levels, groups, subjects and chapters. It never overwrites admin edits, so it is safe on every deploy.
func Catalog(ctx context.Context) error {
	var file catalogFile
	if err := json.Unmarshal(catalogJSON, &file); err != nil {
		return fmt.Errorf("read catalog: %w", err)
	}

	subjectIDs := map[string]int64{}
	for i, s := range file.Subjects {
		subject, _, err := model.FirstOrCreate[models.Subject](ctx,
			db.Values{"slug": s.Slug},
			db.Values{"name_en": s.NameEn, "name_bn": s.NameBn, "icon": s.Icon, "sort": i},
		)
		if err != nil {
			return fmt.Errorf("subject %s: %w", s.Slug, err)
		}
		subjectIDs[s.Slug] = subject.ID

		for n, name := range s.Chapters {
			_, _, err := model.FirstOrCreate[models.Chapter](ctx,
				db.Values{"subject_id": subject.ID, "number": n + 1},
				db.Values{"name": name},
			)
			if err != nil {
				return fmt.Errorf("chapter %s %d: %w", s.Slug, n+1, err)
			}
		}
	}

	for i, l := range file.Levels {
		level, _, err := model.FirstOrCreate[models.Level](ctx,
			db.Values{"slug": l.Slug},
			db.Values{"name_en": l.NameEn, "name_bn": l.NameBn, "sort": i},
		)
		if err != nil {
			return fmt.Errorf("level %s: %w", l.Slug, err)
		}

		for j, t := range l.Tracks {
			track, created, err := model.FirstOrCreate[models.Track](ctx,
				db.Values{"slug": t.Slug},
				db.Values{"level_id": level.ID, "name_en": t.NameEn, "name_bn": t.NameBn, "negative_mark": t.NegativeMark, "sort": j},
			)
			if err != nil {
				return fmt.Errorf("track %s: %w", t.Slug, err)
			}
			if !created {
				continue
			}

			links := map[int64]db.Values{}
			for k, slug := range t.Subjects {
				id, ok := subjectIDs[slug]
				if !ok {
					return fmt.Errorf("track %s lists unknown subject %s", t.Slug, slug)
				}
				links[id] = db.Values{"sort": k}
			}
			if _, err := model.SyncWith(ctx, &track, "subjects", links); err != nil {
				return fmt.Errorf("track %s subjects: %w", t.Slug, err)
			}
		}
	}

	return nil
}

// Bank adds the Android app's built-in questions that the database does not have yet, so questions added to the app
// later reach the server on the next deploy. A question counts as present when its subject already has one with the same
// text, whoever wrote it, so admin edits and deletions of other questions are left alone.
func Bank(ctx context.Context) error {
	var questions []bankQuestion
	if err := json.Unmarshal(questionsJSON, &questions); err != nil {
		return fmt.Errorf("read questions: %w", err)
	}

	chapters, err := model.Query[models.Chapter]().With("subject").Get(ctx)
	if err != nil {
		return err
	}
	chapterIDs := map[string]models.Chapter{}
	for _, c := range chapters {
		chapterIDs[fmt.Sprintf("%s/%d", c.Subject.Slug, c.Number)] = c
	}

	var present []struct {
		SubjectID int64  `db:"subject_id"`
		Stem      string `db:"stem"`
	}
	if err := db.Table("questions").Select("subject_id", "stem").GetInto(ctx, &present); err != nil {
		return err
	}
	have := map[string]bool{}
	for _, p := range present {
		have[fmt.Sprintf("%d/%s", p.SubjectID, p.Stem)] = true
	}

	for _, q := range questions {
		chapter, ok := chapterIDs[fmt.Sprintf("%s/%d", q.Subject, q.Chapter+1)]
		if !ok {
			return fmt.Errorf("unknown chapter %s %d for %q", q.Subject, q.Chapter, q.Stem)
		}
		if have[fmt.Sprintf("%d/%s", chapter.SubjectID, q.Stem)] {
			continue
		}

		_, err := actions.CreateQuestion(ctx, actions.QuestionInput{
			SubjectID:   chapter.SubjectID,
			ChapterID:   chapter.ID,
			Stem:        q.Stem,
			Options:     q.Options,
			Correct:     q.Correct,
			Explanation: q.Explanation,
			Difficulty:  3,
			Status:      models.Published,
			Origin:      models.FromBank,
			SourceNote:  "Prostuti app built-in bank",
		})
		if err != nil {
			return fmt.Errorf("question %q: %w", q.Stem, err)
		}
	}

	return nil
}
