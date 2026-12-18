// Package challenges starts a ten-question challenge against a friend.
package challenges

import (
	"errors"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	FriendID  int64 `json:"friend_id"`
	SubjectID int64 `json:"subject_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FriendID, rule.Required),
		rule.Field(&f.SubjectID, rule.Required, model.Exists[models.Subject]()),
	)
}

// Start starts the challenge, for the website and the app.
func Start(r *web.Request, user *models.User) (*models.Attempt, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	_, attempt, err := actions.StartChallenge(r, user, form.FriendID, form.SubjectID)
	switch {
	case errors.Is(err, actions.ErrNotFriends):
		return nil, web.Invalid("friend_id", "You can only challenge your friends.")
	case errors.Is(err, actions.ErrChallengeLimit):
		return nil, web.Invalid("friend_id", "You have started all of today's challenges. Try again tomorrow.")
	case errors.Is(err, actions.ErrNoQuestions):
		return nil, web.Invalid("subject_id", "There are no questions for this subject yet.")
	case err != nil:
		return nil, web.Fail(err)
	}

	return attempt, nil
}

func Store(r *web.Request) *web.Response {
	attempt, resp := Start(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}

	return web.Redirect(fmt.Sprintf("/tests/%d", attempt.ID))
}
