package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	laravelAuth "go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

type Handler struct {
	service func(context.Context) *Service
}

func NewHandler(resolve func(context.Context) *Service) *Handler {
	return &Handler{service: resolve}
}

func (h *Handler) LoginPage(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func (h *Handler) Login(r *web.Request) *web.Response {
	var form LoginForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			if svc := h.resolveService(r); svc != nil {
				svc.RecordLoginStrike(r, r.IP(), "LOGIN_THROTTLED", r.URL.Path, r.UserAgent(), "Login rate limit exceeded for "+form.Email)
			}
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan login. Silakan coba beberapa saat lagi."))
		}
		return web.Fail(err)
	}

	if err := laravelAuth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		if svc := h.resolveService(r); svc != nil {
			svc.RecordLoginStrike(r, r.IP(), "LOGIN_FAILED", r.URL.Path, r.UserAgent(), "Failed login attempt for "+form.Email)
		}
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return laravelAuth.RedirectIntendedRoute("dashboard")
}

func (h *Handler) Logout(r *web.Request) *web.Response {
	if err := laravelAuth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

func (h *Handler) UsersIndex(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	role := q.Get("role")

	list, err := h.service(r).ListUsers(r, search, role, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{
		"users": list.WithQueryString(),
		"roles": models.AllRoles,
		"filters": map[string]any{
			"search": search,
			"role":   role,
		},
	})
}

func (h *Handler) UsersCreate(r *web.Request) *web.Response {
	return inertia.Render("Users/Form", inertia.Props{
		"user":  nil,
		"roles": models.AllRoles,
	})
}

func (h *Handler) UsersStore(r *web.Request) *web.Response {
	var form CreateUserForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	u, err := h.service(r).CreateUser(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Akun "+u.Name+" ("+u.Role+") berhasil dibuat.")

	return web.RedirectRoute("users.index")
}

func (h *Handler) UsersEdit(r *web.Request) *web.Response {
	target, res := h.findUser(r)
	if res != nil {
		return res
	}

	return inertia.Render("Users/Form", inertia.Props{
		"user":  target,
		"roles": models.AllRoles,
	})
}

func (h *Handler) UsersUpdate(r *web.Request) *web.Response {
	target, res := h.findUser(r)
	if res != nil {
		return res
	}

	form := UpdateUserForm{ignoreID: target.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	if err := h.service(r).UpdateUser(r, actor.ID, &target, form.input()); err != nil {
		switch {
		case errors.Is(err, ErrCannotDeactivateSelf):
			inertia.Flash(r, "error", "Anda tidak dapat menonaktifkan atau menurunkan role akun Anda sendiri.")
		case errors.Is(err, ErrLastActiveAdmin):
			inertia.Flash(r, "error", "Minimal harus ada 1 admin aktif tersisa di sistem.")
		default:
			return web.Fail(err)
		}
		return web.RedirectRoute("users.edit", "user", target.ID).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Data akun "+target.Name+" berhasil diperbarui.")

	return web.RedirectRoute("users.index")
}

func (h *Handler) UsersToggleActive(r *web.Request) *web.Response {
	target, res := h.findUser(r)
	if res != nil {
		return res
	}

	actor := models.CurrentUser(r)
	nextActive, err := h.service(r).ToggleActive(r, actor.ID, &target)
	if err != nil {
		switch {
		case errors.Is(err, ErrCannotDeactivateSelf):
			inertia.Flash(r, "error", "Anda tidak dapat menonaktifkan akun Anda sendiri.")
		case errors.Is(err, ErrLastActiveAdmin):
			inertia.Flash(r, "error", "Minimal harus ada 1 admin aktif tersisa.")
		default:
			return web.Fail(err)
		}
		return web.RedirectRoute("users.index").WithStatus(http.StatusSeeOther)
	}

	stateLabel := "diaktifkan"
	if !nextActive {
		stateLabel = "dinonaktifkan"
	}
	inertia.Flash(r, "success", "Akun "+target.Name+" berhasil "+stateLabel+".")

	return web.RedirectRoute("users.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) resolveService(ctx context.Context) *Service {
	if h.service == nil {
		return nil
	}
	return h.service(ctx)
}

func (h *Handler) findUser(r *web.Request) (models.User, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		return models.User{}, web.Abort(http.StatusNotFound)
	}

	u, err := h.service(r).FindUser(r, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
			return models.User{}, web.Abort(http.StatusNotFound)
		}
		return models.User{}, web.Fail(err)
	}
	return u, nil
}
