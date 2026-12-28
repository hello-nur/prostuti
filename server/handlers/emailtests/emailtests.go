// Package emailtests sends a test email with the saved settings, so admins can check them.
package emailtests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/settings"
)

type Test struct {
	Email string `json:"email"`
}

func (f *Test) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Test]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if cfg.MailKey == "" {
		return web.Invalid("email", "Save a Resend key first.")
	}

	err = mail.To(mail.Addr(form.Email)).Send(r, mail.Message{
		Subject: cfg.Website.En("Prostuti test email"),
		Text:    cfg.Website.En("This is a test. Emails from Prostuti work.\n\n") + cfg.Website.Bn("এটি একটি পরীক্ষা। প্রস্তুতির ইমেইল কাজ করছে।"),
	})
	if err != nil {
		return web.Invalid("email", err.Error())
	}
	if err := actions.Audit(r, "settings.email_tested", "", 0, map[string]any{"email": form.Email}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sent. Look in that inbox, and in its spam folder.")

	return web.Back()
}
