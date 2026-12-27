// Package adminstudygroups lists study groups, the most reported first, so staff can remove harmful ones, with the
// students other students reported.
package adminstudygroups

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminuserreports"
	"app/models"
	"app/permissions"
	"app/settings"
)

type Row struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Key    string `json:"key"`
	Public bool   `json:"public"`
	// Files is null while the group follows the setting for all groups.
	Files      *bool      `json:"files"`
	BannedAt   *time.Time `json:"banned_at"`
	BanReason  *string    `json:"ban_reason"`
	Rules      string     `json:"rules"`
	Owner      string     `json:"owner"`
	OwnerID    int64      `json:"owner_id"`
	Members    int        `json:"members"`
	Reports    int        `json:"reports"`
	WeeklyGoal int        `json:"weekly_goal"`
	Reasons    *string    `json:"reasons"`
	// People are the members, so staff see who is in a reported group. Mixed is true when Class 1–5 students are in it
	// with older ones.
	People db.JSON[[]Member] `json:"people"`
	Mixed  bool              `json:"mixed"`
}

type Member struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Young bool   `json:"young"`
}

func Index(r *web.Request) *web.Response {
	page := r.Page(20)
	form, err := r.Query[struct {
		Text string `json:"q"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(form.Text)
	const found = ` where (? = '' or position(lower(?) in lower(g.name)) > 0 or g.key = upper(?) or g.invite_code = upper(?))`
	within, scope, err := actions.GroupsWithin(r, "g.id")
	if err != nil {
		return web.Fail(err)
	}
	total, err := db.SelectOne[int](r, `select cast(count(*) as integer) from study_groups g`+found+within, append([]any{text, text, text, text}, scope...)...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[Row](r, `select g.id, g.name, g.key, g.public, g.files, g.banned_at, g.ban_reason, g.rules, u.name as owner, g.owner_id, g.reports, g.weekly_goal,
			cast((select count(*) from study_group_members m where m.study_group_id = g.id) as integer) as members,
			(select string_agg(rp.reason, ' · ') from study_group_reports rp where rp.study_group_id = g.id and rp.reason <> '') as reasons,
			(select coalesce(jsonb_agg(jsonb_build_object('id', mu.id, 'name', mu.name, 'young', coalesce(ms.level = ?, false)) order by m.id), '[]')
				from study_group_members m join users mu on mu.id = m.user_id left join students ms on ms.user_id = mu.id where m.study_group_id = g.id) as people,
			(select count(distinct coalesce(ms.level = ?, false)) > 1 from study_group_members m left join students ms on ms.user_id = m.user_id
				where m.study_group_id = g.id) as mixed
		from study_groups g join users u on u.id = g.owner_id`+found+within+` order by mixed desc, g.reports desc, g.id desc limit ? offset ?`,
		append(append([]any{actions.YoungLevel, actions.YoungLevel, text, text, text, text}, scope...), page.Size, page.Offset())...)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := adminuserreports.Open(r, r.PageNamed("people", 20))
	if err != nil {
		return web.Fail(err)
	}
	posts, err := actions.ReportedPosts(r, r.PageNamed("posts", 20))
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)

	return inertia.Render("Admin/StudyGroups", inertia.Props{
		"groups":      pagination.New(rows, total, page).WithQueryString(),
		"search":      text,
		"community":   cfg.Community,
		"battles":     cfg.Battles,
		"rules":       cfg.Groups,
		"posts":       posts.WithQueryString(),
		"userReports": reports.WithQueryString(),
		"canBlock":    me.Can(r, permissions.StudentsBlock, models.Anywhere),
	})
}

// Update closes the reports about a group that staff found nothing wrong with, so new members can join again.
func Update(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "study_group")
	if err != nil {
		return web.Fail(err)
	}
	reports := group.Reports
	if err := actions.ClearGroupReports(r, &group); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study_group.reports_cleared", "study_group", group.ID, map[string]any{"reports": reports}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Reports closed. New members can join again.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.StudyGroup](r, "study_group")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study_group.removed", "study_group", group.ID, map[string]any{"name": group.Name, "reports": group.Reports}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Group removed.")

	return web.Back()
}
