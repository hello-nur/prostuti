// Package tutormessages is the student's chat with the AI tutor.
package tutormessages

import (
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	messages, err := History(r, user)
	if err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	asked, err := model.Query[models.TutorMessage]().
		WhereEq("user_id", user.ID).
		WhereEq("role", "user").
		WhereGe("created_at", date.Now(r).Add(-24*time.Hour)).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tutor/Index", inertia.Props{
		"messages": messages,
		"enabled":  actions.StudyAIOn(r),
		"limit":    cfg.TutorPerDay,
		"used":     asked,
	})
}

// History returns the student's last 60 messages, oldest first.
func History(r *web.Request, user *models.User) ([]models.TutorMessage, error) {
	recent, err := model.Query[models.TutorMessage]().WhereEq("user_id", user.ID).OrderByDesc("id").Limit(60).Get(r)
	if err != nil {
		return nil, err
	}

	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	return recent, nil
}

type Message struct {
	Message string `json:"message"`
}

func (f *Message) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Message, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Message]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.AskTutor(r, models.CurrentUser(r), form.Message)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.Invalid("message", err.Error())
	}
	if err != nil {
		r.Report(err)
		return web.Invalid("message", "The tutor could not answer right now. Try again in a minute.")
	}

	return web.Back()
}

// Destroy clears the student's chat to start a new topic.
func Destroy(r *web.Request) *web.Response {
	if _, err := db.Table("tutor_messages").WhereEq("user_id", models.CurrentUser(r).ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
