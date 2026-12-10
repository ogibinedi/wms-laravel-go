package models

import (
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	RoleAdmin    = "admin"
	RoleInbound  = "inbound"
	RolePicker   = "picker"
	RolePacker   = "packer"
	RoleShipping = "shipping"
)

var AllRoles = []string{
	RoleAdmin,
	RoleInbound,
	RolePicker,
	RolePacker,
	RoleShipping,
}

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            string     `json:"role" db:",default"`
	IsActive        bool       `json:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin
}

func (u *User) HasRole(roles ...string) bool {
	if u == nil {
		return false
	}
	if u.Role == RoleAdmin {
		return true
	}
	return slices.Contains(roles, u.Role)
}

func (u *User) Permissions() map[string]bool {
	return map[string]bool{
		"manage_users":     u.HasRole(RoleAdmin),
		"manage_catalog":   u.HasRole(RoleInbound),
		"manage_inventory": u.HasRole(RoleInbound, RolePicker, RolePacker),
		"manage_inbound":   u.HasRole(RoleInbound),
		"manage_outbound":  u.HasRole(RolePicker, RolePacker),
		"pick_outbound":    u.HasRole(RolePicker),
		"pack_outbound":    u.HasRole(RolePacker),
		"manage_shipping":  u.HasRole(RoleShipping),
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// OptionalUser safely reads the authenticated user and returns nil when ctx
// carries no auth guard (e.g. CLI seeders, unit tests, or concurrency jobs).
func OptionalUser(ctx context.Context) (user *User) {
	defer func() {
		if recover() != nil {
			user = nil
		}
	}()
	return auth.User[User](ctx)
}

func ActorID(ctx context.Context) *int64 {
	u := OptionalUser(ctx)
	if u == nil || u.ID <= 0 {
		return nil
	}
	id := u.ID
	return &id
}

// Users restricts session lookups and login attempts to active accounts.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	u, err := model.Query[User]().
		WhereEq("is_active", true).
		Find(ctx, id)
	return auth.Found(&u, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	u, err := model.Query[User]().
		WhereEq("is_active", true).
		WhereEq("email", email).
		First(ctx)
	return auth.Found(&u, err)
}
