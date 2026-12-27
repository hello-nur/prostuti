package routes

import (
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/adminboard"
	"app/handlers/boardanswerchecks"
	"app/handlers/teacherclasses"
	"app/handlers/teachercqanswers"
	"app/handlers/teacherhome"
	"app/handlers/teacherhomework"
	"app/handlers/teacherpaperquestions"
	"app/handlers/teacherpapers"
	"app/handlers/teacherplans"
	"app/handlers/teacherquestions"
)

// Teacher registers the teacher panel. Every route needs classes.teach and reaches only the teacher's own classes.
func Teacher(route *routing.Router) {
	route.Get("/", teacherhome.Show).Name("home")
	Chats(route)
	route.Resource("classes", routing.Resource{
		Index:   teacherclasses.Index,
		Store:   teacherclasses.Store,
		Show:    teacherclasses.Show,
		Destroy: teacherclasses.Destroy,
	})
	route.Get("/classes/{class}/homework/create", teacherhomework.Create).Name("homework.create")
	route.Post("/classes/{class}/homework", teacherhomework.Store).Name("homework.store")
	route.Get("/classes/{class}/homework/{assignment}", teacherhomework.Show).Name("homework.show")
	route.Delete("/classes/{class}/homework/{assignment}", teacherhomework.Destroy).Name("homework.destroy")
	route.Resource("papers", routing.Resource{
		Index:   teacherpapers.Index,
		Create:  teacherpapers.Create,
		Store:   teacherpapers.Store,
		Show:    teacherpapers.Show,
		Update:  teacherpapers.Update,
		Destroy: teacherpapers.Destroy,
	})
	route.Post("/papers/{paper}/questions", teacherpaperquestions.Store).Name("papers.questions.store")
	route.Put("/papers/{paper}/questions/{question}", teacherpaperquestions.Update).Name("papers.questions.update")
	route.Delete("/papers/{paper}/questions/{question}", teacherpaperquestions.Destroy).Name("papers.questions.destroy")
	route.Get("/plan", teacherplans.Show).Name("plan.show")
	route.Post("/plan/payments", teacherplans.Store).Name("plan.payments.store").Middleware(middleware.ThrottlePerMinute(10).WithBucket("plan-payments"))
	route.Get("/written-answers", teachercqanswers.Index).Name("written-answers.index")
	route.Get("/written-answers/{answer}", teachercqanswers.Show).Name("written-answers.show")
	route.Put("/written-answers/{answer}/parts/{part}", teachercqanswers.Update).Name("written-answers.parts.update")
	route.Get("/questions", teacherquestions.Index).Name("questions.index")
	route.Post("/questions/{question}/answers", adminboard.Answer).Name("questions.answers.store")
	route.Put("/question-answers/{answer}/check", boardanswerchecks.Update).Name("questions.answers.check")
}
