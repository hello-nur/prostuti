// Package contactmessages is the public contact form, for people who cannot sign in. Everyone else uses support.
package contactmessages

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/settings"
)

func Create(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if models.CurrentUser(r) != nil && cfg.SupportForm {
		return web.RedirectRoute("support.index")
	}

	publicpage.Describe(r, "contact", seo.About{Path: "/contact"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		words := publicpage.Words{Heading: p.T("Contact us"), Lead: p.T("Write to us if you have no account or cannot sign in.")}
		if phone, _ := p.Site["support_phone"].(string); phone != "" {
			words.Blocks = append(words.Blocks, publicpage.Block{Items: []publicpage.Item{{Title: phone, Href: "tel:" + phone}}})
		}
		if email, _ := p.Site["support_email"].(string); email != "" {
			words.Blocks = append(words.Blocks, publicpage.Block{Items: []publicpage.Item{{Title: email, Href: "mailto:" + email}}})
		}

		return words
	})

	return inertia.Render("Contact", inertia.Props{})
}

type Form struct {
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Message string `json:"message"`
	// Website is a field people never see; only a program that fills in every box writes in it.
	Website string `json:"website"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Contact, rule.Required, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Min(5), rule.Max(3000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Website == "" {
		err = actions.OpenGuestTicket(r, form.Name, form.Contact, form.Message)
	}
	switch {
	case errors.Is(err, actions.ErrNoWayToReply):
		return web.Invalid("contact", err.Error())
	case errors.Is(err, actions.ErrSupportClosed):
		return web.Invalid("message", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	lang.Flash(r, "toast", "Thanks. We got your message and will reply to your number or email.")

	return web.RedirectRoute("contact.create")
}
