package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/gate"
	"app/handlers/answers"
	"app/handlers/attempts"
	"app/handlers/dashboard"
	"app/handlers/profile"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/subjects"
	"app/handlers/submissions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/dev-login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10))
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect).Middleware(middleware.ThrottlePerMinute(20))
		route.Get("/auth/{provider}/callback", sociallogin.Callback).Middleware(middleware.ThrottlePerMinute(20))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/profile", profile.Edit).Name("profile.edit")
		route.Put("/profile", profile.Update).Name("profile.update")

		route.Middleware(gate.HasProfile{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")
			route.Get("/subjects/{subject}", subjects.Show).Name("subjects.show")
			route.Get("/tests", attempts.Index).Name("attempts.index")
			route.Get("/tests/new", attempts.Create).Name("attempts.create")
			route.Post("/tests", attempts.Store).Name("attempts.store").Middleware(middleware.ThrottlePerMinute(30))
			route.Get("/tests/{attempt}", attempts.Show).Name("attempts.show")
			route.Put("/tests/{attempt}/answers/{question}", answers.Update).Name("answers.update")
			route.Post("/tests/{attempt}/submission", submissions.Store).Name("submissions.store")
			route.Post("/reports", reports.Store).Name("reports.store").Middleware(middleware.ThrottlePerMinute(10))
		})
	})

	Admin(route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{}, gate.Staff{}))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func home(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Home", nil)
}
