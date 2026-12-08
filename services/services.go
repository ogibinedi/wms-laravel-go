package services

import (
	"context"
	"errors"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	authmod "app/modules/auth"
	"app/modules/catalog"
	"app/modules/dashboard"
	"app/modules/inbound"
	"app/modules/inventory"
	"app/modules/monitoring"
	"app/modules/outbound"
	"app/modules/security"
	"app/modules/shared"
	"app/modules/shipping"
)

// Services is the composition root: repositories and transactors are wired into
// module services here and handlers reach them through From(ctx).
type Services struct {
	Auth       *authmod.Service
	Catalog    *catalog.Service
	Inventory  *inventory.Service
	Inbound    *inbound.Service
	Outbound   *outbound.Service
	Shipping   *shipping.Service
	Security   *security.Service
	Monitoring *monitoring.Service
	Dashboard  *dashboard.Service
}

func New(env *config.Env, app *laravel.App) Services {
	cacheStore := shared.NewLaravelCache()

	catSvc := catalog.NewService(
		catalog.NewProductRepository(),
		catalog.NewBarcodeRepository(),
		shared.NewTransactor(shared.DefaultTxAttempts),
	).WithCache(cacheStore)
	invSvc := inventory.NewService(
		inventory.NewLocationRepository(),
		inventory.NewBalanceRepository(),
		inventory.NewMovementRepository(),
		inventory.NewProductLookupRepository(),
		shared.NewTransactor(25),
	).WithCache(cacheStore)
	inbSvc := inbound.NewService(
		inbound.NewSupplierRepository(),
		inbound.NewReceiptRepository(),
		inbound.NewReferenceRepository(),
		catalogBarcodeAdapter{catalog: catSvc},
		inventoryReceiverAdapter{inventory: invSvc},
		shared.NewTransactor(10),
	).WithCache(cacheStore)
	outSvc := outbound.NewService(
		outbound.NewOrderRepository(),
		outbound.NewReferenceRepository(),
		outboundBarcodeAdapter{catalog: catSvc},
		inventoryAllocatorAdapter{inventory: invSvc},
		shared.NewTransactor(25),
	).WithCache(cacheStore)
	shpSvc := shipping.NewService(
		shipping.NewCourierRepository(),
		shipping.NewShipmentRepository(),
		shipping.NewReferenceRepository(),
		outboundOrderAdapter{outbound: outSvc},
		inventoryFulfillerAdapter{inventory: invSvc},
		shared.NewTransactor(25),
	).WithCache(cacheStore)

	secSvc := security.NewService(
		security.NewBlockedIPRepository(),
		security.NewEventRepository(),
	)
	monSvc := monitoring.NewService(
		monitoring.NewErrorLogRepository(),
		cacheStore,
	)
	authSvc := authmod.NewService(authmod.NewUserRepository()).
		WithSecurityRecorder(securityRecorderAdapter{security: secSvc})

	return Services{
		Auth:       authSvc,
		Catalog:    catSvc,
		Inventory:  invSvc,
		Inbound:    inbSvc,
		Outbound:   outSvc,
		Shipping:   shpSvc,
		Security:   secSvc,
		Monitoring: monSvc,
		Dashboard:  dashboard.NewService(cacheStore),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

type catalogBarcodeAdapter struct {
	catalog *catalog.Service
}

func (a catalogBarcodeAdapter) LookupBarcode(ctx context.Context, code string) (inbound.BarcodeMatch, error) {
	b, err := a.catalog.LookupBarcode(ctx, code)
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) || db.IsNotFound(err) {
			return inbound.BarcodeMatch{}, inbound.ErrNotFound
		}
		return inbound.BarcodeMatch{}, err
	}
	if b.Product == nil {
		return inbound.BarcodeMatch{}, inbound.ErrNotFound
	}

	return inbound.BarcodeMatch{
		Code:        b.Code,
		Label:       b.Label,
		PackQty:     b.PackQty,
		ProductID:   b.ProductID,
		ProductName: b.Product.Name,
		ProductSKU:  b.Product.SKU,
	}, nil
}

type inventoryReceiverAdapter struct {
	inventory *inventory.Service
}

func (a inventoryReceiverAdapter) Receive(ctx context.Context, in inbound.ReceiveStockInput) error {
	_, err := a.inventory.Receive(ctx, inventory.MutateInput{
		ProductID:      in.ProductID,
		LocationID:     in.LocationID,
		Qty:            in.Qty,
		ReferenceType:  in.ReferenceType,
		ReferenceID:    in.ReferenceID,
		IdempotencyKey: in.IdempotencyKey,
		Note:           in.Note,
	})
	return err
}

type outboundBarcodeAdapter struct {
	catalog *catalog.Service
}

func (a outboundBarcodeAdapter) LookupBarcode(ctx context.Context, code string) (outbound.BarcodeMatch, error) {
	b, err := a.catalog.LookupBarcode(ctx, code)
	if err != nil {
		if errors.Is(err, catalog.ErrNotFound) || db.IsNotFound(err) {
			return outbound.BarcodeMatch{}, outbound.ErrNotFound
		}
		return outbound.BarcodeMatch{}, err
	}
	if b.Product == nil {
		return outbound.BarcodeMatch{}, outbound.ErrNotFound
	}

	return outbound.BarcodeMatch{
		Code:        b.Code,
		Label:       b.Label,
		PackQty:     b.PackQty,
		ProductID:   b.ProductID,
		ProductName: b.Product.Name,
		ProductSKU:  b.Product.SKU,
	}, nil
}

type inventoryAllocatorAdapter struct {
	inventory *inventory.Service
}

func (a inventoryAllocatorAdapter) Reserve(ctx context.Context, in outbound.StockReserveInput) error {
	_, err := a.inventory.Reserve(ctx, inventory.MutateInput{
		ProductID:      in.ProductID,
		LocationID:     in.LocationID,
		Qty:            in.Qty,
		ReferenceType:  in.ReferenceType,
		ReferenceID:    in.ReferenceID,
		IdempotencyKey: in.IdempotencyKey,
		Note:           in.Note,
	})
	if errors.Is(err, inventory.ErrInsufficientStock) {
		return outbound.ErrInsufficientStock
	}
	return err
}

func (a inventoryAllocatorAdapter) Release(ctx context.Context, in outbound.StockReserveInput) error {
	_, err := a.inventory.Release(ctx, inventory.MutateInput{
		ProductID:      in.ProductID,
		LocationID:     in.LocationID,
		Qty:            in.Qty,
		ReferenceType:  in.ReferenceType,
		ReferenceID:    in.ReferenceID,
		IdempotencyKey: in.IdempotencyKey,
		Note:           in.Note,
	})
	return err
}

type outboundOrderAdapter struct {
	outbound *outbound.Service
}

func (a outboundOrderAdapter) MarkShipped(ctx context.Context, orderID int64) (shipping.OrderInfo, error) {
	ord, items, err := a.outbound.MarkShipped(ctx, orderID)
	if err != nil {
		if errors.Is(err, outbound.ErrInvalidStatusTransition) || errors.Is(err, outbound.ErrAlreadyShipped) {
			return shipping.OrderInfo{}, shipping.ErrOrderNotReadyToShip
		}
		if errors.Is(err, outbound.ErrNotFound) || db.IsNotFound(err) {
			return shipping.OrderInfo{}, shipping.ErrNotFound
		}
		return shipping.OrderInfo{}, err
	}

	outItems := make([]shipping.OrderItemInfo, 0, len(items))
	for _, it := range items {
		outItems = append(outItems, shipping.OrderItemInfo{
			ID:         it.ID,
			ProductID:  it.ProductID,
			LocationID: it.LocationID,
			OrderedQty: it.OrderedQty,
			PackedQty:  it.PackedQty,
		})
	}

	return shipping.OrderInfo{
		ID:          ord.ID,
		OrderNumber: ord.OrderNumber,
		Status:      ord.Status,
		Items:       outItems,
	}, nil
}

type inventoryFulfillerAdapter struct {
	inventory *inventory.Service
}

func (a inventoryFulfillerAdapter) FulfillReserved(ctx context.Context, in shipping.FulfillStockInput) error {
	_, err := a.inventory.FulfillReserved(ctx, inventory.MutateInput{
		ProductID:      in.ProductID,
		LocationID:     in.LocationID,
		Qty:            in.Qty,
		ReferenceType:  in.ReferenceType,
		ReferenceID:    in.ReferenceID,
		IdempotencyKey: in.IdempotencyKey,
		Note:           in.Note,
	})
	if errors.Is(err, inventory.ErrInsufficientStock) {
		return shipping.ErrInsufficientStock
	}
	if errors.Is(err, inventory.ErrInvalidReserved) {
		return shipping.ErrInvalidReserved
	}
	return err
}

type securityRecorderAdapter struct {
	security *security.Service
}

func (a securityRecorderAdapter) RecordLoginStrike(ctx context.Context, ip, eventType, path, ua, detail string) {
	a.security.RecordStrikeAndMaybeBan(
		ctx,
		ip,
		eventType,
		"POST",
		path,
		ua,
		detail,
		nil,
		8,
		30*time.Minute,
		security.EventLoginFailed,
		security.EventLoginThrottled,
	)
}
