package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	lmail "go.laravel.com/mail"
	"go.laravel.com/web"

	"app/settings"
	"app/smsgateway"
)

const (
	DeployKind   = "deploy"
	RollbackKind = "rollback"

	alertsLastRunKey = "alerts:last-run"
	alertWindow      = 5 * time.Minute
	keepErrorsFor    = 30 * 24 * time.Hour
)

// Deploy is one finished run of deploy/deploy.sh or deploy/rollback.sh.
type Deploy struct {
	Kind      string    `json:"kind"`
	Commit    *string   `json:"commit"`
	CreatedAt time.Time `json:"at"`
}

// ErrorCount is what went wrong in a window: server errors that answered a page or API call, and queued jobs that failed for good.
type ErrorCount struct {
	ServerErrors int `json:"server_errors"`
	FailedJobs   int `json:"failed_jobs"`
}

func (c ErrorCount) Total() int { return c.ServerErrors + c.FailedJobs }

// RecordError keeps a server error that answered a request, so alerts and the dashboard can count it.
// It runs inside error reporting, so it logs its own failure instead of reporting it again...
func RecordError(ctx context.Context, err error) {
	r, ok := ctx.(*web.Request)
	if !ok {
		return
	}

	values := db.Values{
		"method":     r.Method,
		"path":       cut(r.URL.Path, 500),
		"message":    cut(err.Error(), 2000),
		"created_at": date.Now(ctx),
	}
	if err := db.Table("error_events").Insert(context.WithoutCancel(ctx), values); err != nil {
		slog.ErrorContext(ctx, "could not record server error", "error", err)
	}
}

// RecordDeploy writes when a deploy or rollback finished, for the admin dashboard.
func RecordDeploy(ctx context.Context, kind, commit string) error {
	if kind != DeployKind && kind != RollbackKind {
		return fmt.Errorf("kind must be %q or %q", DeployKind, RollbackKind)
	}
	var sha any
	if commit = strings.TrimSpace(commit); commit != "" {
		sha = cut(commit, 64)
	}

	return db.Table("deploys").Insert(ctx, db.Values{"kind": kind, "commit": sha, "created_at": date.Now(ctx)})
}

// LastDeploy is the latest deploy or rollback, or nil before the first one.
func LastDeploy(ctx context.Context) (*Deploy, error) {
	d, err := db.Table("deploys").OrderByDesc("id").First[Deploy](ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &d, nil
}

// CountErrors counts server errors and failed jobs from since up to, but not including, until.
func CountErrors(ctx context.Context, since, until time.Time) (ErrorCount, error) {
	var c ErrorCount
	var err error
	c.ServerErrors, err = db.Table("error_events").WhereGe("created_at", since).WhereLt("created_at", until).Count(ctx)
	if err != nil {
		return c, err
	}
	c.FailedJobs, err = db.Table("failed_jobs").WhereGe("failed_at", since).WhereLt("failed_at", until).Count(ctx)

	return c, err
}

// SendErrorAlerts runs every five minutes. When the errors since its last run reach the threshold
// in Admin → Settings, it texts or emails the alert contact.
func SendErrorAlerts(ctx context.Context) error {
	now := date.Now(ctx)
	since, found, err := cache.Get[time.Time](ctx, alertsLastRunKey)
	if err != nil {
		return err
	}
	if !found || since.After(now) || now.Sub(since) > 24*time.Hour {
		since = now.Add(-alertWindow)
	}

	count, err := CountErrors(ctx, since, now)
	if err != nil {
		return err
	}
	if err := cache.Put(ctx, alertsLastRunKey, now, 7*24*time.Hour); err != nil {
		return err
	}
	if _, err := db.Table("error_events").WhereLt("created_at", now.Add(-keepErrorsFor)).Delete(ctx); err != nil {
		return err
	}
	if _, err := db.Table("client_errors").WhereLt("created_at", now.Add(-keepErrorsFor)).Delete(ctx); err != nil {
		return err
	}

	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if cfg.AlertThreshold <= 0 || count.Total() < cfg.AlertThreshold {
		return nil
	}

	return sendAlert(ctx, cfg, count, now.Sub(since))
}

var ErrNoAlertContact = errors.New("errors reached the alert threshold, but no alert contact or support email or phone is set in Admin → Settings")

func sendAlert(ctx context.Context, cfg settings.Settings, count ErrorCount, window time.Duration) error {
	contact := AlertContact(cfg)
	if contact == "" {
		return ErrNoAlertContact
	}

	minutes := max(1, int(window.Round(time.Minute).Minutes()))
	text := fmt.Sprintf(
		"%s: %d server errors and %d failed jobs in the last %d minutes. Check the server log.\n"+
			"%s: গত %d মিনিটে %d টি সার্ভার ত্রুটি ও %d টি ব্যর্থ কাজ। সার্ভারের লগ দেখুন।",
		cfg.Website.NameEn, count.ServerErrors, count.FailedJobs, minutes, cfg.Website.NameBn, minutes, count.ServerErrors, count.FailedJobs,
	)

	if IsEmail(contact) {
		return lmail.To(lmail.Addr(contact)).Send(ctx, lmail.Message{
			Subject: fmt.Sprintf("%s alert: %d errors in %d minutes", cfg.Website.NameEn, count.Total(), minutes),
			Text:    text,
		})
	}

	phone, err := smsgateway.Normalize(contact)
	if err != nil {
		return err
	}
	_, err = smsgateway.Send(ctx, cfg, smsgateway.PurposeAlert, phone, text)

	return err
}

// AlertContact is where alerts go: the alert contact, or else the support email, or else the support phone.
func AlertContact(cfg settings.Settings) string {
	for _, c := range []string{cfg.AlertContact, cfg.SupportEmail, cfg.SupportPhone} {
		if c = strings.TrimSpace(c); c != "" {
			return c
		}
	}

	return ""
}

func IsEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}

	return s
}
