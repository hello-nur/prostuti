// Package planpayments lets someone take back a payment they typed wrongly, before staff check it.
package planpayments

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	payment, err := model.Query[models.PlanPayment]().WhereEq("payer_id", models.CurrentUser(r).ID).FromRoute(r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	// The status is part of the delete, so a payment that staff approve at the same moment stays.
	n, err := model.Query[models.PlanPayment]().WhereEq("id", payment.ID).WhereEq("status", models.PaymentWaiting).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if n > 0 {
		if err := actions.EndTrial(r, payment); err != nil {
			return web.Fail(err)
		}
		lang.Flash(r, "toast", "Taken back. You can send it again.")
	}

	return web.Back()
}
