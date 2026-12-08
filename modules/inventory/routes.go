package inventory

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Get("/inventory", h.Index).Name("inventory.index")
	route.Get("/inventory/movements", h.Movements).Name("inventory.movements")
	route.Get("/locations", h.LocationsIndex).Name("locations.index")

	route.Middleware(policies.RequireRoles{
		Roles: []string{models.RoleInbound, models.RolePicker, models.RolePacker},
	}).Group(func(route *routing.Router) {
		route.Post("/inventory/adjust", h.Adjust).Name("inventory.adjust")
		route.Post("/inventory/transfer", h.Transfer).Name("inventory.transfer")

		route.Get("/locations/create", h.LocationsCreate).Name("locations.create")
		route.Post("/locations", h.LocationsStore).Name("locations.store")
		route.Get("/locations/{location}/edit", h.LocationsEdit).Name("locations.edit")
		route.Put("/locations/{location}", h.LocationsUpdate).Name("locations.update")
		route.Patch("/locations/{location}", h.LocationsUpdate)
		route.Delete("/locations/{location}", h.LocationsDestroy).Name("locations.destroy")
		route.Post("/locations/{location}/restore", h.LocationsRestore).Name("locations.restore")
		route.Delete("/locations/{location}/force", h.LocationsForceDestroy).Name("locations.force_destroy")
	})
}
