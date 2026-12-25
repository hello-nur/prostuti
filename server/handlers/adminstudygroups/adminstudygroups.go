// Package adminstudygroups lists study groups, the most reported first, so staff can remove harmful ones, with the
// students other students reported.
package adminstudygroups

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/adminuserreports"
	"app/models"
	"app/permissions"
	"app/settings"
)

type Row struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Owner      string  `json:"owner"`
	OwnerID    int64   `json:"owner_id"`
	Members    int     `json:"members"`
	Reports    int     `json:"reports"`
	WeeklyGoal int     `json:"weekly_goal"`
	Reasons    *string `json:"reasons"`
}

func Index(r *web.Request) *web.Response {
	rows, err := db.Select[Row](r, `select g.id, g.name, u.name as owner, g.owner_id, g.reports, g.weekly_goal,
			cast((select count(*) from study_group_members m where m.study_group_id = g.id) as integer) as members,
			(select string_agg(rp.reason, ' · ') from study_group_reports rp where rp.study_group_id = g.id and rp.reason <> '') as reasons
		from study_groups g join users u on u.id = g.owner_id order by g.reports desc, g.id desc limit 300`)
	if err != nil {
		return web.Fail(err)
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := adminuserreports.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)

	return inertia.Render("Admin/StudyGroups", inertia.Props{
		"groups":      rows,
		"community":   cfg.Community,
		"battles":     cfg.Battles,
		"userReports": reports,
		"canBlock":    me.Can(r, permissions.StudentsBlock, models.Anywhere),
	})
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
