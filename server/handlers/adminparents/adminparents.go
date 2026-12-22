// Package adminparents sets the weekly summary parents get about a linked child, and shows how many parents follow
// children. It never lists parents or children by name.
package adminparents

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := db.Select[struct {
		Links     int `db:"links" json:"links"`
		Parents   int `db:"parents" json:"parents"`
		Children  int `db:"children" json:"children"`
		WeeklySMS int `db:"weekly_sms" json:"weekly_sms"`
	}](r, `select cast(count(*) as integer) as links, cast(count(distinct guardian_id) as integer) as parents,
		cast(count(distinct student_id) as integer) as children, cast(count(*) filter (where weekly_sms) as integer) as weekly_sms
		from guardian_links`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Parents", inertia.Props{"parents": cfg.Parents, "defaults": settings.DefaultParents(), "stats": stats[0]})
}

type Form struct {
	settings.Parents `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaxChildren, rule.Between(1, 20)),
		rule.Field(&f.SMSEn, rule.Required, rule.Max(320)),
		rule.Field(&f.SMSBn, rule.Required, rule.Max(320)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	for field, text := range map[string]string{"sms_en": form.SMSEn, "sms_bn": form.SMSBn} {
		if !strings.Contains(text, "{link}") {
			return web.Invalid(field, "Keep {link} in the message so parents can open the full summary.")
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	before := cfg.Parents
	cfg.Parents = form.Parents
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.parents_updated", "settings", 0, map[string]any{"from": before, "to": cfg.Parents}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Parent settings saved.")

	return web.Back()
}
