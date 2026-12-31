// Package help shows the help centre's published articles to everyone, signed in or not.
package help

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/publicpage"
	"app/seo"
)

func Index(r *web.Request) *web.Response {
	articles, err := Published(r)
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, "help", seo.About{Path: "/help"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		words := publicpage.Words{Heading: p.T("Help"), Lead: p.T("Answers to common questions.")}
		for _, a := range articles {
			words.Blocks = append(words.Blocks, publicpage.Block{Heading: p.Say(a.TitleEn, a.TitleBn), Text: []string{p.Say(a.BodyEn, a.BodyBn)}})
		}

		return words
	})

	return inertia.Render("Help", inertia.Props{"articles": articles})
}

// Published lists the articles students see, in the order admins set.
func Published(r *web.Request) ([]models.HelpArticle, error) {
	return model.Query[models.HelpArticle]().WhereEq("published", true).OrderBy("category").OrderBy("sort").OrderBy("id").Get(r)
}
