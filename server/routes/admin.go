package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/gate"
	"app/handlers/adminbookmarks"
	"app/handlers/adminchapters"
	"app/handlers/adminexams"
	"app/handlers/adminhome"
	"app/handlers/adminlevels"
	"app/handlers/adminnotices"
	"app/handlers/adminquestions"
	"app/handlers/adminreports"
	"app/handlers/adminresults"
	"app/handlers/adminsettings"
	"app/handlers/adminstaff"
	"app/handlers/adminstudents"
	"app/handlers/adminsubjects"
	"app/handlers/admintopics"
	"app/handlers/admintracks"
	"app/handlers/aibatchbookmarks"
	"app/handlers/aidrafts"
	"app/handlers/auditlogs"
	"app/handlers/examquestions"
	"app/handlers/questionimages"
	"app/handlers/questionimports"
	"app/handlers/questionstatuses"
	"app/handlers/questiontemplates"
	"app/handlers/resultrolls"
	"app/handlers/smstests"
	"app/handlers/staffpasswords"
)

// Admin registers the admin panel. Every route needs staff; the rest need a reviewer, a content manager or an admin.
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
	route.Post("/questions/{question}/image", questionimages.Store).Name("questions.image.store")
	route.Delete("/questions/{question}/image", questionimages.Destroy).Name("questions.image.destroy")

	reviewers := route.Middleware(gate.Reviewers{})
	reviewers.Put("/question-statuses", questionstatuses.Update).Name("question-statuses.update")
	reviewers.Get("/reports", adminreports.Index).Name("reports.index")
	reviewers.Put("/reports/{report}", adminreports.Update).Name("reports.update")
	reviewers.Get("/ai", aidrafts.Create).Name("ai.create")
	reviewers.Post("/ai", aidrafts.Store).Name("ai.store").Middleware(middleware.ThrottlePerMinute(6).WithBucket("ai-drafts"))
	reviewers.Get("/ai/{batch}", aidrafts.Show).Name("ai.show")
	reviewers.Post("/ai/{batch}/bookmarks", aibatchbookmarks.Store).Name("ai.bookmarks.store")
	reviewers.Delete("/ai/{batch}/bookmarks", aibatchbookmarks.Destroy).Name("ai.bookmarks.destroy")
	reviewers.Get("/saved", adminbookmarks.Index).Name("saved.index")

	content := route.Middleware(gate.ContentManagers{})
	content.Get("/imports/new", questionimports.Create).Name("imports.create")
	content.Post("/imports", questionimports.Store).Name("imports.store")
	content.Get("/imports/template", questiontemplates.Show).Name("imports.template")
	content.Get("/syllabus", adminchapters.Index).Name("syllabus")
	content.Post("/levels", adminlevels.Store).Name("levels.store")
	content.Put("/levels/{level}", adminlevels.Update).Name("levels.update")
	content.Post("/tracks", admintracks.Store).Name("tracks.store")
	content.Put("/tracks/{track}", admintracks.Update).Name("tracks.update")
	content.Post("/subjects", adminsubjects.Store).Name("subjects.store")
	content.Put("/subjects/{subject}", adminsubjects.Update).Name("subjects.update")
	content.Post("/chapters", adminchapters.Store).Name("chapters.store")
	content.Put("/chapters/{chapter}", adminchapters.Update).Name("chapters.update")
	content.Post("/topics", admintopics.Store).Name("topics.store")
	content.Put("/topics/{topic}", admintopics.Update).Name("topics.update")
	content.Delete("/topics/{topic}", admintopics.Destroy).Name("topics.destroy")

	exams := route.Middleware(gate.ExamManagers{})
	exams.Resource("exams", routing.Resource{
		Index:   adminexams.Index,
		Create:  adminexams.Create,
		Store:   adminexams.Store,
		Edit:    adminexams.Edit,
		Update:  adminexams.Update,
		Destroy: adminexams.Destroy,
	})
	exams.Post("/exams/{exam}/questions", examquestions.Store).Name("exams.questions.store")
	exams.Put("/exams/{exam}/questions/{question}", examquestions.Update).Name("exams.questions.update")
	exams.Delete("/exams/{exam}/questions/{question}", examquestions.Destroy).Name("exams.questions.destroy")
	exams.Resource("notices", routing.Resource{
		Index:   adminnotices.Index,
		Store:   adminnotices.Store,
		Update:  adminnotices.Update,
		Destroy: adminnotices.Destroy,
	})
	exams.Resource("results", routing.Resource{
		Index:   adminresults.Index,
		Store:   adminresults.Store,
		Edit:    adminresults.Edit,
		Update:  adminresults.Update,
		Destroy: adminresults.Destroy,
	})
	exams.Post("/results/{result}/rolls", resultrolls.Store).Name("results.rolls.store")

	admins := route.Middleware(gate.Admins{})
	admins.Get("/students", adminstudents.Index).Name("students.index")
	admins.Put("/students/{user}", adminstudents.Update).Name("students.update")
	admins.Get("/staff", adminstaff.Index).Name("staff.index")
	admins.Post("/staff", adminstaff.Store).Name("staff.store")
	admins.Put("/staff/{user}", adminstaff.Update).Name("staff.update")
	admins.Post("/staff/{user}/password", staffpasswords.Store).Name("staff.password.store")
	admins.Get("/settings", adminsettings.Edit).Name("settings.edit")
	admins.Put("/settings", adminsettings.Update).Name("settings.update")
	admins.Post("/sms-tests", smstests.Store).Name("sms-tests.store").Middleware(middleware.ThrottlePerMinute(5).WithBucket("sms-tests"))
	admins.Get("/audit", auditlogs.Index).Name("audit.index")
}
