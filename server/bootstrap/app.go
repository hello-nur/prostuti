package bootstrap

import (
	"context"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
	"app/arrivals"
	"app/assets"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/gate"
	"app/jobs"
	"app/lang"
	"app/links"
	"app/listeners"
	"app/look"
	"app/mailer"
	"app/models"
	"app/permissions"
	"app/portal"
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
			m.Global.Append(assets.Middleware{})
			m.Global.Append(assets.JSON{})

			m.Web.Append(arrivals.Count{})
			m.Web.Append(links.Seal{})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(gate.LoginAs{})
			m.Web.Append(gate.StaffSession{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
			m.Web.Append(gate.LookOnly{})
			m.Web.Append(links.Open{})
		},
		Errors: web.Errors{
			Report: actions.RecordError,
			// A form that was refused is kept in the session, which is not encrypted. Keys must not be, and the long AI
			// services form would not fit in a session cookie.
			DontFlash: []string{
				"groq_key", "gemini_key", "claude_key", "key", "added", "services", "sms_api_key", "mail_key",
				"firebase_account",
			},
		},

		// Search engines keep pages that show an error out of their results.
		Head:  head.Config{Errors: func(int) head.Head { return head.Head{Robots: "noindex"} }},
		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Configure:  configure,
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Register: func(app *laravel.Registrar) error {
			app.Mailer(mailer.Name, mailer.Site{})

			return nil
		},
		Services: laravel.BuildServices(services.New),
	}
}

// configure sends emails with the settings of the admin panel unless .env names a mailer, and turns off PostgreSQL's just-in-time compiler. It takes 200 ms or more to compile a query that then runs in
// 30 ms, which made every page that counts questions slow.
func configure(cfg *config.Config, _ *config.Env) {
	if cfg.Mail.Mailer == "log" {
		cfg.Mail.Mailer = mailer.Name
	}
	cfg.Database.Init = append(cfg.Database.Init, "set jit = off")
}

type sharedUser struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Email  *string `json:"email"`
	Phone  *string `json:"phone"`
	Avatar *string `json:"avatar"`
	// AvatarIcon is the drawn picture they picked, shown before Avatar.
	AvatarIcon *string           `json:"avatar_icon"`
	Role       models.LegacyRole `json:"role"`
	Level      string            `json:"level"`
	Track      string            `json:"track"`
	// StudyVersion is bn or en, the version of the curriculum they study in.
	StudyVersion string   `json:"study_version"`
	HasPassword  bool     `json:"has_password"`
	IsStaff      bool     `json:"is_staff"`
	IsParent     bool     `json:"is_parent"`
	CanReview    bool     `json:"can_review"`
	CanManage    bool     `json:"can_manage_content"`
	CanExams     bool     `json:"can_manage_exams"`
	IsAdmin      bool     `json:"is_admin"`
	HasTwoFactor bool     `json:"has_two_factor"`
	Permissions  []string `json:"permissions"`
	IsSuper      bool     `json:"is_super_admin"`
	RoleNames    []string `json:"role_names"`
	OnlyTeaches  bool     `json:"only_teaches"`
	Unread       int      `json:"unread_notices"`
	Inbox        int      `json:"unread_inbox"`
	Chats        int      `json:"unread_chats"`
	ChatHome     string   `json:"chat_home"`
	// Experiments are the keys of the A/B switches this student sees.
	Experiments []string `json:"experiments"`
}

func share(r *web.Request) (inertia.Props, error) {
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}

	props := inertia.Props{
		"name":        cfg.Website.NameEn,
		"status":      r.Session().Get("status"),
		"auth":        map[string]any{"user": nil},
		"site":        cfg.Site(),
		"brand":       look.BrandOf(r, cfg.Website),
		"studyAI":     actions.StudyAIOn(r),
		"ieltsForAll": cfg.IELTSForAll,
		"lang":        lang.Of(r),
		"theme":       look.Theme(r),
		"panelColor":  look.Color(r),
		"siteFont":    look.Font(r),
		"errors":      inertia.Always(lang.Errors(r)),
	}

	if visit := actions.VisitOf(r); visit != nil {
		props["loginAs"] = map[string]any{"admin": visit.Admin.Name, "full": visit.Full}
	}
	if user := models.CurrentUser(r); user != nil {
		access, err := user.Access(r)
		if err != nil {
			return nil, err
		}
		if user.HasProfile() && !strings.HasPrefix(r.URL.Path, "/admin") {
			hidden, err := portal.Hidden(r, user.TrackSlug())
			if err != nil {
				return nil, err
			}
			// Plus is not sold to staff, so its page would only send them back to the dashboard.
			if user.IsStaff() && !slices.Contains(hidden, "/plus") {
				hidden = append(hidden, "/plus")
			}
			if actions.LooksOnly(r) && !slices.Contains(hidden, "/chats") {
				hidden = append(hidden, "/chats")
			}
			props["hiddenPages"] = hidden
		}
		experiments, err := actions.ExperimentsFor(r, user.ID)
		if err != nil {
			return nil, err
		}
		can := func(p string) bool { return access.Can(p, models.Anywhere) }
		names := []string{}
		for _, g := range access.Grants {
			// Everyone starts with Student; staff headers name only the roles that give them work.
			if g.Role != models.StudentRoleSlug || len(access.Grants) == 1 {
				names = append(names, g.Name)
			}
		}
		me := sharedUser{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			Phone:        user.Phone,
			Avatar:       user.Avatar,
			AvatarIcon:   user.AvatarIcon,
			Role:         user.Role,
			Level:        user.LevelSlug(),
			Track:        user.TrackSlug(),
			StudyVersion: user.Version(),
			HasPassword:  user.HasPassword(),
			IsStaff:      user.IsStaff(),
			IsParent:     user.IsParent,
			CanReview:    can(permissions.QuestionsPublish),
			CanManage:    can(permissions.SyllabusEdit),
			CanExams:     can(permissions.ExamsManage),
			IsAdmin:      can(permissions.SettingsEdit),
			HasTwoFactor: user.HasTwoFactor(),
			Permissions:  access.Keys(permissions.Keys()),
			IsSuper:      access.Super,
			RoleNames:    names,
			OnlyTeaches:  access.OnlyTeaches() && can(permissions.ClassesTeach),
			Experiments:  experiments,
			ChatHome:     actions.ChatHome(r, user),
		}
		// Counted once the handler is done, because opening a page can mark its notifications read.
		props["auth"] = inertia.Lazy(func(ctx context.Context) (map[string]any, error) {
			var err error
			if me.Unread, err = actions.UnreadNotices(ctx, user); err != nil {
				return nil, err
			}
			if me.Inbox, err = actions.UnreadInbox(ctx, user.ID); err != nil {
				return nil, err
			}

			if me.Chats, err = actions.UnreadChats(ctx, user.ID); err != nil {
				return nil, err
			}

			return map[string]any{"user": me}, nil
		})

		if !strings.HasPrefix(r.URL.Path, "/admin") {
			props["aiState"] = inertia.Lazy(func(ctx context.Context) (string, error) { return actions.AIState(ctx, user.ID) })
			props["asksBirthDate"] = inertia.Lazy(func(ctx context.Context) (bool, error) { return actions.AsksBirthDate(ctx, user.ID) })
			props["keyServices"] = inertia.Lazy(actions.KeyServices)
			props["aiPending"] = inertia.Lazy(func(ctx context.Context) (int, error) { return actions.AIPendingCount(ctx, user.ID) })
		}

		if user.IsStaff() && strings.HasPrefix(r.URL.Path, "/admin") {
			props["alerts"] = inertia.Lazy(func(ctx context.Context) ([]actions.StaffAlert, error) {
				return actions.StaffAlerts(ctx, user, r.URL.RequestURI())
			})
		}
	}

	return props, nil
}
