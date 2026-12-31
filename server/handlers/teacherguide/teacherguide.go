// Package teacherguide is the public page that shows teachers what they can do here and how to begin.
package teacherguide

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/publicpage"
	"app/seo"
	"app/settings"
)

func Show(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, "teachers", seo.About{Path: "/for-teachers"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		return publicpage.Words{
			Heading: p.T("For teachers"), Lead: p.T("Give homework and see the marks at once. It is free."),
			Blocks: []publicpage.Block{
				{Items: []publicpage.Item{
					{Title: p.T("Open a class"), Text: p.T("Students join with a short code.")},
					{Title: p.T("Give homework"), Text: p.T("Choose a chapter and a day. The questions are ready.")},
					{Title: p.T("See the marks"), Text: p.T("Every student’s mark, and what the class got wrong.")},
					{Title: p.T("Print a question paper"), Text: p.T("With your school’s name, an answer sheet and the right answers.")},
					{Title: p.T("Answer questions"), Text: p.T("Help students who are stuck.")},
				}},
				{Heading: p.T("Three steps"), Text: []string{
					p.T("Create a free account with your mobile number."),
					p.T("Choose your school and press “Apply”."),
					p.T("We check your details. Then your teacher panel opens."),
				}},
			},
		}
	})

	return inertia.Render("Teacher/Guide", inertia.Props{"registration": cfg.Registration})
}
