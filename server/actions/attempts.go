package actions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrNoQuestions = errors.New("there are no published questions for this selection yet")

type NewAttempt struct {
	Mode       models.AttemptMode
	Title      string
	TrackID    *int64
	SubjectIDs []int64
	ChapterIDs []int64
	TopicIDs   []int64
	Difficulty int
	Board      string
	Year       int
	// Institution, when set, keeps the questions of its admission test, of one Unit and Year when those are set too.
	Institution  string
	Unit         string
	Count        int
	Minutes      int
	NegativeMark float64
	// Template, when set, picks each subject's questions in the template's counts instead of Count across SubjectIDs.
	Template *models.MockTemplate
	// Near, when set with Template, keeps the test full: a part that its chapters cannot fill takes from the rest of its
	// subject, and then from the subjects listed here for it.
	Near map[int64][]int64
	// Version, when set, picks and shows the questions in this version instead of the student's.
	Version string
	// BankOnly leaves out AI-written questions and puts the ones from real exams first.
	BankOnly bool
}

// PracticePool is what chapter practice draws from: every type the server marks, since practice shows one question at a
// time with its own way to answer.
func PracticePool() *model.Builder[models.Question] {
	return model.Query[models.Question]().WhereEq("status", models.Published).WhereIn("type", models.AutoTypes)
}

// PublishedMCQs is the pool tests, exams, the Daily Dose and challenges draw from: their answer sheets are one bubble
// per question.
func PublishedMCQs() *model.Builder[models.Question] {
	return model.Query[models.Question]().WhereEq("status", models.Published).WhereEq("type", models.MCQ)
}

// FromBank keeps questions that appeared in the given board or year.
func FromBank(q *model.Builder[models.Question], board string, year int) *model.Builder[models.Question] {
	if board == "" && year == 0 {
		return q
	}

	sources := db.Table("question_sources").Select("question_id")
	if board != "" {
		sources = sources.WhereEq("board", board)
	}
	if year != 0 {
		sources = sources.WhereEq("year", year)
	}

	return q.WhereIn("id", sources)
}

// fromAdmission keeps questions that came in the admission test of an institution.
func fromAdmission(q *model.Builder[models.Question], institution, unit string, year int) *model.Builder[models.Question] {
	if institution == "" {
		return q
	}
	sources := db.Table("question_sources").Select("question_id").WhereRaw("lower(institution) = lower(?)", institution)
	if unit != "" {
		sources = sources.WhereRaw("lower(unit) = lower(?)", unit)
	}
	if year != 0 {
		sources = sources.WhereEq("year", year)
	}

	return q.WhereIn("id", sources)
}

// StartAttempt picks published questions the student has not answered before when it can, and starts the clock for a mock test.
func StartAttempt(ctx context.Context, user *models.User, in NewAttempt) (*models.Attempt, error) {
	var ids []int64
	var parts []models.TemplatePart
	version := cmp.Or(in.Version, user.Version())
	if in.Template != nil {
		parts = slices.Clone(in.Template.Distribution.V)
		in.SubjectIDs, in.Count = nil, 0
		for _, part := range parts {
			in.SubjectIDs = append(in.SubjectIDs, part.SubjectID)
			in.Count += part.Count
			if in.Near != nil {
				continue
			}
			// Ready-made tests take any pick-one question, so IELTS Listening tests get their sound clips.
			pool := model.Query[models.Question]().WhereEq("status", models.Published).WhereIn("type", models.ChoiceTypes)
			pool = pool.WhereEq("subject_id", part.SubjectID)
			if len(part.ChapterIDs) > 0 {
				pool = pool.WhereIn("chapter_id", part.ChapterIDs)
			}
			if in.BankOnly {
				pool = pool.WhereNe("origin", models.FromAI)
			}
			picked, err := composeSet(ctx, user, version, pool, models.Mock, part.Count, in.BankOnly)
			if err != nil {
				return nil, err
			}
			ids = append(ids, picked...)
		}
		if in.Near != nil {
			in.SubjectIDs = uniq(in.SubjectIDs)
			pool := model.Query[models.Question]().WhereEq("status", models.Published).WhereIn("type", models.ChoiceTypes)
			if in.BankOnly {
				pool = pool.WhereNe("origin", models.FromAI)
			}
			var err error
			if ids, err = composePattern(ctx, user, version, pool, parts, in.Near, in.BankOnly); err != nil {
				return nil, err
			}
		}
	} else {
		base := PublishedMCQs()
		if in.Mode == models.Practice {
			base = PracticePool()
		}
		switch {
		case len(in.TopicIDs) > 0:
			base = base.WhereIn("topic_id", in.TopicIDs)
		case len(in.ChapterIDs) > 0:
			base = base.WhereIn("chapter_id", in.ChapterIDs)
		default:
			base = base.WhereIn("subject_id", in.SubjectIDs)
		}
		if in.BankOnly {
			base = base.WhereNe("origin", models.FromAI)
		}
		if in.Difficulty > 0 {
			base = base.WhereEq("difficulty", in.Difficulty)
		}
		var err error
		if in.Difficulty > 0 || in.Board != "" || in.Year != 0 || in.Institution != "" {
			// The student narrowed the set themselves, so it is not balanced for them.
			ids, err = pickFresh(ctx, user, version, fromAdmission(FromBank(base, in.Board, in.Year), in.Institution, in.Unit, in.Year), in.Count)
		} else {
			ids, err = composeSet(ctx, user, version, base, in.Mode, in.Count, in.BankOnly)
		}
		if err != nil {
			return nil, err
		}
	}
	if len(ids) == 0 {
		return nil, ErrNoQuestions
	}

	now := date.Now(ctx)
	attempt := models.Attempt{
		UserID:  user.ID,
		Mode:    in.Mode,
		Title:   in.Title,
		TrackID: in.TrackID,
		Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{
			SubjectIDs: in.SubjectIDs, ChapterIDs: in.ChapterIDs, TopicIDs: in.TopicIDs,
			Count: in.Count, Difficulty: in.Difficulty, Board: in.Board, Year: in.Year, Parts: parts, Version: in.Version,
		}},
		NegativeMark: in.NegativeMark,
		StartedAt:    now,
		Total:        len(ids),
	}
	if in.Mode == models.Mock && in.Minutes > 0 {
		seconds := in.Minutes * 60
		deadline := now.Add(time.Duration(seconds) * time.Second)
		attempt.DurationSeconds = &seconds
		attempt.DeadlineAt = &deadline
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return createAttempt(ctx, &attempt, ids)
	})
	if err != nil {
		return nil, fmt.Errorf("start attempt: %w", err)
	}

	return &attempt, nil
}

// createAttempt saves the attempt with its questions in order, each still unanswered.
func createAttempt(ctx context.Context, attempt *models.Attempt, ids []int64) error {
	if err := model.Create(ctx, attempt); err != nil {
		return err
	}

	rows := make([]db.Values, len(ids))
	for i, id := range ids {
		rows[i] = db.Values{"attempt_id": attempt.ID, "question_id": id, "position": i}
	}

	return db.Table("attempt_answers").Insert(ctx, rows...)
}

// pickFresh picks count questions from base in the given version, those they have not answered before first.
func pickFresh(ctx context.Context, user *models.User, version string, base *model.Builder[models.Question], count int) ([]int64, error) {
	if count <= 0 {
		return nil, nil
	}
	base = models.InVersion(base, version)
	answered := db.Table("attempt_answers").
		Join("attempts", "attempts.id", "=", "attempt_answers.attempt_id").
		WhereEq("attempts.user_id", user.ID).
		Select("attempt_answers.question_id")

	ids, err := base.WhereNotIn("id", answered).InRandomOrder().Limit(count).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, fmt.Errorf("pick new questions: %w", err)
	}
	if len(ids) < count {
		// Every question was seen: take the ones seen longest ago, so a set never repeats the last one while others are left.
		more, err := base.WhereNotIn("id", ids).
			OrderByRaw(`(select max(aa.id) from attempt_answers aa join attempts a on a.id = aa.attempt_id
				where a.user_id = ? and aa.question_id = questions.id)`, user.ID).
			Limit(count - len(ids)).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, fmt.Errorf("pick seen questions: %w", err)
		}
		ids = append(ids, more...)
	}

	return ids, nil
}

var (
	ErrFinished     = errors.New("this test is already finished")
	ErrTimeUp       = errors.New("time is up for this test")
	ErrAlreadyGiven = errors.New("this question is already answered")
	ErrBadOption    = errors.New("that option does not belong to this question")
	ErrPreparing    = errors.New("the AI is still writing this practice set")
)

// Answer records the student's choice. Practice answers are final; mock answers may change until submission.
func Answer(ctx context.Context, attempt *models.Attempt, questionID, optionID int64) (*models.AttemptAnswer, error) {
	answer, err := answerable(ctx, attempt, questionID)
	if err != nil {
		return nil, err
	}
	option, err := model.Query[models.QuestionOption]().
		WhereEq("question_id", questionID).
		WhereEq("id", optionID).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, ErrBadOption
	}
	if err != nil {
		return nil, err
	}
	question, err := model.Find[models.Question](ctx, questionID)
	if err != nil {
		return nil, err
	}
	if !question.Type.IsChoice() {
		return nil, ErrBadOption
	}

	return answer, saveAnswer(ctx, attempt, answer, db.Values{"option_id": option.ID, "response": nil}, option.IsCorrect)
}

// Respond records a typed, arranged or paired answer to a match, order or fill question.
func Respond(ctx context.Context, attempt *models.Attempt, questionID int64, response models.Response) (*models.AttemptAnswer, error) {
	answer, err := answerable(ctx, attempt, questionID)
	if err != nil {
		return nil, err
	}
	question, err := model.Query[models.Question]().WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
		return q.OrderBy("position")
	}).With("translation").Find(ctx, questionID)
	if err != nil {
		return nil, err
	}
	correct, valid := Mark(question, response)
	if other := question.In(models.OtherVersion(question.Language)); !correct {
		// An answer in the other version of the question counts too.
		right, ok := Mark(other, response)
		correct, valid = correct || right, valid || ok
	}
	if !valid {
		return nil, ErrBadOption
	}

	return answer, saveAnswer(ctx, attempt, answer, db.Values{"option_id": nil, "response": db.JSON[models.Response]{V: response}}, correct)
}

// answerable finds the question's place in the attempt, if the attempt still takes answers to it.
func answerable(ctx context.Context, attempt *models.Attempt, questionID int64) (*models.AttemptAnswer, error) {
	if attempt.IsFinished() {
		return nil, ErrFinished
	}
	if attempt.IsExpired(date.Now(ctx)) {
		return nil, ErrTimeUp
	}
	// Practice can begin with the first questions while the AI writes the rest; a test waits for its clock.
	if attempt.IsPreparing() && !attempt.RevealsAtOnce() {
		return nil, ErrPreparing
	}

	answer, err := model.Query[models.AttemptAnswer]().
		WhereEq("attempt_id", attempt.ID).
		WhereEq("question_id", questionID).
		First(ctx)
	if err != nil {
		return nil, err
	}
	if attempt.RevealsAtOnce() && answer.AnsweredAt != nil {
		return nil, ErrAlreadyGiven
	}

	return &answer, nil
}

func saveAnswer(ctx context.Context, attempt *models.Attempt, answer *models.AttemptAnswer, values db.Values, correct bool) error {
	values["is_correct"], values["answered_at"] = correct, date.Now(ctx)
	if err := model.Update(ctx, answer, values); err != nil {
		return err
	}
	if !attempt.RevealsAtOnce() {
		return nil
	}
	if err := countAnswer(ctx, answer.QuestionID, correct); err != nil {
		return err
	}
	if err := Score(ctx, attempt); err != nil {
		return err
	}

	return afterAnswer(ctx, attempt, answer, correct)
}

// Submit finishes the attempt and scores it with the attempt's negative marking.
func Submit(ctx context.Context, attempt *models.Attempt) error {
	if attempt.IsFinished() {
		return nil
	}
	if attempt.IsPreparing() {
		return ErrPreparing
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if !attempt.RevealsAtOnce() {
			answers, err := model.Query[models.AttemptAnswer]().
				WhereEq("attempt_id", attempt.ID).
				WhereNotNull("is_correct").
				Get(ctx)
			if err != nil {
				return err
			}
			for _, a := range answers {
				if err := countAnswer(ctx, a.QuestionID, a.IsCorrect != nil && *a.IsCorrect); err != nil {
					return err
				}
			}
		}

		if err := Score(ctx, attempt); err != nil {
			return err
		}
		if err := model.Update(ctx, attempt, db.Values{"submitted_at": date.Now(ctx)}); err != nil {
			return err
		}

		if err := afterSubmit(ctx, attempt); err != nil {
			return err
		}
		_, err := CheckQuests(ctx, attempt.UserID)

		return err
	})
}

func Score(ctx context.Context, attempt *models.Attempt) error {
	correct, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereEq("is_correct", true).Count(ctx)
	if err != nil {
		return err
	}
	wrong, err := model.Query[models.AttemptAnswer]().WhereEq("attempt_id", attempt.ID).WhereEq("is_correct", false).Count(ctx)
	if err != nil {
		return err
	}

	score := math.Round((float64(correct)-float64(wrong)*attempt.NegativeMark)*100) / 100

	return model.Update(ctx, attempt, db.Values{"correct": correct, "wrong": wrong, "score": score})
}

func countAnswer(ctx context.Context, questionID int64, correct bool) error {
	values := db.Values{"answered_count": db.Raw("answered_count + 1")}
	if correct {
		values["correct_count"] = db.Raw("correct_count + 1")
	}
	_, err := db.Table("questions").WhereEq("id", questionID).Update(ctx, values)

	return err
}
