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
	saved, err := writeChecked(ctx, order{j.ChapterID, j.Count, j.Difficulty, j.Language, j.UserID})

	return len(saved), err
}

// An order asks for count checked questions about one chapter.
type order struct {
	chapterID  int64
	count      int
	difficulty int
	language   string
	userID     *int64
}

// writeChecked has the AI write questions, drops near-duplicates, has a second AI solve them, and saves the confirmed ones for review.
func writeChecked(ctx context.Context, o order) ([]*models.Question, error) {
	client, err := services.AI(ctx)
	if err != nil {
		return nil, err
	}
	if !client.Configured() {
		return nil, ai.ErrNotConfigured
	}

	chapter, err := model.Query[models.Chapter]().With("subject").Find(ctx, o.chapterID)
	if err != nil {
		return nil, err
	}
	level, err := LevelName(ctx, chapter.SubjectID)
	if err != nil {
		return nil, err
	}

	existing, err := model.Query[models.Question]().
		WhereEq("chapter_id", chapter.ID).
		WhereNe("status", models.Rejected).
		Latest("created_at").
		Limit(400).
		Pluck[string](ctx, "stem")
	if err != nil {
		return nil, err
	}

	var saved []*models.Question
	var lastErr error
	for round := 0; round < 4 && len(saved) < o.count; round++ {
		need := min(10, o.count-len(saved)+2)
		drafts, err := client.Write(ctx, ai.Brief{
			Subject:    chapter.Subject.NameEn,
			Level:      level,
			Chapter:    chapter.Name,
			Count:      need,
			Difficulty: o.difficulty,
			Language:   o.language,
			Seen:       recent(existing, 25),
			UserID:     o.userID,
		})
		if errors.Is(err, ai.ErrBudget) {
			return saved, err
		}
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

		checked, err := client.Examine(ctx, chapter.Subject.NameEn, fresh, o.userID)
		if err != nil {
			lastErr = err
			continue
		}

		for _, d := range checked {
			if len(saved) >= o.count {
				break
			}
			q, err := actions.CreateQuestion(ctx, actions.QuestionInput{
				SubjectID:    chapter.SubjectID,
				ChapterID:    chapter.ID,
				Stem:         d.Question,
				Options:      d.Options,
				Correct:      d.Answer,
				Explanation:  d.Explanation,
				Difficulty:   o.difficulty,
				Status:       models.InReview,
				Origin:       models.FromAI,
				ExaminerNote: "A second AI solved it independently and agreed with the answer.",
				CreatedBy:    o.userID,
			})
			if err != nil {
				lastErr = err
				continue
			}
			saved = append(saved, q)
		}
	}

	if len(saved) == 0 && lastErr != nil {
		return nil, fmt.Errorf("no questions saved: %w", lastErr)
	}
	if len(saved) == 0 {
		return nil, errors.New("the AI wrote no questions that passed the checks")
	}

	return saved, nil
}

// knownLevels describe the launch levels the way board question setters do...
var knownLevels = map[string]string{
	"ssc":       "SSC (Class 9-10)",
	"hsc":       "HSC (Class 11-12)",
	"admission": "university admission test",
}

// LevelName describes who studies a subject, from the levels whose groups include it.
func LevelName(ctx context.Context, subjectID int64) (string, error) {
	levels, err := model.Query[models.Level]().
		WhereIn("id", model.Query[models.Track]().
			Join("subject_track", "subject_track.track_id", "=", "tracks.id").
			WhereEq("subject_track.subject_id", subjectID).
			Select("tracks.level_id")).
		OrderBy("sort").
		Get(ctx)
	if err != nil {
		return "", err
	}

	names := make([]string, 0, len(levels))
	for _, l := range levels {
		if known, ok := knownLevels[l.Slug]; ok {
			names = append(names, known)
		} else {
			names = append(names, l.NameEn)
		}
	}
	if len(names) == 0 {
		return "Bangladeshi school", nil
	}

	return strings.Join(names, " and "), nil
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
