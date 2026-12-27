// Package officialitems shows students what the education boards and NCTB publish: notices, exam routines and question
// papers, each opening on the official site.
package officialitems

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/official"
)

type Filters struct {
	Kind   string `json:"kind"`
	Source int64  `json:"source"`
	// Levels is "all" to list every class's items.
	Levels string `json:"levels"`
	Page   int    `json:"-"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(official.Kinds, filters.Kind) {
		filters.Kind = official.Notice
	}
	user := models.CurrentUser(r)
	level, track := user.LevelSlug(), user.TrackSlug()
	if filters.Levels == "all" || level != official.SSC && level != official.HSC {
		// Items name only SSC and HSC, so everyone else sees them all.
		level, track = "", ""
	}

	counts := map[string]int{}
	for _, kind := range official.Kinds {
		if counts[kind], err = actions.OfficialItems(level).WhereEq("kind", kind).Count(r); err != nil {
			return web.Fail(err)
		}
	}
	papers, err := actions.PaperLinks(r, level, track)
	if err != nil {
		return web.Fail(err)
	}
	counts[official.Question] += len(papers)
	if filters.Kind != official.Question || filters.Source > 0 {
		papers = nil
	}
	q := actions.OfficialItems(level).WhereEq("kind", filters.Kind).With("source")
	if filters.Source > 0 {
		q = q.WhereEq("source_id", filters.Source)
	}
	items, err := q.OrderByRaw("published_on desc nulls last, year desc nulls last, id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	sources, err := model.Query[models.OfficialSource]().WhereEq("active", true).OrderBy("sort").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Official", inertia.Props{
		"items": items.WithQueryString(), "papers": append([]models.PaperLink{}, papers...), "counts": counts, "sources": sources, "filters": filters, "narrow": level != "" || filters.Levels == "all",
	})
}
