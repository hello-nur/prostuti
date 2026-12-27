// Package plans shows a student what Prostuti Plus adds and takes the details of a payment. The pages of teachers and
// parents share its view and its form.
package plans

import (
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// Payment is a payment as the person who sent it, or gets the plan, sees it.
type Payment struct {
	ID     int64                `json:"id"`
	Days   int                  `json:"days"`
	Amount int                  `json:"amount"`
	Method string               `json:"method"`
	TrxID  string               `json:"trx_id"`
	Status models.PaymentStatus `json:"status"`
	Note   *string              `json:"note"`
	SentAt time.Time            `json:"sent_at"`
	// TrialUntil is until when the plan is on while the payment is looked for.
	TrialUntil *time.Time `json:"trial_until"`
	// Mine is false when someone else paid, such as a parent; their transaction is then left out.
	Mine bool `json:"mine"`
}

// View is everything a plan page shows.
type View struct {
	Plan     string                `json:"plan"`
	Until    *time.Time            `json:"until"`
	CanPay   bool                  `json:"can_pay"`
	Lengths  []settings.PlanLength `json:"lengths"`
	Ways     []settings.OpenWay    `json:"ways"`
	Features []actions.PlanFeature `json:"features"`
	Refund   int                   `json:"refund_days"`
	// Auto says that the system looks for the payment by itself before a person does.
	Auto     bool      `json:"auto"`
	Payments []Payment `json:"payments"`
	// PostTo is where the page sends a payment.
	PostTo string `json:"post_to"`
}

// ViewOf gathers the page about a person's plan, as seen by viewer, who may be a parent.
func ViewOf(r *web.Request, plan string, person, viewer *models.User, postTo string) (View, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return View{}, err
	}
	v := View{
		Plan: plan, CanPay: cfg.Plans.CanPay(plan), Lengths: cfg.Plans.Prices(plan).Lengths(), Ways: []settings.OpenWay{},
		Features: actions.PlanFeatures(cfg, plan), Refund: cfg.Plans.RefundDays, Payments: []Payment{}, PostTo: postTo,
	}
	if v.CanPay {
		v.Ways = cfg.Plans.Pay.Open()
		if v.Auto, err = actions.ChecksPayments(r, cfg); err != nil {
			return v, err
		}
	}
	until := person.PremiumUntil
	if plan == settings.TeacherPlan {
		until = person.TeacherProUntil
	}
	if until != nil && until.After(date.Now(r)) {
		v.Until = until
	}
	rows, err := model.Query[models.PlanPayment]().WhereEq("user_id", person.ID).WhereEq("plan", plan).OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return v, err
	}
	for _, p := range rows {
		row := Payment{ID: p.ID, Days: p.Days, Amount: p.Amount, Method: p.Method, Status: p.Status, SentAt: p.CreatedAt, TrialUntil: p.TrialUntil}
		if p.PayerID != nil && *p.PayerID == viewer.ID {
			row.Mine, row.TrxID, row.Note = true, p.TrxID, p.Note
		}
		v.Payments = append(v.Payments, row)
	}

	return v, nil
}

// Form is a payment someone has sent. Agree is the tick that they are 18, or that a parent said yes.
type Form struct {
	Length string `json:"length"`
	Amount int    `json:"amount"`
	Method string `json:"method"`
	Sender string `json:"sender"`
	TrxID  string `json:"trx_id"`
	Agree  bool   `json:"agree"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Length, rule.Required, rule.In("month", "quarter", "year")),
		rule.Field(&f.Method, rule.Required, rule.In(settings.PayMethods...)),
		rule.Field(&f.Sender, rule.Required, rule.Max(60)),
		rule.Field(&f.TrxID, rule.Required, rule.Max(60)),
	)
}

// Pay takes the payment form, for the student, teacher and parent pages.
func Pay(r *web.Request, plan string, person, payer *models.User) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.Agree {
		return web.Invalid("agree", lang.Text(r, "Please tick this box first."))
	}
	payment, err := actions.ClaimPayment(r, person, payer, actions.PlanClaim{
		Plan: plan, Length: form.Length, Amount: form.Amount, Method: form.Method, Sender: form.Sender, TrxID: form.TrxID,
	})
	var problem actions.PlanRule
	if errors.As(err, &problem) {
		field := "payment"
		switch problem {
		case actions.ErrTrxUsed, actions.ErrTrxWrong:
			field = "trx_id"
		case actions.ErrPlanClosed, actions.ErrPlanPrice, actions.ErrPlanWaiting, actions.ErrNoPlan:
		default:
			field = "sender"
		}
		return web.Invalid(field, problem.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	message := "Payment sent. We check it and tell you here."
	switch {
	case payment.Status == models.PaymentApproved:
		message = "We found your payment. The plan is on."
	case payment.TrialUntil != nil:
		message = "The plan is on for now, while we look for your payment."
	}
	lang.Flash(r, "toast", message)

	return web.Back()
}

// mine is the signed-in student when Plus is for them.
func mine(r *web.Request) (*models.User, settings.Settings, *web.Response) {
	user := models.CurrentUser(r)
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, cfg, web.Fail(err)
	}
	plan, err := actions.PlanOf(r, user)
	if err != nil {
		return nil, cfg, web.Fail(err)
	}
	if plan != settings.StudentPlan || !cfg.Plans.Student.On {
		return nil, cfg, web.RedirectRoute("dashboard")
	}

	return user, cfg, nil
}

func Show(r *web.Request) *web.Response {
	user, cfg, resp := mine(r)
	if resp != nil {
		return resp
	}
	view, err := ViewOf(r, settings.StudentPlan, user, user, "/plus/payments")
	if err != nil {
		return web.Fail(err)
	}
	helps, err := actions.HelpsThisWeek(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"view": view, "examPlan": cfg.Plans.Student.ExamPlan != settings.ForNobody}
	if h := cfg.Plans.Helpers; h.On && cfg.Groups.On && cfg.Groups.Typed && h.WeeklyTop > 0 && h.WeeklyDays > 0 {
		props["helpers"] = map[string]any{"xp": h.XP, "top": h.WeeklyTop, "min": h.WeeklyMin, "days": h.WeeklyDays, "mine": helps}
	}

	return inertia.Render("Plus/Show", props)
}

func Store(r *web.Request) *web.Response {
	user, _, resp := mine(r)
	if resp != nil {
		return resp
	}

	return Pay(r, settings.StudentPlan, user, user)
}
