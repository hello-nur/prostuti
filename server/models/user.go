package models

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type Role string

const (
	StudentRole    Role = "student"
	Teacher        Role = "teacher"
	Reviewer       Role = "reviewer"
	ExamManager    Role = "exam_manager"
	ContentManager Role = "content_manager"
	Admin          Role = "admin"
)

var Roles = []Role{StudentRole, Teacher, Reviewer, ExamManager, ContentManager, Admin}

// StaffRoles are the roles that open the admin panel.
var StaffRoles = Roles[1:]

func roleNames(roles []Role) []string {
	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = string(role)
	}

	return names
}

// RoleNames lists every role for an In rule.
func RoleNames() []string { return roleNames(Roles) }

// StaffRoleNames lists the staff roles for an In rule.
func StaffRoleNames() []string { return roleNames(StaffRoles) }

type User struct {
	ID                     int64                      `json:"id"`
	Name                   string                     `json:"name"`
	Email                  *string                    `json:"email"`
	EmailVerifiedAt        *time.Time                 `json:"email_verified_at"`
	Phone                  *string                    `json:"phone"`
	Password               *string                    `json:"-"`
	RememberToken          *string                    `json:"-"`
	Provider               *social.Provider           `json:"-"`
	ProviderID             *string                    `json:"-"`
	Avatar                 *string                    `json:"avatar"`
	Role                   Role                       `json:"role" db:",default"`
	PhoneVerifiedAt        *time.Time                 `json:"phone_verified_at"`
	MustChangePassword     bool                       `json:"must_change_password"`
	LastLoginAt            *time.Time                 `json:"last_login_at"`
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"two_factor_confirmed_at"`
	BlockedAt              *time.Time                 `json:"blocked_at"`
	NoticesSeenAt          *time.Time                 `json:"-"`
	CreatedAt              time.Time                  `json:"created_at"`
	UpdatedAt              time.Time                  `json:"updated_at"`

	Student *Student `json:"student,omitzero" model:"has_one"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: deref(u.Email)}
}

// Contact is how staff pages name a user who may have only an email or only a phone.
func (u *User) Contact() string {
	return cmp.Or(deref(u.Email), deref(u.Phone))
}

func (u *User) IsStaff() bool {
	return u.Role != StudentRole && slices.Contains(Roles, u.Role)
}

func (u *User) CanReview() bool {
	return slices.Contains([]Role{Reviewer, ContentManager, Admin}, u.Role)
}

func (u *User) CanManageContent() bool {
	return u.Role == ContentManager || u.Role == Admin
}

// CanManageExams covers exams, results and notices: the exam manager's job in the plan.
func (u *User) CanManageExams() bool {
	return u.Role == ExamManager || u.Role == Admin
}

// HasProfile reports whether the user picked a class or exam group, which every study page depends on.
func (u *User) HasProfile() bool {
	return u.TrackSlug() != ""
}

// TrackSlug is the student's group, or "" when they have not picked one or their Student row is not loaded.
func (u *User) TrackSlug() string {
	if u.Student == nil {
		return ""
	}

	return deref(u.Student.Track)
}

// LevelSlug is the level of the student's group, or "".
func (u *User) LevelSlug() string {
	if u.Student == nil {
		return ""
	}

	return deref(u.Student.Level)
}

// HasPassword reports whether the user can sign in with a password.
func (u *User) HasPassword() bool {
	return u.Password != nil && *u.Password != ""
}

func (u *User) HasTwoFactor() bool {
	return u.TwoFactorConfirmedAt != nil && u.TwoFactorSecret != nil
}

func AccessAdmin() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsStaff())
	}
}

func ReviewQuestions() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanReview())
	}
}

func ManageContent() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanManageContent())
	}
}

func ManageExams() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanManageExams())
	}
}

func ManageSite() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
