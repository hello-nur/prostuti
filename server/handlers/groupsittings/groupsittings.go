// Package groupsittings opens a member's own sheet of a group practice.
package groupsittings

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

// Start starts or goes on with the sheet, for the website and the app.
func Start(r *web.Request) (*models.Attempt, *web.Response) {
	group, resp := studygroups.Mine(r)
	if resp != nil {
		return nil, resp
	}
	practice, err := model.Query[models.StudyGroupPractice]().WhereEq("study_group_id", group.ID).FromRoute(r, "practice")
	if err != nil {
		return nil, web.Fail(err)
	}
	attempt, err := actions.SitGroupPractice(r, models.CurrentUser(r), &practice)
	if err != nil {
		return nil, web.Fail(err)
	}

	return attempt, nil
}

func Store(r *web.Request) *web.Response {
	attempt, resp := Start(r)
	if resp != nil {
		return resp
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
