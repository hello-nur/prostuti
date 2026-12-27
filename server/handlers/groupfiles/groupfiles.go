// Package groupfiles serves the photos and files on study group posts to the group's members.
package groupfiles

import (
	"net/http"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chatfiles"
	"app/models"
)

// Show gives the signed-in student a file from one of their groups.
func Show(r *web.Request) *web.Response { return give(r, models.CurrentUser(r).ID) }

// ShowSigned gives the app a file through a link the server made for one student.
func ShowSigned(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.BlockedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	return give(r, user.ID)
}

func give(r *web.Request, userID int64) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("file"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	file, data, err := actions.ReadGroupFile(r, userID, id)

	return Answer(file, data, err)
}

// Answer sends a file's bytes the way chat files are sent: only pictures open in the page.
func Answer(file models.StudyGroupFile, data []byte, err error) *web.Response {
	return chatfiles.Answer(models.ChatFile{Name: file.Name, MIME: file.MIME, Width: file.Width}, data, err)
}
