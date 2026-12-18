package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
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

// ReplyToTicket adds a message. A staff reply waits for the student; a student reply reopens the ticket for staff.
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

		return model.Update(ctx, ticket, db.Values{"status": status, "closed_at": nil, "updated_at": date.Now(ctx)})
	})
}
