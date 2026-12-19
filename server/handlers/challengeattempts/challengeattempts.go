// Package challengeattempts starts the challenged friend's side: the same questions, in their own time.
package challengeattempts

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Accept starts or resumes the student's side, for the website and the app.
func Accept(r *web.Request, user *models.User) (*models.Attempt, *web.Response) {
	challenge, err := model.Query[models.Challenge]().WhereEq("to_id", user.ID).FromRoute(r, "challenge")
	if err != nil {
		return nil, web.Fail(err)
	}
	attempt, err := actions.AcceptChallenge(r, user, &challenge)
	if errors.Is(err, actions.ErrNotYourTurn) {
		return nil, web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return attempt, nil
}

func Store(r *web.Request) *web.Response {
	attempt, resp := Accept(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/tests/%d", attempt.ID))
}
