package commands

import (
	"context"
	"errors"
	"flag"
	"net/mail"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// CreateAdmin creates the first admin, or makes an existing account an admin with a new password,
// so a new server needs neither Google keys nor database edits to get into the admin panel.
type CreateAdmin struct {
	name  string
	email string
}

func (*CreateAdmin) Name() string { return "admin:create" }
func (*CreateAdmin) Description() string {
	return "Create an admin who signs in with email and password"
}

func (a *CreateAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.name, "name", "", "The admin's `name`")
	flags.StringVar(&a.email, "email", "", "The admin's `email` address")
}

func (a *CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(a.email))
	if email == "" {
		answer, err := c.Ask(ctx, "Email address", console.Required(), console.Validate(validEmail))
		if err != nil {
			return err
		}
		email = strings.ToLower(strings.TrimSpace(answer))
	} else if err := validEmail(email); err != nil {
		return err
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	exists := err == nil
	if err != nil && !db.IsNotFound(err) {
		return err
	}

	name := strings.TrimSpace(a.name)
	if name == "" && !exists {
		if name, err = c.Ask(ctx, "Name", console.Required()); err != nil {
			return err
		}
	}

	password, err := c.Secret(ctx, "Password (at least 10 characters)", console.Required(), console.Validate(validPassword))
	if err != nil {
		return err
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	if exists {
		values := db.Values{"role": models.Admin, "password": hashed, "must_change_password": false, "blocked_at": nil}
		if user.EmailVerifiedAt == nil {
			values["email_verified_at"] = now
		}
		if name != "" {
			values["name"] = name
		}
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}
		if err := actions.GrantOwner(ctx, &user); err != nil {
			return err
		}
		c.Successf("%s is now an admin (Super admin). Sign in at /staff/login.", email)
		return nil
	}

	user = models.User{Name: name, Email: &email, EmailVerifiedAt: &now, Password: &hashed, Role: models.Admin}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	if err := actions.GrantOwner(ctx, &user); err != nil {
		return err
	}
	c.Successf("Admin %s created. They are a Super admin: sign in at /staff/login.", email)

	return nil
}

func validEmail(email string) error {
	if _, err := mail.ParseAddress(email); err != nil || !strings.Contains(email, "@") {
		return errors.New("enter an email address, such as you@example.com")
	}

	return nil
}

func validPassword(password string) error {
	switch {
	case len(password) < 10:
		return errors.New("use at least 10 characters")
	case len(password) > 72:
		return errors.New("use at most 72 bytes")
	}

	return nil
}
