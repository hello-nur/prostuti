package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permissions"
	"app/settings"
)

// TicketInput is a problem report as the website form or the app sends it.
type TicketInput struct {
	Category   string
	Message    string
	Page       string
	AppVersion string
}

// ErrSupportClosed is what someone reads who sends a new message while an admin has the support form turned off.
var ErrSupportClosed = errors.New("support is not taking new messages right now. Please try again later")

// OpenTicket records a student's problem report and notifies the staff who answer them.
func OpenTicket(ctx context.Context, user *models.User, in TicketInput) (*models.SupportTicket, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.SupportForm {
		return nil, ErrSupportClosed
	}
	ticket := models.SupportTicket{UserID: &user.ID, Category: in.Category, Message: strings.TrimSpace(in.Message), Status: models.TicketOpen}
	if page := strings.TrimSpace(in.Page); page != "" {
		ticket.Page = &page
	}
	if version := strings.TrimSpace(in.AppVersion); version != "" {
		ticket.AppVersion = &version
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &ticket); err != nil {
			return err
		}

		return notifySupport(ctx, &ticket, user.ID, user.Name, ticket.Message)
	})
	if err != nil {
		return nil, fmt.Errorf("open ticket: %w", err)
	}

	return &ticket, nil
}

// ErrNoWayToReply is what a visitor reads who left neither a mobile number nor an email.
var ErrNoWayToReply = errors.New("enter your 11-digit mobile number, such as 01712345678, or your email")

// OpenGuestTicket puts a visitor's message from the public contact form in the support inbox.
func OpenGuestTicket(ctx context.Context, name, contact, message string) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if !cfg.ContactForm {
		return ErrSupportClosed
	}
	contact = LoginName(contact)
	if contact == "" || !strings.HasPrefix(contact, "+") && !IsEmail(contact) {
		return ErrNoWayToReply
	}
	name = strings.TrimSpace(name)
	ticket := models.SupportTicket{GuestName: &name, GuestContact: &contact, Category: "other", Message: strings.TrimSpace(message), Status: models.TicketOpen}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &ticket); err != nil {
			return err
		}

		return notifySupport(ctx, &ticket, 0, name, ticket.Message)
	})
	if err != nil {
		return fmt.Errorf("open visitor ticket: %w", err)
	}

	return nil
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

// notifyTicketReply tells the reporter that staff answered, or staff that the reporter did.
func notifyTicketReply(ctx context.Context, ticket *models.SupportTicket, by *models.User, body string, fromStaff bool) error {
	if !fromStaff {
		return notifySupport(ctx, ticket, by.ID, by.Name, body)
	}
	// One answer is enough, so the report leaves every other support member's bell too.
	if err := ReadStaffMessagesFor(ctx, AdminTicketPage(ticket.ID)); err != nil || ticket.UserID == nil || by.ID == *ticket.UserID {
		return err
	}
	text := short(body, 300)

	return Notify(ctx, []int64{*ticket.UserID}, Note{
		Kind: models.NoteSupport, TitleEn: "We answered your report", TitleBn: "তোমার রিপোর্টের উত্তর এসেছে",
		BodyEn: SiteName(ctx).En("Prostuti team: ") + text, BodyBn: SiteName(ctx).Bn("প্রস্তুতি টিম: ") + text, URL: TicketPage(ticket.ID),
	})
}

// notifySupport tells staff about a message from a reporter: the person the report is assigned to, or everyone who
// answers reports while nobody has it. byID is 0 for a visitor.
func notifySupport(ctx context.Context, ticket *models.SupportTicket, byID int64, name, body string) error {
	text := short(body, 200)
	n := Note{
		Kind: models.NoteStaff, TitleEn: "Message from " + name, TitleBn: name + "-এর বার্তা",
		BodyEn: text, BodyBn: text, URL: AdminTicketPage(ticket.ID),
	}
	for _, c := range models.TicketCategories {
		if c.Key == ticket.Category {
			n.BodyEn, n.BodyBn = c.En+": "+text, c.Bn+": "+text
		}
	}
	if ticket.AssignedTo != nil {
		assignee, err := model.Find[models.User](ctx, *ticket.AssignedTo)
		if err != nil {
			return err
		}
		if assignee.BlockedAt == nil && assignee.Can(ctx, permissions.SupportHandle, models.Anywhere) {
			if assignee.ID == byID {
				return nil
			}

			return Notify(ctx, []int64{assignee.ID}, n)
		}
	}

	return NotifyStaff(ctx, permissions.SupportHandle, byID, n)
}
