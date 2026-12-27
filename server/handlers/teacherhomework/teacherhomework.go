// Package teacherhomework lets a teacher give homework to their class, see each student's marks and the questions the
// class got wrong, and remove it.
package teacherhomework

import (
	"cmp"
	"fmt"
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
	"app/catalog"
	"app/handlers/adminroutines"
	"app/handlers/teacherclasses"
	"app/lang"
	"app/models"
)

func Create(r *web.Request) *web.Response {
	class, err := teacherclasses.Mine(r).FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	levels, err := catalog.HomeworkLevels(r, lang.Of(r))
	if err != nil {
		return web.Fail(err)
	}
	subject, err := usualSubject(r, class)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Homework/Create", inertia.Props{"classroom": class, "levels": levels, "subject_id": subject})
}

// usualSubject is the subject of the class's last homework, or the one the teacher signed up with, to start the form on.
func usualSubject(r *web.Request, class models.Classroom) (*int64, error) {
	last, err := model.Query[models.Assignment]().WhereEq("classroom_id", class.ID).OrderByDesc("id").First(r)
	if err == nil && last.SubjectID != nil {
		return last.SubjectID, nil
	}
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	application, err := model.Query[models.TeacherApplication]().WhereEq("user_id", class.TeacherID).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return application.SubjectID, err
}

type Form struct {
	Kind string `json:"kind"`
	// Title is optional: the chapter or subject names the homework without it.
	Title     string `json:"title"`
	SubjectID *int64 `json:"subject_id"`
	ChapterID *int64 `json:"chapter_id"`
	Count     int    `json:"count"`
	Minutes   *int   `json:"minutes"`
	DueAt     string `json:"due_at"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.AssignmentKinds...)),
		rule.Field(&f.Title, rule.Max(150)),
		rule.Field(&f.SubjectID, rule.Required, rule.When(f.SubjectID != nil, model.Exists[models.Subject]())),
		rule.Field(&f.ChapterID, rule.When(f.Kind == models.AssignChapter, rule.Required), rule.When(f.ChapterID != nil, model.Exists[models.Chapter]())),
		rule.Field(&f.Count, rule.When(f.Kind != models.AssignChapter, rule.Between(1, 200))),
		rule.Field(&f.Minutes, rule.When(f.Kind == models.AssignMock, rule.Required), rule.When(f.Minutes != nil, rule.Between(1, 300))),
		rule.Field(&f.DueAt, rule.Required, rule.DateFormat(adminroutines.LocalTime)),
	)
}

func Store(r *web.Request) *web.Response {
	class, err := teacherclasses.Mine(r).FromRoute(r, "class")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	due, _ := time.ParseInLocation(adminroutines.LocalTime, form.DueAt, actions.Dhaka)
	if !due.After(date.Now(r)) {
		return web.Invalid("due_at", "This time has passed. Choose a later one.")
	}
	subject, err := model.Find[models.Subject](r, *form.SubjectID)
	if err != nil {
		return web.Fail(err)
	}
	name := subject.NameEn
	if lang.Of(r) == lang.Bangla {
		name = cmp.Or(subject.NameBn, name)
	}
	if form.ChapterID != nil {
		chapter, err := model.Query[models.Chapter]().WhereEq("id", *form.ChapterID).WhereEq("subject_id", subject.ID).First(r)
		if db.IsNotFound(err) {
			return web.Invalid("chapter_id", "Choose a chapter of this subject.")
		}
		if err != nil {
			return web.Fail(err)
		}
		name = chapter.In(lang.Of(r)).Name
	}

	a := models.Assignment{ClassroomID: class.ID, Kind: form.Kind, SubjectID: form.SubjectID, ChapterID: form.ChapterID,
		Title: cmp.Or(strings.TrimSpace(form.Title), shorten(name, 150)), Count: max(form.Count, 1), Minutes: form.Minutes, DueAt: due}
	if a.Kind != models.AssignMock {
		a.Minutes = nil
	}
	if err := model.Create(r, &a); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "assignment.created", "assignment", a.ID, map[string]any{"class_id": class.ID, "title": a.Title, "due_at": due}); err != nil {
		return web.Fail(err)
	}
	members, err := db.Table("classroom_members").WhereEq("classroom_id", class.ID).Pluck[int64](r, "user_id")
	if err != nil {
		return web.Fail(err)
	}
	titleEn, titleBn := a.Title, a.Title
	if err := actions.SubjectsIn(r, false, &titleEn); err != nil {
		return web.Fail(err)
	}
	if err := actions.SubjectsIn(r, true, &titleBn); err != nil {
		return web.Fail(err)
	}
	when := due.Format("Mon 2 Jan, 3:04 PM")
	err = actions.Notify(r, members, actions.Note{
		Kind: models.NoteClasses, TitleEn: "New assignment: " + titleEn, TitleBn: "নতুন অ্যাসাইনমেন্ট: " + titleBn,
		BodyEn: class.Name + " · due " + when, BodyBn: class.Name + " · শেষ সময় " + when, URL: "/classes",
		Dedupe: fmt.Sprintf("assignment:%d", a.ID),
	})
	if err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Homework given. Your students have been told.")

	return web.RedirectRoute("teacher.classes.show", "class", class.ID)
}

func shorten(text string, most int) string {
	letters := []rune(text)

	return string(letters[:min(len(letters), most)])
}

// find is an assignment of one of the teacher's own classes.
func find(r *web.Request) (models.Classroom, models.Assignment, error) {
	class, err := teacherclasses.Mine(r).FromRoute(r, "class")
	if err != nil {
		return class, models.Assignment{}, err
	}
	a, err := model.Query[models.Assignment]().With("chapter", "subject").WhereEq("classroom_id", class.ID).FromRoute(r, "assignment")

	return class, a, err
}

func Show(r *web.Request) *web.Response {
	class, a, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	version := lang.Of(r)
	summary, err := actions.HomeworkSummaries(r, []models.Assignment{a}, version)
	if err != nil {
		return web.Fail(err)
	}
	marks, err := actions.HomeworkMarks(r, a)
	if err != nil {
		return web.Fail(err)
	}
	missed, err := actions.MissedQuestions(r, a, version)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teacher/Homework/Show", inertia.Props{"classroom": class, "homework": summary[0], "marks": marks, "missed": missed})
}

func Destroy(r *web.Request) *web.Response {
	class, a, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &a); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "assignment.deleted", "assignment", a.ID, map[string]any{"class_id": class.ID, "title": a.Title}); err != nil {
		return web.Fail(err)
	}
	lang.Flash(r, "toast", "Homework removed.")

	return web.RedirectRoute("teacher.classes.show", "class", class.ID)
}
