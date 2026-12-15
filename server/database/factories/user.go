package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           new(fake.Unique().Email()),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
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
func Staff(role models.Role) *factory.Factory[models.User] {
	return User.State(func(_ *factory.Faker, user *models.User) {
		user.Role = role
	})
}
