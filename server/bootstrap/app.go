package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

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
			m.Proxies = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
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
	IsAdmin      bool        `json:"is_admin"`
	HasTwoFactor bool        `json:"has_two_factor"`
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
			IsAdmin:      user.Role == models.Admin,
			HasTwoFactor: user.HasTwoFactor(),
		}}
	}

	return props, nil
}
