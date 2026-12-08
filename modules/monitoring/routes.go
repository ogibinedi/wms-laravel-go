package monitoring

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleAdmin}}).Group(func(route *routing.Router) {
		route.Get("/monitoring/errors", h.Index).Name("monitoring.errors.index")
		route.Post("/monitoring/errors/{errorLog}/resolve", h.Resolve).Name("monitoring.errors.resolve")
		route.Delete("/monitoring/errors/resolved", h.ClearResolved).Name("monitoring.errors.clear_resolved")
		route.Post("/monitoring/cache/flush", h.FlushCache).Name("monitoring.cache.flush")
	})
}
