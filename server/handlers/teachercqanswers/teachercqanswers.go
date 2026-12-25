// Package teachercqanswers shows a teacher the written creative answers of the students in their classes, with the
// AI's marks, and lets them change a part's mark.
package teachercqanswers

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/cqanswers"
	"app/lang"
	"app/models"
)

// mine limits answers to students in the teacher's classes.
func mine(r *web.Request) *model.Builder[models.CQAnswer] {
	return model.Query[models.CQAnswer]().WhereIn("user_id",
		db.Table("classroom_members").Join("classrooms", "classrooms.id", "=", "classroom_members.classroom_id").
			WhereEq("classrooms.teacher_id", models.CurrentUser(r).ID).Select("classroom_members.user_id"))
}

func Index(r *web.Request) *web.Response {
	answers, err := mine(r).With("user", "question").OrderByDesc("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Written/Index", inertia.Props{"answers": answers})
}

func Show(r *web.Request) *web.Response {
	answer, err := mine(r).With("user").FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	data, err := cqanswers.Data(r, answer)
	if err != nil {
		return web.Fail(err)
	}
	data["student"] = answer.User.Name

	return inertia.Render("Teacher/Written/Show", inertia.Props(data))
}

type Form struct {
	Marks int `json:"marks"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Marks, rule.Between(0, 10)))
}

func Update(r *web.Request) *web.Response {
	answer, err := mine(r).FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}
	part, err := model.Query[models.CQAnswerPart]().With("part").WhereEq("cq_answer_id", answer.ID).FromRoute(r, "part")
	if err != nil {
		return web.Fail(err)
	}
	if answer.Status != models.CQMarked {
		return web.Abort(http.StatusConflict)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if part.Part == nil || form.Marks > part.Part.Marks {
		return web.Invalid("marks", "This part is worth at most its own marks.")
	}
	before := part.Marks()
	if err := actions.OverrideCQMark(r, models.CurrentUser(r).ID, &part, form.Marks); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "cq.mark_changed", "cq_answer", answer.ID, map[string]any{"part": part.Part.Part, "from": before, "to": form.Marks}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Mark saved.")

	return web.Back()
}
