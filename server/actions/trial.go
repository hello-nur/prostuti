package actions

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

const (
	// TrialQuick is a visitor's round with the answer after every question, TrialSprint one against the clock.
	TrialQuick  = "quick"
	TrialSprint = "sprint"

	trialKey = "trial"
)

// ErrTrialUsed means the visitor played today's free rounds.
var ErrTrialUsed = errors.New("today's free rounds are used")

// TrialAnswer is one answer a visitor gave on the front page.
type TrialAnswer struct {
	QuestionID int64 `json:"question_id"`
	OptionID   int64 `json:"option_id"`
}

// Trial is what a visitor did on the front page today, kept in their session until they make an account.
type Trial struct {
	Day     string        `json:"day"`
	Rounds  int           `json:"rounds"`
	Right   int           `json:"right"`
	Answers []TrialAnswer `json:"answers"`
}

// TrialOf is the visitor's trial. A new day gives new rounds, and the answers wait on.
func TrialOf(r *web.Request) Trial {
	var trial Trial
	if saved, ok := r.Session().Value[string](trialKey); ok {
		if err := json.Unmarshal([]byte(saved), &trial); err != nil {
			trial = Trial{}
		}
	}
	if today := Today(r).Format(time.DateOnly); trial.Day != today {
		trial.Day, trial.Rounds = today, 0
	}

	return trial
}

// trialPool are the short published MCQs with an explanation in the subjects of these groups.
func trialPool(trackIDs []int64, version string, longest int) *model.Builder[models.Question] {
	subjects := db.Table("subject_track").WhereIn("track_id", trackIDs).Select("subject_id")

	return models.InVersion(PublishedMCQs(), version).
		WhereIn("subject_id", subjects).
		WhereNotNull("explanation").
		WhereNull("image_path").
		WhereLe("difficulty", 3).
		WhereRaw("char_length(stem) between 5 and ?", longest).
		WhereRaw("exists (select 1 from question_options o where o.question_id = questions.id and o.is_correct)").
		WhereRaw("(select max(char_length(o.text)) from question_options o where o.question_id = questions.id) <= 60").
		InRandomOrder()
}

// trialSample is how many questions wait for the rounds of the next minutes.
const trialSample = 500

// TrialQuestions picks a round from the pool. Looking through a class's whole pool takes the database longer than the
// rest of the front page, so rounds come from a sample of it that is made again in the background.
func TrialQuestions(ctx context.Context, trackIDs []int64, mode string, rules settings.Trial) ([]models.Question, error) {
	count, longest := rules.Questions, 140
	if mode == TrialSprint {
		count, longest = rules.SprintQuestions, 80
	}
	version := models.StudyVersion(ctx)
	key := fmt.Sprintf("home:trial:%s:%d:%v", version, longest, trackIDs)
	sample, err := cache.Flexible(ctx, key, 10*time.Minute, 24*time.Hour, func(ctx context.Context) ([]int64, error) {
		return trialPool(trackIDs, version, longest).Limit(trialSample).Pluck[int64](ctx, "id")
	})
	if err != nil {
		return nil, fmt.Errorf("sample trial questions: %w", err)
	}
	// The pool's own rules are asked again, because a question may have been changed or taken down since.
	questions, err := trialPool(trackIDs, version, longest).
		WhereIn("id", sample).
		With("subject", "translation").
		WithQuery("sources", models.ShownSources).
		WithQuery("options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		Limit(count).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("pick trial questions: %w", err)
	}
	for i := range questions {
		questions[i] = questions[i].In(version)
	}
	// The easiest comes first, so the round starts with a likely right answer.
	slices.SortStableFunc(questions, func(a, b models.Question) int { return cmp.Compare(a.Difficulty, b.Difficulty) })

	return questions, nil
}

// FinishTrial marks a visitor's round and keeps its answers for the account they may make.
func FinishTrial(r *web.Request, answers []TrialAnswer, rules settings.Trial) (Trial, error) {
	trial := TrialOf(r)
	if trial.Rounds >= rules.Rounds {
		return trial, ErrTrialUsed
	}
	seen := map[int64]bool{}
	for _, a := range trial.Answers {
		seen[a.QuestionID] = true
	}
	for _, a := range answers {
		if seen[a.QuestionID] {
			continue
		}
		right, err := PublishedMCQs().WhereEq("questions.id", a.QuestionID).
			Join("question_options", "question_options.question_id", "=", "questions.id").
			WhereEq("question_options.id", a.OptionID).Pluck[bool](r, "question_options.is_correct")
		if err != nil {
			return trial, fmt.Errorf("mark a trial answer: %w", err)
		}
		if len(right) == 0 {
			continue
		}
		seen[a.QuestionID] = true
		trial.Answers = append(trial.Answers, a)
		if right[0] {
			trial.Right++
		}
	}
	trial.Rounds++
	// The session is no place for more than a few days of rounds.
	if extra := len(trial.Answers) - 60; extra > 0 {
		trial.Answers = slices.Delete(trial.Answers, 0, extra)
	}
	saved, err := json.Marshal(trial)
	if err != nil {
		return trial, err
	}
	r.Session().Put(trialKey, string(saved))

	return trial, nil
}

// keepTrial moves the answers a visitor gave on the front page into the account they just made, as a finished practice,
// so their points and progress start from there. An account that already studies is left alone: on a shared phone the
// answers may be someone else's.
func keepTrial(r *web.Request, user *models.User) error {
	trial := TrialOf(r)
	r.Session().Forget(trialKey)
	if len(trial.Answers) == 0 || user.IsStaff() || user.IsParent {
		return nil
	}
	studies, err := db.Table("students").WhereEq("user_id", user.ID).WhereNotNull("track").Exists(r)
	if err != nil || studies {
		return err
	}
	ids := make([]int64, len(trial.Answers))
	for i, a := range trial.Answers {
		ids[i] = a.QuestionID
	}
	published, err := PublishedMCQs().WhereIn("id", ids).Pluck[int64](r, "id")
	if err != nil || len(published) == 0 {
		return err
	}
	ids = slices.DeleteFunc(ids, func(id int64) bool { return !slices.Contains(published, id) })

	return db.Transaction(r, func(ctx context.Context) error {
		attempt := models.Attempt{
			UserID: user.ID, Mode: models.Practice, Title: "First practice · প্রথম অনুশীলন", StartedAt: date.Now(ctx), Total: len(ids),
			Settings: db.JSON[models.AttemptSettings]{V: models.AttemptSettings{SubjectIDs: []int64{}, ChapterIDs: []int64{}, Count: len(ids)}},
		}
		if err := createAttempt(ctx, &attempt, ids); err != nil {
			return err
		}
		for _, a := range trial.Answers {
			if !slices.Contains(ids, a.QuestionID) {
				continue
			}
			if _, err := Answer(ctx, &attempt, a.QuestionID, a.OptionID); err != nil {
				return err
			}
		}

		return Submit(ctx, &attempt)
	})
}
