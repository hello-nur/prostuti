package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/settings"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Private networks cover Docker's Caddy; loopback covers nginx or Apache on the same server...
			m.Proxies = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

			// The app's browser preview calls /api from another origin; the API uses bearer tokens, not cookies.
			m.Global.Append(middleware.HandleCORS{})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Errors: web.Errors{Report: actions.RecordError},

		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

type sharedUser struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name"`
	Email        *string     `json:"email"`
	Phone        *string     `json:"phone"`
	Avatar       *string     `json:"avatar"`
	Role         models.Role `json:"role"`
	Level        string      `json:"level"`
	Track        string      `json:"track"`
	HasPassword  bool        `json:"has_password"`
	IsStaff      bool        `json:"is_staff"`
	CanReview    bool        `json:"can_review"`
	CanManage    bool        `json:"can_manage_content"`
	CanExams     bool        `json:"can_manage_exams"`
	IsAdmin      bool        `json:"is_admin"`
	HasTwoFactor bool        `json:"has_two_factor"`
	Unread       int         `json:"unread_notices"`
}

func share(r *web.Request) (inertia.Props, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}

	props := inertia.Props{
		"name":    config.From(r).App.Name,
		"status":  r.Session().Get("status"),
		"auth":    map[string]any{"user": nil},
		"site":    map[string]string{"notice": cfg.Notice, "support_email": cfg.SupportEmail, "support_phone": cfg.SupportPhone},
		"studyAI": cfg.StudentAI,
	}

	if user := models.CurrentUser(r); user != nil {
		unread, err := actions.UnreadNotices(r, user)
		if err != nil {
			return nil, err
		}
		props["auth"] = map[string]any{"user": sharedUser{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			Phone:        user.Phone,
			Avatar:       user.Avatar,
			Role:         user.Role,
			Level:        user.LevelSlug(),
			Track:        user.TrackSlug(),
			HasPassword:  user.HasPassword(),
			IsStaff:      user.IsStaff(),
			CanReview:    user.CanReview(),
			CanManage:    user.CanManageContent(),
			CanExams:     user.CanManageExams(),
			IsAdmin:      user.Role == models.Admin,
			HasTwoFactor: user.HasTwoFactor(),
			Unread:       unread,
		}}

		if user.IsStaff() && strings.HasPrefix(r.URL.Path, "/admin") {
			alerts, err := actions.StaffAlerts(r, user)
			if err != nil {
				return nil, err
			}
			props["alerts"] = alerts
		}
	}

	return props, nil
}
