package security

import (
	"context"
	"errors"
	"net/http"
	"strconv"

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
	eventType := q.Get("event_type")
	ip := q.Get("ip")
	svc := h.service(r)

	blocks, err := svc.ListBlockedIPs(r)
	if err != nil {
		return web.Fail(err)
	}
	events, err := svc.ListEvents(r, eventType, ip, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Security/Index", inertia.Props{
		"blocks":     blocks,
		"events":     events.WithQueryString(),
		"eventTypes": AllEventTypes,
		"filters": map[string]any{
			"event_type": eventType,
			"ip":         ip,
		},
	})
}

func (h *Handler) Block(r *web.Request) *web.Response {
	var form BlockIPForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	b, err := h.service(r).BlockIP(r, BlockIPInput{
		IPAddress:       form.IPAddress,
		Reason:          form.Reason,
		Source:          SourceManual,
		DurationMinutes: form.DurationMinutes,
		BlockedBy:       models.ActorID(r),
	})
	if err != nil {
		if errors.Is(err, ErrInvalidIP) {
			return web.Invalid("ip_address", "Alamat IP tidak valid.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "IP "+b.IPAddress+" berhasil diblokir.")

	return web.RedirectRoute("security.index")
}

func (h *Handler) Unblock(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("block"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := h.service(r).UnblockIP(r, id); err != nil {
		if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Blokir IP berhasil dicabut.")

	return web.RedirectRoute("security.index").WithStatus(http.StatusSeeOther)
}
