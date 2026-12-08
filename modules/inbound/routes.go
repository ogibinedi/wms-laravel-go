package inbound

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleInbound}}).Group(func(route *routing.Router) {
		route.Resource("suppliers", routing.Resource{
			Index:   h.SuppliersIndex,
			Create:  h.SuppliersCreate,
			Store:   h.SuppliersStore,
			Edit:    h.SuppliersEdit,
			Update:  h.SuppliersUpdate,
			Destroy: h.SuppliersDestroy,
		})
		route.Post("/suppliers/{supplier}/restore", h.SuppliersRestore).Name("suppliers.restore")
		route.Delete("/suppliers/{supplier}/force", h.SuppliersForceDestroy).Name("suppliers.force_destroy")

		route.Get("/inbound", h.Index).Name("inbound.index")
		route.Get("/inbound/create", h.Create).Name("inbound.create")
		route.Post("/inbound", h.Store).Name("inbound.store")
		route.Get("/inbound/{receipt}", h.Show).Name("inbound.show")
		route.Post("/inbound/{receipt}/items", h.SaveItem).Name("inbound.items.store")
		route.Delete("/inbound/{receipt}/items/{item}", h.DestroyItem).Name("inbound.items.destroy")
		route.Post("/inbound/{receipt}/complete", h.Complete).Name("inbound.complete")
		route.Post("/inbound/{receipt}/cancel", h.Cancel).Name("inbound.cancel")
	})
}

func RegisterAPI(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Post("/inbound/{receipt}/scan", h.Scan).
		Middleware(policies.RequireRoles{Roles: []string{models.RoleInbound}}).
		Name("api.inbound.scan")
}
