// Package adminreceipts lists the money that really arrived, from the messages a phone passes on or a statement that
// staff paste. Payments are compared with it.
package adminreceipts

import (
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminpayments"
	"app/models"
	"app/settings"
)

type Filters struct {
	Method string `json:"method"`
	// Used is "yes" for money that paid for a plan and "no" for the rest.
	Used   string `json:"used"`
	From   string `json:"from"`
	To     string `json:"to"`
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	q := adminpayments.Between(model.Query[models.Receipt](), filters.From, filters.To)
	if filters.Method != "" {
		q = q.WhereEq("method", filters.Method)
	}
	switch filters.Used {
	case "yes":
		q = q.WhereNotNull("payment_id")
	case "no":
		q = q.WhereNull("payment_id")
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		like := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Receipt]) *model.Builder[models.Receipt] {
			return q.WhereLike("trx_id", like, false).OrWhereLike("sender", like, false)
		})
	}
	receipts, err := q.With("payment.user").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	phones, err := model.Query[models.PaymentPhone]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Receipts", inertia.Props{
		"receipts": receipts.WithQueryString(), "filters": filters, "phones": phones, "auto": cfg.Plans.Pay.Auto,
		"ways": adminpayments.Ways(cfg),
	})
}

type Form struct {
	Method string `json:"method"`
	Text   string `json:"text"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(settings.PayMethods...)),
		rule.Field(&f.Text, rule.Required, rule.Max(50_000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	found, bad := actions.ReadPasted(form.Text)
	if bad != "" {
		if line := []rune(bad); len(line) > 80 {
			bad = string(line[:80]) + "…"
		}
		return web.Invalid("text", fmt.Sprintf("Nothing was added, because we could not read this: %s", bad))
	}
	user := models.CurrentUser(r)
	added, err := actions.AddReceipts(r, form.Method, &user.ID, found...)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "receipts.added", "receipt", 0, map[string]any{"method": form.Method, "read": len(found), "new": added}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d added, %d were here already.", added, len(found)-added))

	return web.Back()
}

// Destroy takes out a receipt that staff typed wrongly, before it has paid for anything.
func Destroy(r *web.Request) *web.Response {
	receipt, err := model.Query[models.Receipt]().WhereEq("source", models.FromStaff).WhereNull("payment_id").FromRoute(r, "receipt")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &receipt); err != nil {
		return web.Fail(err)
	}
	err = actions.Audit(r, "receipts.removed", "receipt", receipt.ID, map[string]any{"method": receipt.Method, "trx_id": receipt.TrxID, "poisha": receipt.Poisha})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Removed.")

	return web.Back()
}
