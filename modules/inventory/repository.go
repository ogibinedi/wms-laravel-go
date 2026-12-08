package inventory

import (
	"context"
	"math/rand/v2"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

type LocationRepository interface {
	shared.SoftDeletableRepository[Location]
	Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Location], error)
	ListActive(ctx context.Context) ([]Location, error)
	FindByCode(ctx context.Context, code string) (Location, error)
}

type BalanceRepository interface {
	List(ctx context.Context, search string, locationID int64, lowStockOnly bool, page pagination.Page) (*pagination.Paginator[Balance], error)
	EnsureRow(ctx context.Context, productID, locationID int64) error
	LockOrCreate(ctx context.Context, productID, locationID int64) (Balance, error)
	SaveBalance(ctx context.Context, b *Balance) error
	SyncProductStock(ctx context.Context, productID int64) error
	Summary(ctx context.Context) (Summary, error)
	HasStock(ctx context.Context, locationID int64) (bool, error)
}

type MovementRepository interface {
	List(ctx context.Context, search string, locationID int64, movementType string, page pagination.Page) (*pagination.Paginator[Movement], error)
	FindByIdempotencyKey(ctx context.Context, key string) (Movement, error)
	Create(ctx context.Context, m *Movement) error
}

type ProductLookupRepository interface {
	ListActiveProducts(ctx context.Context) ([]ProductRef, error)
	ProductExists(ctx context.Context, productID int64) (bool, error)
}

type locationRepository struct {
	shared.SoftDeleteBase[Location]
}

func NewLocationRepository() LocationRepository {
	return locationRepository{
		SoftDeleteBase: shared.SoftDeleteBase[Location]{
			Base: shared.Base[Location]{DefaultOrder: "id"},
		},
	}
}

func (r locationRepository) Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Location], error) {
	var scopes []shared.Scope[Location]
	if trashed {
		scopes = append(scopes, shared.OnlyDeleted[Location], func(q *model.Builder[Location]) *model.Builder[Location] {
			return q.Latest("deleted_at")
		})
	} else {
		scopes = append(scopes, shared.NotDeleted[Location])
	}

	if term = strings.TrimSpace(term); term != "" {
		pattern := "%" + term + "%"
		scopes = append(scopes, func(q *model.Builder[Location]) *model.Builder[Location] {
			return q.WhereGroup(func(g *model.Builder[Location]) *model.Builder[Location] {
				return g.WhereLike("code", pattern, false).
					OrWhereLike("name", pattern, false).
					OrWhereLike("zone", pattern, false)
			})
		})
	}

	return r.Paginate(ctx, page, scopes...)
}

func (locationRepository) ListActive(ctx context.Context) ([]Location, error) {
	return model.Query[Location]().
		Scope(shared.NotDeleted[Location]).
		WhereEq("is_active", true).
		OrderBy("code").
		Get(ctx)
}

func (locationRepository) FindByCode(ctx context.Context, code string) (Location, error) {
	return model.Query[Location]().
		Scope(shared.NotDeleted[Location]).
		WhereEq("code", code).
		First(ctx)
}

type balanceRepository struct{}

func NewBalanceRepository() BalanceRepository {
	return balanceRepository{}
}

func (balanceRepository) List(ctx context.Context, search string, locationID int64, lowStockOnly bool, page pagination.Page) (*pagination.Paginator[Balance], error) {
	q := model.Query[Balance]().
		With("product", "location").
		WhereHas("product", shared.NotDeleted[ProductRef]).
		WhereHas("location", shared.NotDeleted[Location])

	if locationID > 0 {
		q = q.WhereEq("location_id", locationID)
	}
	if lowStockOnly {
		q = q.WhereRaw("(on_hand - reserved) < ?", 10)
	}
	if term := strings.TrimSpace(search); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[Balance]) *model.Builder[Balance] {
			return g.WhereHas("product", func(pq *model.Builder[ProductRef]) *model.Builder[ProductRef] {
				return pq.WhereLike("name", pattern, false).OrWhereLike("sku", pattern, false)
			}).OrWhereHas("location", func(lq *model.Builder[Location]) *model.Builder[Location] {
				return lq.WhereLike("code", pattern, false).OrWhereLike("name", pattern, false)
			})
		})
	}

	return q.Latest("updated_at").Latest("id").Paginate(ctx, page)
}

func (balanceRepository) EnsureRow(ctx context.Context, productID, locationID int64) error {
	var err error
	const maxAttempts = 15

	for attempt := range maxAttempts {
		var exists bool
		exists, err = model.Query[Balance]().
			WhereEq("product_id", productID).
			WhereEq("location_id", locationID).
			Exists(ctx)
		if err == nil && exists {
			return nil
		}
		if err == nil {
			now := date.Now(ctx)
			_, err = db.Table("inventory_balances").InsertOrIgnore(ctx, db.Values{
				"product_id":  productID,
				"location_id": locationID,
				"on_hand":     0,
				"reserved":    0,
				"created_at":  now,
				"updated_at":  now,
			})
			if err == nil {
				return nil
			}
		}

		if !shared.IsRetryableTxError(err) || attempt+1 == maxAttempts {
			return err
		}

		backoff := time.Duration(2+rand.IntN(9)) * time.Millisecond
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}

	return err
}

func (r balanceRepository) LockOrCreate(ctx context.Context, productID, locationID int64) (Balance, error) {
	q := model.Query[Balance]().
		WhereEq("product_id", productID).
		WhereEq("location_id", locationID).
		LockForUpdate()

	b, err := q.First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return b, err
	}

	if err := r.EnsureRow(ctx, productID, locationID); err != nil {
		return Balance{}, err
	}

	return q.First(ctx)
}

func (balanceRepository) SaveBalance(ctx context.Context, b *Balance) error {
	_, err := db.Table("inventory_balances").
		WhereEq("id", b.ID).
		Update(ctx, db.Values{
			"on_hand":    b.OnHand,
			"reserved":   b.Reserved,
			"updated_at": date.Now(ctx),
		})
	return err
}

func (balanceRepository) SyncProductStock(ctx context.Context, productID int64) error {
	_, err := db.Exec(
		ctx,
		"UPDATE products SET stock = (SELECT COALESCE(SUM(on_hand), 0) FROM inventory_balances WHERE product_id = ?) WHERE id = ?",
		productID,
		productID,
	)
	return err
}

func (balanceRepository) Summary(ctx context.Context) (Summary, error) {
	return db.SelectOne[Summary](ctx, `
		SELECT
			COALESCE(SUM(b.on_hand), 0) AS total_on_hand,
			COALESCE(SUM(b.reserved), 0) AS total_reserved,
			COALESCE(SUM(b.on_hand - b.reserved), 0) AS total_available,
			COALESCE(SUM(CASE WHEN (b.on_hand - b.reserved) < 10 THEN 1 ELSE 0 END), 0) AS low_stock_count,
			(SELECT COUNT(*) FROM locations WHERE deleted_at IS NULL AND is_active = 1) AS location_count
		FROM inventory_balances b
		INNER JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
		INNER JOIN locations l ON l.id = b.location_id AND l.deleted_at IS NULL
	`)
}

func (balanceRepository) HasStock(ctx context.Context, locationID int64) (bool, error) {
	return model.Query[Balance]().
		WhereEq("location_id", locationID).
		WhereGroup(func(g *model.Builder[Balance]) *model.Builder[Balance] {
			return g.WhereGt("on_hand", 0).OrWhereGt("reserved", 0)
		}).
		Exists(ctx)
}

type movementRepository struct {
	shared.Base[Movement]
}

func NewMovementRepository() MovementRepository {
	return movementRepository{shared.Base[Movement]{DefaultOrder: "id"}}
}

func (movementRepository) List(ctx context.Context, search string, locationID int64, movementType string, page pagination.Page) (*pagination.Paginator[Movement], error) {
	q := model.Query[Movement]().With("product", "location", "performer")

	if locationID > 0 {
		q = q.WhereEq("location_id", locationID)
	}
	if movementType = strings.ToUpper(strings.TrimSpace(movementType)); movementType != "" {
		q = q.WhereEq("movement_type", movementType)
	}
	if term := strings.TrimSpace(search); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[Movement]) *model.Builder[Movement] {
			return g.WhereLike("note", pattern, false).
				OrWhereHas("product", func(pq *model.Builder[ProductRef]) *model.Builder[ProductRef] {
					return pq.WhereLike("name", pattern, false).OrWhereLike("sku", pattern, false)
				}).
				OrWhereHas("location", func(lq *model.Builder[Location]) *model.Builder[Location] {
					return lq.WhereLike("code", pattern, false)
				})
		})
	}

	return q.Latest("id").Paginate(ctx, page)
}

func (movementRepository) FindByIdempotencyKey(ctx context.Context, key string) (Movement, error) {
	return model.Query[Movement]().WhereEq("idempotency_key", key).First(ctx)
}

type productLookupRepository struct{}

func NewProductLookupRepository() ProductLookupRepository {
	return productLookupRepository{}
}

func (productLookupRepository) ListActiveProducts(ctx context.Context) ([]ProductRef, error) {
	return model.Query[ProductRef]().
		Scope(shared.NotDeleted[ProductRef]).
		OrderBy("name").
		Get(ctx)
}

func (productLookupRepository) ProductExists(ctx context.Context, productID int64) (bool, error) {
	return model.Query[ProductRef]().
		WhereEq("id", productID).
		Scope(shared.NotDeleted[ProductRef]).
		Exists(ctx)
}
