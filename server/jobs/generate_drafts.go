package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
)

// GenerateDrafts writes AI questions for one chapter and puts the ones a second AI agrees with in the review queue.
type GenerateDrafts struct {
	ChapterID  int64
	Count      int
	Difficulty int
	Language   string
	UserID     *int64
}

func (GenerateDrafts) JobName() string { return "questions.generate-drafts" }

func (GenerateDrafts) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: 8 * time.Minute}
}

func (j GenerateDrafts) Handle(ctx context.Context) error {
	_, err := j.Run(ctx)
	return err
}

// Run returns how many drafts it saved.
func (j GenerateDrafts) Run(ctx context.Context) (int, error) {
	client := services.From(ctx).AI
	if !client.Configured() {
		return 0, ai.ErrNotConfigured
	}

	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, j.ChapterID)
	if err != nil {
		return 0, err
	}

	existing, err := model.Query[models.Question]().
		WhereEq("chapter_id", chapter.ID).
		WhereNe("status", models.Rejected).
		Latest("created_at").
		Limit(400).
		Pluck[string](ctx, "stem")
	if err != nil {
		return 0, err
	}

	saved := 0
	var lastErr error
	for round := 0; round < 4 && saved < j.Count; round++ {
		need := min(10, j.Count-saved+2)
		drafts, err := client.Write(ctx, ai.Brief{
			Subject:    chapter.Subject.NameEn,
			Level:      LevelName(chapter.Subject.Slug),
			Chapter:    chapter.Name,
			Count:      need,
			Difficulty: j.Difficulty,
			Language:   j.Language,
			Seen:       recent(existing, 25),
			UserID:     j.UserID,
		})
		if err != nil {
			lastErr = err
			continue
		}

		var fresh []ai.Draft
		for _, d := range drafts {
			if !ai.TooSimilar(d.Question, existing) {
				fresh = append(fresh, d)
				existing = append(existing, d.Question)
			}
		}

		checked, err := client.Examine(ctx, chapter.Subject.NameEn, fresh, j.UserID)
		if err != nil {
			lastErr = err
			continue
		}

		for _, d := range checked {
			if saved >= j.Count {
				break
			}
			_, err := actions.CreateQuestion(ctx, actions.QuestionInput{
				SubjectID:    chapter.SubjectID,
				ChapterID:    chapter.ID,
				Stem:         d.Question,
				Options:      d.Options,
				Correct:      d.Answer,
				Explanation:  d.Explanation,
				Difficulty:   j.Difficulty,
				Status:       models.InReview,
				Origin:       models.FromAI,
				ExaminerNote: "A second AI solved it independently and agreed with the answer.",
				CreatedBy:    j.UserID,
			})
			if err != nil {
				lastErr = err
				continue
			}
			saved++
		}
	}

	if saved == 0 && lastErr != nil {
		return 0, fmt.Errorf("no questions saved: %w", lastErr)
	}
	if saved == 0 {
		return 0, errors.New("the AI wrote no questions that passed the checks")
	}

	return saved, nil
}

func LevelName(subjectSlug string) string {
	switch {
	case strings.HasPrefix(subjectSlug, "ssc_"):
		return "SSC (Class 9-10)"
	case strings.HasPrefix(subjectSlug, "hsc_"):
		return "HSC (Class 11-12)"
	case strings.HasPrefix(subjectSlug, "gk_"):
		return "university admission test"
	default:
		return "SSC and HSC"
	}
}

func recent(stems []string, n int) []string {
	out := make([]string, 0, n)
	for _, s := range stems[:min(n, len(stems))] {
		if r := []rune(s); len(r) > 90 {
			s = string(r[:90]) + "…"
		}
		out = append(out, s)
	}

	return out
}
