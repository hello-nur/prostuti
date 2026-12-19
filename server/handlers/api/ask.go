package api

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/board"
)

// AskBoard is the Ask a teacher board of the student's subjects: approved questions with teachers' answers and the
// student's own questions, newest first. ?subject=slug narrows it to one subject.
func AskBoard(r *web.Request) *web.Response {
	page, err := board.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

// Ask sends a question to the moderators; a teacher answers it once it is approved.
func Ask(r *web.Request) *web.Response {
	q, resp := board.Ask(r)
	if resp != nil {
		return resp
	}

	return web.JSON(map[string]any{"id": q.ID, "status": q.Status}).WithStatus(http.StatusCreated)
}

// AskItem is one question with its answers: an approved one or the student's own.
func AskItem(r *web.Request) *web.Response {
	item, resp := board.Item(r)
	if resp != nil {
		return resp
	}

	return web.JSON(item)
}
