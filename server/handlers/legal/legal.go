// Package legal shows the privacy policy and the terms of use to everyone, signed in or not.
package legal

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/legal"
	"app/publicpage"
	"app/seo"
)

func Privacy(r *web.Request) *web.Response {
	return show(r, legal.Privacy)
}

func Terms(r *web.Request) *web.Response {
	return show(r, legal.Terms)
}

func show(r *web.Request, page string) *web.Response {
	text, err := legal.Current(r, page)
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, page, seo.About{Path: "/" + page}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		title, body, site := "Privacy policy", text.BodyEn, p.Brand.NameEn
		if page == legal.Terms {
			title = "Terms of use"
		}
		// Until someone writes the Bangla, the whole page stays in English.
		if p.Language == lang.Bangla && text.BodyBn != "" {
			title, body, site = p.T(title), text.BodyBn, p.Brand.NameBn
		}

		return publicpage.Words{Heading: title, Blocks: []publicpage.Block{{HTML: legal.HTML(body, site)}}}
	})

	return inertia.Render("Legal", inertia.Props{"page": page, "text": text})
}
