package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        new(fake.Password()),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// Student is a user who has picked SSC science.
func Student(_ *factory.Faker, user *models.User) {
	user.Role = models.Student
	user.Level = new("ssc")
	user.Track = new("ssc-science")
}

func StaffRole(role models.Role) func(*factory.Faker, *models.User) {
	return func(f *factory.Faker, user *models.User) {
		Student(f, user)
		user.Role = role
	}
}
