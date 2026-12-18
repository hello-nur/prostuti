// Package adminhelp lets support staff write the help centre's articles in Bangla and English.
package adminhelp

import (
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
	articles, err := model.Query[models.HelpArticle]().OrderBy("category").OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Help", inertia.Props{"articles": articles})
}

type Form struct {
	Slug      string `json:"slug" transform:"lowercase"`
	Category  string `json:"category"`
	TitleEn   string `json:"title_en"`
	TitleBn   string `json:"title_bn"`
	BodyEn    string `json:"body_en"`
	BodyBn    string `json:"body_bn"`
	Published bool   `json:"published"`
	Sort      int    `json:"sort"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Max(100), rule.Regex(`^[a-z0-9-]+$`)),
		rule.Field(&f.Category, rule.Required, rule.Max(50)),
		rule.Field(&f.TitleEn, rule.Required, rule.Max(200)),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(200)),
		rule.Field(&f.BodyEn, rule.Required, rule.Max(20000)),
		rule.Field(&f.BodyBn, rule.Required, rule.Max(20000)),
		rule.Field(&f.Sort, rule.Between(0, 9999)),
	)
}

func (f *Form) values() db.Values {
	return db.Values{
		"slug": f.Slug, "category": f.Category, "title_en": f.TitleEn, "title_bn": f.TitleBn,
		"body_en": f.BodyEn, "body_bn": f.BodyBn, "published": f.Published, "sort": f.Sort,
	}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := model.Query[models.HelpArticle]().WhereEq("slug", form.Slug).Exists(r); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("slug", "Another article already uses this web address.")
	}

	article := models.HelpArticle{
		Slug: form.Slug, Category: form.Category, TitleEn: form.TitleEn, TitleBn: form.TitleBn,
		BodyEn: form.BodyEn, BodyBn: form.BodyBn, Published: form.Published, Sort: form.Sort,
	}
	if err := model.Create(r, &article); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "help.article_created", "help_article", article.ID, map[string]any{"slug": article.Slug, "published": article.Published}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Article saved.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	article, err := model.FromRoute[models.HelpArticle](r, "help_article")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if taken, err := model.Query[models.HelpArticle]().WhereEq("slug", form.Slug).WhereNe("id", article.ID).Exists(r); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("slug", "Another article already uses this web address.")
	}

	before := map[string]any{"slug": article.Slug, "title_en": article.TitleEn, "published": article.Published}
	if err := model.Update(r, &article, form.values()); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"slug": form.Slug, "title_en": form.TitleEn, "published": form.Published}
	if err := actions.Audit(r, "help.article_updated", "help_article", article.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Article saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	article, err := model.FromRoute[models.HelpArticle](r, "help_article")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &article); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "help.article_deleted", "help_article", article.ID, map[string]any{"slug": article.Slug}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Article deleted.")

	return web.Back()
}
