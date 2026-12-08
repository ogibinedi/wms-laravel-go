package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/pagination"

	"app/models"
)

const PerPage = 15

var (
	ErrNotFound             = errors.New("user not found")
	ErrCannotDeactivateSelf = errors.New("cannot deactivate or demote currently signed-in admin")
	ErrLastActiveAdmin      = errors.New("cannot deactivate or demote the last active admin")
	ErrInvalidRole          = errors.New("invalid role")
)

type CreateUserInput struct {
	Name     string
	Email    string
	Role     string
	Password string
	IsActive bool
}

type UpdateUserInput struct {
	Name     string
	Email    string
	Role     string
	Password string
	IsActive bool
}

type SecurityRecorder interface {
	RecordLoginStrike(ctx context.Context, ip, eventType, path, ua, detail string)
}

type Service struct {
	users    UserRepository
	hash     func(ctx context.Context, password string) (string, error)
	security SecurityRecorder
}

func NewService(users UserRepository) *Service {
	return &Service{
		users: users,
		hash:  hash.Make,
	}
}

func (s *Service) WithSecurityRecorder(rec SecurityRecorder) *Service {
	s.security = rec
	return s
}

func (s *Service) RecordLoginStrike(ctx context.Context, ip, eventType, path, ua, detail string) {
	if s != nil && s.security != nil {
		s.security.RecordLoginStrike(ctx, ip, eventType, path, ua, detail)
	}
}

func NewServiceWithHasher(users UserRepository, fn func(ctx context.Context, password string) (string, error)) *Service {
	if fn == nil {
		fn = hash.Make
	}
	return &Service{
		users: users,
		hash:  fn,
	}
}

func (s *Service) ListUsers(ctx context.Context, search, role string, page pagination.Page) (*pagination.Paginator[models.User], error) {
	return s.users.Search(ctx, search, role, page)
}

func (s *Service) FindUser(ctx context.Context, id int64) (models.User, error) {
	return s.users.Find(ctx, id)
}

func (s *Service) CreateUser(ctx context.Context, in CreateUserInput) (models.User, error) {
	role := normalizeRole(in.Role)
	if !slices.Contains(models.AllRoles, role) {
		return models.User{}, ErrInvalidRole
	}

	hashed, err := s.hash(ctx, in.Password)
	if err != nil {
		return models.User{}, err
	}

	now := time.Now().UTC()
	u := models.User{
		Name:            strings.TrimSpace(in.Name),
		Email:           strings.ToLower(strings.TrimSpace(in.Email)),
		Role:            role,
		IsActive:        in.IsActive,
		EmailVerifiedAt: &now,
		Password:        hashed,
	}
	if err := s.users.Create(ctx, &u); err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (s *Service) UpdateUser(ctx context.Context, actorID int64, target *models.User, in UpdateUserInput) error {
	role := normalizeRole(in.Role)
	if !slices.Contains(models.AllRoles, role) {
		return ErrInvalidRole
	}

	if actorID == target.ID && (!in.IsActive || role != models.RoleAdmin) {
		return ErrCannotDeactivateSelf
	}

	if target.Role == models.RoleAdmin && target.IsActive && (role != models.RoleAdmin || !in.IsActive) {
		count, err := s.users.CountActiveAdmins(ctx)
		if err != nil {
			return err
		}
		if count <= 1 {
			return ErrLastActiveAdmin
		}
	}

	values := db.Values{
		"name":      strings.TrimSpace(in.Name),
		"email":     strings.ToLower(strings.TrimSpace(in.Email)),
		"role":      role,
		"is_active": in.IsActive,
	}

	if pwd := in.Password; pwd != "" {
		hashed, err := s.hash(ctx, pwd)
		if err != nil {
			return err
		}
		values["password"] = hashed
	}

	return s.users.Update(ctx, target, values)
}

func (s *Service) ToggleActive(ctx context.Context, actorID int64, target *models.User) (bool, error) {
	if actorID == target.ID && target.IsActive {
		return target.IsActive, ErrCannotDeactivateSelf
	}

	if target.Role == models.RoleAdmin && target.IsActive {
		count, err := s.users.CountActiveAdmins(ctx)
		if err != nil {
			return target.IsActive, err
		}
		if count <= 1 {
			return target.IsActive, ErrLastActiveAdmin
		}
	}

	next := !target.IsActive
	if err := s.users.Update(ctx, target, db.Values{"is_active": next}); err != nil {
		return target.IsActive, err
	}
	return next, nil
}

func normalizeRole(r string) string {
	return strings.ToLower(strings.TrimSpace(r))
}
