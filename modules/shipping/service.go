package shipping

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
	ErrCourierHasShipments     = errors.New("courier has associated shipments")
	ErrOrderNotReadyToShip     = errors.New("outbound order is not in READY_TO_SHIP status")
	ErrOrderAlreadyHasShipment = errors.New("outbound order already has an active shipment")
	ErrShipmentNotPending      = errors.New("shipment is not in PENDING status")
	ErrShipmentNotDispatched   = errors.New("shipment is not in DISPATCHED status")
	ErrShipmentCancelled       = errors.New("cannot attach proof of delivery to a cancelled shipment")
	ErrVersionConflict         = errors.New("shipment was modified concurrently")
	ErrInvalidQty              = errors.New("weight or colli quantity is invalid")
	ErrInsufficientStock       = errors.New("insufficient stock balance for fulfillment")
	ErrInvalidReserved         = errors.New("insufficient reserved stock for fulfillment")
)

type CourierInput struct {
	Code        string
	Name        string
	ServiceType string
	Phone       string
	IsActive    bool
}

func (in CourierInput) normalized() CourierInput {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.ServiceType = strings.TrimSpace(in.ServiceType)
	in.Phone = strings.TrimSpace(in.Phone)
	return in
}

type CreateShipmentInput struct {
	ShipmentNumber  string
	OutboundOrderID int64
	CourierID       int64
	TrackingNumber  string
	WeightGrams     int64
	ColliCount      int64
	Note            string
}

type UpdateShipmentInput struct {
	Version        int64
	CourierID      int64
	TrackingNumber string
	WeightGrams    int64
	ColliCount     int64
	Note           string
}

type DispatchInput struct {
	Version        int64
	TrackingNumber string
	HandedOverTo   string
}

type Service struct {
	couriers  CourierRepository
	shipments ShipmentRepository
	refs      ReferenceRepository
	orders    OrderPort
	stock     StockFulfiller
	tx        shared.Transactor
	cache     shared.Cache
}

func NewService(
	couriers CourierRepository,
	shipments ShipmentRepository,
	refs ReferenceRepository,
	orders OrderPort,
	stock StockFulfiller,
	tx shared.Transactor,
) *Service {
	if tx == nil {
		tx = shared.NoopTransactor{}
	}

	return &Service{
		couriers:  couriers,
		shipments: shipments,
		refs:      refs,
		orders:    orders,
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

func (s *Service) ListCouriers(ctx context.Context, search string, trashed bool, page pagination.Page) (*pagination.Paginator[Courier], error) {
	return s.couriers.Search(ctx, search, trashed, page)
}

func (s *Service) ListActiveCouriers(ctx context.Context) ([]Courier, error) {
	return s.couriers.ListActive(ctx)
}

func (s *Service) CountTrashedCouriers(ctx context.Context) (int, error) {
	return s.couriers.CountTrashed(ctx)
}

func (s *Service) FindCourier(ctx context.Context, id int64) (Courier, error) {
	return s.couriers.Find(ctx, id)
}

func (s *Service) CreateCourier(ctx context.Context, in CourierInput) (Courier, error) {
	in = in.normalized()
	c := Courier{
		Code:        in.Code,
		Name:        in.Name,
		ServiceType: nullableString(in.ServiceType),
		Phone:       nullableString(in.Phone),
		IsActive:    in.IsActive,
	}
	if err := s.couriers.Create(ctx, &c); err != nil {
		return Courier{}, err
	}
	return c, nil
}

func (s *Service) UpdateCourier(ctx context.Context, c *Courier, in CourierInput) error {
	in = in.normalized()
	return s.couriers.Update(ctx, c, db.Values{
		"code":         in.Code,
		"name":         in.Name,
		"service_type": nullableString(in.ServiceType),
		"phone":        nullableString(in.Phone),
		"is_active":    in.IsActive,
	})
}

func (s *Service) DeleteCourier(ctx context.Context, c *Courier) error {
	hasShipments, err := s.couriers.HasShipments(ctx, c.ID)
	if err != nil {
		return err
	}
	if hasShipments {
		return ErrCourierHasShipments
	}
	return s.couriers.Delete(ctx, c)
}

func (s *Service) RestoreCourier(ctx context.Context, id int64) (Courier, error) {
	c, err := s.couriers.FindTrashed(ctx, id)
	if err != nil {
		return Courier{}, err
	}
	if err := s.couriers.Restore(ctx, &c); err != nil {
		return Courier{}, err
	}
	return c, nil
}

func (s *Service) ForceDeleteCourier(ctx context.Context, id int64) (Courier, error) {
	c, err := s.couriers.FindTrashed(ctx, id)
	if err != nil {
		return Courier{}, err
	}
	if err := s.couriers.ForceDelete(ctx, &c); err != nil {
		return Courier{}, err
	}
	return c, nil
}

func (s *Service) ListShipments(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[Shipment], error) {
	return s.shipments.List(ctx, search, status, page)
}

func (s *Service) FindShipmentWithDetails(ctx context.Context, id int64) (Shipment, error) {
	return s.shipments.FindWithDetails(ctx, id)
}

func (s *Service) ListReadyOrders(ctx context.Context) ([]ReadyOrderRef, error) {
	return s.refs.ListReadyOrders(ctx)
}

func (s *Service) CreateShipment(ctx context.Context, in CreateShipmentInput) (Shipment, error) {
	if in.WeightGrams < 0 {
		return Shipment{}, ErrInvalidQty
	}
	colli := in.ColliCount
	if colli <= 0 {
		colli = 1
	}

	courier, err := s.couriers.Find(ctx, in.CourierID)
	if err != nil {
		return Shipment{}, err
	}
	if !courier.IsActive {
		return Shipment{}, ErrNotFound
	}

	ord, err := s.refs.FindOrder(ctx, in.OutboundOrderID)
	if err != nil {
		return Shipment{}, err
	}
	if ord.Status != "READY_TO_SHIP" {
		return Shipment{}, ErrOrderNotReadyToShip
	}

	num := strings.ToUpper(strings.TrimSpace(in.ShipmentNumber))
	if num == "" {
		num = generatedNumber("SHP")
	}
	tracking := nullableUpper(in.TrackingNumber)

	var created Shipment
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		hasActive, err := s.shipments.HasActiveForOrder(txCtx, in.OutboundOrderID)
		if err != nil {
			return err
		}
		if hasActive {
			return ErrOrderAlreadyHasShipment
		}

		actorID := models.ActorID(ctx)
		sh := Shipment{
			ShipmentNumber:  num,
			OutboundOrderID: in.OutboundOrderID,
			CourierID:       in.CourierID,
			TrackingNumber:  tracking,
			Status:          StatusPending,
			Version:         1,
			WeightGrams:     in.WeightGrams,
			ColliCount:      colli,
			Note:            nullableString(in.Note),
			PerformedBy:     actorID,
		}
		if err := s.shipments.Create(txCtx, &sh); err != nil {
			return err
		}
		created = sh
		return nil
	})
	return created, err
}

func (s *Service) UpdateShipment(ctx context.Context, id int64, in UpdateShipmentInput) (Shipment, error) {
	if in.WeightGrams < 0 || in.ColliCount <= 0 {
		return Shipment{}, ErrInvalidQty
	}

	courier, err := s.couriers.Find(ctx, in.CourierID)
	if err != nil {
		return Shipment{}, err
	}
	if !courier.IsActive {
		return Shipment{}, ErrNotFound
	}

	var updated Shipment
	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		sh, err := s.shipments.LockByID(txCtx, id)
		if err != nil {
			return err
		}
		if sh.Status != StatusPending {
			return ErrShipmentNotPending
		}

		expectedVersion := resolveVersion(in.Version, sh.Version)
		tracking := nullableUpper(in.TrackingNumber)
		note := nullableString(in.Note)

		ok, err := s.shipments.UpdatePending(txCtx, id, expectedVersion, db.Values{
			"courier_id":      in.CourierID,
			"tracking_number": tracking,
			"weight_grams":    in.WeightGrams,
			"colli_count":     in.ColliCount,
			"note":            note,
		})
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		sh.CourierID = in.CourierID
		sh.TrackingNumber = tracking
		sh.WeightGrams = in.WeightGrams
		sh.ColliCount = in.ColliCount
		sh.Note = note
		sh.Version = expectedVersion + 1
		updated = sh
		return nil
	})
	return updated, err
}

func (s *Service) DispatchShipment(ctx context.Context, id int64, in DispatchInput) (Shipment, error) {
	var dispatched Shipment

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		sh, err := s.shipments.LockByID(txCtx, id)
		if err != nil {
			return err
		}
		if sh.Status != StatusPending {
			return ErrShipmentNotPending
		}

		tracking := strings.ToUpper(strings.TrimSpace(in.TrackingNumber))
		if tracking == "" && sh.TrackingNumber != nil {
			tracking = strings.ToUpper(strings.TrimSpace(*sh.TrackingNumber))
		}
		if tracking == "" {
			tracking = generatedNumber("AWB")
		}

		handedOver := strings.TrimSpace(in.HandedOverTo)
		if handedOver == "" {
			handedOver = "Kurir Pengirim"
		}

		expectedVersion := resolveVersion(in.Version, sh.Version)
		now := time.Now().UTC()
		extras := db.Values{
			"tracking_number": tracking,
			"handed_over_to":  handedOver,
			"dispatched_at":   now,
		}
		if actorID := models.ActorID(ctx); actorID != nil {
			extras["performed_by"] = *actorID
			sh.PerformedBy = actorID
		}

		ok, err := s.shipments.TransitionOptimistic(txCtx, id, StatusPending, StatusDispatched, expectedVersion, extras)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		orderInfo, err := s.orders.MarkShipped(txCtx, sh.OutboundOrderID)
		if err != nil {
			return err
		}

		// Sort items deterministically before fulfilling reserved balances in MariaDB.
		items := append([]OrderItemInfo(nil), orderInfo.Items...)
		slices.SortFunc(items, func(a, b OrderItemInfo) int {
			return cmp.Or(
				cmp.Compare(a.ProductID, b.ProductID),
				cmp.Compare(a.LocationID, b.LocationID),
				cmp.Compare(a.ID, b.ID),
			)
		})

		for _, item := range items {
			if item.OrderedQty <= 0 {
				continue
			}
			if err := s.stock.FulfillReserved(txCtx, FulfillStockInput{
				ProductID:      item.ProductID,
				LocationID:     item.LocationID,
				Qty:            item.OrderedQty,
				ReferenceType:  "shipping",
				ReferenceID:    sh.ID,
				IdempotencyKey: fmt.Sprintf("SHP-%d-ITEM-%d", sh.ID, item.ID),
				Note:           fmt.Sprintf("Pengiriman %s (%s)", sh.ShipmentNumber, tracking),
			}); err != nil {
				return err
			}
		}

		sh.TrackingNumber = &tracking
		sh.HandedOverTo = &handedOver
		sh.Status = StatusDispatched
		sh.Version = expectedVersion + 1
		sh.DispatchedAt = &now
		dispatched = sh
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return dispatched, err
}

func (s *Service) MarkDelivered(ctx context.Context, id, version int64) (Shipment, error) {
	var delivered Shipment

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		sh, err := s.shipments.LockByID(txCtx, id)
		if err != nil {
			return err
		}
		if sh.Status != StatusDispatched {
			return ErrShipmentNotDispatched
		}

		expectedVersion := resolveVersion(version, sh.Version)
		now := time.Now().UTC()
		ok, err := s.shipments.TransitionOptimistic(txCtx, id, StatusDispatched, StatusDelivered, expectedVersion, db.Values{
			"delivered_at": now,
		})
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		sh.Status = StatusDelivered
		sh.Version = expectedVersion + 1
		sh.DeliveredAt = &now
		delivered = sh
		return nil
	})

	return delivered, err
}

func (s *Service) CancelShipment(ctx context.Context, id, version int64) (Shipment, error) {
	var cancelled Shipment

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		sh, err := s.shipments.LockByID(txCtx, id)
		if err != nil {
			return err
		}
		if sh.Status != StatusPending {
			return ErrShipmentNotPending
		}

		expectedVersion := resolveVersion(version, sh.Version)
		ok, err := s.shipments.TransitionOptimistic(txCtx, id, StatusPending, StatusCancelled, expectedVersion, nil)
		if err != nil {
			return err
		}
		if !ok {
			return ErrVersionConflict
		}

		sh.Status = StatusCancelled
		sh.Version = expectedVersion + 1
		cancelled = sh
		return nil
	})

	return cancelled, err
}

func (s *Service) SetPodImage(ctx context.Context, id int64, path *string) (string, Shipment, error) {
	sh, err := s.shipments.FindWithDetails(ctx, id)
	if err != nil {
		return "", Shipment{}, err
	}
	if sh.Status == StatusCancelled {
		return "", Shipment{}, ErrShipmentCancelled
	}

	var oldPath string
	if sh.PodImagePath != nil {
		oldPath = *sh.PodImagePath
	}

	if err := s.shipments.UpdatePodImage(ctx, id, path); err != nil {
		return "", Shipment{}, err
	}
	sh.PodImagePath = path

	if oldPath != "" && (path == nil || *path != oldPath) {
		return oldPath, sh, nil
	}
	return "", sh, nil
}

func generatedNumber(prefix string) string {
	suffix := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:6])
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().Format("20060102"), suffix)
}

func resolveVersion(requested, current int64) int64 {
	if requested > 0 {
		return requested
	}
	return current
}

func nullableString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func nullableUpper(s string) *string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return nil
	}
	return &s
}
