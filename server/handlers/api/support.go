package api

import (
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/help"
	"app/handlers/support"
	"app/handlers/supportreplies"
	"app/models"
	"app/settings"
)

// Help lists the published help articles in both languages.
func Help(r *web.Request) *web.Response {
	articles, err := help.Published(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"articles": articles})
}

// SupportTickets lists the student's own problem reports with every reply, newest first, and the categories to pick from.
func SupportTickets(r *web.Request) *web.Response {
	tickets, err := model.Query[models.SupportTicket]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WithQuery("messages", func(q *model.Builder[models.SupportTicketMessage]) *model.Builder[models.SupportTicketMessage] {
			return q.OrderBy("created_at").OrderBy("id")
		}).
		OrderByDesc("updated_at").OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := support.ReadAnswers(r, tickets); err != nil {
		return web.Fail(err)
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"tickets": tickets, "categories": models.TicketCategories, "open": cfg.SupportForm})
}

// OpenSupportTicket records a problem the student reported from the app's Settings.
func OpenSupportTicket(r *web.Request) *web.Response {
	form, err := r.Validate[support.Form]()
	if err != nil {
		return web.Fail(err)
	}
	ticket, err := actions.OpenTicket(r, models.CurrentUser(r), form.Input())
	if errors.Is(err, actions.ErrSupportClosed) {
		return web.Invalid("message", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ticket": ticket}).WithStatus(201)
}

// ReplyToSupportTicket adds the student's answer to one of their own tickets.
func ReplyToSupportTicket(r *web.Request) *web.Response {
	ticket, err := support.Own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[supportreplies.Reply]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReplyToTicket(r, &ticket, models.CurrentUser(r), form.Body, false); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ticket": ticket}).WithStatus(201)
}
