package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
)

type Role string

const (
	Student  Role = "student"
	Teacher  Role = "teacher"
	Reviewer Role = "reviewer"
	Admin    Role = "admin"
)

var Roles = []Role{Student, Teacher, Reviewer, Admin}

type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	Provider        *social.Provider `json:"-"`
	ProviderID      *string          `json:"-"`
	Avatar          *string          `json:"avatar"`
	Role            Role             `json:"role" db:",default"`
	Level           *string          `json:"level"`
	Track           *string          `json:"track"`
	Institution     *string          `json:"institution"`
	District        *string          `json:"district"`
	APIToken        *string          `json:"-" db:"api_token"`
	BlockedAt       *time.Time       `json:"blocked_at"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsStaff() bool {
	return slices.Contains([]Role{Teacher, Reviewer, Admin}, u.Role)
}

func (u *User) CanReview() bool {
	return u.Role == Reviewer || u.Role == Admin
}

func (u *User) HasProfile() bool {
	return u.Track != nil && *u.Track != ""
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

func ManageSite() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin)
	}
}
