package policies

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

func HasAnyRole(roles ...string) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.HasRole(roles...) {
			return nil
		}
		return auth.Deny("Anda tidak memiliki hak akses untuk tindakan ini.")
	}
}

func ManageUsers() auth.Ability[models.User] {
	return HasAnyRole(models.RoleAdmin)
}

func ManageCatalog() auth.Ability[models.User] {
	return HasAnyRole(models.RoleInbound)
}

func ManageInventory() auth.Ability[models.User] {
	return HasAnyRole(models.RoleInbound, models.RolePicker, models.RolePacker)
}

func ManageInbound() auth.Ability[models.User] {
	return HasAnyRole(models.RoleInbound)
}

func ManageOutbound() auth.Ability[models.User] {
	return HasAnyRole(models.RolePicker, models.RolePacker)
}

func PickOutbound() auth.Ability[models.User] {
	return HasAnyRole(models.RolePicker)
}

func PackOutbound() auth.Ability[models.User] {
	return HasAnyRole(models.RolePacker)
}

func ManageShipping() auth.Ability[models.User] {
	return HasAnyRole(models.RoleShipping)
}

// RequireRoles enforces role-based access at the route or route-group level.
type RequireRoles struct {
	Roles []string
}

func (m RequireRoles) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, HasAnyRole(m.Roles...)); err != nil {
		u := models.OptionalUser(r)
		var uid int64
		var role string
		if u != nil {
			uid = u.ID
			role = u.Role
		}
		slog.WarnContext(r, "rbac access denied",
			"ip", r.IP(),
			"path", r.URL.Path,
			"user_id", uid,
			"role", role,
			"required_roles", m.Roles,
		)
		return web.Fail(err)
	}
	return next(r)
}
