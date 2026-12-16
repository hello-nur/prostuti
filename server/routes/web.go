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
	"app/handlers/aipractice"
	"app/handlers/answers"
	"app/handlers/attempts"
	"app/handlers/bank"
	"app/handlers/bookmarks"
	"app/handlers/creative"
	"app/handlers/dashboard"
	"app/handlers/exams"
	"app/handlers/examsittings"
	"app/handlers/leaderboard"
	"app/handlers/notices"
	"app/handlers/passwords"
	"app/handlers/phonecodes"
	"app/handlers/phonelogins"
	"app/handlers/profile"
	"app/handlers/progress"
	"app/handlers/reports"
	"app/handlers/resultchecks"
	"app/handlers/results"
	"app/handlers/savedresults"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/staffsessions"
	"app/handlers/subjects"
	"app/handlers/submissions"
	"app/handlers/tutormessages"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home).Name("home")
	route.Get("/privacy", page("Legal/Privacy")).Name("privacy")
	route.Get("/terms", page("Legal/Terms")).Name("terms")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/dev-login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10))
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect).Middleware(middleware.ThrottlePerMinute(20))
		route.Get("/auth/{provider}/callback", sociallogin.Callback).Middleware(middleware.ThrottlePerMinute(20))
		route.Post("/phone-codes", phonecodes.Store).Name("phone-codes.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("phone-codes"))
		route.Get("/login/code", phonelogins.Create).Name("login.code")
		route.Post("/login/code", phonelogins.Store).Name("login.code.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("phone-logins"))
		route.Get("/staff/login", staffsessions.Create).Name("staff.login")
		route.Post("/staff/login", staffsessions.Store).Name("staff.login.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("staff-logins"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Middleware(gate.Staff{}).Group(func(staff *routing.Router) {
			staff.Get("/password", passwords.Edit).Name("password.edit")
			staff.Put("/password", passwords.Update).Name("password.update").Middleware(middleware.ThrottlePerMinute(10).WithBucket("passwords"))
		})

		route.Middleware(gate.FreshPassword{}).Group(func(route *routing.Router) {
			route.Get("/profile", profile.Edit).Name("profile.edit")
			route.Put("/profile", profile.Update).Name("profile.update")

			staff := route.Middleware(gate.Staff{})
			staff.Get("/two-factor", twofactor.Edit).Name("two-factor.edit")
			staff.Put("/two-factor", twofactor.Update).Name("two-factor.update").Middleware(middleware.ThrottlePerMinute(10).WithBucket("two-factor"))
			staff.Delete("/two-factor", twofactor.Destroy).Name("two-factor.destroy")
			staff.Get("/two-factor/challenge", twofactorchallenges.Create).Name("two-factor.challenge")
			staff.Post("/two-factor/challenge", twofactorchallenges.Store).Name("two-factor.challenge.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("two-factor"))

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
				route.Get("/bank", bank.Index).Name("bank.index")
				route.Get("/creative", creative.Index).Name("creative.index")
				route.Get("/bookmarks", bookmarks.Index).Name("bookmarks.index")
				route.Post("/bookmarks", bookmarks.Store).Name("bookmarks.store").Middleware(middleware.ThrottlePerMinute(60).WithBucket("bookmarks"))
				route.Put("/bookmarks/{bookmark}", bookmarks.Update).Name("bookmarks.update")
				route.Delete("/bookmarks/{bookmark}", bookmarks.Destroy).Name("bookmarks.destroy")
				route.Get("/progress", progress.Show).Name("progress.show")
				route.Get("/ai-practice", aipractice.Create).Name("ai-practice.create")
				route.Post("/ai-practice", aipractice.Store).Name("ai-practice.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("ai-practice"))
				route.Get("/tutor", tutormessages.Index).Name("tutor.index")
				route.Post("/tutor/messages", tutormessages.Store).Name("tutor.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("tutor"))
				route.Delete("/tutor/messages", tutormessages.Destroy).Name("tutor.destroy")
				route.Get("/exams", exams.Index).Name("exams.index")
				route.Get("/exams/{exam}", exams.Show).Name("exams.show")
				route.Post("/exams/{exam}/sitting", examsittings.Store).Name("exams.sitting.store").Middleware(middleware.ThrottlePerMinute(20).WithBucket("exam-sittings"))
				route.Get("/leaderboard", leaderboard.Show).Name("leaderboard")
				route.Get("/notices", notices.Index).Name("notices.index")
				route.Get("/results", results.Index).Name("results.index")
				route.Post("/results/{result}/checks", resultchecks.Store).Name("results.checks.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("result-checks"))
				route.Post("/my-results", savedresults.Store).Name("my-results.store").Middleware(middleware.ThrottlePerMinute(30).WithBucket("my-results"))
				route.Delete("/my-results/{saved}", savedresults.Destroy).Name("my-results.destroy")
			})
		})
	})

	Admin(route.Prefix("/admin").Name("admin.").Middleware(auth.Authenticate{}, gate.Staff{}, gate.FreshPassword{}, gate.TwoFactor{}))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// page serves a page that needs no data, such as the privacy policy.
func page(component string) func(*web.Request) *web.Response {
	return func(*web.Request) *web.Response {
		return inertia.Render(component, nil)
	}
}

func home(r *web.Request) *web.Response {
	if auth.Check(r) {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Home", nil)
}
