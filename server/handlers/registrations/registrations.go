// Package registrations makes a student account from a name, a mobile number and a password.
// Admins may also ask for a texted code or an email link before the student studies: see gate.Verified.
package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/gate"
	"app/lang"
	"app/models"
	"app/publicpage"
	"app/seo"
	"app/services"
	"app/settings"
	"app/smsgateway"
)

func Create(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	link, err := r.Query[GuideLink]()
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, "register", seo.About{Path: "/register"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		return publicpage.Words{Heading: p.T("Create account"), Lead: p.T("Free for every student. You only need your mobile number.")}
	})

	return inertia.Render("Auth/Register", inertia.Props{
		"parent":      link.As == "parent",
		"teacher":     link.As == "teacher",
		"open":        cfg.Registration,
		"emailNeeded": cfg.EmailVerify,
		"smsVerify":   cfg.SMSVerify,
		"waiting":     actions.TrialOf(r).Right,
		"googleLogin": cfg.GoogleLogin && services.From(r).GoogleReady,
	})
}

// GuideLink is how the parents' and teachers' guides open this page: ?as=parent or ?as=teacher makes an account that
// needs no class.
type GuideLink struct {
	As string `json:"as"`
}

type SignUp struct {
	As       string `json:"as"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules(r *web.Request) (validation.Rules, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), actions.NameRule),
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
		rule.Field(&f.Email, rule.When(cfg.EmailVerify, rule.Required)),
		rule.Field(&f.Email, rule.When(f.Email != "", rule.Email, rule.Max(255),
			rule.Message(model.Unique[models.User](), "This email already has an account. Sign in instead."))),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	), nil
}

func Store(r *web.Request) *web.Response {
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if !cfg.Registration {
		lang.Flash(r, "error", "New accounts are closed for now. Please try again later.")
		return web.RedirectRoute("register")
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	phone, err := smsgateway.Normalize(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter your 11-digit mobile number, such as 01712345678.")
	}
	taken, err := model.Query[models.User]().WhereEq("phone", phone).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("phone", "This number already has an account. Sign in instead.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Phone: &phone, Password: &hashed}
	if form.Email != "" {
		user.Email = &form.Email
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if form.As == "parent" {
		if err := actions.OpenParentAccount(r, &user); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.Login(r, &user, true, "password"); err != nil {
		return web.Fail(err)
	}

	if cfg.SMSVerify {
		if err := actions.TextCode(r, phone, r.IP()); err != nil {
			r.Report(err)
			lang.Flash(r, "error", "We could not send the SMS yet. Tap “Send a new code” in a minute.")
		}
	}
	if cfg.EmailOn() && user.Email != nil {
		if err := auth.SendVerificationLink(r, &user); err != nil {
			return web.Fail(err)
		}
	}
	lang.Flash(r, "toast", "Welcome to Prostuti!")

	switch form.As {
	case "parent":
		return web.Redirect("/parent")
	case "teacher":
		r.Session().Put(gate.WantsToTeach, true)
		return web.Redirect("/teach")
	}

	return web.Redirect("/dashboard")
}
