package admintickets

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/permissions"
	"app/settings"
)

// study is what the reporter studies and how they are getting on, for staff who may see them.
type study struct {
	LevelEn    *string `json:"level_en" db:"level_en"`
	LevelBn    *string `json:"level_bn" db:"level_bn"`
	TrackEn    *string `json:"track_en" db:"track_en"`
	TrackBn    *string `json:"track_bn" db:"track_bn"`
	School     *string `json:"school" db:"school"`
	District   *string `json:"district" db:"district"`
	TargetExam *string `json:"target_exam" db:"target_exam"`
	Tests      int     `json:"tests" db:"tests"`
	XP         int     `json:"xp" db:"xp"`
	Streak     int     `json:"streak" db:"-"`
	Version    string  `json:"version" db:"-"`
	Current    int     `json:"-" db:"current"`
	Freezes    int     `json:"-" db:"freezes"`
	// OwnAIKey names the AI keys they saved, never the keys: "", "Groq", "Gemini" or both.
	OwnAIKey    string     `json:"own_ai_key" db:"own_ai_key"`
	LastStudied *time.Time `json:"last_studied" db:"last_active_on"`
}

type otherReport struct {
	ID        int64               `json:"id"`
	Message   string              `json:"message"`
	Status    models.TicketStatus `json:"status"`
	CreatedAt time.Time           `json:"created_at" db:"created_at"`
}

// reporter is the profile of the person behind a report, so staff can answer without looking them up elsewhere.
type reporter struct {
	ID            int64         `json:"id"`
	Name          string        `json:"name"`
	Email         *string       `json:"email"`
	EmailVerified bool          `json:"email_verified"`
	Phone         *string       `json:"phone"`
	PhoneVerified bool          `json:"phone_verified"`
	Avatar        *string       `json:"avatar"`
	AvatarIcon    *string       `json:"avatar_icon"`
	Roles         []string      `json:"roles"`
	IsParent      bool          `json:"is_parent"`
	Blocked       bool          `json:"blocked"`
	JoinedAt      time.Time     `json:"joined_at"`
	LastLoginAt   *time.Time    `json:"last_login_at"`
	Reports       int           `json:"reports"`
	Others        []otherReport `json:"others"`
	// Study is nil for someone who does not study, and for a student outside the staff member's scope.
	Study *study `json:"study"`
	// CanOpen says whether the staff member may open the account under Users.
	CanOpen bool `json:"can_open"`
}

// reporterOf is nil for a visitor, who has no account.
func reporterOf(r *web.Request, ticket *models.SupportTicket) (*reporter, error) {
	if ticket.UserID == nil {
		return nil, nil
	}
	u, err := model.Query[models.User]().With("student").Find(r, *ticket.UserID)
	if err != nil {
		return nil, err
	}
	access, err := u.Access(r)
	if err != nil {
		return nil, err
	}
	p := reporter{
		ID: u.ID, Name: u.Name, Email: u.Email, EmailVerified: u.EmailVerifiedAt != nil, Phone: u.Phone, PhoneVerified: u.PhoneVerifiedAt != nil,
		Avatar: u.Avatar, AvatarIcon: u.AvatarIcon, IsParent: u.IsParent, Blocked: u.BlockedAt != nil, JoinedAt: u.CreatedAt, LastLoginAt: u.LastLoginAt,
		Roles: []string{},
	}
	for _, g := range access.Grants {
		p.Roles = append(p.Roles, g.Name)
	}

	mine := model.Query[models.SupportTicket]().WhereEq("user_id", u.ID)
	if p.Reports, err = mine.Count(r); err != nil {
		return nil, err
	}
	p.Others, err = db.Select[otherReport](r, `select id, message, status, created_at from support_tickets
		where user_id = ? and id <> ? order by id desc limit 5`, u.ID, ticket.ID)
	if err != nil {
		return nil, err
	}

	me, err := models.CurrentUser(r).Access(r)
	if err != nil {
		return nil, err
	}
	if u.Role != models.StudentRole {
		p.CanOpen = me.Can(permissions.StaffManage, models.Anywhere)

		return &p, nil
	}
	scopes, everywhere := me.Scopes(permissions.StudentsView)
	if !everywhere && len(scopes) == 0 {
		return &p, nil
	}
	p.CanOpen, err = actions.InStudentScope(model.Query[models.User]().WhereEq("id", u.ID), "id", scopes, everywhere).Exists(r)
	if err != nil || !p.CanOpen || u.Student == nil {
		return &p, err
	}
	p.Study, err = studyOf(r, &u)

	return &p, err
}

func studyOf(r *web.Request, u *models.User) (*study, error) {
	s, err := db.SelectOne[study](r, `select l.name_en as level_en, l.name_bn as level_bn, t.name_en as track_en, t.name_bn as track_bn,
			coalesce(sc.name_en, s.institution) as school, s.district, s.target_exam,
			cast((select count(*) from attempts a where a.user_id = s.user_id and a.submitted_at is not null) as integer) as tests,
			cast(coalesce((select sum(points) from xp_events x where x.user_id = s.user_id), 0) as integer) as xp,
			coalesce((select concat_ws(', ', case when k.groq_key is not null then 'Groq' end, case when k.gemini_key is not null then 'Gemini' end,
				case when k.claude_key is not null then 'Claude' end)
				from ai_keys k where k.user_id = s.user_id), '') as own_ai_key,
			coalesce(st.current, 0) as current, coalesce(st.freezes, 0) as freezes, st.last_active_on
		from students s
		left join levels l on l.slug = s.level
		left join tracks t on t.slug = s.track and t.level_id = l.id
		left join schools sc on sc.id = s.school_id
		left join streaks st on st.user_id = s.user_id
		where s.user_id = ?`, u.ID)
	if err != nil {
		return nil, err
	}
	own, err := model.Query[models.AddedAIKey]().WhereEq("user_id", u.ID).OrderBy("id").Pluck[string](r, "service")
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Get(r)
	if err != nil {
		return nil, err
	}
	names := strings.Split(s.OwnAIKey, ", ")
	for _, key := range own {
		if service, found := cfg.FindAI(key); found {
			names = append(names, service.Title)
		}
	}
	s.OwnAIKey = strings.TrimPrefix(strings.Join(names, ", "), ", ")
	s.Version = u.Version()
	s.Streak = actions.LiveStreak(models.Streak{Current: s.Current, LastActiveOn: s.LastStudied, Freezes: s.Freezes}, actions.Today(r)).Current

	return &s, nil
}
