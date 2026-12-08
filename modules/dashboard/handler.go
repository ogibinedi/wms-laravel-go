package dashboard

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Handler struct {
	service func(context.Context) *Service
}

func NewHandler(resolve func(context.Context) *Service) *Handler {
	return &Handler{service: resolve}
}

func (h *Handler) Index(r *web.Request) *web.Response {
	overview, err := h.service(r).Overview(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"overview": overview,
	})
}
