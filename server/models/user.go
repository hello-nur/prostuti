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

// LegacyRole is the old single role kept in users.role so older app versions and the API keep working.
// It is derived from the user's named roles (see actions.SyncLegacyRole) and never edited on its own.
type LegacyRole string

const (
	StudentRole    LegacyRole = "student"
	Teacher        LegacyRole = "teacher"
	Reviewer       LegacyRole = "reviewer"
	ExamManager    LegacyRole = "exam_manager"
	ContentManager LegacyRole = "content_manager"
	Admin          LegacyRole = "admin"
)

const (
	TwoFactorInherit  = "inherit"
	TwoFactorRequired = "required"
	TwoFactorOptional = "optional"
)

var LegacyRoles = []LegacyRole{StudentRole, Teacher, Reviewer, ExamManager, ContentManager, Admin}

// StaffRoles are the legacy roles that open the admin panel.
var StaffRoles = LegacyRoles[1:]

func roleNames(roles []LegacyRole) []string {
	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = string(role)
	}

	return names
}

// RoleNames lists every role for an In rule.
func RoleNames() []string { return roleNames(LegacyRoles) }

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
	Role                   LegacyRole                 `json:"role" db:",default"`
	PhoneVerifiedAt        *time.Time                 `json:"phone_verified_at"`
	MustChangePassword     bool                       `json:"must_change_password"`
	LastLoginAt            *time.Time                 `json:"last_login_at"`
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"two_factor_confirmed_at"`
	TwoFactorPolicy        string                     `json:"-" db:",default"`
	BlockedAt              *time.Time                 `json:"blocked_at"`
	NoticesSeenAt          *time.Time                 `json:"-"`
	// IsParent marks an account a parent opened to follow a child, which needs no class or group.
	IsParent       bool `json:"-" db:",default"`
	ReviewerCredit bool `json:"reviewer_credit" db:",default"`
	// BornOn is the birth date they gave for a service that is only for people of 18 or older.
	BornOn *time.Time `json:"-"`
	// Language is bn or en, the one language this person reads the site in; nil follows the admin's default.
	Language *string `json:"-"`
	// Theme is auto, light or dark; nil follows the admin's default.
	Theme *string `json:"-"`
	// PanelColor is one of look.Colors; nil is Prostuti's green.
	PanelColor *string `json:"-"`
	// AvatarIcon names the drawn picture they picked, one of look.Avatars.
	AvatarIcon *string `json:"-"`
	// StudyVersion is bn or en, the version of the curriculum this student studies in.
	StudyVersion      string     `json:"-" db:",default"`
	DeleteRequestedAt *time.Time `json:"delete_requested_at"`
	// PremiumUntil is when their premium ends; nil or past is the free plan.
	PremiumUntil *time.Time `json:"-"`
	// TeacherProUntil is the same for a teacher's plan.
	TeacherProUntil *time.Time `json:"-"`
	// LastSeenAt is when they last opened anything, to the minute.
	LastSeenAt *time.Time `json:"-"`
	// ChatPresence shows the people they chat with when they are online or were last here, ChatReceipts shows when they
	// read a message, and ChatWrites lets friends, or the students of their classes, write to them.
	ChatPresence bool      `json:"-" db:",default"`
	ChatReceipts bool      `json:"-" db:",default"`
	ChatWrites   bool      `json:"-" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Student *Student `json:"student,omitzero" model:"has_one"`

	access *Access
}

// IsPremium reports whether the account has premium at that moment.
func (u *User) IsPremium(now time.Time) bool {
	return u.PremiumUntil != nil && u.PremiumUntil.After(now)
}

// IsPro reports whether a teacher has Teacher Pro at that moment.
func (u *User) IsPro(now time.Time) bool {
	return u.TeacherProUntil != nil && u.TeacherProUntil.After(now)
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

// IsStaff reports whether the user holds a role that opens the admin panel, from the legacy column that mirrors their roles.
func (u *User) IsStaff() bool {
	return u.Role != StudentRole && slices.Contains(LegacyRoles, u.Role)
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

// bankOnlyTracks are the admission groups whose question-bank sets leave out questions the AI wrote: the Arts units.
var bankOnlyTracks = []string{"du-b", "gst-arts"}

// BankOnly reports whether the student's group gets no AI-written questions from the question bank.
func (u *User) BankOnly() bool {
	return slices.Contains(bankOnlyTracks, u.TrackSlug())
}

// LevelSlug is the level of the student's group, or "".
func (u *User) LevelSlug() string {
	if u.Student == nil {
		return ""
	}

	return deref(u.Student.Level)
}

// HasEnglishVersion reports whether the user can study in the English version: in Class 1 to 12, or before they pick a
// group.
func (u *User) HasEnglishVersion() bool {
	level := u.LevelSlug()

	return level == "" || LevelHasEnglish(level)
}

// Version is the version of the curriculum the user studies in: Bangla unless they chose English and their group has it.
func (u *User) Version() string {
	if !u.HasEnglishVersion() {
		return BanglaVersion
	}

	return cmp.Or(u.StudyVersion, BanglaVersion)
}

// HasPassword reports whether the user can sign in with a password.
func (u *User) HasPassword() bool {
	return u.Password != nil && *u.Password != ""
}

func (u *User) HasTwoFactor() bool {
	return u.TwoFactorConfirmedAt != nil && u.TwoFactorSecret != nil
}

func (u *User) RequiresTwoFactor(global bool) bool {
	switch u.TwoFactorPolicy {
	case TwoFactorRequired:
		return true
	case TwoFactorOptional:
		return false
	default:
		return global
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
