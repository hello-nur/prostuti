// Package grouppostanswers marks the best answer on a student's own post in a study group.
package grouppostanswers

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/groupposts"
	"app/handlers/studygroups"
)

// Form without a comment takes the mark away.
type Form struct {
	CommentID *int64 `json:"comment_id"`
}

func Update(r *web.Request) *web.Response {
	_, post, resp := groupposts.Own(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MarkBest(r, &post, form.CommentID); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "")
}
