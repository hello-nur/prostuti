package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
)

// TicketInput is a problem report as the website form or the app sends it.
type TicketInput struct {
	Category   string
	Message    string
	Page       string
	AppVersion string
}

// OpenTicket records a student's problem report.
func OpenTicket(ctx context.Context, user *models.User, in TicketInput) (*models.SupportTicket, error) {
	ticket := models.SupportTicket{UserID: user.ID, Category: in.Category, Message: strings.TrimSpace(in.Message), Status: models.TicketOpen}
	if page := strings.TrimSpace(in.Page); page != "" {
		ticket.Page = &page
	}
	if version := strings.TrimSpace(in.AppVersion); version != "" {
		ticket.AppVersion = &version
	}
	if err := model.Create(ctx, &ticket); err != nil {
		return nil, fmt.Errorf("open ticket: %w", err)
	}

	return &ticket, nil
}

// ReplyToTicket adds a message. A staff reply waits for the student; a student reply reopens the ticket for staff. The
// other side is notified.
func ReplyToTicket(ctx context.Context, ticket *models.SupportTicket, by *models.User, body string, fromStaff bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		msg := models.SupportTicketMessage{SupportTicketID: ticket.ID, UserID: &by.ID, FromStaff: fromStaff, Body: strings.TrimSpace(body)}
		if err := model.Create(ctx, &msg); err != nil {
			return fmt.Errorf("reply to ticket: %w", err)
		}
		status := models.TicketOpen
		if fromStaff {
			status = models.TicketWaiting
		}

		if err := model.Update(ctx, ticket, db.Values{"status": status, "closed_at": nil, "updated_at": date.Now(ctx)}); err != nil {
			return err
		}

		return notifyTicketReply(ctx, ticket, by, msg.Body, fromStaff)
	})
}

// TicketPage is where a person reads the answers to their own report.
func TicketPage(id int64) string { return fmt.Sprintf("/support?ticket=%d", id) }

// AdminTicketPage is where staff answer a report.
func AdminTicketPage(id int64) string { return fmt.Sprintf("/admin/tickets/%d", id) }

// notifyTicketReply tells the reporter that staff answered, or the staff member the report is assigned to that the
// reporter did. A report nobody has yet shows under every support member's bell as work waiting (see StaffAlerts).
func notifyTicketReply(ctx context.Context, ticket *models.SupportTicket, by *models.User, body string, fromStaff bool) error {
	if fromStaff {
		if by.ID == ticket.UserID {
			return nil
		}
		text := short(body, 300)

		return Notify(ctx, []int64{ticket.UserID}, Note{
			Kind: models.NoteSupport, TitleEn: "We answered your report", TitleBn: "তোমার রিপোর্টের উত্তর এসেছে",
			BodyEn: "Prostuti team: " + text, BodyBn: "প্রস্তুতি টিম: " + text, URL: TicketPage(ticket.ID),
		})
	}
	if ticket.AssignedTo == nil || *ticket.AssignedTo == by.ID {
		return nil
	}
	assignee, err := model.Find[models.User](ctx, *ticket.AssignedTo)
	if err != nil {
		return err
	}
	if !assignee.Can(ctx, permissions.SupportHandle, models.Anywhere) {
		return nil
	}

	return Notify(ctx, []int64{assignee.ID}, Note{
		Kind: models.NoteStaff, TitleEn: fmt.Sprintf("New answer on report #%d", ticket.ID), TitleBn: fmt.Sprintf("রিপোর্ট #%d-এ নতুন উত্তর", ticket.ID),
		BodyEn: by.Name + " wrote back. The report is assigned to you.", BodyBn: by.Name + " উত্তর দিয়েছে। রিপোর্টটি আপনার দায়িত্বে আছে।", URL: AdminTicketPage(ticket.ID),
	})
}
