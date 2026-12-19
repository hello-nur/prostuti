// Package adminleagues lets admins set the weekly leagues' size, how many move up and down, and the tiers' names.
package adminleagues

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// TierCount is how many leagues and students each tier has this week.
type TierCount struct {
	Tier     int `json:"tier"`
	Leagues  int `json:"leagues"`
	Students int `json:"students"`
}

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.Select[TierCount](r, `select l.tier, cast(count(distinct l.id) as integer) as leagues, cast(count(m.id) as integer) as students
		from leagues l left join league_members m on m.league_id = l.id
		where l.week_start = ? group by l.tier order by l.tier`, actions.LeagueWeek(date.Now(r)))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Leagues", inertia.Props{"leagues": cfg.Leagues, "defaults": settings.DefaultLeagues(), "counts": counts})
}

type Form struct {
	settings.Leagues `json:",inline"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Size, rule.Required, rule.Between(5, 100)),
		rule.Field(&f.Promote, rule.Between(0, 50)),
		rule.Field(&f.Demote, rule.Between(0, 50)),
		rule.Field(&f.Tiers, rule.Required, rule.Min(1), rule.Max(20)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Promote+form.Demote > form.Size {
		return web.Invalid("promote", "Moving up and moving down together cannot be more than the league size.")
	}
	for _, t := range form.Tiers {
		if t.En == "" || t.Bn == "" || len(t.En) > 40 || len(t.Bn) > 80 {
			return web.Invalid("tiers", "Every tier needs a short English and Bangla name.")
		}
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	old := cfg.Leagues
	cfg.Leagues = form.Leagues
	if err := settings.Save(r, cfg, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "settings.leagues_updated", "settings", 0, map[string]any{"from": old, "to": cfg.Leagues}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "League settings saved.")

	return web.Back()
}
