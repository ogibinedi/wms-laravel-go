package inbound

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

type SupplierRepository interface {
	shared.SoftDeletableRepository[Supplier]
	Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Supplier], error)
	ListActive(ctx context.Context) ([]Supplier, error)
	HasReceipts(ctx context.Context, supplierID int64) (bool, error)
}

type ReceiptRepository interface {
	List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[InboundReceipt], error)
	FindWithDetails(ctx context.Context, id int64) (InboundReceipt, error)
	LockByID(ctx context.Context, id int64) (InboundReceipt, error)
	Create(ctx context.Context, r *InboundReceipt) error
	CompleteOptimistic(ctx context.Context, id, expectedVersion int64, receivedAt time.Time, performedBy *int64) (bool, error)
	CancelOptimistic(ctx context.Context, id, expectedVersion int64) (bool, error)
	UpsertItemQty(ctx context.Context, receiptID, productID, expectedDelta, receivedDelta int64, setExact bool, lastCode *string) (InboundItem, error)
	ListItems(ctx context.Context, receiptID int64) ([]InboundItem, error)
	DeleteItem(ctx context.Context, receiptID, itemID int64) error
	FindScanByScanID(ctx context.Context, scanID string) (InboundScan, error)
	CreateScan(ctx context.Context, s *InboundScan) error
	ListRecentScans(ctx context.Context, receiptID int64, limit int) ([]InboundScan, error)
}

type ReferenceRepository interface {
	ListActiveProducts(ctx context.Context) ([]ProductRef, error)
	ListActiveLocations(ctx context.Context) ([]LocationRef, error)
	ProductExists(ctx context.Context, productID int64) (bool, error)
	LocationExists(ctx context.Context, locationID int64) (bool, error)
}

type supplierRepository struct {
	shared.SoftDeleteBase[Supplier]
}

func NewSupplierRepository() SupplierRepository {
	return supplierRepository{
		SoftDeleteBase: shared.SoftDeleteBase[Supplier]{
			Base: shared.Base[Supplier]{DefaultOrder: "id"},
		},
	}
}

func (r supplierRepository) Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Supplier], error) {
	var scopes []shared.Scope[Supplier]
	if trashed {
		scopes = append(scopes, shared.OnlyDeleted[Supplier], func(q *model.Builder[Supplier]) *model.Builder[Supplier] {
			return q.Latest("deleted_at")
		})
	} else {
		scopes = append(scopes, shared.NotDeleted[Supplier])
	}

	if term = strings.TrimSpace(term); term != "" {
		pattern := "%" + term + "%"
		scopes = append(scopes, func(q *model.Builder[Supplier]) *model.Builder[Supplier] {
			return q.WhereGroup(func(g *model.Builder[Supplier]) *model.Builder[Supplier] {
				return g.WhereLike("code", pattern, false).
					OrWhereLike("name", pattern, false).
					OrWhereLike("phone", pattern, false)
			})
		})
	}

	return r.Paginate(ctx, page, scopes...)
}

func (supplierRepository) ListActive(ctx context.Context) ([]Supplier, error) {
	return model.Query[Supplier]().
		Scope(shared.NotDeleted[Supplier]).
		OrderBy("name").
		Get(ctx)
}

func (supplierRepository) HasReceipts(ctx context.Context, supplierID int64) (bool, error) {
	return model.Query[InboundReceipt]().
		WhereEq("supplier_id", supplierID).
		Exists(ctx)
}

type receiptRepository struct{}

func NewReceiptRepository() ReceiptRepository {
	return receiptRepository{}
}

func (receiptRepository) List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[InboundReceipt], error) {
	q := model.Query[InboundReceipt]().With("supplier", "location", "items")

	if status = strings.ToUpper(strings.TrimSpace(status)); status != "" {
		q = q.WhereEq("status", status)
	}
	if term := strings.TrimSpace(search); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[InboundReceipt]) *model.Builder[InboundReceipt] {
			return g.WhereLike("receipt_number", pattern, false).
				OrWhereLike("note", pattern, false).
				OrWhereHas("supplier", func(sq *model.Builder[Supplier]) *model.Builder[Supplier] {
					return sq.WhereLike("name", pattern, false).OrWhereLike("code", pattern, false)
				})
		})
	}

	return q.Latest("id").Paginate(ctx, page)
}

func (receiptRepository) FindWithDetails(ctx context.Context, id int64) (InboundReceipt, error) {
	return model.Query[InboundReceipt]().
		With("supplier", "location", "items.product").
		Find(ctx, id)
}

func (receiptRepository) LockByID(ctx context.Context, id int64) (InboundReceipt, error) {
	return model.Query[InboundReceipt]().
		WhereEq("id", id).
		LockForUpdate().
		First(ctx)
}

func (receiptRepository) Create(ctx context.Context, r *InboundReceipt) error {
	return model.Create(ctx, r)
}

func (receiptRepository) CompleteOptimistic(ctx context.Context, id, expectedVersion int64, receivedAt time.Time, performedBy *int64) (bool, error) {
	if performedBy != nil {
		res, err := db.Exec(
			ctx,
			"UPDATE inbound_receipts SET status = ?, received_at = ?, performed_by = ?, version = version + 1, updated_at = ? WHERE id = ? AND status = ? AND version = ?",
			StatusCompleted,
			receivedAt,
			*performedBy,
			date.Now(ctx),
			id,
			StatusDraft,
			expectedVersion,
		)
		if err != nil {
			return false, err
		}
		affected, err := res.RowsAffected()
		return affected > 0, err
	}

	res, err := db.Exec(
		ctx,
		"UPDATE inbound_receipts SET status = ?, received_at = ?, version = version + 1, updated_at = ? WHERE id = ? AND status = ? AND version = ?",
		StatusCompleted,
		receivedAt,
		date.Now(ctx),
		id,
		StatusDraft,
		expectedVersion,
	)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	return affected > 0, err
}

func (receiptRepository) CancelOptimistic(ctx context.Context, id, expectedVersion int64) (bool, error) {
	res, err := db.Exec(
		ctx,
		"UPDATE inbound_receipts SET status = ?, version = version + 1, updated_at = ? WHERE id = ? AND status = ? AND version = ?",
		StatusCancelled,
		date.Now(ctx),
		id,
		StatusDraft,
		expectedVersion,
	)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	return affected > 0, err
}

func (receiptRepository) UpsertItemQty(
	ctx context.Context,
	receiptID, productID, expectedDelta, receivedDelta int64,
	setExact bool,
	lastCode *string,
) (InboundItem, error) {
	q := model.Query[InboundItem]().
		WhereEq("inbound_receipt_id", receiptID).
		WhereEq("product_id", productID).
		LockForUpdate()

	item, err := q.First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return InboundItem{}, err
		}

		created := InboundItem{
			InboundReceiptID: receiptID,
			ProductID:        productID,
			ExpectedQty:      max(expectedDelta, 0),
			ReceivedQty:      max(receivedDelta, 0),
			LastScannedCode:  lastCode,
		}
		if err := model.Create(ctx, &created); err != nil {
			return InboundItem{}, err
		}
		return created, nil
	}

	if setExact {
		item.ExpectedQty = expectedDelta
		item.ReceivedQty = receivedDelta
	} else {
		item.ExpectedQty += expectedDelta
		item.ReceivedQty += receivedDelta
	}
	if lastCode != nil {
		item.LastScannedCode = lastCode
	}

	now := date.Now(ctx)
	values := db.Values{
		"expected_qty": item.ExpectedQty,
		"received_qty": item.ReceivedQty,
		"updated_at":   now,
	}
	if lastCode != nil {
		values["last_scanned_code"] = *lastCode
	}
	if _, err := db.Table("inbound_items").WhereEq("id", item.ID).Update(ctx, values); err != nil {
		return InboundItem{}, err
	}
	item.UpdatedAt = now
	return item, nil
}

func (receiptRepository) ListItems(ctx context.Context, receiptID int64) ([]InboundItem, error) {
	return model.Query[InboundItem]().
		WhereEq("inbound_receipt_id", receiptID).
		OrderBy("product_id").
		Get(ctx)
}

func (receiptRepository) DeleteItem(ctx context.Context, receiptID, itemID int64) error {
	deleted, err := model.Query[InboundItem]().
		WhereEq("inbound_receipt_id", receiptID).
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

func (receiptRepository) FindScanByScanID(ctx context.Context, scanID string) (InboundScan, error) {
	return model.Query[InboundScan]().
		WhereEq("scan_id", scanID).
		First(ctx)
}

func (receiptRepository) CreateScan(ctx context.Context, s *InboundScan) error {
	return model.Create(ctx, s)
}

func (receiptRepository) ListRecentScans(ctx context.Context, receiptID int64, limit int) ([]InboundScan, error) {
	return model.Query[InboundScan]().
		With("product").
		WhereEq("inbound_receipt_id", receiptID).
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
		WhereEq("id", productID).
		Scope(shared.NotDeleted[ProductRef]).
		Exists(ctx)
}

func (referenceRepository) LocationExists(ctx context.Context, locationID int64) (bool, error) {
	return model.Query[LocationRef]().
		WhereEq("id", locationID).
		Scope(shared.NotDeleted[LocationRef]).
		WhereEq("is_active", true).
		Exists(ctx)
}
