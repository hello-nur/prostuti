package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/gate"
	"app/handlers/adminchapters"
	"app/handlers/adminhome"
	"app/handlers/adminquestions"
	"app/handlers/adminreports"
	"app/handlers/adminusers"
	"app/handlers/aidrafts"
	"app/handlers/questionimports"
	"app/handlers/questionstatuses"
)

// Admin registers the admin panel. Every route needs staff; some need a reviewer or an admin.
func Admin(route *routing.Router) {
	route.Get("/", adminhome.Show).Name("home")

	route.Resource("questions", routing.Resource{
		Index:   adminquestions.Index,
		Create:  adminquestions.Create,
		Store:   adminquestions.Store,
		Edit:    adminquestions.Edit,
		Update:  adminquestions.Update,
		Destroy: adminquestions.Destroy,
	})

	reviewers := route.Middleware(gate.Reviewers{})
	reviewers.Put("/question-statuses", questionstatuses.Update).Name("question-statuses.update")
	reviewers.Get("/reports", adminreports.Index).Name("reports.index")
	reviewers.Put("/reports/{report}", adminreports.Update).Name("reports.update")
	reviewers.Get("/ai", aidrafts.Create).Name("ai.create")
	reviewers.Post("/ai", aidrafts.Store).Name("ai.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("ai-drafts"))
	reviewers.Get("/imports/new", questionimports.Create).Name("imports.create")
	reviewers.Post("/imports", questionimports.Store).Name("imports.store")

	admins := route.Middleware(gate.Admins{})
	admins.Get("/syllabus", adminchapters.Index).Name("syllabus")
	admins.Post("/chapters", adminchapters.Store).Name("chapters.store")
	admins.Put("/chapters/{chapter}", adminchapters.Update).Name("chapters.update")
	admins.Get("/users", adminusers.Index).Name("users.index")
	admins.Put("/users/{user}", adminusers.Update).Name("users.update")

}
