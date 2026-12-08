package catalog

import (
	"context"

	"go.laravel.com/routing"

	"app/models"
	"app/policies"
)

func RegisterWeb(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Get("/products", h.Index).Name("products.index")

	route.Middleware(policies.RequireRoles{Roles: []string{models.RoleInbound}}).Group(func(route *routing.Router) {
		route.Get("/products/create", h.Create).Name("products.create")
		route.Post("/products", h.Store).Name("products.store")
		route.Get("/products/{product}/edit", h.Edit).Name("products.edit")
		route.Put("/products/{product}", h.Update).Name("products.update")
		route.Patch("/products/{product}", h.Update)
		route.Delete("/products/{product}", h.Destroy).Name("products.destroy")
		route.Post("/products/{product}/restore", h.Restore).Name("products.restore")
		route.Delete("/products/{product}/force", h.ForceDestroy).Name("products.force_destroy")
		route.Post("/products/{product}/image", h.StoreImage).Name("products.image.store")
		route.Delete("/products/{product}/image", h.DestroyImage).Name("products.image.destroy")
		route.Post("/products/{product}/barcodes", h.StoreBarcode).Name("products.barcodes.store")
		route.Patch("/products/{product}/barcodes/{barcode}/primary", h.SetPrimaryBarcode).Name("products.barcodes.primary")
		route.Delete("/products/{product}/barcodes/{barcode}", h.DestroyBarcode).Name("products.barcodes.destroy")
	})

	route.Get("/products/{product}", h.Show).Name("products.show")
	route.Get("/products/{product}/image", h.ShowImage).Name("products.image")
}

func RegisterAPI(route *routing.Router, resolve func(context.Context) *Service) {
	h := NewHandler(resolve)

	route.Get("/barcodes/lookup", h.LookupBarcode).Name("api.barcodes.lookup")
}
