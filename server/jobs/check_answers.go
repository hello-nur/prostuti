package jobs

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
	"app/settings"
)

// CheckAnswers has the AI go over the questions staff chose in Admin → Fix wrong answers. It solves them without their
// answers. Where it comes to another answer, another AI solves them again, and only two that agree change the answer.
type CheckAnswers struct{}

func (CheckAnswers) JobName() string { return "questions.check-answers" }

func (CheckAnswers) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: actions.AnswerCheckTimeout}
}

const (
	// answerRounds keeps one run, with two calls a round, within its time. A longer queue goes on in the next run.
	answerRounds = 5
	// answerSize is how many questions one call solves. Half of what pack checks send leaves room for the reasons within a
	// free AI plan's limit on tokens a minute.
	answerSize = 5
	// firstKept is how long the first answer to a question waits for the second call, when that failed.
	firstKept = 7 * 24 * time.Hour
	// answerTries is how often the AI may leave a question out before a reviewer gets it.
	answerTries = 3
)

// QueueAnswerChecks is the scheduled task: it takes up a queue that stopped, such as at the daily limit of the AI.
func QueueAnswerChecks(ctx context.Context) error {
	client, err := services.AI(ctx)
	if err != nil || !client.Can(ai.PartFixFirst, ai.PartFixSecond) {
		return err
	}
	waiting, err := actions.AnswersWait(ctx)
	if err != nil || !waiting {
		return err
	}

	return StartAnswerChecks(ctx)
}

// StartAnswerChecks asks the worker to go on with the queue.
func StartAnswerChecks(ctx context.Context) error {
	if err := actions.AnswerRunAsked(ctx); err != nil {
		return err
	}
	_, err := queue.Dispatch(ctx, CheckAnswers{})

	return err
}

func (CheckAnswers) Handle(ctx context.Context) error {
	more := false
	_, err := cache.Lock("questions.check-answers", actions.AnswerCheckTimeout).Run(ctx, func(ctx context.Context) error {
		finish, err := actions.StartAnswerRun(ctx)
		if err != nil {
			return err
		}
		left, stop, err := runAnswers(ctx)
		more = left

		return errors.Join(err, finish(stop, err))
	})
	if err != nil || !more {
		return err
	}

	return StartAnswerChecks(ctx)
}

// runAnswers checks a few rounds of questions. It reports whether to go on at once, and else what stopped it, if anything did.
func runAnswers(ctx context.Context) (bool, actions.AnswerStop, error) {
	client, err := services.AI(ctx)
	if err != nil || !client.Can(ai.PartFixFirst, ai.PartFixSecond) {
		return false, actions.AnswerNoKey, err
	}
	cfg, err := settings.Get(ctx)
	if err != nil {
		return false, "", err
	}
	for range answerRounds {
		if over, err := actions.PoolOverBudget(ctx, client, cfg.Pool, ai.PartFixFirst, ai.PartFixSecond); err != nil || over {
			return false, actions.AnswerMonth, err
		}
		if err := actions.AnswerTurn(ctx, client, cfg.Pool); err != nil {
			if errors.Is(err, actions.ErrPoolDay) {
				return false, actions.AnswerDay, nil
			}
			return false, "", err
		}
		if left, err := checkAnswers(ctx, client); err != nil || !left {
			return false, "", err
		}
	}

	return true, "", nil
}

// checkAnswers checks the next questions of one subject and reports whether there were any.
func checkAnswers(ctx context.Context, client *ai.Client) (bool, error) {
	checks, err := nextAnswers(ctx)
	if err != nil || len(checks) == 0 {
		return false, err
	}
	subject := checks[0].Question.Subject
	level, err := LevelName(ctx, subject.ID)
	if err != nil {
		return false, err
	}
	var chapters []string
	texts := make([]ai.QuestionText, len(checks))
	for i, c := range checks {
		if name := c.Question.Chapter.BothNames(models.EnglishVersion); !slices.Contains(chapters, name) {
			chapters = append(chapters, name)
		}
		texts[i].Stem = c.Question.Stem
		for _, o := range c.Question.Options {
			texts[i].Options = append(texts[i].Options, o.Text)
		}
	}
	solved, err := firstAnswers(ctx, client, checks, subject.NameEn, level, strings.Join(chapters, "; "), texts)
	if err != nil {
		return false, err
	}

	// A question students have needs no second look when the first agrees; one in the review queue does before they get it.
	// The second look is by another AI, so the questions go by who solved them first.
	again := map[string][]int{}
	var failed error
	for i, c := range checks {
		first, ok := solved[i]
		switch {
		case !ok:
			failed = errors.Join(failed, leftOut(ctx, c))
		case c.Question.Status == models.Published && isRight(*c.Question, first.Option):
			failed = errors.Join(failed, actions.SettleAnswerCheck(ctx, c, *c.Question, judge(*c.Question, first.Option, ai.Solution{Correct: first.Option}, false)))
		default:
			again[first.By] = append(again[first.By], i)
		}
	}
	for by, places := range again {
		doubted := make([]ai.QuestionText, len(places))
		for i, at := range places {
			doubted[i] = texts[at]
		}
		second, other, err := client.SecondOpinion(ctx, by, subject.NameEn, level, strings.Join(chapters, "; "), doubted)
		if err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		for i, at := range places {
			c := checks[at]
			if s, ok := second[i]; ok {
				failed = errors.Join(failed, actions.SettleAnswerCheck(ctx, c, *c.Question, judge(*c.Question, solved[at].Option, s, other)))
			} else {
				failed = errors.Join(failed, leftOut(ctx, c))
			}
		}
	}

	return failed == nil, failed
}

// leftOut counts that the AI said nothing about a question. After a few times a reviewer gets it.
func leftOut(ctx context.Context, c models.AnswerCheck) error {
	if c.Tries+1 < answerTries {
		return model.Update(ctx, &c, db.Values{"tries": c.Tries + 1})
	}

	return actions.SettleAnswerCheck(ctx, c, *c.Question, judge(*c.Question, ai.Unsolved, ai.Solution{Correct: ai.Unsolved}, false))
}

// firstAnswer is what an AI answered to a question before the second call.
type firstAnswer struct {
	Option int    `json:"option"`
	By     string `json:"by"`
}

// firstAnswers has the AI solve questions, by their place, and says which AI did. An answer is kept until its question is
// settled, so when the second call fails, the next run does not ask for the first again.
func firstAnswers(ctx context.Context, client *ai.Client, checks []models.AnswerCheck, subject, level, chapters string, texts []ai.QuestionText) (map[int]firstAnswer, error) {
	solved := map[int]firstAnswer{}
	var ask []ai.QuestionText
	var places []int
	for i, c := range checks {
		first, found, err := cache.Get[firstAnswer](ctx, firstKey(c))
		if err != nil {
			return nil, err
		}
		if found {
			solved[i] = first
			continue
		}
		ask, places = append(ask, texts[i]), append(places, i)
	}
	if len(ask) == 0 {
		return solved, nil
	}
	full, err := actions.GroqDayFull(ctx)
	if err != nil {
		return nil, err
	}
	fresh, by, err := client.FirstAnswer(ctx, full, subject, level, chapters, ask)
	if err != nil {
		return nil, err
	}
	for i, option := range fresh {
		solved[places[i]] = firstAnswer{option, by}
		if err := cache.Put(ctx, firstKey(checks[places[i]]), solved[places[i]], firstKept); err != nil {
			return nil, err
		}
	}

	return solved, nil
}

// firstKey changes with the question, so an edited one is solved anew.
func firstKey(c models.AnswerCheck) string {
	return fmt.Sprintf("answer-checks:first:%d:%d", c.ID, c.Question.UpdatedAt.Unix())
}

// nextAnswers are the next questions that wait, all of one subject.
func nextAnswers(ctx context.Context) ([]models.AnswerCheck, error) {
	waiting := func() *model.Builder[models.AnswerCheck] {
		return model.Query[models.AnswerCheck]().WhereEq("result", models.CheckWaiting).OrderByRaw("tries, id")
	}
	first, err := waiting().With("question").Limit(1).Get(ctx)
	if err != nil || len(first) == 0 {
		return nil, err
	}

	return waiting().With("question.subject", "question.chapter").
		WithQuery("question.options", func(q *model.Builder[models.QuestionOption]) *model.Builder[models.QuestionOption] {
			return q.OrderBy("position")
		}).
		WhereRaw("question_id in (select id from questions where subject_id = ?)", first[0].Question.SubjectID).Limit(answerSize).Get(ctx)
}

func isRight(q models.Question, option int) bool {
	return option >= 0 && option < len(q.Options) && q.Options[option].IsCorrect
}

// bangla are the subjects of Bangla language and literature. AIs are weakest there, in pronunciation, spelling and grammar
// above all, and tend to share their mistakes.
var bangla = regexp.MustCompile(`(^|_)(ban1?|soho)$`)

// judge weighs the AI's two answers, where other tells that two different AIs gave them. One is enough to keep the answer of a
// question students have. To give students a question from the review queue, or another answer, two different ones must
// agree, and in Bangla only a person changes an answer.
func judge(q models.Question, first int, second ai.Solution, other bool) actions.Verdict {
	name := func(option int) string {
		if option < 0 || option >= len(q.Options) {
			return "no single right option"
		}
		return q.Options[option].Text
	}
	unsure := func(note string) actions.Verdict {
		return actions.Verdict{Result: models.CheckUnsure, Note: note}
	}
	switch {
	case q.Status == models.Published && isRight(q, second.Correct):
		return actions.Verdict{Result: models.CheckAgreed, Option: second.Correct, Note: "The AI answered it without seeing the key and agreed."}
	case first != second.Correct || first < 0 || first >= len(q.Options):
		return unsure(fmt.Sprintf("The AI could not settle the answer. It found: %s; then: %s.", name(first), name(second.Correct)))
	case !other:
		return unsure(fmt.Sprintf("Only one AI could check it. It found: %s.", name(first)))
	case isRight(q, first):
		return actions.Verdict{Result: models.CheckAgreed, Option: first, Note: "Two different AIs answered it without seeing the key and agreed."}
	case q.Subject != nil && bangla.MatchString(q.Subject.Slug):
		return unsure(fmt.Sprintf("Two AIs found another answer: %s. In Bangla they are often wrong, so please check it. %s", name(first), second.Reason))
	default:
		was := ""
		for _, o := range q.Options {
			if o.IsCorrect {
				was = o.Text
			}
		}
		return actions.Verdict{Result: models.CheckFixed, Option: first, Reason: second.Reason, Note: fmt.Sprintf("Two different AIs answered it without seeing the key and changed the answer from %s to %s.", was, name(first))}
	}
}
