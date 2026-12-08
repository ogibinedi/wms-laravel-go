package dashboard

import (
	"context"

	"go.laravel.com/routing"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Get("/dashboard", h.Index).Name("dashboard")
}
