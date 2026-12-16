package models

import (
	"context"
	"strings"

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

// FindForLogin finds a user by their phone in +880 form, or else by email. Password resets and email links use it too.
func (Users) FindForLogin(ctx context.Context, login string) (*User, error) {
	column := "email"
	if strings.HasPrefix(login, "+") {
		column = "phone"
	}
	user, err := model.Query[User]().
		With("student").
		WhereNull("blocked_at").
		Where(column, "=", login).
		First(ctx)

	return auth.Found(&user, err)
}
