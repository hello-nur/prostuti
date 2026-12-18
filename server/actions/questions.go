package actions

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// QuestionInput is a complete question as typed by staff, imported, or written by AI:
// an MCQ with four options, or a creative question (CQ) with four parts.
type QuestionInput struct {
	Type         models.QuestionType
	SubjectID    int64
	ChapterID    int64
	TopicID      *int64
	Stem         string
	Options      []string
	Correct      int
	Parts        []PartInput
	Sources      []SourceInput
	Explanation  string
	Difficulty   int
	Status       models.QuestionStatus
	Origin       models.Origin
	SourceNote   string
	ExaminerNote string
	CreatedBy    *int64
	ReviewedBy   *int64
	AIBatchID    *int64
}

type PartInput struct {
	Prompt      string `json:"prompt"`
	ModelAnswer string `json:"model_answer"`
	Marks       int    `json:"marks"`
}

type SourceInput struct {
	Exam        string `json:"exam"`
	Board       string `json:"board"`
	Year        int    `json:"year"`
	Institution string `json:"institution"`
	Unit        string `json:"unit"`
}

var bengali = regexp.MustCompile(`\p{Bengali}`)

func Language(text string) string {
	if bengali.MatchString(text) {
		return "bn"
	}

	return "en"
}

func (in *QuestionInput) Check() error {
	if in.Type == "" {
		in.Type = models.MCQ
	}
	in.Stem = strings.TrimSpace(in.Stem)
	if in.Stem == "" {
		return errors.New("the question text is empty")
	}
	if in.Difficulty < 1 || in.Difficulty > 5 {
		in.Difficulty = 3
	}
	if err := in.checkSources(); err != nil {
		return err
	}

	switch in.Type {
	case models.MCQ:
		return in.checkOptions()
	case models.CQ:
		return in.checkParts()
	default:
		return fmt.Errorf("unknown question type %q", in.Type)
	}
}

func (in *QuestionInput) checkOptions() error {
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

	return nil
}

func (in *QuestionInput) checkParts() error {
	if len(in.Parts) != len(models.CQPartLabels) {
		return fmt.Errorf("a creative question needs %d parts (ক খ গ ঘ), got %d", len(models.CQPartLabels), len(in.Parts))
	}

	for i := range in.Parts {
		p := &in.Parts[i]
		p.Prompt = strings.TrimSpace(p.Prompt)
		p.ModelAnswer = strings.TrimSpace(p.ModelAnswer)
		if p.Prompt == "" {
			return fmt.Errorf("part %s has no question", models.CQPartLabels[i])
		}
		if p.Marks < 1 || p.Marks > 10 {
			p.Marks = i + 1
		}
	}
	in.Options = nil

	return nil
}

func (in *QuestionInput) checkSources() error {
	for i := range in.Sources {
		s := &in.Sources[i]
		s.Exam, s.Board = strings.TrimSpace(s.Exam), strings.TrimSpace(s.Board)
		s.Institution, s.Unit = strings.TrimSpace(s.Institution), strings.TrimSpace(s.Unit)
		if s.Exam == "" {
			return fmt.Errorf("source %d needs an exam, such as SSC", i+1)
		}
		if s.Year != 0 && (s.Year < 1990 || s.Year > 2100) {
			return fmt.Errorf("source %d has an impossible year %d", i+1, s.Year)
		}
	}

	return nil
}

func (in *QuestionInput) text() string {
	parts := []string{in.Stem}
	parts = append(parts, in.Options...)
	for _, p := range in.Parts {
		parts = append(parts, p.Prompt)
	}

	return strings.Join(parts, " ")
}

func CreateQuestion(ctx context.Context, in QuestionInput) (*models.Question, error) {
	if err := in.Check(); err != nil {
		return nil, err
	}

	q := models.Question{
		SubjectID:    in.SubjectID,
		ChapterID:    in.ChapterID,
		TopicID:      in.TopicID,
		Type:         in.Type,
		Stem:         in.Stem,
		Explanation:  optional(in.Explanation),
		Difficulty:   in.Difficulty,
		Language:     Language(in.text()),
		Status:       in.Status,
		Origin:       in.Origin,
		SourceNote:   optional(in.SourceNote),
		ExaminerNote: optional(in.ExaminerNote),
		CreatedBy:    in.CreatedBy,
		ReviewedBy:   in.ReviewedBy,
		ReviewedAt:   reviewedAt(ctx, in.ReviewedBy),
		AIBatchID:    in.AIBatchID,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &q); err != nil {
			return fmt.Errorf("create question: %w", err)
		}

		return saveBody(ctx, &q, in)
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
			"type":        in.Type,
			"subject_id":  in.SubjectID,
			"chapter_id":  in.ChapterID,
			"topic_id":    in.TopicID,
			"stem":        in.Stem,
			"explanation": optional(in.Explanation),
			"difficulty":  in.Difficulty,
			"language":    Language(in.text()),
			"status":      in.Status,
			"source_note": optional(in.SourceNote),
			"reviewed_by": in.ReviewedBy,
			"reviewed_at": reviewedAt(ctx, in.ReviewedBy),
		})
		if err != nil {
			return fmt.Errorf("update question: %w", err)
		}

		return saveBody(ctx, q, in)
	})
}

// saveBody writes the options or parts and the sources. Options keep their IDs so students' past answers stay linked...
func saveBody(ctx context.Context, q *models.Question, in QuestionInput) error {
	if in.Type == models.MCQ {
		if err := saveOptions(ctx, q, in.Options, in.Correct); err != nil {
			return err
		}
	} else if _, err := db.Table("question_options").WhereEq("question_id", q.ID).Delete(ctx); err != nil {
		return fmt.Errorf("clear options: %w", err)
	}

	if _, err := db.Table("cq_parts").WhereEq("question_id", q.ID).Delete(ctx); err != nil {
		return fmt.Errorf("clear parts: %w", err)
	}
	q.Parts = nil
	for i, p := range in.Parts {
		part := models.CQPart{QuestionID: q.ID, Part: i, Prompt: p.Prompt, ModelAnswer: optional(p.ModelAnswer), Marks: p.Marks}
		if err := model.Create(ctx, &part); err != nil {
			return fmt.Errorf("create part: %w", err)
		}
		q.Parts = append(q.Parts, part)
	}

	if _, err := db.Table("question_sources").WhereEq("question_id", q.ID).Delete(ctx); err != nil {
		return fmt.Errorf("clear sources: %w", err)
	}
	q.Sources = nil
	for _, s := range in.Sources {
		source := models.QuestionSource{
			QuestionID: q.ID, Exam: s.Exam, Board: optional(s.Board), Institution: optional(s.Institution), Unit: optional(s.Unit),
		}
		if s.Year != 0 {
			source.Year = &s.Year
		}
		if err := model.Create(ctx, &source); err != nil {
			return fmt.Errorf("create source: %w", err)
		}
		q.Sources = append(q.Sources, source)
	}

	return nil
}

func saveOptions(ctx context.Context, q *models.Question, options []string, correct int) error {
	existing, err := model.Query[models.QuestionOption]().WhereEq("question_id", q.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return fmt.Errorf("load options: %w", err)
	}
	byPosition := map[int]models.QuestionOption{}
	for _, o := range existing {
		byPosition[o.Position] = o
	}

	q.Options = make([]models.QuestionOption, len(options))
	for i, text := range options {
		if old, ok := byPosition[i]; ok {
			if err := model.Update(ctx, &old, db.Values{"text": text, "is_correct": i == correct}); err != nil {
				return fmt.Errorf("update option: %w", err)
			}
			q.Options[i] = old
			continue
		}

		q.Options[i] = models.QuestionOption{QuestionID: q.ID, Position: i, Text: text, IsCorrect: i == correct}
		if err := model.Create(ctx, &q.Options[i]); err != nil {
			return fmt.Errorf("create option: %w", err)
		}
	}

	return nil
}

func reviewedAt(ctx context.Context, reviewer *int64) *time.Time {
	if reviewer == nil {
		return nil
	}

	return new(date.Now(ctx))
}

func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	return &s
}

// Thresholds for the nightly statistics check: a question needs enough answers before its rate means anything...
const (
	StatsMinAnswers = 30
	TooEasyRate     = 0.95
	TooHardRate     = 0.20
)

// FlagQuestionStats marks published questions that nearly everyone, or nearly no one, answers correctly.
func FlagQuestionStats(ctx context.Context) error {
	rate := "correct_count::float / answered_count"
	enough := func() *db.Query { return db.Table("questions").WhereGe("answered_count", StatsMinAnswers) }

	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("questions").WhereNotNull("stats_flag").Update(ctx, db.Values{"stats_flag": nil}); err != nil {
			return fmt.Errorf("clear stats flags: %w", err)
		}
		if _, err := enough().WhereRaw(rate+" >= ?", TooEasyRate).Update(ctx, db.Values{"stats_flag": models.TooEasy}); err != nil {
			return fmt.Errorf("flag easy questions: %w", err)
		}
		if _, err := enough().WhereRaw(rate+" <= ?", TooHardRate).Update(ctx, db.Values{"stats_flag": models.TooHard}); err != nil {
			return fmt.Errorf("flag hard questions: %w", err)
		}

		return nil
	})
}
