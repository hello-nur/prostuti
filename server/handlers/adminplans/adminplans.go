// Package adminplans sets the paid plans: what they cost and add, how people pay, and what helping others earns.
package adminplans

import (
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
	"app/smsgateway"
)

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Plans", inertia.Props{
		"plans": cfg.Plans,
		// The free limits that the plan's own limits stand beside, and those that are set on other pages.
		"free":     map[string]int{"battles": cfg.Battles.PerDay, "groups": cfg.Groups.Max},
		"features": map[string]any{"student": actions.PlanFeatures(cfg, settings.StudentPlan), "teacher": actions.PlanFeatures(cfg, settings.TeacherPlan)},
	})
}

type Form struct {
	settings.Plans `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	price := rule.Between(0, 100_000)

	return validation.For(f,
		rule.Field(&f.Student.Prices.Month, price), rule.Field(&f.Student.Prices.Quarter, price), rule.Field(&f.Student.Prices.Year, price),
		rule.Field(&f.Teacher.Prices.Month, price), rule.Field(&f.Teacher.Prices.Quarter, price), rule.Field(&f.Teacher.Prices.Year, price),
		rule.Field(&f.Student.ExamPlan, rule.Required, rule.In(settings.FeatureChoices...)),
		rule.Field(&f.Student.BattlesPerDay, rule.Between(0, 500)),
		rule.Field(&f.Student.Groups, rule.Between(0, 100)),
		rule.Field(&f.Teacher.CleanPapers, rule.Required, rule.In(settings.FeatureChoices...)),
		rule.Field(&f.Teacher.PaperSets, rule.Required, rule.In(settings.FeatureChoices...)),
		rule.Field(&f.Teacher.PapersFree, rule.Between(0, 1000)),
		rule.Field(&f.Teacher.PapersPro, rule.Between(0, 1000)),
		rule.Field(&f.Pay.OtherEn, rule.Max(30)), rule.Field(&f.Pay.OtherBn, rule.Max(30)),
		rule.Field(&f.Pay.TrialHours, rule.Between(0, 168)),
		rule.Field(&f.RemindDays, rule.Between(0, 30)),
		rule.Field(&f.RefundDays, rule.Between(0, 90)),
		rule.Field(&f.Helpers.XP, rule.Between(0, 100)),
		rule.Field(&f.Helpers.PerDay, rule.Between(1, 100)),
		rule.Field(&f.Helpers.WeeklyTop, rule.Between(0, 500)),
		rule.Field(&f.Helpers.WeeklyMin, rule.Between(1, 500)),
		rule.Field(&f.Helpers.WeeklyDays, rule.Between(0, 60)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	pay := &form.Pay
	pay.OtherEn, pay.OtherBn = strings.TrimSpace(pay.OtherEn), strings.TrimSpace(pay.OtherBn)
	for _, key := range settings.PayMethods {
		field, way := "pay."+key, pay.Way(key)
		way.Number, way.NoteEn, way.NoteBn = strings.TrimSpace(way.Number), strings.TrimSpace(way.NoteEn), strings.TrimSpace(way.NoteBn)
		way.Senders = strings.TrimSpace(way.Senders)
		if len([]rune(way.Number)) > 300 || len([]rune(way.Senders)) > 200 || len([]rune(way.NoteEn)) > 500 || len([]rune(way.NoteBn)) > 500 {
			return web.Invalid(field, "Too long: 300 letters for the account, 200 for the message names and 500 for each note.")
		}
		if way.On && way.Number == "" {
			return web.Invalid(field, "Write where people send the money, or turn this way off.")
		}
		switch key {
		case "bkash", "nagad", "rocket":
			if way.Number == "" {
				continue
			}
			digits := strings.NewReplacer(" ", "", "-", "").Replace(way.Number)
			// A Rocket account has one more digit after the mobile number.
			last := ""
			if key == "rocket" && len(digits) == 12 {
				digits, last = digits[:11], digits[11:]
			}
			number, err := smsgateway.Normalize(digits)
			if err != nil {
				return web.Invalid(field, "Enter an 11-digit mobile number, such as 01712345678.")
			}
			way.Number = strings.TrimPrefix(number, "+88") + last
		case "other":
			if way.On && pay.OtherEn == "" {
				return web.Invalid(field, "Write the name of this way to pay, such as Upay.")
			}
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Plans
	cfg.Plans = form.Plans
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.plans_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Plans}); err != nil {
		return web.Fail(err)
	}
	message := "Plans saved."
	if !slices.ContainsFunc([]string{settings.StudentPlan, settings.TeacherPlan}, cfg.Plans.CanPay) {
		message = "Plans saved. Nobody can pay yet: turn on a way to pay and a price."
	}
	inertia.Flash(r, "toast", message)

	return web.Back()
}
