package auth

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type UserRepository interface {
	Search(ctx context.Context, term, role string, page pagination.Page) (*pagination.Paginator[models.User], error)
	Find(ctx context.Context, id int64) (models.User, error)
	Create(ctx context.Context, u *models.User) error
	Update(ctx context.Context, u *models.User, values db.Values) error
	CountActiveAdmins(ctx context.Context) (int, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return userRepository{}
}

func (userRepository) Search(ctx context.Context, term, role string, page pagination.Page) (*pagination.Paginator[models.User], error) {
	q := model.Query[models.User]()

	if role = strings.ToLower(strings.TrimSpace(role)); role != "" {
		q = q.WhereEq("role", role)
	}
	if term = strings.TrimSpace(term); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[models.User]) *model.Builder[models.User] {
			return g.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false)
		})
	}

	return q.OrderByDesc("is_active").OrderBy("name").Paginate(ctx, page)
}

func (userRepository) Find(ctx context.Context, id int64) (models.User, error) {
	return model.Query[models.User]().Find(ctx, id)
}

func (userRepository) Create(ctx context.Context, u *models.User) error {
	return model.Create(ctx, u)
}

func (userRepository) Update(ctx context.Context, u *models.User, values db.Values) error {
	return model.Update(ctx, u, values)
}

func (userRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	return model.Query[models.User]().
		WhereEq("role", models.RoleAdmin).
		WhereEq("is_active", true).
		Count(ctx)
}
