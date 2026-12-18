package catalog

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

type SheetOption struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	IsCorrect *bool  `json:"is_correct,omitempty"`
}

type SheetQuestion struct {
	ID          int64         `json:"id"`
	Position    int           `json:"position"`
	Stem        string        `json:"stem"`
	Image       *string       `json:"image"`
	Chapter     string        `json:"chapter"`
	TopicID     *int64        `json:"topic_id"`
	FromAI      bool          `json:"from_ai"`
	Options     []SheetOption `json:"options"`
	Chosen      *int64        `json:"chosen"`
	IsCorrect   *bool         `json:"is_correct,omitempty"`
	Explanation *string       `json:"explanation,omitempty"`
	BookmarkID  *int64        `json:"bookmark_id"`
	// CheckedBy names the reviewer who approved the question, when they chose to be credited.
	CheckedBy *string `json:"checked_by,omitempty"`
}

// Sheet hides answer keys until the student may see them: after each practice answer, after a mock is submitted, or
// after a live exam ends, so students who finish early cannot pass the answers on.
func Sheet(ctx context.Context, attempt *models.Attempt, answers []models.AttemptAnswer) ([]SheetQuestion, error) {
	finished, err := ResultsVisible(ctx, attempt)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(answers))
	for i, a := range answers {
		ids[i] = a.QuestionID
	}
	saved, err := Bookmarked(ctx, attempt.UserID, ids)
	if err != nil {
		return nil, err
	}
	credits, err := CheckedBy(ctx, ids)
	if err != nil {
		return nil, err
	}

	sheet := make([]SheetQuestion, 0, len(answers))
	for _, a := range answers {
		q := a.Question
		reveal := finished || (attempt.RevealsAtOnce() && a.OptionID != nil)

		item := SheetQuestion{
			ID: q.ID, Position: a.Position, Stem: q.Stem, Image: ImageURL(ctx, q.ImagePath),
			FromAI: q.Origin == models.FromAI, Chosen: a.OptionID, BookmarkID: saved[q.ID], TopicID: q.TopicID,
		}
		if q.Chapter != nil {
			item.Chapter = q.Chapter.Name
		}
		for _, o := range inOrder(q.Options, a.OptionOrder) {
			opt := SheetOption{ID: o.ID, Text: o.Text}
			if reveal {
				opt.IsCorrect = &o.IsCorrect
			}
			item.Options = append(item.Options, opt)
		}
		if reveal {
			item.IsCorrect = a.IsCorrect
			item.Explanation = q.Explanation
			if name, ok := credits[q.ID]; ok {
				item.CheckedBy = &name
			}
		}
		sheet = append(sheet, item)
	}

	return sheet, nil
}

// SheetAnswers loads an attempt's questions in order, with what the sheet shows of each.
// inOrder puts the options in the order this student was given, when the exam shuffled them.
func inOrder(options []models.QuestionOption, order *db.JSON[[]int64]) []models.QuestionOption {
	if order == nil || len(order.V) == 0 {
		return options
	}
	place := make(map[int64]int, len(order.V))
	for i, id := range order.V {
		place[id] = i
	}
	sorted := slices.Clone(options)
	slices.SortStableFunc(sorted, func(a, b models.QuestionOption) int {
		pa, okA := place[a.ID]
		pb, okB := place[b.ID]
		if !okA {
			pa = len(place) + a.Position
		}
		if !okB {
			pb = len(place) + b.Position
		}
		return pa - pb
	})

	return sorted
}

func SheetAnswers(ctx context.Context, attemptID int64) ([]models.AttemptAnswer, error) {
	return model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", attemptID).
		WithQuery("question.options", byPosition).
		With("question.chapter").
		OrderBy("position").
		Get(ctx)
}

// Bookmarked maps each of the questions the user saved to its bookmark's ID.
func Bookmarked(ctx context.Context, userID int64, questionIDs []int64) (map[int64]*int64, error) {
	out := map[int64]*int64{}
	if len(questionIDs) == 0 {
		return out, nil
	}

	marks, err := model.Query[models.Bookmark]().WhereEq("user_id", userID).WhereIn("question_id", questionIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range marks {
		out[b.QuestionID] = &b.ID
	}

	return out, nil
}

// ImageURL is the public address of a question's picture, or nil when it has none.
func ImageURL(ctx context.Context, path *string) *string {
	if path == nil || *path == "" {
		return nil
	}

	link, err := storage.Use("public").URL(ctx, *path)
	if err != nil {
		return nil
	}

	return &link
}

func byPosition(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
	return q.OrderBy("position")
}

// HideScore blanks a sitting's score while its live exam is still running, so it shows only once ranks open.
func HideScore(attempt *models.Attempt, visible bool) {
	if attempt.IsFinished() && !visible {
		attempt.Correct, attempt.Wrong, attempt.Score = 0, 0, 0
	}
}

// ResultsVisible reports whether a finished attempt may show its answers: always, unless it is a live exam still running.
func ResultsVisible(ctx context.Context, attempt *models.Attempt) (bool, error) {
	if !attempt.IsFinished() {
		return false, nil
	}
	if attempt.ExamID == nil {
		return true, nil
	}
	exam, err := model.Find[models.Exam](ctx, *attempt.ExamID)
	if err != nil {
		return false, err
	}

	return exam.ResultsOpen(date.Now(ctx)), nil
}

// CheckedBy maps questions to the names of the reviewers who approved them and chose to be credited.
func CheckedBy(ctx context.Context, questionIDs []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(questionIDs) == 0 {
		return out, nil
	}
	rows, err := db.Select[struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}](ctx, `select q.id, u.name from questions q join users u on u.id = q.reviewed_by
		where q.id = any(?) and u.reviewer_credit`, questionIDs)
	for _, row := range rows {
		out[row.ID] = row.Name
	}

	return out, err
}
