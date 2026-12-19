package answers

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Choice is a picked option, or a response for questions answered by typing, arranging or pairing.
type Choice struct {
	OptionID int64            `json:"option_id"`
	Response *models.Response `json:"response"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OptionID, rule.When(f.Response == nil, rule.Required)),
		rule.Field(&f.Response),
	)
}

func Update(r *web.Request) *web.Response {
	attempt, err := model.FromRoute[models.Attempt](r, "attempt")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewAttempt(&attempt)); err != nil {
		return web.Fail(err)
	}

	question, err := r.PathInt("question")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CheckDevice(&attempt, actions.DeviceID(r)); err != nil {
		inertia.Flash(r, "error", "This exam is open on another device. · পরীক্ষাটি অন্য ডিভাইসে খোলা।")
		return web.RedirectRoute("exams.show", "exam", *attempt.ExamID)
	}

	if form.Response != nil {
		_, err = actions.Respond(r, &attempt, question, *form.Response)
	} else {
		_, err = actions.Answer(r, &attempt, question, form.OptionID)
	}
	switch {
	case errors.Is(err, actions.ErrFinished), errors.Is(err, actions.ErrTimeUp), errors.Is(err, actions.ErrPreparing):
		inertia.Flash(r, "error", err.Error())
	case errors.Is(err, actions.ErrAlreadyGiven), errors.Is(err, actions.ErrBadOption):
		return web.Invalid("option_id", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	return web.RedirectRoute("attempts.show", "attempt", attempt.ID)
}
