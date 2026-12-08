package shipping

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleShipping}}).Group(func(route *routing.Router) {
		route.Resource("couriers", routing.Resource{
			Index:   h.CouriersIndex,
			Create:  h.CouriersCreate,
			Store:   h.CouriersStore,
			Edit:    h.CouriersEdit,
			Update:  h.CouriersUpdate,
			Destroy: h.CouriersDestroy,
		})
		route.Post("/couriers/{courier}/restore", h.CouriersRestore).Name("couriers.restore")
		route.Delete("/couriers/{courier}/force", h.CouriersForceDestroy).Name("couriers.force_destroy")

		route.Get("/shipping", h.Index).Name("shipping.index")
		route.Get("/shipping/create", h.Create).Name("shipping.create")
		route.Post("/shipping", h.Store).Name("shipping.store")
		route.Get("/shipping/{shipment}", h.Show).Name("shipping.show")
		route.Put("/shipping/{shipment}", h.Update).Name("shipping.update")
		route.Post("/shipping/{shipment}/dispatch", h.Dispatch).Name("shipping.dispatch")
		route.Post("/shipping/{shipment}/deliver", h.Deliver).Name("shipping.deliver")
		route.Post("/shipping/{shipment}/cancel", h.Cancel).Name("shipping.cancel")
		route.Get("/shipping/{shipment}/pod", h.ShowPod).Name("shipping.pod.show")
		route.Post("/shipping/{shipment}/pod", h.StorePod).Name("shipping.pod.store")
		route.Delete("/shipping/{shipment}/pod", h.DestroyPod).Name("shipping.pod.destroy")
	})
}
