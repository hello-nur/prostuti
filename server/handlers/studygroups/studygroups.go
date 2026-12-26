// Package studygroups is a student's study groups: start one, open its page, change it, and leave.
package studygroups

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/board"
	"app/lang"
	"app/models"
	"app/settings"
)

// Mine finds a group the student belongs to. No group is there while study groups are switched off.
func Mine(r *web.Request) (models.StudyGroup, *web.Response) {
	return find(r, model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", models.CurrentUser(r).ID).Select("study_group_id")))
}

// Led finds a group the student leads.
func Led(r *web.Request) (models.StudyGroup, *web.Response) {
	return find(r, model.Query[models.StudyGroup]().WhereEq("owner_id", models.CurrentUser(r).ID))
}

func find(r *web.Request, query *model.Builder[models.StudyGroup]) (models.StudyGroup, *web.Response) {
	cfg, err := settings.Get(r)
	if err != nil {
		return models.StudyGroup{}, web.Fail(err)
	}
	if !cfg.Groups.On {
		return models.StudyGroup{}, web.Abort(http.StatusNotFound)
	}
	group, err := query.FromRoute(r, "group")
	if err != nil {
		return group, web.Fail(err)
	}

	return group, nil
}

// Refuse turns a group rule the student ran into into a message, and any other error into a failure.
func Refuse(err error) *web.Response {
	var rule actions.GroupRule
	if errors.As(err, &rule) {
		return web.Invalid("group", rule.Error())
	}

	return web.Fail(err)
}

// IsApp tells whether the Android app asked, which gets JSON instead of a page.
func IsApp(r *web.Request) bool { return strings.HasPrefix(r.URL.Path, "/api/") }

// Done answers a change that went well: back to the page with a message on the website, nothing more in the app.
func Done(r *web.Request, toast string) *web.Response {
	if IsApp(r) {
		return web.NoContent()
	}
	if toast != "" {
		lang.Flash(r, "toast", toast)
	}

	return web.Back()
}

type Form struct {
	Name       string `json:"name"`
	WeeklyGoal int    `json:"weekly_goal"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.WeeklyGoal, rule.Required, rule.Between(50, 100000)),
	)
}

// badName checks a name for rude words and contact details.
func badName(r *web.Request, name string) string {
	if bad := actions.BadName(r, name); bad != "" {
		return bad
	}
	if actions.HasContact(name) {
		return actions.ErrPostContact.Error()
	}

	return ""
}

// Create starts a group, for the website and the app.
func Create(r *web.Request, user *models.User) (*models.StudyGroup, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	if bad := badName(r, form.Name); bad != "" {
		return nil, web.Invalid("name", bad)
	}
	group, err := actions.CreateGroup(r, user.ID, form.Name, form.WeeklyGoal)
	if err != nil {
		var rule actions.GroupRule
		if errors.As(err, &rule) {
			return nil, web.Invalid("name", rule.Error())
		}
		return nil, web.Fail(err)
	}

	return group, nil
}

func Store(r *web.Request) *web.Response {
	group, resp := Create(r, models.CurrentUser(r))
	if resp != nil {
		return resp
	}
	lang.Flash(r, "toast", "Group started. Invite your friends. · গ্রুপ শুরু হয়েছে। বন্ধুদের ডাকো।")

	return web.RedirectRoute("groups.show", "group", group.ID)
}

// Show is the group's page, for the website and the app.
func Show(r *web.Request) *web.Response {
	group, resp := Mine(r)
	if resp != nil {
		return resp
	}
	query, err := r.Query[struct {
		Shown int `json:"shown"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.ViewGroup(r, models.CurrentUser(r), &group, query.Shown)
	if err != nil {
		return web.Fail(err)
	}
	subjects, err := board.Subjects(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(subjects))
	for _, s := range subjects {
		ids = append(ids, s.ID)
	}
	// Practice and battles are offered only in subjects that have questions.
	playable, err := db.Select[int64](r, `select id from subjects s where id = any(?) and exists (select 1 from questions q
		where q.subject_id = s.id and q.status = ? and q.type = ?)`, ids, models.Published, models.MCQ)
	if err != nil {
		return web.Fail(err)
	}
	if IsApp(r) {
		return web.JSON(map[string]any{"group": page, "subjects": subjects, "playable": playable})
	}

	return inertia.Render("Groups/Show", inertia.Props{"group": page, "subjects": subjects, "playable": playable})
}

type UpdateForm struct {
	Name       string `json:"name"`
	WeeklyGoal int    `json:"weekly_goal"`
	ExamName   string `json:"exam_name"`
	ExamOn     string `json:"exam_on"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.WeeklyGoal, rule.Required, rule.Between(50, 100000)),
		rule.Field(&f.ExamName, rule.When(f.ExamOn != "", rule.Required), rule.Max(80)),
		rule.Field(&f.ExamOn, rule.When(f.ExamName != "", rule.Required), rule.When(f.ExamOn != "", rule.DateFormat(time.DateOnly))),
	)
}

// Update changes the group's name, weekly goal and exam.
func Update(r *web.Request) *web.Response {
	group, resp := Led(r)
	if resp != nil {
		return resp
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	for field, text := range map[string]string{"name": form.Name, "exam_name": form.ExamName} {
		if bad := badName(r, text); bad != "" {
			return web.Invalid(field, bad)
		}
	}
	values := db.Values{"name": form.Name, "weekly_goal": form.WeeklyGoal, "exam_name": nil, "exam_on": nil}
	if form.ExamOn != "" {
		day, err := actions.ParseDay(form.ExamOn)
		if err != nil {
			return web.Invalid("exam_on", "Pick a date. · একটি তারিখ বেছে নাও।")
		}
		values["exam_name"], values["exam_on"] = form.ExamName, day
	}
	if err := model.Update(r, &group, values); err != nil {
		return web.Fail(err)
	}

	return Done(r, "Saved. · সংরক্ষণ হয়েছে।")
}

// Leave takes the student out of a group they belong to. It works while groups are switched off too.
func Leave(r *web.Request, user *models.User) *web.Response {
	group, err := model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", user.ID).Select("study_group_id")).FromRoute(r, "group")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.LeaveGroup(r, user.ID, &group); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if resp := Leave(r, models.CurrentUser(r)); resp != nil {
		return resp
	}
	lang.Flash(r, "toast", "You left the group.")

	return web.RedirectRoute("friends.index")
}
