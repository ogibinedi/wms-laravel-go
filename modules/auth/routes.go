package auth

import (
	"context"

	laravelAuth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterGuestWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(laravelAuth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", h.LoginPage).Name("login")
		route.Post("/login", h.Login).Name("login.store")
	})
}

func RegisterAuthWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Post("/logout", h.Logout).Name("logout")

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleAdmin}}).Group(func(route *routing.Router) {
		route.Get("/users", h.UsersIndex).Name("users.index")
		route.Get("/users/create", h.UsersCreate).Name("users.create")
		route.Post("/users", h.UsersStore).Name("users.store")
		route.Get("/users/{user}/edit", h.UsersEdit).Name("users.edit")
		route.Put("/users/{user}", h.UsersUpdate).Name("users.update")
		route.Patch("/users/{user}", h.UsersUpdate)
		route.Post("/users/{user}/toggle-active", h.UsersToggleActive).Name("users.toggle_active")
	})
}
