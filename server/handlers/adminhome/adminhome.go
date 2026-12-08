package adminhome

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type count struct {
	Status string `json:"status"`
	Total  int    `json:"total"`
}

func Show(r *web.Request) *web.Response {
	var byStatus []count
	err := db.Table("questions").Select("status").SelectRaw("count(*) as total").GroupBy("status").GetInto(r, &byStatus)
	if err != nil {
		return web.Fail(err)
	}

	today := date.Now(r).Truncate(24 * time.Hour)
	numbers := map[string]func() (int, error){
		"open_reports": func() (int, error) { return model.Query[models.Report]().WhereEq("status", models.ReportOpen).Count(r) },
		"students":     func() (int, error) { return model.Query[models.User]().WhereEq("role", models.Student).Count(r) },
		"new_students": func() (int, error) { return model.Query[models.User]().WhereGe("created_at", today).Count(r) },
		"tests_today":  func() (int, error) { return model.Query[models.Attempt]().WhereGe("created_at", today).Count(r) },
		"ai_ok_today": func() (int, error) {
			return model.Query[models.AIRequest]().WhereGe("created_at", today).WhereEq("ok", true).Count(r)
		},
		"ai_failed_today": func() (int, error) {
			return model.Query[models.AIRequest]().WhereGe("created_at", today).WhereEq("ok", false).Count(r)
		},
	}

	stats := map[string]int{}
	for name, get := range numbers {
		n, err := get()
		if err != nil {
			return web.Fail(err)
		}
		stats[name] = n
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"byStatus":     byStatus,
		"stats":        stats,
		"aiConfigured": services.From(r).AI.Configured(),
	})
}
