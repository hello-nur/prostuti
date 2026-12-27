// Package ieltswritings lets a student answer an IELTS Writing Task 1 or Task 2 prompt and get bands for the four
// public criteria with feedback in English and Bangla, scored by the AI.
package ieltswritings

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/jobs"
	"app/lang"
	"app/models"
)

type prompt struct {
	ID    int64   `json:"id"`
	Task  int     `json:"task"`
	Stem  string  `json:"stem"`
	Image *string `json:"image"`
}

// Prompts are the published Writing prompts with their pictures, for the website and the app.
func Prompts(r *web.Request) ([]prompt, error) {
	list, err := actions.IELTSPrompts(r)
	if err != nil {
		return nil, err
	}
	link := catalog.MediaLinker(r)
	out := make([]prompt, len(list))
	for i, q := range list {
		task := 2
		if q.Chapter != nil && q.Chapter.Number == 1 {
			task = 1
		}
		out[i] = prompt{ID: q.ID, Task: task, Stem: q.Stem, Image: link(q.ImagePath)}
	}

	return out, nil
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	prompts, err := Prompts(r)
	if err != nil {
		return web.Fail(err)
	}
	past, err := model.Query[models.IELTSWriting]().WhereEq("user_id", user.ID).OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	used, err := actions.IELTSUsed(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	limit, open := actions.IELTSOpen(r, user.ID)
	closed := ""
	if open != nil {
		closed = lang.Text(r, open.Error())
	}

	return inertia.Render("IELTS/Writing", inertia.Props{"prompts": prompts, "past": past, "used": used, "limit": limit, "closed": closed})
}

type Form struct {
	QuestionID int64  `json:"question_id"`
	Essay      string `json:"essay"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QuestionID, rule.Required),
		rule.Field(&f.Essay, rule.Required, rule.Max(8000)),
	)
}

// Start saves the answer and queues the scoring, for the website and the app.
func Start(r *web.Request, form Form) (*models.IELTSWriting, *web.Response) {
	question, err := model.Query[models.Question]().With("chapter").WhereEq("type", models.Writing).WhereEq("status", models.Published).
		Find(r, form.QuestionID)
	if err != nil {
		return nil, web.Invalid("question_id", "Pick one of the Writing tasks.")
	}
	w, err := actions.StartIELTSWriting(r, models.CurrentUser(r), question, form.Essay)
	if errors.Is(err, actions.ErrAILimit) || errors.Is(err, actions.ErrIELTSOff) || errors.Is(err, actions.ErrStudyAIOff) ||
		errors.Is(err, actions.ErrIELTSTooShort) {
		return nil, web.Invalid("essay", err.Error())
	}
	if err != nil {
		return nil, web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.ScoreIELTSWriting{WritingID: w.ID}); err != nil {
		return nil, web.Fail(err)
	}

	return w, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	w, resp := Start(r, form)
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/ielts/writing/%d", w.ID))
}

// Own finds the signed-in student's answer.
func Own(r *web.Request) (models.IELTSWriting, error) {
	return model.Query[models.IELTSWriting]().With("question").WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "writing")
}

func Show(r *web.Request) *web.Response {
	w, err := Own(r)
	if err != nil {
		return web.Fail(err)
	}

	wait, problem, err := actions.AIPage(r, actions.AIWriting, w.ID, w.UserID, w.Status, w.CreatedAt, w.AIStartedAt, w.Error)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("IELTS/Result", inertia.Props{"writing": w, "wait": wait, "problem": problem})
}
