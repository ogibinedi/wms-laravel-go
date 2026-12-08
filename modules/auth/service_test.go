package auth_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
	"app/modules/auth"
)

type fakeUserRepo struct {
	nextID int64
	users  map[int64]models.User
}

func newFakeUserRepo(seed ...models.User) *fakeUserRepo {
	r := &fakeUserRepo{users: make(map[int64]models.User)}
	for _, u := range seed {
		if u.ID > r.nextID {
			r.nextID = u.ID
		}
		r.users[u.ID] = u
	}
	return r
}

func (f *fakeUserRepo) Search(context.Context, string, string, pagination.Page) (*pagination.Paginator[models.User], error) {
	return nil, nil
}
func (f *fakeUserRepo) Find(_ context.Context, id int64) (models.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return models.User{}, auth.ErrNotFound
}
func (f *fakeUserRepo) Create(_ context.Context, u *models.User) error {
	f.nextID++
	u.ID = f.nextID
	f.users[u.ID] = *u
	return nil
}
func (f *fakeUserRepo) Update(_ context.Context, u *models.User, v db.Values) error {
	if name, ok := v["name"].(string); ok {
		u.Name = name
	}
	if email, ok := v["email"].(string); ok {
		u.Email = email
	}
	if role, ok := v["role"].(string); ok {
		u.Role = role
	}
	if active, ok := v["is_active"].(bool); ok {
		u.IsActive = active
	}
	if pwd, ok := v["password"].(string); ok {
		u.Password = pwd
	}
	f.users[u.ID] = *u
	return nil
}
func (f *fakeUserRepo) CountActiveAdmins(context.Context) (int, error) {
	var count int
	for _, u := range f.users {
		if u.Role == models.RoleAdmin && u.IsActive {
			count++
		}
	}
	return count, nil
}

func TestUserCreationAndSelfAndLastAdminGuards(t *testing.T) {
	ctx := context.Background()
	admin := models.User{
		ID:       1,
		Name:     "Admin Utama",
		Email:    "admin@wms.test",
		Role:     models.RoleAdmin,
		IsActive: true,
		Password: "secret",
	}
	repo := newFakeUserRepo(admin)
	svc := auth.NewServiceWithHasher(repo, func(_ context.Context, pwd string) (string, error) {
		return "hashed:" + pwd, nil
	})

	// Invalid role rejected.
	if _, err := svc.CreateUser(ctx, auth.CreateUserInput{
		Name:     "Bad",
		Email:    "bad@wms.test",
		Role:     "superhero",
		Password: "password123",
		IsActive: true,
	}); !errors.Is(err, auth.ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	// Self deactivation / self demotion rejected.
	if err := svc.UpdateUser(ctx, 1, &admin, auth.UpdateUserInput{
		Name:     admin.Name,
		Email:    admin.Email,
		Role:     models.RoleInbound,
		IsActive: true,
	}); !errors.Is(err, auth.ErrCannotDeactivateSelf) {
		t.Fatalf("expected ErrCannotDeactivateSelf on role demotion, got %v", err)
	}
	if _, err := svc.ToggleActive(ctx, 1, &admin); !errors.Is(err, auth.ErrCannotDeactivateSelf) {
		t.Fatalf("expected ErrCannotDeactivateSelf on toggle, got %v", err)
	}

	// Other actor cannot deactivate last active admin either.
	if _, err := svc.ToggleActive(ctx, 99, &admin); !errors.Is(err, auth.ErrLastActiveAdmin) {
		t.Fatalf("expected ErrLastActiveAdmin, got %v", err)
	}

	// Add second admin -> now other actor may deactivate first admin cleanly.
	_, err := svc.CreateUser(ctx, auth.CreateUserInput{
		Name:     "Admin Kedua",
		Email:    "ADMIN2@WMS.TEST",
		Role:     models.RoleAdmin,
		Password: "password123",
		IsActive: true,
	})
	if err != nil {
		t.Fatalf("create second admin: %v", err)
	}

	next, err := svc.ToggleActive(ctx, 2, &admin)
	if err != nil || next {
		t.Fatalf("expected admin 1 deactivated cleanly, got next=%v err=%v", next, err)
	}
}
