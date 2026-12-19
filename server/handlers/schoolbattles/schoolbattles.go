// Package schoolbattles shows this week's school ranking by average XP per active student, and the battle between the
// groups of the student's own school.
package schoolbattles

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

// Data is the school battle, shared with the app's API.
func Data(r *web.Request, user *models.User) (map[string]any, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	var mine int64
	var school *models.School
	if user.Student != nil && user.Student.SchoolID != nil {
		mine = *user.Student.SchoolID
		s, err := model.Find[models.School](r, mine)
		if err != nil {
			return nil, err
		}
		school = &s
	}
	ranks, me, err := actions.SchoolRanks(r, date.Now(r), cfg.Community.SchoolMinActive, 20, mine)
	if err != nil {
		return nil, err
	}
	classes := []actions.ClassRank{}
	if mine > 0 && user.LevelSlug() != actions.YoungLevel {
		if classes, err = actions.ClassBattle(r, mine); err != nil {
			return nil, err
		}
	}

	return map[string]any{
		"ranks": ranks, "mine": me, "school": school, "classes": classes, "min_active": cfg.Community.SchoolMinActive,
		"young": user.LevelSlug() == actions.YoungLevel, "week_started": actions.WeekStart(date.Now(r)),
	}, nil
}

func Index(r *web.Request) *web.Response {
	data, err := Data(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SchoolBattle", inertia.Props(data))
}
