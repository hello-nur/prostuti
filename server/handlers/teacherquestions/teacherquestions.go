// Package teacherquestions is where a teacher answers what students asked, and corrects or confirms the AI tutor's answers.
package teacherquestions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type filter struct {
	Tab string `json:"tab"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[filter]()
	if err != nil {
		return web.Fail(err)
	}
	answered := f.Tab == "answered"
	items, err := actions.BoardPage(r, actions.BoardFilter{Status: models.BoardApproved, Unanswered: !answered, Answered: answered}, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := actions.BoardWaiting(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Questions", inertia.Props{
		"answered": answered,
		"items": items.WithQueryString().Map(func(i actions.BoardItem) actions.BoardItem {
			i.AINote = nil

			return i
		}),
		"waiting": waiting,
	})
}
