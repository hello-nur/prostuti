// Package studychanges lets a student withdraw a class or group change that is still waiting for an admin.
package studychanges

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	err := db.Transaction(r, func(ctx context.Context) error {
		change, err := model.Query[models.StudentProfileChange]().
			WhereEq("user_id", user.ID).
			WhereEq("status", models.StudentProfileChangePending).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		change.Status = models.StudentProfileChangeCancelled
		now := date.Now(ctx)
		change.ReviewedAt = &now
		if err := model.Save(ctx, &change); err != nil {
			return err
		}

		return actions.AuditIn(ctx, r, "student.profile_change_cancelled", "student_profile_change", change.ID, map[string]any{
			"to_track": change.ToTrack, "to_class_no": change.ToClassNo,
		})
	})
	if db.IsNotFound(err) {
		return web.Invalid("track", "There is no request waiting to cancel.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Request cancelled. · অনুরোধ বাতিল হয়েছে।")

	return web.RedirectRoute("profile.class.edit")
}
