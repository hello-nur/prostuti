// Package trials lets visitors practise on the front page before they make an account: a few rounds a day of real
// questions for their class. The answers wait in their session and move into the account they make.
package trials

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type Option struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

type Name struct {
	En string `json:"en"`
	Bn string `json:"bn"`
}

type Question struct {
	ID      int64    `json:"id"`
	Subject Name     `json:"subject"`
	Stem    string   `json:"stem"`
	Options []Option `json:"options"`
	// Correct is the right option's place. The browser marks a round at once; the server marks it again when it ends.
	Correct     int    `json:"correct"`
	Explanation string `json:"explanation"`
	FromAI      bool   `json:"from_ai"`
	// Sources are the real exams the question came in.
	Sources []models.PastExam `json:"sources,omitempty"`
}

// State is what the visitor has left today and what waits for their account.
type State struct {
	Left     int `json:"left"`
	Answered int `json:"answered"`
	Right    int `json:"right"`
}

func StateOf(trial actions.Trial, rules settings.Trial) State {
	return State{Left: max(0, rules.Rounds-trial.Rounds), Answered: len(trial.Answers), Right: trial.Right}
}

// Pick chooses a round's questions for these groups.
func Pick(ctx context.Context, trackIDs []int64, mode string, rules settings.Trial) ([]Question, error) {
	found, err := actions.TrialQuestions(ctx, trackIDs, mode, rules)
	if err != nil {
		return nil, err
	}
	list := []Question{}
	for _, q := range found {
		if q.Subject == nil || q.Explanation == nil {
			continue
		}
		item := Question{
			ID: q.ID, Subject: Name{q.Subject.NameEn, q.Subject.NameBn}, Stem: q.Stem, Explanation: *q.Explanation,
			FromAI: q.Origin == models.FromAI, Sources: q.PastExams(),
		}
		for i, o := range q.Options {
			item.Options = append(item.Options, Option{o.ID, o.Text})
			if o.IsCorrect {
				item.Correct = i
			}
		}
		list = append(list, item)
	}

	return list, nil
}

type Query struct {
	Class string `json:"class"`
	Mode  string `json:"mode"`
}

// Show gives a new round for a class.
func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Trial.On {
		return web.Abort(http.StatusNotFound)
	}
	q, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	class, err := FindClass(r, q.Class)
	if err != nil {
		return web.Fail(err)
	}
	if class == nil {
		return web.Abort(http.StatusNotFound)
	}
	state := StateOf(actions.TrialOf(r), cfg.Trial)
	if state.Left == 0 {
		return web.JSON(map[string]any{"questions": []Question{}, "state": state})
	}
	questions, err := Pick(r, class.TrackIDs, q.Mode, cfg.Trial)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"questions": questions, "state": state})
}

type Round struct {
	Answers []actions.TrialAnswer `json:"answers"`
}

func (f *Round) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Answers, rule.Required, rule.Max(20)))
}

// Store ends a round.
func Store(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Trial.On {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Round]()
	if err != nil {
		return web.Fail(err)
	}
	trial, err := actions.FinishTrial(r, form.Answers, cfg.Trial)
	if err != nil && !errors.Is(err, actions.ErrTrialUsed) {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"state": StateOf(trial, cfg.Trial)})
}
