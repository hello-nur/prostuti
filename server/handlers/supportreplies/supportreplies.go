// Package supportreplies lets students answer staff on their own problem reports.
package supportreplies

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Reply struct {
	Body string `json:"body"`
}

func (f *Reply) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(3000)))
}

func Store(r *web.Request) *web.Response {
	ticket, err := support.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Reply]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReplyToTicket(r, &ticket, models.CurrentUser(r), form.Body, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Reply sent. · উত্তর পাঠানো হয়েছে।")

	return web.Back()
}
