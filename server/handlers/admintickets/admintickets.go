// Package admintickets is the support inbox: staff read students' problem reports, assign them, reply and close them.
package admintickets

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
)

type Filters struct {
	Status   string `json:"status"`
	Category string `json:"category"`
	// Assigned is "me", "none", or empty for everyone's tickets.
	Assigned string `json:"assigned"`
	Search   string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	q := model.Query[models.SupportTicket]().With("user", "assignee")
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if filters.Category != "" {
		q = q.WhereEq("category", filters.Category)
	}
	switch filters.Assigned {
	case "me":
		q = q.WhereEq("assigned_to", models.CurrentUser(r).ID)
	case "none":
		q = q.WhereNull("assigned_to")
	}
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.SupportTicket]) *model.Builder[models.SupportTicket] {
			return q.WhereLike("message", like, false).OrWhereLike("guest_name", like, false).OrWhereLike("guest_contact", like, false).
				OrWhereRaw("user_id in (select id from users where name ilike ? or email ilike ? or phone ilike ?)", like, like, like)
		})
	}

	tickets, err := q.OrderByDesc("updated_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	staff, err := supportStaff(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Tickets/Index", inertia.Props{
		"tickets":    tickets.WithQueryString(),
		"filters":    filters,
		"categories": models.TicketCategories,
		"statuses":   models.TicketStatuses,
		"staff":      staff,
	})
}

func Show(r *web.Request) *web.Response {
	ticket, err := model.Query[models.SupportTicket]().
		With("user", "assignee").
		WithQuery("messages", func(q *model.Builder[models.SupportTicketMessage]) *model.Builder[models.SupportTicketMessage] {
			return q.With("user").OrderBy("created_at").OrderBy("id")
		}).
		Find(r, r.PathValue("ticket"))
	if err != nil {
		return web.Fail(err)
	}
	staff, err := supportStaff(r)
	if err != nil {
		return web.Fail(err)
	}

	reporter, err := reporterOf(r, &ticket)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReadMessagesFor(r, models.CurrentUser(r).ID, actions.AdminTicketPage(ticket.ID)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Tickets/Show", inertia.Props{
		"ticket":     ticket,
		"reporter":   reporter,
		"categories": models.TicketCategories,
		"statuses":   models.TicketStatuses,
		"staff":      staff,
	})
}

type Change struct {
	Status     string `json:"status"`
	AssignedTo *int64 `json:"assigned_to"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.TicketStatuses...)),
		rule.Field(&f.AssignedTo, rule.When(f.AssignedTo != nil, model.Exists[models.User]())),
	)
}

func Update(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.SupportTicket](r, "ticket")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if form.AssignedTo != nil {
		assignee, err := model.Find[models.User](r, *form.AssignedTo)
		if err != nil {
			return web.Fail(err)
		}
		if !assignee.Can(r, permissions.SupportHandle, models.Anywhere) {
			return web.Invalid("assigned_to", "Pick someone who handles support.")
		}
	}

	values := db.Values{"status": form.Status, "assigned_to": form.AssignedTo, "closed_at": nil}
	if models.TicketStatus(form.Status) == models.TicketClosed {
		values["closed_at"] = date.Now(r)
		if err := actions.ReadStaffMessagesFor(r, actions.AdminTicketPage(ticket.ID)); err != nil {
			return web.Fail(err)
		}
		if ticket.ClosedAt != nil {
			values["closed_at"] = *ticket.ClosedAt
		}
	}
	before := map[string]any{"status": ticket.Status, "assigned_to": ticket.AssignedTo}
	if err := model.Update(r, &ticket, values); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"status": form.Status, "assigned_to": form.AssignedTo}
	if err := actions.Audit(r, "support.ticket_updated", "support_ticket", ticket.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ticket saved.")

	return web.Back()
}

type staffMember struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// supportStaff lists who a ticket can be assigned to.
func supportStaff(r *web.Request) ([]staffMember, error) {
	return db.Select[staffMember](r, `select distinct u.id, u.name from users u
		join user_roles ur on ur.user_id = u.id
		join role_permissions rp on rp.role_id = ur.role_id
		where u.blocked_at is null and (rp.permission = ? or ur.role_id in (select id from roles where slug = ?))
		order by u.name`, permissions.SupportHandle, models.SuperAdminRole)
}
