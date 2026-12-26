// Package grouprequests is the leader's answer to students who asked to join with the code.
package grouprequests

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
)

// Update lets the student in.
func Update(r *web.Request) *web.Response { return answer(r, true) }

// Destroy turns them down.
func Destroy(r *web.Request) *web.Response { return answer(r, false) }

func answer(r *web.Request, yes bool) *web.Response {
	group, resp := studygroups.Led(r)
	if resp != nil {
		return resp
	}
	student, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AnswerRequest(r, &group, int64(student), yes); err != nil {
		return studygroups.Refuse(err)
	}

	return studygroups.Done(r, "")
}
