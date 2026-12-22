// Package boardanswerchecks lets a teacher confirm the AI tutor's answer on the Ask board, correcting it when needed.
package boardanswerchecks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminboard"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	answer, err := model.Query[models.BoardAnswer]().FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	if !answer.ByAI {
		return web.Invalid("body", "Only the AI tutor's answers are checked here.")
	}
	form, err := r.Validate[adminboard.AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}
	before := answer.Body
	if err := actions.CheckBoardAnswer(r, models.CurrentUser(r), answer, form.Body); err != nil {
		return web.Fail(err)
	}
	changes := map[string]any{"question": answer.BoardQuestionID}
	if before != form.Body {
		changes["from"], changes["to"] = before, form.Body
	}
	if err := actions.Audit(r, "board.answer_checked", "board_answer", answer.ID, changes); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved. Students see that a teacher checked it.")

	return web.Back()
}
