package outbound

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(policies.RequireRoles{
		Roles: []string{models.RolePicker, models.RolePacker},
	}).Group(func(route *routing.Router) {
		route.Get("/outbound", h.Index).Name("outbound.index")
		route.Get("/outbound/create", h.Create).Name("outbound.create")
		route.Post("/outbound", h.Store).Name("outbound.store")
		route.Get("/outbound/{order}", h.Show).Name("outbound.show")
		route.Post("/outbound/{order}/items", h.SaveItem).Name("outbound.items.store")
		route.Delete("/outbound/{order}/items/{item}", h.DestroyItem).Name("outbound.items.destroy")
		route.Post("/outbound/{order}/reserve", h.Reserve).Name("outbound.reserve")
		route.Post("/outbound/{order}/cancel", h.Cancel).Name("outbound.cancel")
	})

	route.Post("/outbound/{order}/start-picking", h.StartPicking).
		Middleware(policies.RequireRoles{Roles: []string{models.RolePicker}}).
		Name("outbound.start_picking")
	route.Post("/outbound/{order}/complete-picking", h.CompletePicking).
		Middleware(policies.RequireRoles{Roles: []string{models.RolePicker}}).
		Name("outbound.complete_picking")
	route.Post("/outbound/{order}/complete-packing", h.CompletePacking).
		Middleware(policies.RequireRoles{Roles: []string{models.RolePacker}}).
		Name("outbound.complete_packing")
}

func RegisterAPI(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Post("/outbound/{order}/scan-pick", h.ScanPick).
		Middleware(policies.RequireRoles{Roles: []string{models.RolePicker}}).
		Name("api.outbound.scan_pick")
	route.Post("/outbound/{order}/scan-pack", h.ScanPack).
		Middleware(policies.RequireRoles{Roles: []string{models.RolePacker}}).
		Name("api.outbound.scan_pack")
}
