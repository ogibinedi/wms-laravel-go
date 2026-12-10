package bootstrap

import (
	"context"
	"errors"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/modules/security"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			waf := security.IPBlockAndWAF{
				Resolve: func(ctx context.Context) *security.Service {
					return services.From(ctx).Security
				},
			}
			m.Global.Append(security.HardenedHeaders{}, security.BodyLimit{MaxBytes: 1 << 20, UploadMaxBytes: 5 << 20})
			m.Web.Prepend(waf)
			m.API.Prepend(waf)

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Views: resources.Views,

		Errors: web.Errors{
			Report: reportError,
			Render: renderError,
		},

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func reportError(ctx context.Context, err error) {
	defer func() {
		_ = recover()
	}()

	if err == nil {
		return
	}
	svcs := services.From(ctx)
	if svcs == nil || svcs.Monitoring == nil {
		return
	}
	svcs.Monitoring.RecordError(ctx, err)
}

func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "Sesi kamu sudah kedaluwarsa. Muat ulang halaman lalu coba lagi.")
	}

	return nil
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	var authProp map[string]any
	if user != nil {
		authProp = map[string]any{
			"user": user,
			"can":  user.Permissions(),
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   authProp,
	}, nil
}
