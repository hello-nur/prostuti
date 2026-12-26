// Package support lets students report a problem and follow their reports.
package support

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

type Query struct {
	Page string `json:"page"`
	// Category is the topic to pick for them, such as ai from the warning that AI does not work.
	Category string `json:"category"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	tickets, err := model.Query[models.SupportTicket]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WithQuery("messages", oldestFirst).
		OrderByDesc("updated_at").OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	// The answers are on this page, so their notifications are read.
	if err := ReadAnswers(r, tickets.Items()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Support/Index", inertia.Props{
		"tickets":    tickets,
		"categories": models.TicketCategories,
		"page":       query.Page,
		"category":   query.Category,
	})
}

// ReadAnswers marks read the notifications about these reports, once their reporter sees them on the website or in the
// app.
func ReadAnswers(r *web.Request, tickets []models.SupportTicket) error {
	pages := make([]string, len(tickets))
	for i, t := range tickets {
		pages[i] = actions.TicketPage(t.ID)
	}

	return actions.ReadMessagesFor(r, models.CurrentUser(r).ID, pages...)
}

// Form is a problem report from the website or the app.
type Form struct {
	Category   string `json:"category"`
	Message    string `json:"message"`
	Page       string `json:"page"`
	AppVersion string `json:"app_version"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.In(models.TicketCategoryKeys()...)),
		rule.Field(&f.Message, rule.Required, rule.Min(5), rule.Max(3000)),
		rule.Field(&f.Page, rule.Max(500)),
		rule.Field(&f.AppVersion, rule.Max(50)),
	)
}

func (f *Form) Input() actions.TicketInput {
	return actions.TicketInput{Category: f.Category, Message: f.Message, Page: f.Page, AppVersion: f.AppVersion}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = actions.OpenTicket(r, models.CurrentUser(r), form.Input())
	if errors.Is(err, actions.ErrSupportClosed) {
		return web.Invalid("message", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Thanks. We got your report and will reply here. · রিপোর্ট পেয়েছি, এখানেই উত্তর দেব।")

	return web.RedirectRoute("support.index")
}

// Own loads the ticket in the route when it belongs to the signed-in student.
func Own(r *web.Request) (models.SupportTicket, error) {
	ticket, err := model.FromRoute[models.SupportTicket](r, "ticket")
	if err != nil {
		return ticket, err
	}

	return ticket, auth.Authorize(r, models.OwnTicket(&ticket))
}

func oldestFirst(q *model.Builder[models.SupportTicketMessage]) *model.Builder[models.SupportTicketMessage] {
	return q.OrderBy("created_at").OrderBy("id")
}
