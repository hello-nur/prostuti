package gate

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
)

// LoginAs finds the Super admin behind a session that is logged in as someone else, and ends the visit once they are no
// longer allowed to be there.
type LoginAs struct{}

func (LoginAs) Handle(r *web.Request, next web.Next) *web.Response {
	req, ok, err := actions.FindAdminBehind(r)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		r.Session().Invalidate()

		return web.RedirectRoute("staff.login")
	}

	return next(req)
}

// leaving are the only changes an admin can make while logged in as someone else.
var leaving = []string{"login-as.destroy", "logout"}

// LookOnly keeps an admin who is logged in as someone else from changing anything in that person's name, while the setting
// says so.
type LookOnly struct{}

func (LookOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !actions.LooksOnly(r) || r.Method == http.MethodGet || r.Method == http.MethodHead {
		return next(r)
	}
	for _, name := range leaving {
		if r.Route().Name == name {
			return next(r)
		}
	}
	if !wantsPage(r) {
		return web.Abort(http.StatusForbidden)
	}
	lang.Flash(r, "error", "You can look but not change anything while logged in as someone else.")

	return web.Back()
}

// FullOnly closes private chats and the download of someone's data to an admin who is logged in as them, unless the
// setting gives full access.
type FullOnly struct{}

func (FullOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if !actions.LooksOnly(r) {
		return next(r)
	}

	return staysPrivate(r)
}

// OwnerOnly closes what is only for the person themselves, such as their password, to an admin who is logged in as them,
// whatever the setting says.
type OwnerOnly struct{}

func (OwnerOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if actions.AdminBehind(r) == nil {
		return next(r)
	}

	return staysPrivate(r)
}

func staysPrivate(r *web.Request) *web.Response {
	if !wantsPage(r) {
		return web.Abort(http.StatusForbidden)
	}
	lang.Flash(r, "error", "This stays private while you are logged in as someone else.")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Back()
	}
	if models.CurrentUser(r).IsStaff() {
		return web.RedirectRoute("admin.home")
	}

	return web.RedirectRoute("dashboard")
}

func wantsPage(r *web.Request) bool {
	return r.Header.Get("X-Inertia") != "" || strings.Contains(r.Header.Get("Accept"), "text/html")
}
