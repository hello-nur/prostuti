// Package examcalendar shows students the admission and job exams ahead, with the dates to apply, print the admit card,
// sit and get the result, and lets them follow the exams they will take.
package examcalendar

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	all := r.URL.Query().Get("groups") == "all"
	track := user.TrackSlug()
	if all {
		track = ""
	}
	exams, err := actions.ExamCalendar(r, user.ID, track)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ExamCalendar", inertia.Props{
		"exams": exams, "all": all, "today": actions.Today(r).Format(time.DateOnly),
		"remind_days": cfg.Notifications.ExamDays,
		// Details are the public circular pages, which an admin can switch off.
		"details": cfg.Public.Circulars.On,
	})
}

// Store follows an exam.
func Store(r *web.Request) *web.Response {
	c, err := model.Query[models.Circular]().WhereEq("published", true).FromRoute(r, "circular")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.FollowExam(r, models.CurrentUser(r).ID, c.ID); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Added to your exams. · তোমার পরীক্ষায় যোগ হয়েছে।")

	return web.Back()
}

// Destroy stops following an exam.
func Destroy(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Circular](r, "circular")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UnfollowExam(r, models.CurrentUser(r).ID, c.ID); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Removed from your exams. · তোমার পরীক্ষা থেকে সরানো হয়েছে।")

	return web.Back()
}
