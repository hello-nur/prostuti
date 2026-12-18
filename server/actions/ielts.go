package actions

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

var (
	ErrIELTSOff      = errors.New("IELTS Writing scoring is turned off right now")
	ErrIELTSTooShort = errors.New("write at least 50 words so there is enough to score")
)

// IELTSSubject holds the Writing prompts: chapter 1 is Task 1, chapter 2 is Task 2.
const IELTSSubject = "ielts_writing"

// IELTSPrompts are the published Writing prompts, Task 1 first.
func IELTSPrompts(ctx context.Context) ([]models.Question, error) {
	return model.Query[models.Question]().WhereEq("type", models.Writing).WhereEq("status", models.Published).
		WhereRaw("subject_id in (select id from subjects where slug = ?)", IELTSSubject).With("chapter").
		OrderBy("chapter_id").OrderBy("id").Get(ctx)
}

// IELTSUsed counts the answers a student sent for scoring in the last 24 hours, failed ones aside.
func IELTSUsed(ctx context.Context, userID int64) (int, error) {
	n, err := model.Query[models.IELTSWriting]().WhereEq("user_id", userID).WhereNe("status", models.WritingFailed).
		WhereGe("created_at", date.Now(ctx).Add(-24*time.Hour)).Count(ctx)

	return int(n), err
}

// IELTSOpen returns the daily limit when a student may send an answer now, or why not.
func IELTSOpen(ctx context.Context, userID int64) (int, error) {
	cfg, err := studyAI(ctx)
	if err != nil {
		return cfg.IELTSPerDay, err
	}
	if cfg.IELTSPerDay <= 0 {
		return 0, ErrIELTSOff
	}
	used, err := IELTSUsed(ctx, userID)
	if err != nil {
		return cfg.IELTSPerDay, err
	}
	if used >= cfg.IELTSPerDay {
		return cfg.IELTSPerDay, ErrAILimit
	}

	return cfg.IELTSPerDay, nil
}

// StartIELTSWriting saves a student's answer to a Writing prompt; jobs.ScoreIELTSWriting then scores it.
func StartIELTSWriting(ctx context.Context, user *models.User, prompt models.Question, essay string) (*models.IELTSWriting, error) {
	if _, err := IELTSOpen(ctx, user.ID); err != nil {
		return nil, err
	}
	essay = strings.TrimSpace(essay)
	words := len(strings.Fields(essay))
	if words < 50 {
		return nil, ErrIELTSTooShort
	}
	task := 2
	if prompt.Chapter != nil && prompt.Chapter.Number == 1 {
		task = 1
	}
	w := models.IELTSWriting{UserID: user.ID, QuestionID: prompt.ID, Task: task, Essay: essay, Words: words, Status: models.WritingPending}
	if err := model.Create(ctx, &w); err != nil {
		return nil, err
	}

	return &w, nil
}

// OverallBand averages the four criteria the IELTS way: to the nearest half band, with quarters rounded up.
func OverallBand(task, coherence, lexical, grammar float64) float64 {
	avg := (task + coherence + lexical + grammar) / 4

	return math.Floor(avg*2+0.5) / 2
}

// ScoreIELTSWriting asks the AI for the four bands and feedback, keeping each band a whole number from 0 to 9.
func ScoreIELTSWriting(ctx context.Context, id int64) error {
	w, err := model.Query[models.IELTSWriting]().With("question").Find(ctx, id)
	if err != nil {
		return err
	}
	if w.Status != models.WritingPending || w.Question == nil {
		return nil
	}
	client, err := services.AI(ctx)
	if err != nil {
		return err
	}
	got, err := client.ScoreIELTS(ctx, w.Task, w.Question.Stem, w.Essay, w.Words, &w.UserID)
	if err != nil {
		message := err.Error()
		if len(message) > 480 {
			message = message[:480] + "…"
		}
		return model.Update(ctx, &w, db.Values{"status": models.WritingFailed, "error": message})
	}
	band := func(b float64) float64 { return math.Min(9, math.Max(0, math.Round(b))) }
	b := models.Bands{Task: band(got.Task), Coherence: band(got.Coherence), Lexical: band(got.Lexical), Grammar: band(got.Grammar)}
	b.Overall = OverallBand(b.Task, b.Coherence, b.Lexical, b.Grammar)

	return model.Update(ctx, &w, db.Values{
		"status": models.WritingScored, "bands": db.JSON[models.Bands]{V: b},
		"feedback_en": got.FeedbackEn, "feedback_bn": got.FeedbackBn,
	})
}
