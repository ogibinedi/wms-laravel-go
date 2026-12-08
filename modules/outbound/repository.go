package outbound

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

type OrderRepository interface {
	List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[OutboundOrder], error)
	FindWithDetails(ctx context.Context, id int64) (OutboundOrder, error)
	LockByID(ctx context.Context, id int64) (OutboundOrder, error)
	Create(ctx context.Context, o *OutboundOrder) error
	TransitionOptimistic(ctx context.Context, id int64, expectedStatus, nextStatus string, expectedVersion int64, extra db.Values) (bool, error)
	UpsertItem(ctx context.Context, orderID, productID, locationID, orderedQty int64) (OutboundItem, error)
	ListItemsSorted(ctx context.Context, orderID int64) ([]OutboundItem, error)
	UpdateItemProgress(ctx context.Context, itemID, pickedQty, packedQty int64, lastCode *string) error
	DeleteItem(ctx context.Context, orderID, itemID int64) error
	FindScanByScanID(ctx context.Context, scanID string) (OutboundScan, error)
	CreateScan(ctx context.Context, s *OutboundScan) error
	ListRecentScans(ctx context.Context, orderID int64, limit int) ([]OutboundScan, error)
}

type ReferenceRepository interface {
	ListActiveProducts(ctx context.Context) ([]ProductRef, error)
	ListActiveLocations(ctx context.Context) ([]LocationRef, error)
	ProductExists(ctx context.Context, productID int64) (bool, error)
	LocationExists(ctx context.Context, locationID int64) (bool, error)
	ListAvailableBalances(ctx context.Context) ([]AvailableBalance, error)
}

type orderRepository struct{}

func NewOrderRepository() OrderRepository {
	return orderRepository{}
}

func (orderRepository) List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[OutboundOrder], error) {
	q := model.Query[OutboundOrder]().With("items")

	if status = strings.ToUpper(strings.TrimSpace(status)); status != "" {
		q = q.WhereEq("status", status)
	}
	if term := strings.TrimSpace(search); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[OutboundOrder]) *model.Builder[OutboundOrder] {
			return g.WhereLike("order_number", pattern, false).
				OrWhereLike("customer_name", pattern, false).
				OrWhereLike("note", pattern, false)
		})
	}

	return q.Latest("id").Paginate(ctx, page)
}

func (orderRepository) FindWithDetails(ctx context.Context, id int64) (OutboundOrder, error) {
	return model.Query[OutboundOrder]().
		With("items", "items.product", "items.location").
		Find(ctx, id)
}

func (orderRepository) LockByID(ctx context.Context, id int64) (OutboundOrder, error) {
	return model.Query[OutboundOrder]().
		WhereEq("id", id).
		LockForUpdate().
		First(ctx)
}

func (orderRepository) Create(ctx context.Context, o *OutboundOrder) error {
	return model.Create(ctx, o)
}

func (orderRepository) TransitionOptimistic(
	ctx context.Context,
	id int64,
	expectedStatus, nextStatus string,
	expectedVersion int64,
	extra db.Values,
) (bool, error) {
	values := db.Values{
		"status":     nextStatus,
		"version":    expectedVersion + 1,
		"updated_at": date.Now(ctx),
	}
	for k, v := range extra {
		values[k] = v
	}

	affected, err := db.Table("outbound_orders").
		WhereEq("id", id).
		WhereEq("status", expectedStatus).
		WhereEq("version", expectedVersion).
		Update(ctx, values)
	return affected > 0, err
}

func (orderRepository) UpsertItem(ctx context.Context, orderID, productID, locationID, orderedQty int64) (OutboundItem, error) {
	q := model.Query[OutboundItem]().
		WhereEq("outbound_order_id", orderID).
		WhereEq("product_id", productID).
		WhereEq("location_id", locationID).
		LockForUpdate()

	item, err := q.First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return OutboundItem{}, err
		}

		created := OutboundItem{
			OutboundOrderID: orderID,
			ProductID:       productID,
			LocationID:      locationID,
			OrderedQty:      orderedQty,
		}
		if err := model.Create(ctx, &created); err != nil {
			return OutboundItem{}, err
		}
		return created, nil
	}

	now := date.Now(ctx)
	if _, err := db.Table("outbound_items").WhereEq("id", item.ID).Update(ctx, db.Values{
		"ordered_qty": orderedQty,
		"updated_at":  now,
	}); err != nil {
		return OutboundItem{}, err
	}
	item.OrderedQty = orderedQty
	item.UpdatedAt = now
	return item, nil
}

func (orderRepository) ListItemsSorted(ctx context.Context, orderID int64) ([]OutboundItem, error) {
	return model.Query[OutboundItem]().
		WhereEq("outbound_order_id", orderID).
		OrderBy("product_id").
		OrderBy("location_id").
		OrderBy("id").
		Get(ctx)
}

func (orderRepository) UpdateItemProgress(ctx context.Context, itemID, pickedQty, packedQty int64, lastCode *string) error {
	values := db.Values{
		"picked_qty": pickedQty,
		"packed_qty": packedQty,
		"updated_at": date.Now(ctx),
	}
	if lastCode != nil {
		values["last_scanned_code"] = *lastCode
	}
	_, err := db.Table("outbound_items").
		WhereEq("id", itemID).
		Update(ctx, values)
	return err
}

func (orderRepository) DeleteItem(ctx context.Context, orderID, itemID int64) error {
	deleted, err := model.Query[OutboundItem]().
		WhereEq("outbound_order_id", orderID).
		WhereEq("id", itemID).
		Delete(ctx)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

func (orderRepository) FindScanByScanID(ctx context.Context, scanID string) (OutboundScan, error) {
	return model.Query[OutboundScan]().
		WhereEq("scan_id", scanID).
		First(ctx)
}

func (orderRepository) CreateScan(ctx context.Context, s *OutboundScan) error {
	return model.Create(ctx, s)
}

func (orderRepository) ListRecentScans(ctx context.Context, orderID int64, limit int) ([]OutboundScan, error) {
	return model.Query[OutboundScan]().
		With("product", "location").
		WhereEq("outbound_order_id", orderID).
		Latest("id").
		Limit(limit).
		Get(ctx)
}

type referenceRepository struct{}

func NewReferenceRepository() ReferenceRepository {
	return referenceRepository{}
}

func (referenceRepository) ListActiveProducts(ctx context.Context) ([]ProductRef, error) {
	return model.Query[ProductRef]().
		Scope(shared.NotDeleted[ProductRef]).
		OrderBy("name").
		Get(ctx)
}

func (referenceRepository) ListActiveLocations(ctx context.Context) ([]LocationRef, error) {
	return model.Query[LocationRef]().
		Scope(shared.NotDeleted[LocationRef]).
		WhereEq("is_active", true).
		OrderBy("code").
		Get(ctx)
}

func (referenceRepository) ProductExists(ctx context.Context, productID int64) (bool, error) {
	return model.Query[ProductRef]().
		Scope(shared.NotDeleted[ProductRef]).
		WhereEq("id", productID).
		Exists(ctx)
}

func (referenceRepository) LocationExists(ctx context.Context, locationID int64) (bool, error) {
	return model.Query[LocationRef]().
		Scope(shared.NotDeleted[LocationRef]).
		WhereEq("id", locationID).
		WhereEq("is_active", true).
		Exists(ctx)
}

func (referenceRepository) ListAvailableBalances(ctx context.Context) ([]AvailableBalance, error) {
	return db.Select[AvailableBalance](ctx, `
		SELECT
			b.product_id,
			p.name AS product_name,
			p.sku,
			b.location_id,
			l.code AS location_code,
			l.name AS location_name,
			b.on_hand,
			b.reserved,
			(b.on_hand - b.reserved) AS available
		FROM inventory_balances b
		INNER JOIN products p ON p.id = b.product_id AND p.deleted_at IS NULL
		INNER JOIN locations l ON l.id = b.location_id AND l.deleted_at IS NULL AND l.is_active = 1
		WHERE (b.on_hand - b.reserved) > 0
		ORDER BY p.name ASC, l.code ASC
	`)
}
