// Package adminlegal lets admins write the privacy policy and the terms of use.
package adminlegal

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/legal"
	"app/models"
)

// earlier is how many saved versions of each page the editor offers to bring back. Older ones stay in the database.
const earlier = 10

// version is a text that was shown at some time. By is empty for the built-in one.
type version struct {
	legal.Text `json:",inline"`
	By         string `json:"by"`
	BuiltIn    bool   `json:"built_in"`
}

func Edit(r *web.Request) *web.Response {
	// The first version of each page is the one that shows now.
	pages := map[string][]version{}
	for _, page := range legal.Pages {
		saved, err := legal.Saved(r, page, earlier)
		if err != nil {
			return web.Fail(err)
		}
		for _, s := range saved {
			v := version{Text: legal.Text{BodyEn: s.BodyEn, BodyBn: s.BodyBn, UpdatedAt: s.CreatedAt}}
			if s.User != nil {
				v.By = s.User.Name
			}
			pages[page] = append(pages[page], v)
		}
		pages[page] = append(pages[page], version{Text: legal.BuiltIn(page), BuiltIn: true})
	}

	return inertia.Render("Admin/Legal", inertia.Props{"pages": pages})
}

type Form struct {
	Page   string `json:"page"`
	BodyEn string `json:"body_en"`
	BodyBn string `json:"body_bn"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Required, rule.In(legal.Pages...)),
		rule.Field(&f.BodyEn, rule.Required, rule.Max(60000)),
		rule.Field(&f.BodyBn, rule.Max(60000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	now, err := legal.Current(r, form.Page)
	if err != nil {
		return web.Fail(err)
	}

	// The date readers see is when the words last changed, so saving the same words again keeps it.
	next := models.LegalText{Page: form.Page, BodyEn: tidy(form.BodyEn), BodyBn: tidy(form.BodyBn)}
	if next.BodyEn == tidy(now.BodyEn) && next.BodyBn == tidy(now.BodyBn) {
		inertia.Flash(r, "toast", "Nothing changed.")

		return web.Back()
	}
	if user := models.CurrentUser(r); user != nil {
		next.UserID = &user.ID
		if admin := actions.AdminBehind(r); admin != nil {
			next.UserID = &admin.ID
		}
	}
	if err := model.Create(r, &next); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "legal."+form.Page+"_updated", "legal_text", next.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved. Everyone sees the new text now.")

	return web.Back()
}

func tidy(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
}
