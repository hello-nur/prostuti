// Package grouppostapprovals is the answer of a group's leader or moderator to posts that wait for them.
package grouppostapprovals

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/studygroups"
	"app/models"
)

// Store shows the post to the group.
func Store(r *web.Request) *web.Response { return answer(r, true) }

// Destroy turns the post down and deletes it.
func Destroy(r *web.Request) *web.Response { return answer(r, false) }

func answer(r *web.Request, yes bool) *web.Response {
	group, resp := studygroups.Run(r)
	if resp != nil {
		return resp
	}
	post, err := model.Query[models.StudyGroupPost]().WhereEq("study_group_id", group.ID).FromRoute(r, "post")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.AnswerPost(r, &group, &post, yes); err != nil {
		return studygroups.Refuse(err)
	}
	if yes {
		return studygroups.Done(r, "The post is in the group. · পোস্টটি গ্রুপে দেখানো হচ্ছে।")
	}

	return studygroups.Done(r, "Deleted. · মুছে ফেলা হয়েছে।")
}
