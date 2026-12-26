// Package admingroupmembers lets staff remove one student from a study group.
package admingroupmembers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "study_group")
	if err != nil {
		return web.Fail(err)
	}
	member, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RemoveMember(r, &group, int64(member)); err != nil {
		return studygroups.Refuse(err)
	}
	if err := actions.Audit(r, "study_group.member_removed", "study_group", group.ID, map[string]any{"user_id": member}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Student removed from the group.")

	return web.Back()
}
