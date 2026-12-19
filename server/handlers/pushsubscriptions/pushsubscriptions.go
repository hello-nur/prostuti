// Package pushsubscriptions records the phones and browsers where a student allowed notifications.
package pushsubscriptions

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Platform string `json:"platform"`
	// Token is the Firebase token (android) or the push endpoint (web).
	Token string `json:"token"`
	Keys  struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Platform, rule.Required, rule.In("android", "web")),
		rule.Field(&f.Token, rule.Required, rule.Max(2000)),
		rule.Field(&f.Keys.P256dh, rule.When(f.Platform == "web", rule.Required), rule.Max(200)),
		rule.Field(&f.Keys.Auth, rule.When(f.Platform == "web", rule.Required), rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	var keys map[string]string
	if form.Platform == "web" {
		keys = map[string]string{"p256dh": form.Keys.P256dh, "auth": form.Keys.Auth}
	}
	if err := actions.Subscribe(r, models.CurrentUser(r).ID, form.Platform, form.Token, keys); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type Removal struct {
	Token string `json:"token"`
}

func (f *Removal) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(2000)))
}

// Destroy forgets a phone or browser, such as when the student signs out.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Removal]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Table("push_subscriptions").WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("endpoint", form.Token).Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
