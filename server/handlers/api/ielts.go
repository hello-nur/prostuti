package api

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/ieltswritings"
)

// IELTSPrompts are the IELTS Writing tasks a student can answer.
func IELTSPrompts(r *web.Request) *web.Response {
	prompts, err := ieltswritings.Prompts(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"prompts": prompts})
}

// StartIELTSWriting sends an answer for scoring; the app then polls IELTSWriting.
func StartIELTSWriting(r *web.Request) *web.Response {
	form, err := r.Validate[ieltswritings.Form]()
	if err != nil {
		return web.Fail(err)
	}
	w, resp := ieltswritings.Start(r, form)
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"writing": w}).WithStatus(201)
}

func IELTSWriting(r *web.Request) *web.Response {
	w, err := ieltswritings.Own(r)
	if err != nil {
		return web.Fail(err)
	}

	wait, problem, err := actions.AIPage(r, actions.AIWriting, w.ID, w.UserID, w.Status, w.CreatedAt, w.AIStartedAt, w.Error)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"writing": w, "wait": wait, "problem": problem})
}
