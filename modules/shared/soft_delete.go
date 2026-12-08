package shared

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func NotDeleted[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.WhereNull("deleted_at")
}

func OnlyDeleted[T any](q *model.Builder[T]) *model.Builder[T] {
	return q.WhereNotNull("deleted_at")
}

type SoftDeletableRepository[T any] interface {
	Repository[T]
	FindTrashed(ctx context.Context, id int64) (T, error)
	Restore(ctx context.Context, m *T) error
	ForceDelete(ctx context.Context, m *T) error
	CountTrashed(ctx context.Context) (int, error)
}

// SoftDeleteBase keeps active queries scoped to deleted_at IS NULL while
// exposing Trash lookup, Restore, and ForceDelete for any model with DeletedAt.
type SoftDeleteBase[T any] struct {
	Base[T]
}

func (SoftDeleteBase[T]) Find(ctx context.Context, id int64) (T, error) {
	return model.Query[T]().Scope(NotDeleted[T]).Find(ctx, id)
}

func (SoftDeleteBase[T]) FindTrashed(ctx context.Context, id int64) (T, error) {
	return model.Query[T]().Scope(OnlyDeleted[T]).Find(ctx, id)
}

func (SoftDeleteBase[T]) Delete(ctx context.Context, m *T) error {
	return model.Update(ctx, m, db.Values{"deleted_at": date.Now(ctx)})
}

func (SoftDeleteBase[T]) Restore(ctx context.Context, m *T) error {
	return model.Update(ctx, m, db.Values{"deleted_at": nil})
}

func (SoftDeleteBase[T]) ForceDelete(ctx context.Context, m *T) error {
	return model.Delete(ctx, m)
}

func (SoftDeleteBase[T]) CountTrashed(ctx context.Context) (int, error) {
	return model.Query[T]().Scope(OnlyDeleted[T]).Count(ctx)
}
