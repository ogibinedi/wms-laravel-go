package outbound

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
	"app/modules/shared"
)

const PerPage = 15

var (
	ErrNotFound                = errors.New("not found")
	ErrOrderNotDraft           = errors.New("outbound order is not in DRAFT status")
	ErrInvalidStatusTransition = errors.New("invalid outbound order status transition")
	ErrEmptyOrder              = errors.New("outbound order has no items with ordered qty > 0")
	ErrVersionConflict         = errors.New("outbound order was modified concurrently")
	ErrBarcodeNotFound         = errors.New("barcode not found")
	ErrItemNotInOrder          = errors.New("scanned product is not in this outbound order")
	ErrExceedsOrderedQty       = errors.New("picked quantity would exceed ordered quantity")
	ErrExceedsPickedQty        = errors.New("packed quantity would exceed picked quantity")
	ErrIncompletePicking       = errors.New("not all items have been completely picked")
	ErrIncompletePacking       = errors.New("not all items have been completely packed")
	ErrInvalidQty              = errors.New("quantity must be positive")
	ErrInsufficientStock       = errors.New("insufficient available stock")
	ErrAlreadyShipped          = errors.New("outbound order is already shipped")
)

type CreateOrderInput struct {
	OrderNumber     string
	CustomerName    string
	CustomerPhone   string
	ShippingAddress string
	Note            string
}

type SaveItemInput struct {
	ProductID  int64
	LocationID int64
	OrderedQty int64
}

type ScanInput struct {
	Code       string
	Multiplier int64
	ScanID     string
}

type ScanResult struct {
	Scan      OutboundScan `json:"scan"`
	Match     BarcodeMatch `json:"match"`
	Duplicate bool         `json:"duplicate"`
}

type Service struct {
	orders   OrderRepository
	refs     ReferenceRepository
	barcodes BarcodeLookup
	stock    StockAllocator
	tx       shared.Transactor
	cache    shared.Cache
}

func NewService(
	orders OrderRepository,
	refs ReferenceRepository,
	barcodes BarcodeLookup,
	stock StockAllocator,
	tx shared.Transactor,
) *Service {
	if tx == nil {
		tx = shared.NoopTransactor{}
	}

	return &Service{
		orders:   orders,
		refs:     refs,
		barcodes: barcodes,
		stock:    stock,
		tx:       tx,
		cache:    shared.NoopCache{},
	}
}

func (s *Service) WithCache(c shared.Cache) *Service {
	if c != nil {
		s.cache = c
	}
	return s
}

func (s *Service) invalidateDashboard(ctx context.Context) {
	shared.InvalidateOutsideTx(ctx, s.cache, shared.CacheKeyDashboardOverview)
}

func (s *Service) ListOrders(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[OutboundOrder], error) {
	return s.orders.List(ctx, search, status, page)
}

func (s *Service) FindOrderWithDetails(ctx context.Context, id int64) (OutboundOrder, error) {
	return s.orders.FindWithDetails(ctx, id)
}

func (s *Service) ListRecentScans(ctx context.Context, orderID int64, limit int) ([]OutboundScan, error) {
	return s.orders.ListRecentScans(ctx, orderID, limit)
}

func (s *Service) ListActiveProducts(ctx context.Context) ([]ProductRef, error) {
	return s.refs.ListActiveProducts(ctx)
}

func (s *Service) ListActiveLocations(ctx context.Context) ([]LocationRef, error) {
	return s.refs.ListActiveLocations(ctx)
}

func (s *Service) ListAvailableBalances(ctx context.Context) ([]AvailableBalance, error) {
	return s.refs.ListAvailableBalances(ctx)
}

func (s *Service) CreateOrder(ctx context.Context, in CreateOrderInput) (OutboundOrder, error) {
	num := strings.ToUpper(strings.TrimSpace(in.OrderNumber))
	if num == "" {
		suffix := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:6])
		num = fmt.Sprintf("OUT-%s-%s", time.Now().Format("20060102"), suffix)
	}

	actorID := models.ActorID(ctx)
	o := OutboundOrder{
		OrderNumber:     num,
		CustomerName:    strings.TrimSpace(in.CustomerName),
		CustomerPhone:   nullableString(in.CustomerPhone),
		ShippingAddress: nullableString(in.ShippingAddress),
		Status:          StatusDraft,
		Version:         1,
		Note:            nullableString(in.Note),
		PerformedBy:     actorID,
	}
	if err := s.orders.Create(ctx, &o); err != nil {
		return OutboundOrder{}, err
	}
	return o, nil
}

func (s *Service) SaveItem(ctx context.Context, orderID int64, in SaveItemInput) (OutboundItem, error) {
	if in.OrderedQty <= 0 {
		return OutboundItem{}, ErrInvalidQty
	}

	okProd, err := s.refs.ProductExists(ctx, in.ProductID)
	if err != nil {
		return OutboundItem{}, err
	}
	if !okProd {
		return OutboundItem{}, ErrNotFound
	}

	okLoc, err := s.refs.LocationExists(ctx, in.LocationID)
	if err != nil {
		return OutboundItem{}, err
	}
	if !okLoc {
		return OutboundItem{}, ErrNotFound
	}

	var saved OutboundItem
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusDraft {
			return ErrOrderNotDraft
		}

		item, err := s.orders.UpsertItem(txCtx, orderID, in.ProductID, in.LocationID, in.OrderedQty)
		if err != nil {
			return err
		}
		saved = item
		return nil
	})
	return saved, err
}

func (s *Service) RemoveItem(ctx context.Context, orderID, itemID int64) error {
	return s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusDraft {
			return ErrOrderNotDraft
		}
		return s.orders.DeleteItem(txCtx, orderID, itemID)
	})
}

func (s *Service) ReserveOrder(ctx context.Context, orderID, version int64) (OutboundOrder, error) {
	var updated OutboundOrder

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusDraft {
			return ErrOrderNotDraft
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrEmptyOrder
		}
		for _, item := range items {
			if item.OrderedQty <= 0 {
				return ErrEmptyOrder
			}
		}

		// Always sort lock targets identically across orders to prevent deadlocks
		// when concurrent orders reserve overlapping SKUs in opposite entry orders.
		sortItemsDeterministic(items)

		expectedVersion := resolveVersion(version, o.Version)
		now := time.Now().UTC()
		extras := db.Values{"reserved_at": now}
		if actorID := models.ActorID(ctx); actorID != nil {
			extras["performed_by"] = *actorID
			o.PerformedBy = actorID
		}
		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusDraft, StatusReserved, expectedVersion, extras)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		for _, item := range items {
			if err := s.stock.Reserve(txCtx, StockReserveInput{
				ProductID:      item.ProductID,
				LocationID:     item.LocationID,
				Qty:            item.OrderedQty,
				ReferenceType:  "outbound",
				ReferenceID:    o.ID,
				IdempotencyKey: fmt.Sprintf("OUT-RES-%d-ITEM-%d", o.ID, item.ID),
				Note:           "Reservasi " + o.OrderNumber,
			}); err != nil {
				return err
			}
		}

		o.Status = StatusReserved
		o.Version = expectedVersion + 1
		o.ReservedAt = &now
		updated = o
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return updated, err
}

func (s *Service) StartPicking(ctx context.Context, orderID, version int64) (OutboundOrder, error) {
	var updated OutboundOrder

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusReserved {
			return ErrInvalidStatusTransition
		}

		expectedVersion := resolveVersion(version, o.Version)
		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusReserved, StatusPicking, expectedVersion, nil)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		o.Status = StatusPicking
		o.Version = expectedVersion + 1
		updated = o
		return nil
	})

	return updated, err
}

func (s *Service) ScanPick(ctx context.Context, orderID int64, in ScanInput) (ScanResult, error) {
	code, multiplier, scanID, err := normalizeScanInput(in)
	if err != nil {
		return ScanResult{}, err
	}

	match, err := s.barcodes.LookupBarcode(ctx, code)
	if err != nil {
		if db.IsNotFound(err) || errors.Is(err, ErrNotFound) {
			return ScanResult{}, ErrBarcodeNotFound
		}
		return ScanResult{}, err
	}

	var out ScanResult
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status == StatusReserved {
			ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusReserved, StatusPicking, o.Version, nil)
			if err != nil {
				return err
			}
			if !ok {
				return ErrVersionConflict
			}
			o.Status = StatusPicking
			o.Version++
		} else if o.Status != StatusPicking {
			return ErrInvalidStatusTransition
		}

		if scanID != "" {
			existing, err := s.orders.FindScanByScanID(txCtx, scanID)
			if err == nil {
				out = ScanResult{Scan: existing, Match: match, Duplicate: true}
				return nil
			}
			if !db.IsNotFound(err) && !errors.Is(err, ErrNotFound) {
				return err
			}
		} else {
			scanID = uuid.NewString()
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}

		var matching []*OutboundItem
		var totalRemaining int64
		for i := range items {
			if items[i].ProductID == match.ProductID {
				matching = append(matching, &items[i])
				totalRemaining += max(items[i].OrderedQty-items[i].PickedQty, 0)
			}
		}
		if len(matching) == 0 {
			return ErrItemNotInOrder
		}

		packQty := int64(max(match.PackQty, 1))
		added := packQty * multiplier
		if added > totalRemaining {
			return ErrExceedsOrderedQty
		}

		toAllocate := added
		var scanLocationID *int64
		for _, item := range matching {
			rem := item.OrderedQty - item.PickedQty
			if rem <= 0 || toAllocate <= 0 {
				continue
			}
			take := min(rem, toAllocate)
			item.PickedQty += take
			toAllocate -= take
			if scanLocationID == nil {
				locID := item.LocationID
				scanLocationID = &locID
			}
			if err := s.orders.UpdateItemProgress(txCtx, item.ID, item.PickedQty, item.PackedQty, &match.Code); err != nil {
				return err
			}
		}

		scan := OutboundScan{
			OutboundOrderID: orderID,
			Phase:           PhasePick,
			ScanID:          scanID,
			BarcodeCode:     match.Code,
			ProductID:       match.ProductID,
			LocationID:      scanLocationID,
			PackQty:         packQty,
			QtyAdded:        added,
		}
		if err := s.orders.CreateScan(txCtx, &scan); err != nil {
			return err
		}

		out = ScanResult{
			Scan:  scan,
			Match: match,
		}
		return nil
	})

	return out, err
}

func (s *Service) CompletePicking(ctx context.Context, orderID, version int64) (OutboundOrder, error) {
	var updated OutboundOrder

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusPicking {
			return ErrInvalidStatusTransition
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrEmptyOrder
		}
		for _, item := range items {
			if item.PickedQty != item.OrderedQty {
				return ErrIncompletePicking
			}
		}

		expectedVersion := resolveVersion(version, o.Version)
		now := time.Now().UTC()
		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusPicking, StatusPacking, expectedVersion, db.Values{
			"picked_at": now,
		})
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		o.Status = StatusPacking
		o.Version = expectedVersion + 1
		o.PickedAt = &now
		updated = o
		return nil
	})

	return updated, err
}

func (s *Service) ScanPack(ctx context.Context, orderID int64, in ScanInput) (ScanResult, error) {
	code, multiplier, scanID, err := normalizeScanInput(in)
	if err != nil {
		return ScanResult{}, err
	}

	match, err := s.barcodes.LookupBarcode(ctx, code)
	if err != nil {
		if db.IsNotFound(err) || errors.Is(err, ErrNotFound) {
			return ScanResult{}, ErrBarcodeNotFound
		}
		return ScanResult{}, err
	}

	var out ScanResult
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusPacking {
			return ErrInvalidStatusTransition
		}

		if scanID != "" {
			existing, err := s.orders.FindScanByScanID(txCtx, scanID)
			if err == nil {
				out = ScanResult{Scan: existing, Match: match, Duplicate: true}
				return nil
			}
			if !db.IsNotFound(err) && !errors.Is(err, ErrNotFound) {
				return err
			}
		} else {
			scanID = uuid.NewString()
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}

		var matching []*OutboundItem
		var totalRemaining int64
		for i := range items {
			if items[i].ProductID == match.ProductID {
				matching = append(matching, &items[i])
				totalRemaining += max(items[i].PickedQty-items[i].PackedQty, 0)
			}
		}
		if len(matching) == 0 {
			return ErrItemNotInOrder
		}

		packQty := int64(max(match.PackQty, 1))
		added := packQty * multiplier
		if added > totalRemaining {
			return ErrExceedsPickedQty
		}

		toAllocate := added
		var scanLocationID *int64
		for _, item := range matching {
			rem := item.PickedQty - item.PackedQty
			if rem <= 0 || toAllocate <= 0 {
				continue
			}
			take := min(rem, toAllocate)
			item.PackedQty += take
			toAllocate -= take
			if scanLocationID == nil {
				locID := item.LocationID
				scanLocationID = &locID
			}
			if err := s.orders.UpdateItemProgress(txCtx, item.ID, item.PickedQty, item.PackedQty, &match.Code); err != nil {
				return err
			}
		}

		scan := OutboundScan{
			OutboundOrderID: orderID,
			Phase:           PhasePack,
			ScanID:          scanID,
			BarcodeCode:     match.Code,
			ProductID:       match.ProductID,
			LocationID:      scanLocationID,
			PackQty:         packQty,
			QtyAdded:        added,
		}
		if err := s.orders.CreateScan(txCtx, &scan); err != nil {
			return err
		}

		out = ScanResult{
			Scan:  scan,
			Match: match,
		}
		return nil
	})

	return out, err
}

func (s *Service) CompletePacking(ctx context.Context, orderID, version int64) (OutboundOrder, error) {
	var updated OutboundOrder

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status != StatusPacking {
			return ErrInvalidStatusTransition
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrEmptyOrder
		}
		for _, item := range items {
			if item.PackedQty != item.OrderedQty {
				return ErrIncompletePacking
			}
		}

		expectedVersion := resolveVersion(version, o.Version)
		now := time.Now().UTC()
		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusPacking, StatusReadyToShip, expectedVersion, db.Values{
			"packed_at": now,
		})
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		o.Status = StatusReadyToShip
		o.Version = expectedVersion + 1
		o.PackedAt = &now
		updated = o
		return nil
	})

	return updated, err
}

func (s *Service) MarkShipped(ctx context.Context, orderID int64) (OutboundOrder, []OutboundItem, error) {
	var updated OutboundOrder
	var shippedItems []OutboundItem

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if o.Status == StatusShipped {
			return ErrAlreadyShipped
		}
		if o.Status != StatusReadyToShip {
			return ErrInvalidStatusTransition
		}

		items, err := s.orders.ListItemsSorted(txCtx, orderID)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrEmptyOrder
		}
		sortItemsDeterministic(items)

		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, StatusReadyToShip, StatusShipped, o.Version, nil)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		o.Status = StatusShipped
		o.Version++
		updated = o
		shippedItems = items
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return updated, shippedItems, err
}

func (s *Service) CancelOrder(ctx context.Context, orderID, version int64) (OutboundOrder, error) {
	var cancelled OutboundOrder

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		o, err := s.orders.LockByID(txCtx, orderID)
		if err != nil {
			return err
		}

		switch o.Status {
		case StatusDraft, StatusReserved, StatusPicking, StatusPacking:
		default:
			return ErrInvalidStatusTransition
		}

		needsRelease := o.Status != StatusDraft
		expectedVersion := resolveVersion(version, o.Version)
		ok, err := s.orders.TransitionOptimistic(txCtx, orderID, o.Status, StatusCancelled, expectedVersion, nil)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		if needsRelease {
			items, err := s.orders.ListItemsSorted(txCtx, orderID)
			if err != nil {
				return err
			}
			sortItemsDeterministic(items)

			for _, item := range items {
				if item.OrderedQty <= 0 {
					continue
				}
				if err := s.stock.Release(txCtx, StockReserveInput{
					ProductID:      item.ProductID,
					LocationID:     item.LocationID,
					Qty:            item.OrderedQty,
					ReferenceType:  "outbound",
					ReferenceID:    o.ID,
					IdempotencyKey: fmt.Sprintf("OUT-REL-%d-ITEM-%d", o.ID, item.ID),
					Note:           "Pembatalan " + o.OrderNumber,
				}); err != nil {
					return err
				}
			}
		}

		o.Status = StatusCancelled
		o.Version = expectedVersion + 1
		cancelled = o
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return cancelled, err
}

func sortItemsDeterministic(items []OutboundItem) {
	slices.SortFunc(items, func(a, b OutboundItem) int {
		return cmp.Or(
			cmp.Compare(a.ProductID, b.ProductID),
			cmp.Compare(a.LocationID, b.LocationID),
			cmp.Compare(a.ID, b.ID),
		)
	})
}

func resolveVersion(requested, current int64) int64 {
	if requested > 0 {
		return requested
	}
	return current
}

func normalizeScanInput(in ScanInput) (code string, multiplier int64, scanID string, err error) {
	code = strings.ToUpper(strings.TrimSpace(in.Code))
	if code == "" {
		return "", 0, "", ErrBarcodeNotFound
	}
	multiplier = in.Multiplier
	if multiplier <= 0 {
		multiplier = 1
	}
	scanID = strings.TrimSpace(in.ScanID)
	return code, multiplier, scanID, nil
}

func nullableString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
