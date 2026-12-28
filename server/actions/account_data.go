package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/settings"
)

// ErrStaffCannotDelete stops staff from deleting their own account: an owner removes staff from the Users page.
var ErrStaffCannotDelete = errors.New("staff accounts cannot delete themselves")

// AccountExport is everything a student can download about themselves.
type AccountExport struct {
	ExportedAt time.Time       `json:"exported_at"`
	Profile    map[string]any  `json:"profile"`
	Streak     *ExportStreak   `json:"streak"`
	Attempts   []ExportAttempt `json:"attempts"`
	XP         []ExportXP      `json:"xp"`
	// Messages are those the student wrote in chats, not what others wrote to them.
	Messages []ExportMessage `json:"messages"`
	// Payments are those for this person's plan and those they sent for a child.
	Payments []ExportPayment `json:"payments"`
	PlanDays []ExportDays    `json:"plan_days"`
	Visits   []ExportVisit   `json:"page_visits"`
}

type ExportPayment struct {
	Plan   string    `json:"plan" db:"plan"`
	Days   int       `json:"days" db:"days"`
	Amount int       `json:"amount" db:"amount"`
	Method string    `json:"method" db:"method"`
	Sender string    `json:"sender" db:"sender"`
	TrxID  string    `json:"trx_id" db:"trx_id"`
	Status string    `json:"status" db:"status"`
	SentAt time.Time `json:"sent_at" db:"created_at"`
}

type ExportDays struct {
	Plan   string    `json:"plan" db:"plan"`
	Days   int       `json:"days" db:"days"`
	Source string    `json:"source" db:"source"`
	EndsAt time.Time `json:"ends_at" db:"ends_at"`
}

type ExportVisit struct {
	Page *string   `json:"page" db:"page"`
	Area *string   `json:"area" db:"area"`
	At   time.Time `json:"at" db:"visited_at"`
}

type ExportMessage struct {
	To     string    `json:"to" db:"to_name"`
	Body   string    `json:"body" db:"body"`
	SentAt time.Time `json:"sent_at" db:"created_at"`
}

type ExportStreak struct {
	Current      int        `json:"current" db:"current"`
	Best         int        `json:"best" db:"best"`
	LastActiveOn *time.Time `json:"last_active_on" db:"last_active_on"`
}

type ExportAttempt struct {
	ID          int64          `json:"id" db:"id"`
	Mode        string         `json:"mode" db:"mode"`
	Title       string         `json:"title" db:"title"`
	StartedAt   time.Time      `json:"started_at" db:"started_at"`
	SubmittedAt *time.Time     `json:"submitted_at" db:"submitted_at"`
	Total       int            `json:"total" db:"total"`
	Correct     int            `json:"correct" db:"correct"`
	Wrong       int            `json:"wrong" db:"wrong"`
	Score       float64        `json:"score" db:"score"`
	Answers     []ExportAnswer `json:"answers" db:"-"`
}

type ExportAnswer struct {
	AttemptID  int64      `json:"-" db:"attempt_id"`
	QuestionID int64      `json:"question_id" db:"question_id"`
	Question   string     `json:"question" db:"question"`
	Chosen     *string    `json:"chosen" db:"chosen"`
	IsCorrect  *bool      `json:"is_correct" db:"is_correct"`
	AnsweredAt *time.Time `json:"answered_at" db:"answered_at"`
}

type ExportXP struct {
	Day    time.Time `json:"day" db:"day"`
	Kind   string    `json:"kind" db:"kind"`
	Points int       `json:"points" db:"points"`
}

// ExportAccount gathers a student's profile, tests with every answer, XP and streak.
func ExportAccount(ctx context.Context, userID int64) (AccountExport, error) {
	user, err := model.Query[models.User]().With("student").Find(ctx, userID)
	if err != nil {
		return AccountExport{}, err
	}
	profile := map[string]any{
		"name": user.Name, "email": user.Email, "phone": user.Phone, "joined_at": user.CreatedAt,
		"last_login_at": user.LastLoginAt, "born_on": user.BornOn,
	}
	if s := user.Student; s != nil {
		profile["level"], profile["track"], profile["class_no"] = s.Level, s.Track, s.ClassNo
		profile["target_exam"], profile["institution"], profile["district"] = s.TargetExam, s.Institution, s.District
		profile["guardian_phone"] = s.GuardianPhone
	}
	out := AccountExport{ExportedAt: date.Now(ctx), Profile: profile, Attempts: []ExportAttempt{}, XP: []ExportXP{}}

	streaks, err := db.Select[ExportStreak](ctx, `select current, best, last_active_on from streaks where user_id = ?`, userID)
	if err != nil {
		return out, fmt.Errorf("export streak: %w", err)
	}
	if len(streaks) > 0 {
		out.Streak = &streaks[0]
	}

	attempts, err := db.Select[ExportAttempt](ctx, `select id, mode, title, started_at, submitted_at, total, correct, wrong, score
		from attempts where user_id = ? order by id`, userID)
	if err != nil {
		return out, fmt.Errorf("export attempts: %w", err)
	}
	answers, err := db.Select[ExportAnswer](ctx, `select aa.attempt_id, aa.question_id, q.stem as question, o.text as chosen,
			aa.is_correct, aa.answered_at
		from attempt_answers aa join attempts a on a.id = aa.attempt_id join questions q on q.id = aa.question_id
		left join question_options o on o.id = aa.option_id
		where a.user_id = ? order by aa.attempt_id, aa.position`, userID)
	if err != nil {
		return out, fmt.Errorf("export answers: %w", err)
	}
	byAttempt := map[int64][]ExportAnswer{}
	for _, a := range answers {
		byAttempt[a.AttemptID] = append(byAttempt[a.AttemptID], a)
	}
	for i := range attempts {
		attempts[i].Answers = byAttempt[attempts[i].ID]
		if attempts[i].Answers == nil {
			attempts[i].Answers = []ExportAnswer{}
		}
	}
	out.Attempts = attempts

	xp, err := db.Select[ExportXP](ctx, `select day, kind, points from xp_events where user_id = ? order by day, id`, userID)
	if err != nil {
		return out, fmt.Errorf("export xp: %w", err)
	}
	out.XP = xp

	out.Messages, err = db.Select[ExportMessage](ctx, `select o.name as to_name, m.body, m.created_at from chat_messages m join chats c on c.id = m.chat_id
		join users o on o.id = case when c.low_id = m.user_id then c.high_id else c.low_id end where m.user_id = ? order by m.id`, userID)
	if err != nil {
		return out, fmt.Errorf("export messages: %w", err)
	}

	// Of a payment someone else made, such as a parent, their number and transaction stay theirs.
	out.Payments, err = db.Select[ExportPayment](ctx, `select plan, days, amount, method, status, created_at,
			case when payer_id = ? then sender else '' end as sender, case when payer_id = ? then trx_id else '' end as trx_id
		from plan_payments where user_id = ? or payer_id = ? order by id`, userID, userID, userID, userID)
	if err != nil {
		return out, fmt.Errorf("export payments: %w", err)
	}
	out.PlanDays, err = db.Select[ExportDays](ctx, `select plan, days, source, ends_at from plan_days where user_id = ? order by id`, userID)
	if err != nil {
		return out, fmt.Errorf("export plan days: %w", err)
	}
	out.Visits, err = db.Select[ExportVisit](ctx, `select page, area, visited_at from page_visits where user_id = ? order by id`, userID)
	if err != nil {
		return out, fmt.Errorf("export page visits: %w", err)
	}

	return out, nil
}

// RequestDeletion schedules a student's account for deletion once the undo period passes.
func RequestDeletion(ctx context.Context, user *models.User) (time.Time, error) {
	if user.IsStaff() {
		return time.Time{}, ErrStaffCannotDelete
	}
	requested := date.Now(ctx)
	if user.DeleteRequestedAt != nil {
		requested = *user.DeleteRequestedAt
	} else if err := model.Update(ctx, user, db.Values{"delete_requested_at": requested}); err != nil {
		return time.Time{}, err
	}

	return DeletesOn(ctx, requested)
}

// CancelDeletion keeps an account the student asked to delete.
func CancelDeletion(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{"delete_requested_at": nil})
}

// DeletesOn is when an account asked to be deleted at requested is removed.
func DeletesOn(ctx context.Context, requested time.Time) (time.Time, error) {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return time.Time{}, err
	}

	return requested.Add(time.Duration(cfg.DeleteAfterDays) * 24 * time.Hour), nil
}

// DeleteRequestedAccounts removes the student accounts whose undo period has passed, with everything that belongs to
// them. Reports and AI requests stay without a name. It runs hourly.
func DeleteRequestedAccounts(ctx context.Context) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	cutoff := date.Now(ctx).Add(-time.Duration(cfg.DeleteAfterDays) * 24 * time.Hour)
	// A payment stays in the accounts without the number it came from.
	_, err = db.Exec(ctx, `update receipts set sender = '' where payment_id in (select p.id from plan_payments p
		join users u on u.id = p.payer_id where u.delete_requested_at is not null and u.delete_requested_at <= ? and u.role = ?)`, cutoff, models.StudentRole)
	if err != nil {
		return fmt.Errorf("clear receipt numbers: %w", err)
	}
	_, err = db.Exec(ctx, `update plan_payments set sender = '' where payer_id in (
		select id from users where delete_requested_at is not null and delete_requested_at <= ? and role = ?)`, cutoff, models.StudentRole)
	if err != nil {
		return fmt.Errorf("clear payment numbers: %w", err)
	}
	_, err = db.Exec(ctx, `delete from users where delete_requested_at is not null and delete_requested_at <= ? and role = ?`,
		cutoff, models.StudentRole)
	if err != nil {
		return fmt.Errorf("delete accounts: %w", err)
	}

	return nil
}
