// Package shared provides DRY primitives shared across modular monolith domains.
package shared

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

type Scope[T any] func(*model.Builder[T]) *model.Builder[T]

// Repository is the CRUD contract shared by every aggregate.
type Repository[T any] interface {
	Paginate(ctx context.Context, page pagination.Page, scopes ...Scope[T]) (*pagination.Paginator[T], error)
	Find(ctx context.Context, id int64) (T, error)
	Create(ctx context.Context, m *T) error
	Update(ctx context.Context, m *T, values db.Values) error
	Delete(ctx context.Context, m *T) error
}

// Base implements Repository on top of the framework ORM. Embed it in a
// concrete repository so each aggregate only adds its own queries.
type Base[T any] struct {
	// DefaultOrder is applied when listing, so pagination stays deterministic.
	DefaultOrder string
}

func (b Base[T]) Query(scopes ...Scope[T]) *model.Builder[T] {
	q := model.Query[T]()
	for _, scope := range scopes {
		q = q.Scope(scope)
	}

	return q
}

func (b Base[T]) Paginate(ctx context.Context, page pagination.Page, scopes ...Scope[T]) (*pagination.Paginator[T], error) {
	q := b.Query(scopes...)
	if b.DefaultOrder != "" {
		q = q.Latest(b.DefaultOrder)
	}

	return q.Paginate(ctx, page)
}

func (Base[T]) Find(ctx context.Context, id int64) (T, error) {
	return model.Find[T](ctx, id)
}

func (Base[T]) Create(ctx context.Context, m *T) error {
	return model.Create(ctx, m)
}

func (Base[T]) Update(ctx context.Context, m *T, values db.Values) error {
	return model.Update(ctx, m, values)
}

func (Base[T]) Delete(ctx context.Context, m *T) error {
	return model.Delete(ctx, m)
}
