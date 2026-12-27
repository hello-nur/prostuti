// Package adminpaymentphones connects the phones that pass on messages about money that arrived.
package adminpaymentphones

import (
	"crypto/rand"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Name string `json:"name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

// Store adds a phone and shows its address and secret this one time.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	secret := rand.Text()
	phone := models.PaymentPhone{Name: form.Name, Secret: crypt.NewEncrypted(secret)}
	if err := model.Create(r, &phone); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "payment_phone.added", "payment_phone", phone.ID, map[string]any{"name": phone.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "phone", map[string]string{
		"name": phone.Name, "secret": secret, "url": fmt.Sprintf("%s/api/v1/payment-phones/%d/messages", strings.TrimSuffix(config.From(r).App.URL, "/"), phone.ID),
	})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	phone, err := model.Query[models.PaymentPhone]().FromRoute(r, "phone")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &phone); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "payment_phone.removed", "payment_phone", phone.ID, map[string]any{"name": phone.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Phone removed. Its messages are refused from now on.")

	return web.Back()
}
