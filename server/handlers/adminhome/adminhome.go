package adminhome

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/ai"
	"app/models"
	"app/permissions"
	"app/services"
	"app/settings"
)

type count struct {
	Status string `json:"status"`
	Total  int    `json:"total"`
}

type backup struct {
	Name  string    `json:"name"`
	Bytes int64     `json:"bytes"`
	At    time.Time `json:"at"`
}

// dhaka is Bangladesh time, which has no daylight saving, so "today" on the overview starts at the students' midnight
// even when the server runs in UTC.
var dhaka = time.FixedZone("Asia/Dhaka", 6*60*60)

func Show(r *web.Request) *web.Response {
	access, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return web.Fail(err)
	}
	if access.OnlyTeaches() && access.Can(permissions.ClassesTeach, models.Anywhere) {
		return web.RedirectRoute("teacher.home")
	}

	var byStatus []count
	err = db.Table("questions").Select("status").SelectRaw("count(*) as total").GroupBy("status").GetInto(r, &byStatus)
	if err != nil {
		return web.Fail(err)
	}

	today := date.StartOfDay(date.Now(r).In(dhaka))
	numbers := map[string]func() (int, error){
		"open_reports": func() (int, error) { return model.Query[models.Report]().WhereEq("status", models.ReportOpen).Count(r) },
		"students":     func() (int, error) { return model.Query[models.User]().WhereEq("role", models.StudentRole).Count(r) },
		"new_students": func() (int, error) {
			return model.Query[models.User]().WhereEq("role", models.StudentRole).WhereGe("created_at", today).Count(r)
		},
		"active_today": func() (int, error) {
			return model.Query[models.Attempt]().
				WhereRaw("user_id in (select id from users where role = ?)", models.StudentRole).
				WhereGe("created_at", today).
				CountDistinct(r, "user_id")
		},
		"tests_today": func() (int, error) { return model.Query[models.Attempt]().WhereGe("created_at", today).Count(r) },
		"ai_ok_today": func() (int, error) {
			return model.Query[models.AIRequest]().WhereGe("created_at", today).WhereEq("ok", true).Count(r)
		},
		"ai_failed_today": func() (int, error) {
			return model.Query[models.AIRequest]().WhereGe("created_at", today).WhereEq("ok", false).Count(r)
		},
		"ai_tokens_today": func() (int, error) {
			n, err := model.Query[models.AIRequest]().WhereGe("created_at", today).Sum[*int64](r, "tokens")
			if n == nil {
				return 0, err
			}
			return int(*n), err
		},
		"ai_tokens_month": func() (int, error) { return ai.MonthTokens(r) },
		"new_tickets": func() (int, error) {
			return model.Query[models.SupportTicket]().WhereEq("status", models.TicketOpen).Count(r)
		},
		"flagged": func() (int, error) {
			return model.Query[models.Question]().WhereNotNull("stats_flag").WhereEq("status", models.Published).Count(r)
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

	cfg, err := settings.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	client, err := services.AI(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	errors, err := actions.CountErrors(r, now.Add(-24*time.Hour), now.Add(time.Second))
	if err != nil {
		return web.Fail(err)
	}
	deploy, err := actions.LastDeploy(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"health": map[string]any{
			"last_deploy": deploy,
			"errors_24h":  errors,
		},
		"byStatus": byStatus,
		"stats":    stats,
		"setup": map[string]any{
			"ai":            client.Configured(),
			"ai_budget":     cfg.AIMonthlyTokens,
			"google":        cfg.GoogleLogin && services.From(r).GoogleReady,
			"phone":         cfg.PhoneLogin,
			"sms_gateway":   cfg.SMSGateway,
			"two_factor":    cfg.StaffTwoFactor,
			"backups_known": services.From(r).BackupDir != "",
		},
		"backup":     latestBackup(services.From(r).BackupDir),
		"drive_copy": lastDriveCopy(services.From(r).BackupDir),
	}
	if models.CurrentUser(r).Can(r, permissions.AnalyticsView, models.Anywhere) {
		weeks, err := actions.MetricWeeks(r, 1, cfg.AITakaPerMillion)
		if err != nil {
			return web.Fail(err)
		}
		var latest *actions.MetricWeek
		if len(weeks) > 0 {
			latest = &weeks[0]
		}
		props["success"] = latest
	}

	return inertia.Render("Admin/Dashboard", props)
}

// latestBackup reads the folder the nightly backup service writes to, when the app can see it.
func latestBackup(dir string) *backup {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var found []backup
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || e.IsDir() || !strings.HasSuffix(e.Name(), ".dump") {
			continue
		}
		found = append(found, backup{Name: filepath.Base(e.Name()), Bytes: info.Size(), At: info.ModTime()})
	}
	if len(found) == 0 {
		return nil
	}

	latest := slices.MaxFunc(found, func(a, b backup) int { return a.At.Compare(b.At) })

	return &latest
}

// lastDriveCopy is when deploy/backup.sh last put a backup in Google Drive: it touches this file after each one.
func lastDriveCopy(dir string) *time.Time {
	if dir == "" {
		return nil
	}
	info, err := os.Stat(filepath.Join(dir, "drive-copy"))
	if err != nil {
		return nil
	}
	at := info.ModTime()

	return &at
}
