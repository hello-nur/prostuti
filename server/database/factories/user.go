package factories

import (
	"context"

	"go.laravel.com/factory"

	"app/actions"
	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           new(fake.Unique().Email()),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
		TwoFactorPolicy: models.TwoFactorInherit,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// StudentProfile is the study details of a student who picked SSC science.
var StudentProfile = factory.New(func(*factory.Faker) models.Student {
	return models.Student{Level: new("ssc"), Track: new("ssc-science")}
}).For("user", User)

// Student is a student user with their StudentProfile loaded.
var Student = User.HasOne("student", StudentProfile)

// Staff is a staff member with role. Staff have no Student row unless a test adds one.
func Staff(role models.LegacyRole) *factory.Factory[models.User] {
	return User.State(func(_ *factory.Faker, user *models.User) {
		user.Role = role
	})
}

// SuperAdmin is an admin who also holds the Super admin role, like the owner.
var SuperAdmin = Staff(models.Admin).AfterCreating(func(ctx context.Context, user *models.User) error {
	return actions.GrantOwner(ctx, user)
})

// WithRole is a user who holds the named role, limited to scope, besides the Student role every account starts with.
func WithRole(slug string, scope models.Scope) *factory.Factory[models.User] {
	return User.AfterCreating(func(ctx context.Context, user *models.User) error {
		return actions.AssignRole(ctx, user, slug, scope)
	})
}
