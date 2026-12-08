package security

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleAdmin}}).Group(func(route *routing.Router) {
		route.Get("/security", h.Index).Name("security.index")
		route.Post("/security/block-ip", h.Block).Name("security.block_ip")
		route.Delete("/security/block-ip/{block}", h.Unblock).Name("security.unblock_ip")
	})
}
