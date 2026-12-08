package actions

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// QuestionInput is a complete MCQ with its four options, as typed by staff, imported, or written by AI.
type QuestionInput struct {
	SubjectID    int64
	ChapterID    int64
	TopicID      *int64
	Stem         string
	Options      []string
	Correct      int
	Explanation  string
	Difficulty   int
	Status       models.QuestionStatus
	Origin       models.Origin
	SourceNote   string
	ExaminerNote string
	CreatedBy    *int64
	ReviewedBy   *int64
}

var bengali = regexp.MustCompile(`\p{Bengali}`)

func Language(text string) string {
	if bengali.MatchString(text) {
		return "bn"
	}

	return "en"
}

func (in *QuestionInput) Check() error {
	in.Stem = strings.TrimSpace(in.Stem)
	if in.Stem == "" {
		return errors.New("the question text is empty")
	}
	if len(in.Options) != 4 {
		return fmt.Errorf("a question needs exactly 4 options, got %d", len(in.Options))
	}

	seen := map[string]bool{}
	for i, opt := range in.Options {
		opt = strings.TrimSpace(opt)
		if opt == "" {
			return fmt.Errorf("option %d is empty", i+1)
		}
		key := strings.ToLower(opt)
		if seen[key] {
			return fmt.Errorf("option %q appears twice", opt)
		}
		seen[key] = true
		in.Options[i] = opt
	}

	if in.Correct < 0 || in.Correct > 3 {
		return errors.New("the correct answer must be one of the 4 options")
	}
	if in.Difficulty < 1 || in.Difficulty > 5 {
		in.Difficulty = 3
	}

	return nil
}

func CreateQuestion(ctx context.Context, in QuestionInput) (*models.Question, error) {
	if err := in.Check(); err != nil {
		return nil, err
	}

	q := models.Question{
		SubjectID:    in.SubjectID,
		ChapterID:    in.ChapterID,
		TopicID:      in.TopicID,
		Type:         "mcq",
		Stem:         in.Stem,
		Explanation:  optional(in.Explanation),
		Difficulty:   in.Difficulty,
		Language:     Language(in.Stem + strings.Join(in.Options, " ")),
		Status:       in.Status,
		Origin:       in.Origin,
		SourceNote:   optional(in.SourceNote),
		ExaminerNote: optional(in.ExaminerNote),
		CreatedBy:    in.CreatedBy,
		ReviewedBy:   in.ReviewedBy,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &q); err != nil {
			return fmt.Errorf("create question: %w", err)
		}

		return saveOptions(ctx, &q, in.Options, in.Correct)
	})
	if err != nil {
		return nil, err
	}

	return &q, nil
}

func UpdateQuestion(ctx context.Context, q *models.Question, in QuestionInput) error {
	if err := in.Check(); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, q, db.Values{
			"subject_id":  in.SubjectID,
			"chapter_id":  in.ChapterID,
			"topic_id":    in.TopicID,
			"stem":        in.Stem,
			"explanation": optional(in.Explanation),
			"difficulty":  in.Difficulty,
			"language":    Language(in.Stem + strings.Join(in.Options, " ")),
			"status":      in.Status,
			"source_note": optional(in.SourceNote),
			"reviewed_by": in.ReviewedBy,
		})
		if err != nil {
			return fmt.Errorf("update question: %w", err)
		}

		if _, err := db.Table("question_options").WhereEq("question_id", q.ID).Delete(ctx); err != nil {
			return fmt.Errorf("clear options: %w", err)
		}

		return saveOptions(ctx, q, in.Options, in.Correct)
	})
}

func saveOptions(ctx context.Context, q *models.Question, options []string, correct int) error {
	q.Options = make([]models.QuestionOption, len(options))
	for i, text := range options {
		q.Options[i] = models.QuestionOption{QuestionID: q.ID, Position: i, Text: text, IsCorrect: i == correct}
		if err := model.Create(ctx, &q.Options[i]); err != nil {
			return fmt.Errorf("create option: %w", err)
		}
	}

	return nil
}

func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	return &s
}
