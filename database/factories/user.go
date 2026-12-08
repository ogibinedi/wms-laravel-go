package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		Role:            models.RoleAdmin,
		IsActive:        true,
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func WithRole(role string) func(*factory.Faker, *models.User) {
	return func(_ *factory.Faker, user *models.User) {
		user.Role = role
	}
}

func Inactive(_ *factory.Faker, user *models.User) {
	user.IsActive = false
}
