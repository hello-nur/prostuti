// Package assignmentattempts starts a student's attempt at their teacher's assignment.
package assignmentattempts

import (
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Start begins or resumes the attempt, for the website and the app. Only members of the assignment's class may.
func Start(r *web.Request, user *models.User) (*models.Attempt, *web.Response) {
	a, err := model.Query[models.Assignment]().
		WhereIn("classroom_id", db.Table("classroom_members").WhereEq("user_id", user.ID).Select("classroom_id")).
		FromRoute(r, "assignment")
	if err != nil {
		return nil, web.Fail(err)
	}
	attempt, err := actions.StartAssignment(r, user, &a)
	if errors.Is(err, actions.ErrNoQuestions) {
		return nil, web.Invalid("assignment", "There are no questions for this assignment yet. Tell your teacher.")
	}
	if err != nil {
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
