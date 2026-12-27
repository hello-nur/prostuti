// Package classes shows a student the classes they joined and their teachers' assignments with due dates.
package classes

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/lang"
	"app/models"
	"app/settings"
)

// Data is the classes page, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	classes, err := model.Query[models.Classroom]().With("teacher").
		WhereIn("id", db.Table("classroom_members").WhereEq("user_id", user.ID).Select("classroom_id")).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	type class struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Teacher string `json:"teacher"`
		// TeacherID opens a chat with the teacher; it is 0 while chats with teachers are off.
		TeacherID int64 `json:"teacher_id"`
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	out := make([]class, len(classes))
	for i, c := range classes {
		out[i] = class{ID: c.ID, Name: c.Name}
		if c.Teacher != nil {
			out[i].Teacher = c.Teacher.Name
			if cfg.Chats.Teachers {
				out[i].TeacherID = c.TeacherID
			}
		}
	}
	assignments, err := actions.StudentAssignments(r, user.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{"classes": out, "assignments": assignments}, nil
}

func Index(r *web.Request) *web.Response {
	data, err := Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	assignments := data["assignments"].([]actions.AssignmentState)
	titles := make([]*string, len(assignments))
	for i := range assignments {
		titles[i] = &assignments[i].Title
	}
	if err := actions.SubjectsIn(r, lang.BanglaPage(r), titles...); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Classes", inertia.Props(data))
}
