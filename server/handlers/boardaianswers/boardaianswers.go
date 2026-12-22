// Package boardaianswers sends a question on the Ask board to the AI tutor again, for one that failed, stayed unsure or
// was asked while the tutor was off.
package boardaianswers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/board"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	q, err := model.Query[models.BoardQuestion]().FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}
	if q.Status == models.BoardRejected {
		return web.Invalid("ai", "This question was rejected.")
	}
	if !actions.StudyAIOn(r) {
		return web.Invalid("ai", "The AI is off: check the key, the budget and the student AI switch in Settings.")
	}
	if err := board.AskAI(r, q.ID); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "board.ai_asked", "board_question", q.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "The AI tutor is on it. Refresh in a minute.")

	return web.Back()
}
