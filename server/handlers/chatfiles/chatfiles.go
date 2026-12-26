// Package chatfiles serves the photos and files of private chats to the two people in them, until their time is over.
package chatfiles

import (
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/chats"
	"app/models"
)

// Show gives the signed-in person a file from one of their chats.
func Show(r *web.Request) *web.Response {
	if resp := chats.Elsewhere(r); resp != nil {
		return resp
	}

	return give(r, models.CurrentUser(r).ID)
}

// ShowSigned gives the app a file through a link the server made for one person.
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
	id, err := strconv.ParseInt(r.PathValue("message"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	file, data, err := actions.ReadChatFile(r, userID, id)

	return Answer(file, data, err)
}

// Answer sends a file's bytes. Only pictures open in the page; anything else is downloaded, never run.
func Answer(file models.ChatFile, data []byte, err error) *web.Response {
	if db.IsNotFound(err) || errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	how := "attachment"
	if file.Width > 0 {
		how = "inline"
	}

	return web.Text(string(data)).WithHeader("Content-Type", file.MIME).
		WithHeader("Content-Disposition", mime.FormatMediaType(how, map[string]string{"filename": file.Name})).
		WithHeader("X-Content-Type-Options", "nosniff").
		// Long enough to scroll through a chat, short enough that a deleted photo does not stay in the browser.
		WithHeader("Cache-Control", "private, max-age=600")
}
