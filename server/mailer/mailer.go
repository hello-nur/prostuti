// Package mailer sends the site's emails through the Resend account an admin set up in Admin → Settings → Email.
package mailer

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/mail/resend"

	"app/settings"
)

// Name is the mailer that replaces the log mailer when .env names no other.
const Name = "site"

// Site reads the key from the settings for each email, so a new key works without a restart. Without a key it writes
// emails to the log, as a new application does.
type Site struct{}

func (Site) Send(ctx context.Context, email *mail.Email) error {
	cfg, err := settings.Get(ctx)
	if err != nil {
		return err
	}
	if cfg.Website.NameEn != settings.DefaultWebsite().NameEn {
		email.From.Name = cfg.Website.NameEn
	}
	if cfg.MailKey == "" {
		return mail.LogTransport{}.Send(ctx, email)
	}
	if cfg.MailFrom != "" {
		email.From.Email = cfg.MailFrom
	}

	return (&resend.Transport{Key: cfg.MailKey}).Send(ctx, email)
}
