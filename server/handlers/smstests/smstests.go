// Package smstests sends a test message through the saved SMS gateway, so admins can check it works.
package smstests

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/settings"
	"app/smsgateway"
)

type Test struct {
	Phone string `json:"phone"`
}

func (f *Test) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, rule.Required, rule.Max(20)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Test]()
	if err != nil {
		return web.Fail(err)
	}
	phone, err := smsgateway.Normalize(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter an 11-digit Bangladeshi mobile number, such as 01712345678.")
	}

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reply, err := smsgateway.Send(r, cfg, smsgateway.PurposeTest, phone, cfg.Website.En("Prostuti test message: your SMS gateway works."))
	if err != nil {
		return web.Invalid("phone", err.Error())
	}
	if err := actions.Audit(r, "settings.sms_tested", "", 0, map[string]any{"phone": phone}); err != nil {
		return web.Fail(err)
	}

	if len(reply) > 200 {
		reply = reply[:200] + "…"
	}
	inertia.Flash(r, "toast", "Sent. The gateway replied: "+reply)

	return web.Back()
}
