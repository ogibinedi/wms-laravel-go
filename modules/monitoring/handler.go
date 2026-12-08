package monitoring

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type Handler struct {
	service func(context.Context) *Service
}

func NewHandler(resolve func(context.Context) *Service) *Handler {
	return &Handler{service: resolve}
}

func (h *Handler) Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	status := q.Get("status")
	if status == "" {
		status = "open"
	}
	level := q.Get("level")
	search := q.Get("search")

	svc := h.service(r)

	summary, err := svc.Summary(r)
	if err != nil {
		return web.Fail(err)
	}

	errorLogs, err := svc.ListErrors(r, status, level, search, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	logFile, logLines, err := svc.TailDailyLogs(80)
	if err != nil {
		logLines = []string{"Gagal membaca file log: " + err.Error()}
	}

	cfg := config.From(r)
	channels := make([]string, 0, len(cfg.Log.Channels))
	for _, ch := range cfg.Log.Channels {
		channels = append(channels, ch.Name)
	}

	return inertia.Render("Monitoring/Errors", inertia.Props{
		"summary":  summary,
		"errors":   errorLogs.WithQueryString(),
		"logFile":  logFile,
		"logLines": logLines,
		"filters": map[string]any{
			"status": status,
			"level":  level,
			"search": search,
		},
		"runtime": map[string]any{
			"cache_store": cfg.Cache.Store,
			"log_channel": strings.Join(channels, ", "),
			"app_env":     cfg.App.Env,
		},
	})
}

func (h *Handler) Resolve(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("errorLog"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := h.service(r).ResolveError(r, id, models.ActorID(r)); err != nil {
		if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Catatan error ditandai selesai.")

	return web.RedirectRoute("monitoring.errors.index")
}

func (h *Handler) ClearResolved(r *web.Request) *web.Response {
	deleted, err := h.service(r).ClearResolved(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", strconv.FormatInt(deleted, 10)+" log error selesai berhasil dibersihkan.")

	return web.RedirectRoute("monitoring.errors.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) FlushCache(r *web.Request) *web.Response {
	if err := h.service(r).FlushCache(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Cache aplikasi berhasil dibersihkan.")

	return web.RedirectRoute("monitoring.errors.index")
}
