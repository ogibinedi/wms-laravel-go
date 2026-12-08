package monitoring

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

type ErrorLogRepository interface {
	RecordOrIncrement(ctx context.Context, entry *ErrorLog) error
	List(ctx context.Context, status, level, search string, page pagination.Page) (*pagination.Paginator[ErrorLog], error)
	Summary(ctx context.Context) (Summary, error)
	Resolve(ctx context.Context, id int64, actorID *int64, now time.Time) error
	ClearResolved(ctx context.Context) (int64, error)
}

type errorLogRepository struct{}

func NewErrorLogRepository() ErrorLogRepository {
	return errorLogRepository{}
}

func (errorLogRepository) RecordOrIncrement(ctx context.Context, entry *ErrorLog) error {
	existing, err := model.Query[ErrorLog]().
		WhereEq("fingerprint", entry.Fingerprint).
		WhereNull("resolved_at").
		First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}
		return model.Create(ctx, entry)
	}

	now := entry.LastSeenAt
	if now.IsZero() {
		now = date.Now(ctx)
	}

	_, err = db.Table("error_logs").
		WhereEq("id", existing.ID).
		Update(ctx, db.Values{
			"occurrences":  existing.Occurrences + 1,
			"last_seen_at": now,
			"updated_at":   now,
			"message":      entry.Message,
			"stack_trace":  entry.StackTrace,
			"request_id":   entry.RequestID,
			"ip_address":   entry.IPAddress,
			"user_id":      entry.UserID,
		})
	return err
}

func (errorLogRepository) List(ctx context.Context, status, level, search string, page pagination.Page) (*pagination.Paginator[ErrorLog], error) {
	q := model.Query[ErrorLog]().With("actor", "resolver")

	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "open":
		q = q.WhereNull("resolved_at")
	case "resolved":
		q = q.WhereNotNull("resolved_at")
	case "all":
	}

	if level = strings.ToLower(strings.TrimSpace(level)); level == LevelError || level == LevelPanic {
		q = q.WhereEq("level", level)
	}

	if search = strings.TrimSpace(search); search != "" {
		like := "%" + search + "%"
		q = q.WhereGroup(func(g *model.Builder[ErrorLog]) *model.Builder[ErrorLog] {
			return g.WhereLike("error_type", like, false).
				OrWhereLike("message", like, false).
				OrWhereLike("path", like, false).
				OrWhereLike("request_id", like, false)
		})
	}

	return q.Latest("last_seen_at").Latest("id").Paginate(ctx, page)
}

func (errorLogRepository) Summary(ctx context.Context) (Summary, error) {
	cutoff := date.Now(ctx).Add(-24 * time.Hour)
	return db.SelectOne[Summary](ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN resolved_at IS NULL THEN 1 ELSE 0 END), 0) AS open_count,
			COALESCE(SUM(CASE WHEN resolved_at IS NULL THEN occurrences ELSE 0 END), 0) AS total_occurrences,
			COALESCE(SUM(CASE WHEN resolved_at IS NULL AND level = ? THEN 1 ELSE 0 END), 0) AS panic_count,
			COALESCE(SUM(CASE WHEN resolved_at IS NULL AND last_seen_at >= ? THEN 1 ELSE 0 END), 0) AS recent_count
		FROM error_logs
	`, LevelPanic, cutoff)
}

func (errorLogRepository) Resolve(ctx context.Context, id int64, actorID *int64, now time.Time) error {
	affected, err := db.Table("error_logs").
		WhereEq("id", id).
		WhereNull("resolved_at").
		Update(ctx, db.Values{
			"resolved_at": now,
			"resolved_by": actorID,
			"updated_at":  now,
		})
	if err != nil {
		return err
	}
	if affected == 0 {
		exists, findErr := model.Query[ErrorLog]().WhereEq("id", id).Exists(ctx)
		if findErr != nil {
			return findErr
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

func (errorLogRepository) ClearResolved(ctx context.Context) (int64, error) {
	deleted, err := model.Query[ErrorLog]().WhereNotNull("resolved_at").Delete(ctx)
	return int64(deleted), err
}
