// Package studygroups is a student's study groups: start one, open its page, change it, and leave.
package studygroups

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/urls"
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
	return find(r, mine(r))
}

func mine(r *web.Request) *model.Builder[models.StudyGroup] {
	return model.Query[models.StudyGroup]().
		WhereIn("id", db.Table("study_group_members").WhereEq("user_id", models.CurrentUser(r).ID).Select("study_group_id"))
}

// Run finds a group the student leads or moderates.
func Run(r *web.Request) (models.StudyGroup, *web.Response) {
	group, resp := Mine(r)
	if resp != nil {
		return group, resp
	}
	runs, err := actions.RunsGroup(r, &group, models.CurrentUser(r).ID)
	if err != nil {
		return group, web.Fail(err)
	}
	if !runs {
		return group, web.Abort(http.StatusNotFound)
	}

	return group, nil
}

// Led finds a group the student leads.
func Led(r *web.Request) (models.StudyGroup, *web.Response) {
	return find(r, model.Query[models.StudyGroup]().WhereEq("owner_id", models.CurrentUser(r).ID))
}

// find leaves a banned group to its page, which says why it is closed.
func find(r *web.Request, query *model.Builder[models.StudyGroup]) (models.StudyGroup, *web.Response) {
	group, resp := findAny(r, query)
	if resp == nil && group.BannedAt != nil {
		resp = Refuse(actions.ErrGroupBanned)
	}

	return group, resp
}

func findAny(r *web.Request, query *model.Builder[models.StudyGroup]) (models.StudyGroup, *web.Response) {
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
	// Older versions of the app send only the two above, which starts a private group without rules.
	Public       bool   `json:"public"`
	ApprovePosts bool   `json:"approve_posts"`
	About        string `json:"about"`
	Guide        string `json:"rules"`
	Cover        string `json:"cover"`
	Emblem       string `json:"emblem"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.WeeklyGoal, rule.Required, rule.Between(50, 100000)),
		rule.Field(&f.About, rule.Max(300)),
		rule.Field(&f.Guide, rule.Max(1500)),
		rule.Field(&f.Cover, rule.In(models.GroupCovers...)),
		rule.Field(&f.Emblem, rule.In(models.GroupEmblems...)),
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

func badWords(r *web.Request, texts map[string]string) *web.Response {
	for field, text := range texts {
		if bad := badName(r, text); bad != "" {
			return web.Invalid(field, bad)
		}
	}

	return nil
}

// tidy drops the empty lines of the rules, which are one on each line.
func tidy(rules string) string {
	lines := []string{}
	for line := range strings.Lines(rules) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

// Create starts a group, for the website and the app.
func Create(r *web.Request, user *models.User) (*models.StudyGroup, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return nil, web.Fail(err)
	}
	if resp := badWords(r, map[string]string{"name": form.Name, "about": form.About, "rules": form.Guide}); resp != nil {
		return nil, resp
	}
	group, err := actions.StartGroup(r, user.ID, form.Name, form.WeeklyGoal, actions.NewGroup{
		Public: form.Public, ApprovePosts: form.ApprovePosts, About: strings.TrimSpace(form.About), Rules: tidy(form.Guide),
		Cover: form.Cover, Emblem: form.Emblem,
	})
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

// Index is where a student finds their groups, starts one, and looks for public ones.
func Index(r *web.Request) *web.Response {
	me := models.CurrentUser(r)
	groups, err := actions.GroupsOf(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	invites, err := actions.GroupInvitesOf(r, me.ID)
	if err != nil {
		return web.Fail(err)
	}
	search, open, err := Search(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Index", inertia.Props{
		"groups": groups, "invites": invites, "open": open.WithQueryString(), "search": search,
		"on": cfg.Groups.On, "can_open": actions.MayLeadOpen(r, cfg.Groups, me.ID),
	})
}

// Search finds public groups by what the student typed.
func Search(r *web.Request) (string, *pagination.Paginator[actions.OpenGroupView], error) {
	form, err := r.Query[struct {
		Text string `json:"q"`
	}]()
	if err != nil {
		return "", nil, err
	}
	text := []rune(form.Text)
	search := string(text[:min(len(text), 60)])
	open, err := actions.OpenGroups(r, models.CurrentUser(r).ID, search, r.Page(12))

	return search, open, err
}

// door is what a student sees of a group they are not in, or of one staff closed.
func door(r *web.Request) *web.Response {
	id, err := r.PathInt("group")
	if err != nil {
		return web.Fail(err)
	}
	open, err := actions.OpenGroupFor(r, models.CurrentUser(r).ID, int64(id))
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Door", inertia.Props{"group": open})
}

// Show is the group's page, for the website and the app.
func Show(r *web.Request) *web.Response {
	group, resp := findAny(r, mine(r))
	if resp != nil {
		if !IsApp(r) {
			return door(r)
		}
		return resp
	}
	if group.BannedAt != nil {
		if IsApp(r) {
			return Refuse(actions.GroupRule(actions.ErrGroupBanned.Error() + " " + *group.BanReason))
		}
		return inertia.Render("Groups/Door", inertia.Props{"banned": map[string]any{"id": group.ID, "name": group.Name, "key": group.Key,
			"cover": group.Cover, "emblem": group.Emblem, "reason": group.BanReason}})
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
		if err := link(r, page); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"group": page, "subjects": subjects, "playable": playable})
	}

	return inertia.Render("Groups/Show", inertia.Props{"group": page, "subjects": subjects, "playable": playable})
}

// link puts on each file a link that works without signing in, for a few hours. It stays the same within the hour, so
// that the app does not load a photo again each time.
func link(r *web.Request, page *actions.GroupPage) error {
	until := date.Now(r).Truncate(time.Hour).Add(2 * time.Hour)
	lists := [][]actions.GroupFileView{page.Files}
	for _, p := range slices.Concat(page.Feed.Posts, page.Queue) {
		lists = append(lists, p.Files)
	}
	for _, files := range lists {
		for i := range files {
			url, err := urls.TemporarySignedRouteUntil(r, "api.group-files.show", until, "file", files[i].ID, "user", models.CurrentUser(r).ID)
			if err != nil {
				return err
			}
			files[i].URL = url
		}
	}

	return nil
}

type UpdateForm struct {
	Name       string `json:"name"`
	WeeklyGoal int    `json:"weekly_goal"`
	ExamName   string `json:"exam_name"`
	ExamOn     string `json:"exam_on"`
	// These stay as they are when a version of the app that does not know them saves the rest.
	Public       *bool   `json:"public"`
	ApprovePosts *bool   `json:"approve_posts"`
	About        *string `json:"about"`
	Guide        *string `json:"rules"`
	Cover        *string `json:"cover"`
	Emblem       *string `json:"emblem"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(3), rule.Max(60)),
		rule.Field(&f.WeeklyGoal, rule.Required, rule.Between(50, 100000)),
		rule.Field(&f.ExamName, rule.When(f.ExamOn != "", rule.Required), rule.Max(80)),
		rule.Field(&f.ExamOn, rule.When(f.ExamName != "", rule.Required), rule.When(f.ExamOn != "", rule.DateFormat(time.DateOnly))),
		rule.Field(&f.About, rule.Max(300)),
		rule.Field(&f.Guide, rule.Max(1500)),
		rule.Field(&f.Cover, rule.In(models.GroupCovers...)),
		rule.Field(&f.Emblem, rule.In(models.GroupEmblems...)),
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
	if resp := badWords(r, map[string]string{
		"name": form.Name, "exam_name": form.ExamName, "about": text(form.About), "rules": text(form.Guide),
	}); resp != nil {
		return resp
	}
	values := db.Values{"name": form.Name, "weekly_goal": form.WeeklyGoal, "exam_name": nil, "exam_on": nil}
	if form.ExamOn != "" {
		day, err := actions.ParseDay(form.ExamOn)
		if err != nil {
			return web.Invalid("exam_on", "Pick a date. · একটি তারিখ বেছে নাও।")
		}
		values["exam_name"], values["exam_on"] = form.ExamName, day
	}
	if form.Public != nil {
		values["public"] = *form.Public
	}
	if form.ApprovePosts != nil {
		values["approve_posts"] = *form.ApprovePosts
	}
	if form.Guide != nil {
		values["rules"] = tidy(*form.Guide)
	}
	for field, value := range map[string]*string{"about": form.About, "cover": form.Cover, "emblem": form.Emblem} {
		if value != nil {
			values[field] = strings.TrimSpace(*value)
		}
	}
	if err := actions.ChangeGroup(r, &group, values); err != nil {
		return Refuse(err)
	}

	return Done(r, "Saved. · সংরক্ষণ হয়েছে।")
}

func text(s *string) string {
	if s == nil {
		return ""
	}

	return *s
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

	return web.RedirectRoute("groups.index")
}
