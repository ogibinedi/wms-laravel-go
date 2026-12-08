package inbound

import (
	"context"
	"errors"
	"fmt"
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
	ErrNotFound            = errors.New("not found")
	ErrSupplierHasReceipts = errors.New("supplier has inbound receipts")
	ErrReceiptNotDraft     = errors.New("inbound receipt is not in DRAFT status")
	ErrEmptyReceipt        = errors.New("inbound receipt has no received items")
	ErrVersionConflict     = errors.New("inbound receipt was modified concurrently")
	ErrBarcodeNotFound     = errors.New("barcode not found")
	ErrInvalidQty          = errors.New("quantity must be valid")
)

type SupplierInput struct {
	Code    string
	Name    string
	Phone   string
	Email   string
	Address string
}

func (in SupplierInput) normalized() SupplierInput {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Address = strings.TrimSpace(in.Address)
	return in
}

type CreateReceiptInput struct {
	ReceiptNumber string
	SupplierID    int64
	LocationID    int64
	Note          string
}

type SaveItemInput struct {
	ProductID   int64
	ExpectedQty int64
	ReceivedQty int64
}

type ScanInput struct {
	Code       string
	Multiplier int64
	ScanID     string
}

type ScanResult struct {
	Scan      InboundScan  `json:"scan"`
	Item      InboundItem  `json:"item"`
	Match     BarcodeMatch `json:"match"`
	Duplicate bool         `json:"duplicate"`
}

type Service struct {
	suppliers SupplierRepository
	receipts  ReceiptRepository
	refs      ReferenceRepository
	barcodes  BarcodeLookup
	stock     StockReceiver
	tx        shared.Transactor
	cache     shared.Cache
}

func NewService(
	suppliers SupplierRepository,
	receipts ReceiptRepository,
	refs ReferenceRepository,
	barcodes BarcodeLookup,
	stock StockReceiver,
	tx shared.Transactor,
) *Service {
	if tx == nil {
		tx = shared.NoopTransactor{}
	}

	return &Service{
		suppliers: suppliers,
		receipts:  receipts,
		refs:      refs,
		barcodes:  barcodes,
		stock:     stock,
		tx:        tx,
		cache:     shared.NoopCache{},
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

func (s *Service) ListSuppliers(ctx context.Context, search string, trashed bool, page pagination.Page) (*pagination.Paginator[Supplier], error) {
	return s.suppliers.Search(ctx, search, trashed, page)
}

func (s *Service) ListActiveSuppliers(ctx context.Context) ([]Supplier, error) {
	return s.suppliers.ListActive(ctx)
}

func (s *Service) CountTrashedSuppliers(ctx context.Context) (int, error) {
	return s.suppliers.CountTrashed(ctx)
}

func (s *Service) FindSupplier(ctx context.Context, id int64) (Supplier, error) {
	return s.suppliers.Find(ctx, id)
}

func (s *Service) CreateSupplier(ctx context.Context, in SupplierInput) (Supplier, error) {
	in = in.normalized()
	sup := Supplier{
		Code:    in.Code,
		Name:    in.Name,
		Phone:   nullableString(in.Phone),
		Email:   nullableString(in.Email),
		Address: nullableString(in.Address),
	}
	if err := s.suppliers.Create(ctx, &sup); err != nil {
		return Supplier{}, err
	}
	s.invalidateDashboard(ctx)
	return sup, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, sup *Supplier, in SupplierInput) error {
	in = in.normalized()
	if err := s.suppliers.Update(ctx, sup, db.Values{
		"code":    in.Code,
		"name":    in.Name,
		"phone":   nullableString(in.Phone),
		"email":   nullableString(in.Email),
		"address": nullableString(in.Address),
	}); err != nil {
		return err
	}
	s.invalidateDashboard(ctx)
	return nil
}

func (s *Service) DeleteSupplier(ctx context.Context, sup *Supplier) error {
	hasReceipts, err := s.suppliers.HasReceipts(ctx, sup.ID)
	if err != nil {
		return err
	}
	if hasReceipts {
		return ErrSupplierHasReceipts
	}
	if err := s.suppliers.Delete(ctx, sup); err != nil {
		return err
	}
	s.invalidateDashboard(ctx)
	return nil
}

func (s *Service) RestoreSupplier(ctx context.Context, id int64) (Supplier, error) {
	sup, err := s.suppliers.FindTrashed(ctx, id)
	if err != nil {
		return Supplier{}, err
	}
	if err := s.suppliers.Restore(ctx, &sup); err != nil {
		return Supplier{}, err
	}
	s.invalidateDashboard(ctx)
	return sup, nil
}

func (s *Service) ForceDeleteSupplier(ctx context.Context, id int64) (Supplier, error) {
	sup, err := s.suppliers.FindTrashed(ctx, id)
	if err != nil {
		return Supplier{}, err
	}
	if err := s.suppliers.ForceDelete(ctx, &sup); err != nil {
		return Supplier{}, err
	}
	s.invalidateDashboard(ctx)
	return sup, nil
}

func (s *Service) ListReceipts(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[InboundReceipt], error) {
	return s.receipts.List(ctx, search, status, page)
}

func (s *Service) FindReceiptWithDetails(ctx context.Context, id int64) (InboundReceipt, error) {
	return s.receipts.FindWithDetails(ctx, id)
}

func (s *Service) ListRecentScans(ctx context.Context, receiptID int64, limit int) ([]InboundScan, error) {
	return s.receipts.ListRecentScans(ctx, receiptID, limit)
}

func (s *Service) ListActiveProducts(ctx context.Context) ([]ProductRef, error) {
	return s.refs.ListActiveProducts(ctx)
}

func (s *Service) ListActiveLocations(ctx context.Context) ([]LocationRef, error) {
	return s.refs.ListActiveLocations(ctx)
}

func (s *Service) CreateReceipt(ctx context.Context, in CreateReceiptInput) (InboundReceipt, error) {
	if _, err := s.suppliers.Find(ctx, in.SupplierID); err != nil {
		return InboundReceipt{}, err
	}
	okLoc, err := s.refs.LocationExists(ctx, in.LocationID)
	if err != nil {
		return InboundReceipt{}, err
	}
	if !okLoc {
		return InboundReceipt{}, ErrNotFound
	}

	num := strings.ToUpper(strings.TrimSpace(in.ReceiptNumber))
	if num == "" {
		suffix := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:6])
		num = fmt.Sprintf("GRN-%s-%s", time.Now().Format("20060102"), suffix)
	}

	r := InboundReceipt{
		ReceiptNumber: num,
		SupplierID:    in.SupplierID,
		LocationID:    in.LocationID,
		Status:        StatusDraft,
		Version:       1,
		Note:          nullableString(in.Note),
		PerformedBy:   models.ActorID(ctx),
	}
	if err := s.receipts.Create(ctx, &r); err != nil {
		return InboundReceipt{}, err
	}
	s.invalidateDashboard(ctx)
	return r, nil
}

func (s *Service) SaveItem(ctx context.Context, receiptID int64, in SaveItemInput) (InboundItem, error) {
	if in.ExpectedQty < 0 || in.ReceivedQty < 0 {
		return InboundItem{}, ErrInvalidQty
	}
	okProd, err := s.refs.ProductExists(ctx, in.ProductID)
	if err != nil {
		return InboundItem{}, err
	}
	if !okProd {
		return InboundItem{}, ErrNotFound
	}

	var saved InboundItem
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		r, err := s.receipts.LockByID(txCtx, receiptID)
		if err != nil {
			return err
		}
		if r.Status != StatusDraft {
			return ErrReceiptNotDraft
		}

		item, err := s.receipts.UpsertItemQty(txCtx, receiptID, in.ProductID, in.ExpectedQty, in.ReceivedQty, true, nil)
		if err != nil {
			return err
		}
		saved = item
		return nil
	})
	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return saved, err
}

func (s *Service) RemoveItem(ctx context.Context, receiptID, itemID int64) error {
	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		r, err := s.receipts.LockByID(txCtx, receiptID)
		if err != nil {
			return err
		}
		if r.Status != StatusDraft {
			return ErrReceiptNotDraft
		}
		return s.receipts.DeleteItem(txCtx, receiptID, itemID)
	})
	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return err
}

func (s *Service) ScanBarcode(ctx context.Context, receiptID int64, in ScanInput) (ScanResult, error) {
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if code == "" {
		return ScanResult{}, ErrBarcodeNotFound
	}
	multiplier := in.Multiplier
	if multiplier <= 0 {
		multiplier = 1
	}
	scanID := strings.TrimSpace(in.ScanID)

	match, err := s.barcodes.LookupBarcode(ctx, code)
	if err != nil {
		if db.IsNotFound(err) || errors.Is(err, ErrNotFound) {
			return ScanResult{}, ErrBarcodeNotFound
		}
		return ScanResult{}, err
	}

	var out ScanResult
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		r, err := s.receipts.LockByID(txCtx, receiptID)
		if err != nil {
			return err
		}
		if r.Status != StatusDraft {
			return ErrReceiptNotDraft
		}

		if scanID != "" {
			existing, err := s.receipts.FindScanByScanID(txCtx, scanID)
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

		packQty := int64(max(match.PackQty, 1))
		added := packQty * multiplier

		item, err := s.receipts.UpsertItemQty(txCtx, receiptID, match.ProductID, 0, added, false, &match.Code)
		if err != nil {
			return err
		}

		scan := InboundScan{
			InboundReceiptID: receiptID,
			ScanID:           scanID,
			BarcodeCode:      match.Code,
			ProductID:        match.ProductID,
			PackQty:          packQty,
			QtyAdded:         added,
		}
		if err := s.receipts.CreateScan(txCtx, &scan); err != nil {
			return err
		}

		out = ScanResult{
			Scan:  scan,
			Item:  item,
			Match: match,
		}
		return nil
	})
	if err == nil && !out.Duplicate {
		s.invalidateDashboard(ctx)
	}
	return out, err
}

func (s *Service) CompleteReceipt(ctx context.Context, receiptID, version int64) (InboundReceipt, error) {
	var completed InboundReceipt

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		r, err := s.receipts.LockByID(txCtx, receiptID)
		if err != nil {
			return err
		}
		if r.Status != StatusDraft {
			return ErrReceiptNotDraft
		}

		items, err := s.receipts.ListItems(txCtx, receiptID)
		if err != nil {
			return err
		}

		hasReceived := false
		for _, item := range items {
			if item.ReceivedQty > 0 {
				hasReceived = true
				break
			}
		}
		if !hasReceived {
			return ErrEmptyReceipt
		}

		expectedVersion := version
		if expectedVersion <= 0 {
			expectedVersion = r.Version
		}
		now := time.Now().UTC()
		actorID := models.ActorID(ctx)
		ok, err := s.receipts.CompleteOptimistic(txCtx, receiptID, expectedVersion, now, actorID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}
		if actorID != nil {
			r.PerformedBy = actorID
		}

		for _, item := range items {
			if item.ReceivedQty <= 0 {
				continue
			}
			if err := s.stock.Receive(txCtx, ReceiveStockInput{
				ProductID:      item.ProductID,
				LocationID:     r.LocationID,
				Qty:            item.ReceivedQty,
				ReferenceType:  "inbound",
				ReferenceID:    r.ID,
				IdempotencyKey: fmt.Sprintf("INB-%d-PROD-%d", r.ID, item.ProductID),
				Note:           "Penerimaan " + r.ReceiptNumber,
			}); err != nil {
				return err
			}
		}

		r.Status = StatusCompleted
		r.Version = expectedVersion + 1
		r.ReceivedAt = &now
		completed = r
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return completed, err
}

func (s *Service) CancelReceipt(ctx context.Context, receiptID, version int64) (InboundReceipt, error) {
	var cancelled InboundReceipt

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		r, err := s.receipts.LockByID(txCtx, receiptID)
		if err != nil {
			return err
		}
		if r.Status != StatusDraft {
			return ErrReceiptNotDraft
		}

		expectedVersion := version
		if expectedVersion <= 0 {
			expectedVersion = r.Version
		}
		ok, err := s.receipts.CancelOptimistic(txCtx, receiptID, expectedVersion)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		r.Status = StatusCancelled
		r.Version = expectedVersion + 1
		cancelled = r
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return cancelled, err
}

func nullableString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
