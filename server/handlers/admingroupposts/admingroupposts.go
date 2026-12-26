// Package admingroupposts lets staff put a reported study group post back or delete it.
package admingroupposts

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Decision restores the post, deletes it, or deletes it and warns its writer.
type Decision struct {
	Action string `json:"action"`
}

func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Action, rule.Required, rule.In("restore", "delete", "warn")))
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.StudyGroupPost](r, "post")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.Action == "restore" {
			if err := actions.RestorePost(ctx, &post); err != nil {
				return err
			}
		} else if err := model.Delete(ctx, &post); err != nil {
			return err
		}
		if form.Action == "warn" {
			if err := actions.WarnStudent(ctx, post.UserID, ""); err != nil {
				return err
			}
		}
		return actions.AuditIn(ctx, r, "study_group_post."+form.Action, "study_group_post", post.ID, map[string]any{"user_id": post.UserID, "body": post.Body})
	})
	if err != nil {
		return web.Fail(err)
	}
	if form.Action == "restore" {
		inertia.Flash(r, "toast", "The post is back in the group.")
	} else {
		inertia.Flash(r, "toast", "Post deleted.")
	}

	return web.Back()
}
