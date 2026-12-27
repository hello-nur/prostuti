// Package adminpayments is where staff compare payments with their own statement, and approve, refuse or refund them.
package adminpayments

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

type Filters struct {
	Status string `json:"status"`
	Search string `json:"search"`
}

// totals are this month's money and how many have a plan now.
type totals struct {
	Month    int `json:"month" db:"month"`
	Payments int `json:"payments" db:"payments"`
	Plus     int `json:"plus" db:"plus"`
	Pro      int `json:"pro" db:"pro"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.PlanPayment]().With("user", "payer", "checker")
	if filters.Status != "" {
		q = q.WhereEq("status", filters.Status)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		like := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.PlanPayment]) *model.Builder[models.PlanPayment] {
			return q.WhereLike("trx_id", like, false).OrWhereLike("sender", like, false).
				OrWhereRaw("user_id in (select id from users where name ilike ? or email ilike ? or phone ilike ?)", like, like, like)
		})
	}
	// Those waiting longest come first; checked ones follow, the newest first.
	payments, err := q.OrderByRaw("case when status = 'waiting' then 0 else 1 end").
		OrderByRaw("case when status = 'waiting' then id else -id end").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	today := actions.Today(r)
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, actions.Dhaka)
	sum, err := db.SelectOne[totals](r, `select
			cast(coalesce((select sum(amount) from plan_payments where status = 'approved' and checked_at >= ?), 0) as integer) as month,
			(select cast(count(*) as integer) from plan_payments where status = 'approved' and checked_at >= ?) as payments,
			(select cast(count(*) as integer) from users where premium_until > ?) as plus,
			(select cast(count(*) as integer) from users where teacher_pro_until > ?) as pro`,
		month, month, now, now)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReadMessagesFor(r, models.CurrentUser(r).ID, actions.PaymentsPage); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Payments", inertia.Props{
		"payments": payments.WithQueryString(), "filters": filters, "totals": sum,
		"open": cfg.Plans.CanPay(settings.StudentPlan) || cfg.Plans.CanPay(settings.TeacherPlan),
	})
}

type Form struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(string(models.PaymentApproved), string(models.PaymentRefused), string(models.PaymentRefunded))),
		rule.Field(&f.Note, rule.When(f.Status != string(models.PaymentApproved), rule.Required), rule.Max(300)),
	)
}

func Update(r *web.Request) *web.Response {
	payment, err := model.Query[models.PlanPayment]().FromRoute(r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	checked, err := actions.CheckPayment(r, models.CurrentUser(r), payment.ID, models.PaymentStatus(form.Status), strings.TrimSpace(form.Note))
	if errors.Is(err, actions.ErrPaymentClosed) {
		return web.Invalid("status", "Someone already checked this payment. Reload the page.")
	}
	if err != nil {
		return web.Fail(err)
	}
	err = actions.Audit(r, "payment."+form.Status, "plan_payment", payment.ID, map[string]any{
		"user_id": checked.UserID, "plan": checked.Plan, "days": checked.Days, "amount": checked.Amount, "trx_id": checked.TrxID, "note": form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{
		"approved": "Approved. The plan is on, and they were told.", "refused": "Refused. They were told why.",
		"refunded": "Marked as returned. The days were taken back.",
	}[form.Status])

	return web.Back()
}
