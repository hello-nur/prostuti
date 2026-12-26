// Package ticketreplies lets support staff answer a student's problem report.
package ticketreplies

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Reply struct {
	Body string `json:"body"`
}

func (f *Reply) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(5000)))
}

func Store(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.SupportTicket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}
	if ticket.UserID == nil {
		return web.Invalid("body", "This person has no account to reply to. Call or email them instead.")
	}
	form, err := r.Validate[Reply]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReplyToTicket(r, &ticket, models.CurrentUser(r), form.Body, true); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "support.ticket_replied", "support_ticket", ticket.ID, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Reply sent. They get a notification and see it under Report a problem.")

	return web.Back()
}
