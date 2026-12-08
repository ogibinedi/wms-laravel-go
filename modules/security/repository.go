package security

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

type BlockedIPRepository interface {
	List(ctx context.Context) ([]BlockedIP, error)
	FindActiveByIP(ctx context.Context, ip string, now time.Time) (BlockedIP, error)
	UpsertBlock(ctx context.Context, ip, reason, source string, expiresAt *time.Time, blockedBy *int64) (BlockedIP, error)
	IncrementHit(ctx context.Context, id int64) error
	DeleteByID(ctx context.Context, id int64) error
}

type EventRepository interface {
	Create(ctx context.Context, ev *SecurityEvent) error
	List(ctx context.Context, eventType, ip string, page pagination.Page) (*pagination.Paginator[SecurityEvent], error)
	CountRecentByIP(ctx context.Context, ip string, since time.Time, eventTypes ...string) (int, error)
}

type blockedIPRepository struct{}

func NewBlockedIPRepository() BlockedIPRepository {
	return blockedIPRepository{}
}

func (blockedIPRepository) List(ctx context.Context) ([]BlockedIP, error) {
	return model.Query[BlockedIP]().
		With("blocker").
		Latest("id").
		Get(ctx)
}

func (blockedIPRepository) FindActiveByIP(ctx context.Context, ip string, now time.Time) (BlockedIP, error) {
	return model.Query[BlockedIP]().
		WhereEq("ip_address", ip).
		WhereGroup(func(g *model.Builder[BlockedIP]) *model.Builder[BlockedIP] {
			return g.WhereNull("expires_at").OrWhereGt("expires_at", now)
		}).
		First(ctx)
}

func (blockedIPRepository) UpsertBlock(ctx context.Context, ip, reason, source string, expiresAt *time.Time, blockedBy *int64) (BlockedIP, error) {
	existing, err := model.Query[BlockedIP]().WhereEq("ip_address", ip).First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return BlockedIP{}, err
		}
		b := BlockedIP{
			IPAddress: ip,
			Reason:    reason,
			Source:    source,
			HitCount:  1,
			ExpiresAt: expiresAt,
			BlockedBy: blockedBy,
		}
		if err := model.Create(ctx, &b); err != nil {
			return BlockedIP{}, err
		}
		return b, nil
	}

	now := date.Now(ctx)
	if _, err := db.Table("blocked_ips").WhereEq("id", existing.ID).Update(ctx, db.Values{
		"reason":     reason,
		"source":     source,
		"expires_at": expiresAt,
		"blocked_by": blockedBy,
		"hit_count":  existing.HitCount + 1,
		"updated_at": now,
	}); err != nil {
		return BlockedIP{}, err
	}
	existing.Reason = reason
	existing.Source = source
	existing.ExpiresAt = expiresAt
	existing.BlockedBy = blockedBy
	existing.HitCount++
	existing.UpdatedAt = now
	return existing, nil
}

func (blockedIPRepository) IncrementHit(ctx context.Context, id int64) error {
	_, err := db.Exec(
		ctx,
		"UPDATE blocked_ips SET hit_count = hit_count + 1, updated_at = ? WHERE id = ?",
		date.Now(ctx),
		id,
	)
	return err
}

func (blockedIPRepository) DeleteByID(ctx context.Context, id int64) error {
	deleted, err := model.Query[BlockedIP]().WhereEq("id", id).Delete(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

type eventRepository struct{}

func NewEventRepository() EventRepository {
	return eventRepository{}
}

func (eventRepository) Create(ctx context.Context, ev *SecurityEvent) error {
	return model.Create(ctx, ev)
}

func (eventRepository) List(ctx context.Context, eventType, ip string, page pagination.Page) (*pagination.Paginator[SecurityEvent], error) {
	q := model.Query[SecurityEvent]().With("actor")

	if eventType = strings.ToUpper(strings.TrimSpace(eventType)); eventType != "" {
		q = q.WhereEq("event_type", eventType)
	}
	if ip = strings.TrimSpace(ip); ip != "" {
		q = q.WhereLike("ip_address", "%"+ip+"%", false)
	}

	return q.Latest("id").Paginate(ctx, page)
}

func (eventRepository) CountRecentByIP(ctx context.Context, ip string, since time.Time, eventTypes ...string) (int, error) {
	q := model.Query[SecurityEvent]().
		WhereEq("ip_address", ip).
		WhereGe("created_at", since)
	if len(eventTypes) > 0 {
		q = q.WhereIn("event_type", eventTypes)
	}
	return q.Count(ctx)
}
