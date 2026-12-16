// Package adminnotices lets exam managers write notices for every student or for one level.
package adminnotices

import (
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

func Index(r *web.Request) *web.Response {
	notices, err := model.Query[models.Notice]().Latest("created_at").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	levels, err := model.Query[models.Level]().OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Notices", inertia.Props{"notices": notices, "levels": levels})
}

type Form struct {
	Title   string `json:"title"`
	Body    string `json:"body"`
	Link    string `json:"link"`
	Level   string `json:"level"`
	Pinned  bool   `json:"pinned"`
	Publish bool   `json:"publish"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.Link, rule.Max(500), rule.When(f.Link != "", rule.Regex(`^(/|https?://)\S*$`))),
		rule.Field(&f.Level, rule.When(f.Level != "", model.Exists[models.Level]("slug"))),
	)
}

func (f *Form) values(r *web.Request, was *models.Notice) db.Values {
	values := db.Values{"title": f.Title, "body": f.Body, "link": nil, "level": nil, "pinned": f.Pinned, "published_at": nil}
	if f.Link != "" {
		values["link"] = f.Link
	}
	if f.Level != "" {
		values["level"] = f.Level
	}
	if f.Publish {
		values["published_at"] = date.Now(r)
		if was != nil && was.PublishedAt != nil {
			values["published_at"] = *was.PublishedAt
		}
	}

	return values
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	values := form.values(r, nil)
	notice := models.Notice{Title: form.Title, Body: form.Body, Pinned: form.Pinned, CreatedBy: &models.CurrentUser(r).ID}
	if link, ok := values["link"].(string); ok {
		notice.Link = &link
	}
	if level, ok := values["level"].(string); ok {
		notice.Level = &level
	}
	if form.Publish {
		notice.PublishedAt = new(date.Now(r))
	}
	if err := model.Create(r, &notice); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "notice.created", "notice", notice.ID, map[string]any{"title": notice.Title, "published": form.Publish}); err != nil {
		return web.Fail(err)
	}

	message := "Notice saved as a draft."
	if form.Publish {
		message = "Notice published. Students see it on their notice board."
	}
	inertia.Flash(r, "toast", message)

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	notice, err := model.FromRoute[models.Notice](r, "notice")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &notice, form.values(r, &notice)); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "notice.updated", "notice", notice.ID, map[string]any{"title": notice.Title, "published": form.Publish}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Notice saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	notice, err := model.FromRoute[models.Notice](r, "notice")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &notice); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "notice.deleted", "notice", notice.ID, map[string]any{"title": notice.Title}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Notice deleted.")

	return web.Back()
}
