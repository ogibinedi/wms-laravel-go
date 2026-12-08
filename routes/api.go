package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/buildinfo"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("api-public"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"app":      buildinfo.Version,
		"commit":   buildinfo.Commit,
		"built_at": buildinfo.BuildTime,
		"laravel":  laravel.Version,
	})
}
