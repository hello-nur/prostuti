// Package parents lets a parent follow their children with each child's code and read a weekly summary: streak,
// chapters mastered and mock tests. Parents see only the children they linked, and nothing else about them.
package parents

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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

// Children are the summaries of the signed-in parent's linked children.
func Children(r *web.Request) ([]actions.ChildSummary, error) {
	links, err := model.Query[models.GuardianLink]().WhereEq("guardian_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	out := make([]actions.ChildSummary, 0, len(links))
	for _, l := range links {
		s, err := actions.SummaryOf(r, l)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}

	return out, nil
}

// invited is the session key of the code in the link a child sent, kept while the parent signs in or signs up.
const invited = "parent_code"

type invite struct {
	Code string `json:"code"`
}

// code is the child's code from the link the parent opened, or "".
func code(r *web.Request) (string, error) {
	link, err := r.Query[invite]()
	if err != nil {
		return "", err
	}
	if c := strings.ToUpper(strings.TrimSpace(link.Code)); c != "" && len(c) <= 12 {
		r.Session().Put(invited, c)
		return c, nil
	}
	saved, _ := r.Session().Value[string](invited)

	return saved, nil
}

// Guide explains to anyone, signed in or not, how a parent follows a child. The link a child sends opens it with the
// child's code.
func Guide(r *web.Request) *web.Response {
	c, err := code(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	publicpage.Describe(r, "parents", seo.About{Path: "/for-parents"}, func(p publicpage.Page, _ seo.Words) publicpage.Words {
		return publicpage.Words{
			Heading: p.T("Follow your child’s study"), Lead: p.T("A free weekly summary of your child on Prostuti."),
			Blocks: []publicpage.Block{
				{Heading: p.T("Three steps"), Text: []string{
					p.T("Your child signs in to Prostuti, opens Profile and finds “For your parents”."),
					p.T("They send you the link there, or read you the 8-letter code."),
					p.T("Open your own free parent account, enter the code and press Link."),
				}},
				{Heading: p.T("What you see"), Items: []publicpage.Item{
					{Text: p.T("Days studied this week and the streak")}, {Text: p.T("Chapters mastered and strong")},
					{Text: p.T("Mock tests, questions answered and how many were right")},
				}},
				{Heading: p.T("What stays private"), Items: []publicpage.Item{
					{Text: p.T("Your child’s answers, messages and friends")}, {Text: p.T("Every other student")},
				}},
			},
		}
	})

	return inertia.Render("Parent/Guide", inertia.Props{"code": c, "registration": cfg.Registration, "sms": cfg.Parents.WeeklySMS})
}

func Index(r *web.Request) *web.Response {
	c, err := code(r)
	if err != nil {
		return web.Fail(err)
	}
	children, err := Children(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	plus, err := plusOf(r, cfg)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Parent/Index", inertia.Props{
		"plus":     plus,
		"children": children, "code": c, "max": cfg.Parents.MaxChildren, "sms": cfg.Parents.WeeklySMS,
		"hasPhone": models.CurrentUser(r).Phone != nil,
	})
}

type childPlus struct {
	LinkID int64 `json:"link_id"`
	// Until is when the child's Plus ends, or nil when they have none.
	Until *time.Time `json:"until"`
}

// plusOf lists the parent's children whom Plus is for.
func plusOf(r *web.Request, cfg settings.Settings) ([]childPlus, error) {
	out := []childPlus{}
	if !cfg.Plans.Student.On {
		return out, nil
	}
	links, err := model.Query[models.GuardianLink]().With("student.student").WhereEq("guardian_id", models.CurrentUser(r).ID).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		plan, err := actions.PlanOf(r, l.Student)
		if err != nil {
			return nil, err
		}
		if plan != settings.StudentPlan {
			continue
		}
		child := childPlus{LinkID: l.ID}
		if l.Student.IsPremium(date.Now(r)) {
			child.Until = l.Student.PremiumUntil
		}
		out = append(out, child)
	}

	return out, nil
}

type LinkForm struct {
	Code string `json:"code"`
}

func (f *LinkForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(12)))
}

// Link links the signed-in parent to a child, for the website and the app.
func Link(r *web.Request) (*models.GuardianLink, *web.Response) {
	form, err := r.Validate[LinkForm]()
	if err != nil {
		return nil, web.Fail(err)
	}
	link, err := actions.LinkChild(r, models.CurrentUser(r), form.Code)
	for _, known := range []error{actions.ErrNoSuchChild, actions.ErrOwnChild, actions.ErrTooManyKids, actions.ErrAlreadyChild} {
		if errors.Is(err, known) {
			return nil, web.Invalid("code", err.Error())
		}
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return link, nil
}

func Store(r *web.Request) *web.Response {
	if _, resp := Link(r); resp != nil {
		return resp
	}
	r.Session().Forget(invited)
	lang.Flash(r, "toast", "Linked. · যুক্ত হয়েছে।")

	return web.Back()
}

// own finds one of the signed-in parent's links.
func own(r *web.Request) (models.GuardianLink, error) {
	return model.Query[models.GuardianLink]().WhereEq("guardian_id", models.CurrentUser(r).ID).FromRoute(r, "link")
}

type PrefsForm struct {
	WeeklySMS   bool   `json:"weekly_sms"`
	SMSLanguage string `json:"sms_language"`
}

func (f *PrefsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SMSLanguage, rule.Required, rule.In("bn", "en")))
}

func Update(r *web.Request) *web.Response {
	link, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PrefsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.WeeklySMS && models.CurrentUser(r).Phone == nil {
		return web.Invalid("weekly_sms", "Add your phone number to your account first. · আগে অ্যাকাউন্টে ফোন নম্বর যোগ করুন।")
	}
	if err := model.Update(r, &link, db.Values{"weekly_sms": form.WeeklySMS, "sms_language": form.SMSLanguage}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	link, err := own(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Summary is the read-only page the weekly text links to; the token in the link is the only key to it.
func Summary(r *web.Request) *web.Response {
	link, err := model.Query[models.GuardianLink]().WhereEq("token", r.PathValue("token")).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.SummaryOf(r, link)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Parent/Summary", inertia.Props{"child": s}).WithHeader("X-Robots-Tag", "noindex, nofollow").
		WithHeader("Referrer-Policy", "no-referrer")
}
