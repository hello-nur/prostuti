// Package adminplandays gives someone free days of a plan, such as a scholarship or a sorry.
package adminplandays

import (
	"crypto/rand"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/smsgateway"
)

type Form struct {
	// Who is the person's email or mobile number.
	Who  string `json:"who"`
	Days int    `json:"days"`
	Note string `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Who, rule.Required, rule.Max(150)),
		rule.Field(&f.Days, rule.Required, rule.Between(1, 366)),
		rule.Field(&f.Note, rule.Required, rule.Max(300)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	who := strings.TrimSpace(form.Who)
	q := model.Query[models.User]().With("student")
	if phone, err := smsgateway.Normalize(who); err == nil {
		q = q.WhereEq("phone", phone)
	} else {
		q = q.WhereRaw("lower(email) = lower(?)", who)
	}
	user, err := q.First(r)
	if db.IsNotFound(err) {
		return web.Invalid("who", "Nobody has an account with this email or number.")
	}
	if err != nil {
		return web.Fail(err)
	}
	plan, err := actions.PlanOf(r, &user)
	if err != nil {
		return web.Fail(err)
	}
	if plan == "" {
		return web.Invalid("who", "There is no plan for this account: Class 1–5 students and other staff have none.")
	}
	note, by := strings.TrimSpace(form.Note), models.CurrentUser(r).ID
	ends, _, err := actions.AddPlanDays(r, actions.NewPlanDays{
		UserID: user.ID, Plan: plan, Days: form.Days, Source: models.DaysStaff, Ref: "staff:" + rand.Text(), Note: &note, GivenBy: &by,
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "plan.days_given", "user", user.ID, map[string]any{"plan": plan, "days": form.Days, "note": note}); err != nil {
		return web.Fail(err)
	}
	if err := actions.TellFreeDays(r, user.ID, plan, form.Days, ends); err != nil {
		return web.Fail(err)
	}
	en, _ := actions.PlanName(r, plan)
	inertia.Flash(r, "toast", fmt.Sprintf("%s has %s for %d more days.", user.Name, en, form.Days))

	return web.Back()
}
