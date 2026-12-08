package auth

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type CreateUserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Role     string `json:"role" transform:"lowercase"`
	Password string `json:"password"`
	IsActive bool   `json:"is_active"`
}

func (f *CreateUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(128)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), rule.Unique("users", "email")),
		rule.Field(&f.Role, rule.Required, rule.In(models.AllRoles...)),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

func (f *CreateUserForm) input() CreateUserInput {
	return CreateUserInput{
		Name:     f.Name,
		Email:    f.Email,
		Role:     f.Role,
		Password: f.Password,
		IsActive: f.IsActive,
	}
}

type UpdateUserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Role     string `json:"role" transform:"lowercase"`
	Password string `json:"password"`
	IsActive bool   `json:"is_active"`

	ignoreID int64
}

func (f *UpdateUserForm) Rules() validation.Rules {
	uniqueEmail := rule.Unique("users", "email")
	if f.ignoreID != 0 {
		uniqueEmail = uniqueEmail.Ignore(f.ignoreID)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(128)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(190), uniqueEmail),
		rule.Field(&f.Role, rule.Required, rule.In(models.AllRoles...)),
		rule.Field(&f.Password, rule.When(f.Password != "", rule.Min(8))),
	)
}

func (f *UpdateUserForm) input() UpdateUserInput {
	return UpdateUserInput{
		Name:     f.Name,
		Email:    f.Email,
		Role:     f.Role,
		Password: f.Password,
		IsActive: f.IsActive,
	}
}
