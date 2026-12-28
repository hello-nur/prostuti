// Package sheets serves a chapter's one-page formula and summary sheet as a PDF, for the website and the app.
package sheets

import (
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/sheetpdf"
)

// URL is where a chapter's sheet PDF is served.
func URL(chapterID int64) string {
	return fmt.Sprintf("/sheets/%d", chapterID)
}

func Show(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().With("subject").WhereNe("sheet", "").FromRoute(r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	host := config.From(r).App.URL
	if u, err := url.Parse(host); err == nil && u.Host != "" {
		host = u.Host
	}
	out, err := sheetpdf.Render(sheetpdf.Sheet{
		Title:    fmt.Sprintf("%s · Chapter %d: %s", chapter.Subject.NameEn, chapter.Number, chapter.Name),
		Subtitle: fmt.Sprintf("%s · অধ্যায় %s · সূত্র ও সারসংক্ষেপ", chapter.Subject.NameBn, actions.BanglaDigits(fmt.Sprint(chapter.Number))),
		Body:     chapter.Sheet,
		Footer:   actions.SiteName(r).En("Prostuti · free practice for every student · ") + host,
	})
	if err != nil {
		return web.Fail(err)
	}
	name := fmt.Sprintf("prostuti-%s-chapter-%d.pdf", strings.ReplaceAll(chapter.Subject.Slug, "_", "-"), chapter.Number)
	stamp := chapter.UpdatedAt
	if chapter.SheetUpdatedAt != nil {
		stamp = *chapter.SheetUpdatedAt
	}

	return web.Text(string(out)).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Content-Disposition", `inline; filename="`+name+`"`).
		WithHeader("Cache-Control", "public, max-age=3600").
		WithHeader("Last-Modified", stamp.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"))
}
