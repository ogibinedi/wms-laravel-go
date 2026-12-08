package routes

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authmod "app/modules/auth"
	"app/modules/catalog"
	"app/modules/dashboard"
	"app/modules/inbound"
	"app/modules/inventory"
	"app/modules/monitoring"
	"app/modules/outbound"
	"app/modules/security"
	"app/modules/shipping"
	"app/services"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(middleware.ThrottlePerMinute(30).WithBucket("guest-auth")).Group(func(route *routing.Router) {
		authmod.RegisterGuestWeb(route, func(ctx context.Context) *authmod.Service {
			return services.From(ctx).Auth
		})
	})

	route.Middleware(
		auth.Authenticate{},
		middleware.ThrottlePerMinute(180).WithBucket("web-global"),
	).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.RedirectRoute("dashboard")
		})

		authmod.RegisterAuthWeb(route, func(ctx context.Context) *authmod.Service {
			return services.From(ctx).Auth
		})

		security.RegisterWeb(route, func(ctx context.Context) *security.Service {
			return services.From(ctx).Security
		})

		monitoring.RegisterWeb(route, func(ctx context.Context) *monitoring.Service {
			return services.From(ctx).Monitoring
		})

		dashboard.RegisterWeb(route, func(ctx context.Context) *dashboard.Service {
			return services.From(ctx).Dashboard
		})

		catalog.RegisterWeb(route, func(ctx context.Context) *catalog.Service {
			return services.From(ctx).Catalog
		})

		inventory.RegisterWeb(route, func(ctx context.Context) *inventory.Service {
			return services.From(ctx).Inventory
		})

		inbound.RegisterWeb(route, func(ctx context.Context) *inbound.Service {
			return services.From(ctx).Inbound
		})

		outbound.RegisterWeb(route, func(ctx context.Context) *outbound.Service {
			return services.From(ctx).Outbound
		})

		shipping.RegisterWeb(route, func(ctx context.Context) *shipping.Service {
			return services.From(ctx).Shipping
		})

		route.Prefix("/api").
			Middleware(middleware.ThrottlePerMinute(120).WithBucket("api-scan")).
			Group(func(route *routing.Router) {
				catalog.RegisterAPI(route, func(ctx context.Context) *catalog.Service {
					return services.From(ctx).Catalog
				})

				inbound.RegisterAPI(route, func(ctx context.Context) *inbound.Service {
					return services.From(ctx).Inbound
				})

				outbound.RegisterAPI(route, func(ctx context.Context) *outbound.Service {
					return services.From(ctx).Outbound
				})
			})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
