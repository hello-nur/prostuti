// Package adminlabitems corrects what the 3D lab says about a substance, a mixture or a part, and records who checked it.
package adminlabitems

import (
	"maps"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Formula  string                    `json:"formula"`
	Texts    map[string]models.LabText `json:"texts"`
	SSC      bool                      `json:"ssc"`
	Featured bool                      `json:"featured"`
	On       bool                      `json:"on"`
	Checked  bool                      `json:"checked"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Formula, rule.Max(200)))
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.LabItem](r, "lab_item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	texts := maps.Clone(item.Texts.V)
	for name := range texts {
		sent := form.Texts[name]
		texts[name] = models.LabText{strings.TrimSpace(sent[0]), strings.TrimSpace(sent[1])}
		if texts[name][0] == "" || texts[name][1] == "" || len([]rune(sent[0])) > 1000 || len([]rune(sent[1])) > 1000 {
			return web.Invalid("texts."+name, "Write this in English and Bangla, each in at most 1000 letters.")
		}
	}
	formula := item.Formula
	if formula != nil {
		text := strings.TrimSpace(form.Formula)
		formula = &text
		if text == "" {
			return web.Invalid("formula", "This cannot be empty.")
		}
		if item.Kind == models.LabMixture && !actions.Balanced(text) {
			return web.Invalid("formula", "This equation is not balanced. Write it like 2H2 + O2 -> 2H2O.")
		}
	}

	changed := !maps.Equal(texts, item.Texts.V) || formula != nil && *formula != *item.Formula
	values := db.Values{"texts": db.JSON[map[string]models.LabText]{V: texts}, "formula": formula, "ssc": form.SSC, "featured": form.Featured, "on": form.On}
	switch {
	case !form.Checked:
		values["checked_by"], values["checked_at"] = nil, nil
	case item.CheckedAt == nil || changed:
		values["checked_by"], values["checked_at"] = models.CurrentUser(r).ID, date.Now(r)
	}
	before := summary(item, item.CheckedAt != nil)
	if err := model.Update(r, &item, values); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "lab.item_updated", "lab_item", item.ID, map[string]any{"key": item.Key, "from": before, "to": summary(item, form.Checked)}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved.")

	return web.Back()
}

func summary(item models.LabItem, checked bool) map[string]any {
	out := map[string]any{"ssc": item.SSC, "featured": item.Featured, "on": item.On, "checked": checked, "formula": item.Formula}
	for _, name := range slices.Sorted(maps.Keys(item.Texts.V)) {
		out[name] = item.Texts.V[name]
	}

	return out
}
