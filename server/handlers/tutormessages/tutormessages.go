// Package tutormessages is what the student asks the AI tutor in a chat, and the answers they bookmark.
package tutormessages

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/tutorchats"
	"app/models"
)

// History returns the last 60 messages of the student's most recent chat, oldest first, for the app.
func History(r *web.Request, user *models.User) ([]models.TutorMessage, error) {
	chat, err := actions.LatestTutorChat(r, user.ID, false)
	if err != nil || chat == nil {
		return []models.TutorMessage{}, err
	}

	return tutorchats.Messages(r, chat.ID, 60)
}

type Message struct {
	Message string `json:"message"`
}

func (f *Message) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Message, rule.Required, rule.Max(2000)))
}

func Store(r *web.Request) *web.Response {
	chat, err := tutorchats.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Message]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.AskTutor(r, models.CurrentUser(r), &chat, form.Message)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.Invalid("message", err.Error())
	}
	if err != nil {
		r.Report(err)
		return web.Invalid("message", "The tutor could not answer right now. Try again in a minute.")
	}

	return web.Back()
}

type Bookmark struct {
	Bookmarked bool `json:"bookmarked"`
}

func (f *Bookmark) Rules() validation.Rules {
	return validation.For(f)
}

// Update bookmarks or un-bookmarks one of the tutor's answers.
func Update(r *web.Request) *web.Response {
	message, err := model.Query[models.TutorMessage]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("role", "assistant").
		FromRoute(r, "message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Bookmark]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := db.Table("tutor_messages").WhereEq("id", message.ID).Update(r, db.Values{"bookmarked": form.Bookmarked}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
