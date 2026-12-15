package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users keeps blocked accounts out of the application and loads each user's Student row with them.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().With("student").WhereNull("blocked_at").Find(ctx, id)

	return auth.Found(&user, err)
}

// FindForLogin finds staff by email for the password form. Students sign in with Google or a texted code.
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().
		With("student").
		WhereNull("blocked_at").
		WhereNe("role", StudentRole).
		Where("email", "=", email).
		First(ctx)

	return auth.Found(&user, err)
}
