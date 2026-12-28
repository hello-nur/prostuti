// Package profilebirthdates saves the birth date a student gives, which some AI services need because they are for people
// who are 18 or older.
package profilebirthdates

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

type Form struct {
	BornOn string `json:"born_on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.BornOn, rule.Required))
}

// Update saves the date once, so nobody tries dates until one works.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	born, err := time.Parse(time.DateOnly, form.BornOn)
	now := date.Now(r)
	if err != nil || born.After(now.AddDate(-3, 0, 0)) || born.Before(now.AddDate(-110, 0, 0)) {
		return web.Invalid("born_on", "Choose your real birth date.")
	}
	saved, err := model.Query[models.User]().WhereEq("id", models.CurrentUser(r).ID).WhereNull("born_on").Update(r, db.Values{"born_on": born})
	if err != nil {
		return web.Fail(err)
	}
	if saved == 0 {
		return web.Invalid("born_on", "Your birth date is already saved. Message support if it is wrong.")
	}

	lang.Flash(r, "toast", "Birth date saved.")
	return web.Back()
}
