// Package adminsearch lets admins word what search engines, AI assistants and shared links say about the public pages.
package adminsearch

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/arrivals"
	"app/catalog"
	"app/handlers/home"
	"app/models"
	"app/seo"
	"app/settings"
)

// page is one page, or kind of page, in the editor.
type page struct {
	seo.Kind
	Words models.SearchPage `json:"words"`
	// BuiltIn are the words the project came with, and Edited tells whether an admin changed them.
	BuiltIn models.SearchPage `json:"built_in"`
	Edited  bool              `json:"edited"`
}

func Edit(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	saved, err := seo.Pages(r)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := home.StatsOf(r)
	if err != nil {
		return web.Fail(err)
	}
	pages := make([]page, len(seo.Kinds))
	for i, kind := range seo.Kinds {
		words, builtIn := saved[kind.Key], seo.BuiltIn[kind.Key]
		pages[i] = page{Kind: kind, Words: words, BuiltIn: builtIn, Edited: seo.Sum(words) != seo.Sum(builtIn)}
	}
	overrides, err := model.Query[models.SearchOverride]().OrderBy("path").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := seo.Chapters(r)
	if err != nil {
		return web.Fail(err)
	}
	sizes := make([]int, len(chapters))
	for i, chapter := range chapters {
		sizes[i] = chapter.Questions
	}
	sources, err := arrivals.Arrivals(r)
	if err != nil {
		return web.Fail(err)
	}
	robots, err := arrivals.RobotVisits(r)
	if err != nil {
		return web.Fail(err)
	}
	told, err := arrivals.LastAnnounced(r)
	if err != nil {
		return web.Fail(err)
	}
	share := ""
	if own := catalog.MediaLinker(r)(&cfg.Search.Share); own != nil {
		share = *own
	}

	return inertia.Render("Admin/Search", inertia.Props{
		"pages": pages, "address": strings.TrimRight(seo.Address(r, "/"), "/"), "share": share, "share_built_in": seo.SharePicture,
		"rules": cfg.Search, "robots": seo.Robots, "overrides": overrides, "chapter_sizes": sizes,
		"arrivals": sources, "arrival_days": arrivals.Days, "robot_visits": robots, "announced": told,
		"counts": map[string]string{
			"questions": seo.Count(stats.Questions), "chapters": seo.Count(stats.Chapters), "subjects": seo.Count(stats.Subjects),
		},
	})
}

type Form struct {
	Key           string `json:"key"`
	TitleBn       string `json:"title_bn"`
	TitleEn       string `json:"title_en"`
	DescriptionBn string `json:"description_bn"`
	DescriptionEn string `json:"description_en"`
	IntroBn       string `json:"intro_bn"`
	IntroEn       string `json:"intro_en"`
}

func (f *Form) Rules() validation.Rules {
	kind, _ := seo.KindOf(f.Key)
	blanks := func(text string) validation.Rule {
		return rule.Func(func(_ context.Context, field validation.Field) error {
			if unknown := kind.Unknown(text); len(unknown) > 0 {
				return field.Fail("This page cannot fill in " + strings.Join(slices.Compact(unknown), ", ") + ". Use the ones listed under the boxes.")
			}

			return nil
		})
	}
	keys := make([]string, len(seo.Kinds))
	for i, k := range seo.Kinds {
		keys[i] = k.Key
	}

	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.In(keys...)),
		rule.Field(&f.TitleBn, rule.Required, rule.Max(150), blanks(f.TitleBn)),
		rule.Field(&f.TitleEn, rule.Required, rule.Max(150), blanks(f.TitleEn)),
		rule.Field(&f.DescriptionBn, rule.Required, rule.Max(400), blanks(f.DescriptionBn)),
		rule.Field(&f.DescriptionEn, rule.Required, rule.Max(400), blanks(f.DescriptionEn)),
		rule.Field(&f.IntroBn, rule.Max(5000), blanks(f.IntroBn)),
		rule.Field(&f.IntroEn, rule.Max(5000), blanks(f.IntroEn)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	pages, err := seo.Pages(r)
	if err != nil {
		return web.Fail(err)
	}
	next := models.SearchPage{
		Key: form.Key, TitleBn: tidy(form.TitleBn), TitleEn: tidy(form.TitleEn), DescriptionBn: tidy(form.DescriptionBn),
		DescriptionEn: tidy(form.DescriptionEn), IntroBn: tidy(form.IntroBn), IntroEn: tidy(form.IntroEn),
	}
	// The project's own words, put back, follow the project again.
	if err := seo.Save(r, next, seo.Sum(next) == seo.Sum(seo.BuiltIn[form.Key])); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "search.page_updated", "search_page", 0, map[string]any{"from": pages[form.Key], "to": next}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved. Search engines show it after their next visit, often in a few days.")

	return web.Back()
}

func tidy(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
}
