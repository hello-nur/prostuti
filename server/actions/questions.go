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
	Type      models.QuestionType
	SubjectID int64
	ChapterID int64
	TopicID   *int64
	Stem      string
	Options   []string
	Correct   int
	// OptionImages are the pictures of a picture question's options, as stored paths.
	OptionImages []string
	// Pairs are the items a match question pairs with each option, in the options' order.
	Pairs []string
	// AudioPath is a listening question's sound clip.
	AudioPath   string
	Parts       []PartInput
	Sources     []SourceInput
	Explanation string
	// Difficulty is 1 to 5, or 0 when it is not known. DifficultySet is whether a person chose it.
	Difficulty    int
	DifficultySet bool
	Status        models.QuestionStatus
	Origin        models.Origin
	SourceNote    string
	ExaminerNote  string
	CreatedBy     *int64
	ReviewedBy    *int64
	AIBatchID     *int64
	PackID        *int64
	// AskedTopicID is the topic of real board papers that the AI wrote this question on.
	AskedTopicID *int64
	// Translation is the question in the other version; nil leaves the saved one alone.
	Translation  *TranslationInput
	TranslatedBy *int64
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
	PaperID     int64  `json:"paper_id"`
	PaperItem   string `json:"paper_item"`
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
		in.Difficulty, in.DifficultySet = 3, false
	}
	if err := in.checkSources(); err != nil {
		return err
	}

	if in.Type != models.Picture {
		in.OptionImages = nil
	}
	if in.Type != models.Match {
		in.Pairs = nil
	}
	if in.Type != models.Listening {
		in.AudioPath = ""
	}
	switch in.Type {
	case models.MCQ:
		return in.checkOptions()
	case models.CQ:
		return in.checkParts()
	case models.Structured:
		return in.checkStructuredParts()
	case models.Writing, models.Speaking:
		in.Options, in.Parts = nil, nil
		return nil
	case models.Listening:
		if strings.TrimSpace(in.AudioPath) == "" {
			return errors.New("a listening question needs a sound clip")
		}
		return in.checkOptions()
	case models.TrueFalse:
		if in.Correct < 0 || in.Correct > 1 {
			return errors.New("the answer must be True or False")
		}
		in.Options = []string{"True", "False"}
		return nil
	case models.Picture:
		return in.checkPictures()
	case models.Match:
		return in.checkPairs()
	case models.Order:
		return in.checkList("step", 3, 8)
	case models.Fill:
		return in.checkList("accepted answer", 1, 6)
	default:
		return fmt.Errorf("unknown question type %q", in.Type)
	}
}

// checkPictures wants two to four options, each with a picture; their words are optional captions.
func (in *QuestionInput) checkPictures() error {
	n := len(in.OptionImages)
	if n < 2 || n > 4 {
		return fmt.Errorf("a picture question needs 2 to 4 pictures, got %d", n)
	}
	in.Options = append(in.Options, make([]string, max(0, n-len(in.Options)))...)[:n]
	for i := range in.OptionImages {
		in.Options[i] = strings.TrimSpace(in.Options[i])
		if strings.TrimSpace(in.OptionImages[i]) == "" {
			return fmt.Errorf("picture %d is missing", i+1)
		}
	}
	if in.Correct < 0 || in.Correct >= n {
		return errors.New("the correct answer must be one of the pictures")
	}

	return nil
}

// checkPairs wants three to six pairs, every item filled and none repeated on either side.
func (in *QuestionInput) checkPairs() error {
	if len(in.Options) != len(in.Pairs) || len(in.Options) < 3 || len(in.Options) > 6 {
		return fmt.Errorf("a match question needs 3 to 6 complete pairs, got %d", min(len(in.Options), len(in.Pairs)))
	}
	left, right := map[string]bool{}, map[string]bool{}
	for i := range in.Options {
		in.Options[i], in.Pairs[i] = strings.TrimSpace(in.Options[i]), strings.TrimSpace(in.Pairs[i])
		if in.Options[i] == "" || in.Pairs[i] == "" {
			return fmt.Errorf("pair %d is not complete", i+1)
		}
		l, r := NormalizeAnswer(in.Options[i]), NormalizeAnswer(in.Pairs[i])
		if left[l] || right[r] {
			return fmt.Errorf("pair %d repeats an item", i+1)
		}
		left[l], right[r] = true, true
	}

	return nil
}

// checkList wants between least and most filled, distinct items, such as the steps of an order question.
func (in *QuestionInput) checkList(what string, least, most int) error {
	var items []string
	seen := map[string]bool{}
	for _, o := range in.Options {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if key := NormalizeAnswer(o); seen[key] {
			return fmt.Errorf("%s %q appears twice", what, o)
		} else {
			seen[key] = true
		}
		items = append(items, o)
	}
	if len(items) < least || len(items) > most {
		return fmt.Errorf("needs %d to %d of %ss, got %d", least, most, what, len(items))
	}
	in.Options = items

	return nil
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
	marks, ok := models.CQPartMarks[len(in.Parts)]
	if !ok {
		return fmt.Errorf("a creative question needs 4 parts (ক খ গ ঘ), or 3 in maths, got %d", len(in.Parts))
	}

	for i := range in.Parts {
		p := &in.Parts[i]
		p.Prompt = strings.TrimSpace(p.Prompt)
		p.ModelAnswer = strings.TrimSpace(p.ModelAnswer)
		if p.Prompt == "" {
			return fmt.Errorf("part %s has no question", models.CQPartLabels[i])
		}
		if p.Marks < 1 || p.Marks > 10 {
			p.Marks = marks[i]
		}
	}
	in.Options = nil

	return nil
}

// checkStructuredParts takes one to eight parts, each with the marks the past paper gives it.
func (in *QuestionInput) checkStructuredParts() error {
	if len(in.Parts) == 0 || len(in.Parts) > len(models.StructuredPartLabels) {
		return fmt.Errorf("a structured question needs 1 to %d parts, got %d", len(models.StructuredPartLabels), len(in.Parts))
	}

	for i := range in.Parts {
		p := &in.Parts[i]
		p.Prompt = strings.TrimSpace(p.Prompt)
		p.ModelAnswer = strings.TrimSpace(p.ModelAnswer)
		if p.Prompt == "" {
			return fmt.Errorf("part %s has no question", models.StructuredPartLabels[i])
		}
		if p.Marks < 1 || p.Marks > 20 {
			return fmt.Errorf("part %s needs 1 to 20 marks", models.StructuredPartLabels[i])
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
		s.PaperItem = strings.TrimSpace(s.PaperItem)
		if s.Exam == "" {
			return fmt.Errorf("source %d needs an exam, such as SSC", i+1)
		}
		if s.Year != 0 && (s.Year < FirstPaperYear || s.Year > 2100) {
			return fmt.Errorf("source %d has an impossible year %d", i+1, s.Year)
		}
		// A place on a paper the site does not have yet is kept when the source says which paper, as FillPaper uses it later.
		if s.PaperID == 0 && s.PaperItem != "" && (s.Institution == "" || s.Year == 0) {
			return fmt.Errorf("source %d needs a linked paper for its item number", i+1)
		}
	}

	return nil
}

func (in *QuestionInput) text() string {
	parts := []string{in.Stem}
	parts = append(parts, in.Options...)
	parts = append(parts, in.Pairs...)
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
		SubjectID:     in.SubjectID,
		ChapterID:     in.ChapterID,
		TopicID:       in.TopicID,
		Type:          in.Type,
		Stem:          in.Stem,
		Explanation:   optional(in.Explanation),
		Difficulty:    in.Difficulty,
		DifficultySet: in.DifficultySet,
		Language:      Language(in.text()),
		Status:        in.Status,
		Origin:        in.Origin,
		SourceNote:    optional(in.SourceNote),
		ExaminerNote:  optional(in.ExaminerNote),
		CreatedBy:     in.CreatedBy,
		ReviewedBy:    in.ReviewedBy,
		ReviewedAt:    reviewedAt(ctx, in.ReviewedBy),
		AIBatchID:     in.AIBatchID,
		PackID:        in.PackID,
		AskedTopicID:  in.AskedTopicID,
		AudioPath:     optional(in.AudioPath),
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

	switch {
	case in.DifficultySet:
	case q.DifficultyLogit != nil:
		in.Difficulty = levelOf(*q.DifficultyLogit)
	case !q.DifficultySet:
		in.Difficulty = q.Difficulty
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		asked := q.AskedTopicID
		if in.ChapterID != q.ChapterID {
			// The topic belongs to the chapter the question leaves.
			asked = nil
		}
		err := model.Update(ctx, q, db.Values{
			"asked_topic_id": asked,
			"type":           in.Type,
			"subject_id":     in.SubjectID,
			"chapter_id":     in.ChapterID,
			"topic_id":       in.TopicID,
			"stem":           in.Stem,
			"explanation":    optional(in.Explanation),
			"difficulty":     in.Difficulty,
			"difficulty_set": in.DifficultySet,
			"language":       Language(in.text()),
			"status":         in.Status,
			"source_note":    optional(in.SourceNote),
			"reviewed_by":    in.ReviewedBy,
			"reviewed_at":    reviewedAt(ctx, in.ReviewedBy),
			"audio_path":     optional(in.AudioPath),
		})
		if err != nil {
			return fmt.Errorf("update question: %w", err)
		}

		return saveBody(ctx, q, in)
	})
}

// saveBody writes the options or parts and the sources. Options keep their IDs so students' past answers stay linked...
func saveBody(ctx context.Context, q *models.Question, in QuestionInput) error {
	if !in.Type.IsWritten() && in.Type != models.Writing && in.Type != models.Speaking {
		if err := saveOptions(ctx, q, in); err != nil {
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
		part := models.CQPart{QuestionID: q.ID, Part: i + 1, Prompt: p.Prompt, ModelAnswer: optional(p.ModelAnswer), Marks: p.Marks}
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
		if err := validatePaperSource(ctx, in.SubjectID, s); err != nil {
			return err
		}

		source := models.QuestionSource{
			QuestionID: q.ID, Exam: s.Exam, Board: optional(s.Board), Institution: optional(s.Institution), Unit: optional(s.Unit),
			PaperItem: optional(s.PaperItem),
		}
		if s.PaperID != 0 {
			source.PaperID = &s.PaperID
		}
		if s.Year != 0 {
			source.Year = &s.Year
		}
		if err := model.Create(ctx, &source); err != nil {
			return fmt.Errorf("create source: %w", err)
		}
		q.Sources = append(q.Sources, source)
	}

	return saveTranslation(ctx, q, in)
}

// AddToPaper notes that a question already in the bank also appeared on the paper.
func AddToPaper(ctx context.Context, q models.Question, paper models.QuestionPaper, item string) error {
	s := PaperSource(paper, strings.TrimSpace(item))
	if err := validatePaperSource(ctx, q.SubjectID, s); err != nil {
		return err
	}
	on, err := model.Query[models.QuestionSource]().WhereEq("paper_id", paper.ID).WhereEq("question_id", q.ID).WhereNotNull("paper_item").Exists(ctx)
	if err != nil {
		return err
	}
	if on {
		return errors.New("the question is already on this paper")
	}
	source := models.QuestionSource{
		QuestionID: q.ID, Exam: s.Exam, Board: optional(s.Board), Year: paper.Year, Institution: optional(s.Institution),
		Unit: optional(s.Unit), PaperID: &paper.ID, PaperItem: &s.PaperItem,
	}

	return model.Create(ctx, &source)
}

func validatePaperSource(ctx context.Context, subjectID int64, source SourceInput) error {
	if source.PaperID == 0 {
		return nil
	}
	if source.PaperItem == "" {
		return fmt.Errorf("paper-linked sources need an item number")
	}

	paper, err := model.Find[models.QuestionPaper](ctx, source.PaperID)
	if err != nil {
		return fmt.Errorf("load source paper: %w", err)
	}
	from := PaperSource(paper, source.PaperItem)
	if paper.RightsStatus != models.PaperRightsAuthorized || (paper.SubjectID != nil && *paper.SubjectID != subjectID) ||
		from.Exam != source.Exam || from.Board != source.Board || from.Year != source.Year {
		return fmt.Errorf("source paper does not match this question or is not authorized")
	}
	taken, err := model.Query[models.QuestionSource]().WhereEq("paper_id", paper.ID).WhereEq("paper_item", source.PaperItem).Exists(ctx)
	if err != nil {
		return fmt.Errorf("check paper item: %w", err)
	}
	if taken {
		return fmt.Errorf("%s is already on this paper", source.PaperItem)
	}

	return nil
}

func saveOptions(ctx context.Context, q *models.Question, in QuestionInput) error {
	existing, err := model.Query[models.QuestionOption]().WhereEq("question_id", q.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return fmt.Errorf("load options: %w", err)
	}
	byPosition := map[int]models.QuestionOption{}
	for _, o := range existing {
		byPosition[o.Position] = o
	}

	q.Options = make([]models.QuestionOption, len(in.Options))
	for i, text := range in.Options {
		// Match, order and fill have no single right option: every row is part of the answer.
		correct := i == in.Correct || !in.Type.IsChoice()
		var image, match *string
		if i < len(in.OptionImages) {
			image = optional(in.OptionImages[i])
		}
		if i < len(in.Pairs) {
			match = optional(in.Pairs[i])
		}
		values := db.Values{"text": text, "is_correct": correct, "image_path": image, "match_text": match}
		if old, ok := byPosition[i]; ok {
			if err := model.Update(ctx, &old, values); err != nil {
				return fmt.Errorf("update option: %w", err)
			}
			q.Options[i] = old
			continue
		}

		q.Options[i] = models.QuestionOption{QuestionID: q.ID, Position: i, Text: text, IsCorrect: correct, ImagePath: image, MatchText: match}
		if err := model.Create(ctx, &q.Options[i]); err != nil {
			return fmt.Errorf("create option: %w", err)
		}
	}
	if _, err := db.Table("question_options").WhereEq("question_id", q.ID).WhereGe("position", len(in.Options)).Delete(ctx); err != nil {
		return fmt.Errorf("drop extra options: %w", err)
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
