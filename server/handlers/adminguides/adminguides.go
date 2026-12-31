// Package adminguides lets admins write the About page and the guides to exams, which anyone can read.
package adminguides

import (
	"regexp"
	"strings"
	"time"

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
	guides, err := model.Query[models.Guide]().OrderBy("sort").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Guides", inertia.Props{"guides": guides})
}

// address is a full web address.
var address = regexp.MustCompile(`^https?://[^\s/]+\.[^\s]+$`)

type Source struct {
	Name string `json:"name"`
	Link string `json:"link"`
}

type Form struct {
	Slug          string   `json:"slug" transform:"lowercase"`
	TitleBn       string   `json:"title_bn"`
	TitleEn       string   `json:"title_en"`
	DescriptionBn string   `json:"description_bn"`
	DescriptionEn string   `json:"description_en"`
	BodyBn        string   `json:"body_bn"`
	BodyEn        string   `json:"body_en"`
	Sources       []Source `json:"sources"`
	Practice      string   `json:"practice"`
	CheckedOn     string   `json:"checked_on"`
	Published     bool     `json:"published"`
	Sort          int      `json:"sort"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Max(100), rule.Message(rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`), "Use small letters, numbers and dashes, such as bcs-written.")),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(200)),
		rule.Field(&f.TitleEn, rule.Required, rule.Max(200)),
		rule.Field(&f.DescriptionBn, rule.Required, rule.Max(400)),
		rule.Field(&f.DescriptionEn, rule.Required, rule.Max(400)),
		rule.Field(&f.BodyBn, rule.Required, rule.Max(60000)),
		rule.Field(&f.BodyEn, rule.Required, rule.Max(60000)),
		rule.Field(&f.Practice, rule.Max(200), rule.Message(rule.Regex(`^/[A-Za-z0-9][A-Za-z0-9/_#?=&-]*$`), "Start with /, such as /learn/jobs/job-bcs.")),
		rule.Field(&f.CheckedOn, rule.Regex(`^\d{4}-\d\d-\d\d$`)),
		rule.Field(&f.Sort, rule.Between(0, 9999)),
	)
}

// read turns the form into a guide, or says what is wrong with it.
func read(r *web.Request, id int64) (models.Guide, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return models.Guide{}, web.Fail(err)
	}
	taken, err := model.Query[models.Guide]().WhereEq("slug", form.Slug).WhereNe("id", id).Exists(r)
	if err != nil {
		return models.Guide{}, web.Fail(err)
	}
	if taken {
		return models.Guide{}, web.Invalid("slug", "Another guide already uses this web address.")
	}
	guide := models.Guide{
		Slug: form.Slug, TitleBn: tidy(form.TitleBn), TitleEn: tidy(form.TitleEn), DescriptionBn: tidy(form.DescriptionBn),
		DescriptionEn: tidy(form.DescriptionEn), BodyBn: tidy(form.BodyBn), BodyEn: tidy(form.BodyEn),
		Practice: form.Practice, Published: form.Published, Sort: form.Sort,
	}
	guide.Sources.V = []models.GuideSource{}
	for _, s := range form.Sources {
		s.Name, s.Link = tidy(s.Name), tidy(s.Link)
		if s.Name == "" && s.Link == "" {
			continue
		}
		if s.Name == "" || !address.MatchString(s.Link) || len(s.Name) > 200 || len(s.Link) > 1000 {
			return guide, invalidSources()
		}
		guide.Sources.V = append(guide.Sources.V, models.GuideSource{Name: s.Name, Link: s.Link})
	}
	if len(guide.Sources.V) > 20 {
		return guide, invalidSources()
	}
	if form.CheckedOn != "" {
		day, err := time.Parse(time.DateOnly, form.CheckedOn)
		if err != nil {
			return guide, web.Invalid("checked_on", "This is not a day.")
		}
		guide.CheckedOn = &day
	}

	return guide, nil
}

func invalidSources() *web.Response {
	return web.Invalid("sources", "Each source needs a name and a full address that starts with https://. There can be 20.")
}

func tidy(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
}

func Store(r *web.Request) *web.Response {
	guide, resp := read(r, 0)
	if resp != nil {
		return resp
	}
	if err := model.Create(r, &guide); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "guide.created", "guide", guide.ID, map[string]any{"slug": guide.Slug, "published": guide.Published}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Guide saved.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	guide, err := model.FromRoute[models.Guide](r, "guide")
	if err != nil {
		return web.Fail(err)
	}
	next, resp := read(r, guide.ID)
	if resp != nil {
		return resp
	}
	// A new address would make the next deploy add the guide again, and break links to it.
	if guide.FileSum != "" && next.Slug != guide.Slug {
		return web.Invalid("slug", "The address of a guide that came with the site cannot change.")
	}
	if guide.Slug == models.AboutGuide && !next.Published {
		return web.Invalid("published", "Every page links to About, so it stays published.")
	}
	before := map[string]any{"slug": guide.Slug, "title_en": guide.TitleEn, "published": guide.Published}
	if err := model.Update(r, &guide, db.Values{
		"slug": next.Slug, "title_bn": next.TitleBn, "title_en": next.TitleEn, "description_bn": next.DescriptionBn,
		"description_en": next.DescriptionEn, "body_bn": next.BodyBn, "body_en": next.BodyEn, "sources": next.Sources,
		"practice": next.Practice, "checked_on": next.CheckedOn, "published": next.Published, "sort": next.Sort,
	}); err != nil {
		return web.Fail(err)
	}
	after := map[string]any{"slug": next.Slug, "title_en": next.TitleEn, "published": next.Published}
	if err := actions.Audit(r, "guide.updated", "guide", guide.ID, map[string]any{"from": before, "to": after}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Guide saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	guide, err := model.FromRoute[models.Guide](r, "guide")
	if err != nil {
		return web.Fail(err)
	}
	if guide.FileSum != "" {
		return web.Invalid("guide", "This guide came with the site, so an update would bring it back. Turn off Published to hide it.")
	}
	if err := model.Delete(r, &guide); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "guide.deleted", "guide", guide.ID, map[string]any{"slug": guide.Slug}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Guide deleted.")

	return web.Back()
}
