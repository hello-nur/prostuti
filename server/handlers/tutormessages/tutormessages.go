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
	"app/ai"
	"app/handlers/tutorchats"
	"app/lang"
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

	_, err = actions.AskTutor(r, models.CurrentUser(r), &chat, form.Message, nil)
	if errors.Is(err, actions.ErrStudyAIOff) || errors.Is(err, actions.ErrAILimit) {
		return web.Invalid("message", err.Error())
	}
	if err != nil {
		r.Report(err)
		return web.Invalid("message", tutorFailure(err))
	}

	return web.Back()
}

// Stream asks the tutor and sends the answer while it is being written: "update" events carry its next piece, "restart"
// means it begins again, "done" that it is saved in the chat, and "failed" why there is none.
func Stream(r *web.Request) *web.Response {
	chat, err := tutorchats.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Message]()
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamEvents(func(send func(web.Event) error) error {
		// A student who leaves gets the answer when they come back, so a broken connection does not stop the tutor.
		_, err := actions.AskTutor(r, models.CurrentUser(r), &chat, form.Message, func(piece string) {
			if piece == "" {
				_ = send(web.Event{Name: "restart", Data: "{}"})
				return
			}
			_ = send(web.Event{Data: map[string]string{"text": piece}})
		})
		switch {
		case errors.Is(err, actions.ErrStudyAIOff), errors.Is(err, actions.ErrAILimit):
			_ = send(web.Event{Name: "failed", Data: map[string]string{"message": lang.Text(r, err.Error())}})
		case err != nil:
			r.Report(err)
			_ = send(web.Event{Name: "failed", Data: map[string]string{"message": lang.Text(r, tutorFailure(err))}})
		default:
			_ = send(web.Event{Name: "done", Data: "{}"})
		}

		return nil
	}).WithHeader("X-Accel-Buffering", "no")
}

// tutorFailure tells a student apart a used-up limit, a key that does not work, and a tutor that is down.
func tutorFailure(err error) string {
	switch ai.Problem(err.Error()) {
	case ai.ProblemLimit:
		return "Your AI limit is used up for now. Try again in a minute."
	case ai.ProblemCredit:
		return "Your AI account has no credit left. Add credit on the service's website."
	case ai.ProblemKey:
		return "Your AI key did not work. Check it on your profile."
	}

	return "The tutor could not answer right now. Try again in a minute."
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
