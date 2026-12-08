package inventory

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/models"
	"app/modules/shared"
)

const PerPage = 15

var (
	ErrNotFound          = errors.New("not found")
	ErrInsufficientStock = errors.New("insufficient available stock")
	ErrInvalidQty        = errors.New("quantity must be positive")
	ErrSameLocation      = errors.New("source and destination locations must differ")
	ErrInvalidReserved   = errors.New("cannot release more than reserved")
	ErrLocationHasStock  = errors.New("location still holds stock")
	ErrInvalidNewOnHand  = errors.New("new on_hand cannot be less than reserved stock")
)

type LocationInput struct {
	Code     string
	Name     string
	Zone     string
	IsActive bool
}

func (in LocationInput) normalized() LocationInput {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.Zone = strings.ToUpper(strings.TrimSpace(in.Zone))
	if in.Zone == "" {
		in.Zone = ZoneStorage
	}
	return in
}

type MutateInput struct {
	ProductID      int64
	LocationID     int64
	Qty            int64
	ReferenceType  string
	ReferenceID    int64
	IdempotencyKey string
	Note           string
}

type AdjustInput struct {
	ProductID      int64
	LocationID     int64
	NewOnHand      int64
	IdempotencyKey string
	Note           string
}

type TransferInput struct {
	ProductID      int64
	FromLocationID int64
	ToLocationID   int64
	Qty            int64
	IdempotencyKey string
	Note           string
}

type TransferResult struct {
	Out Movement `json:"out"`
	In  Movement `json:"in"`
}

type Service struct {
	locations LocationRepository
	balances  BalanceRepository
	movements MovementRepository
	products  ProductLookupRepository
	tx        shared.Transactor
	cache     shared.Cache
}

func NewService(
	locations LocationRepository,
	balances BalanceRepository,
	movements MovementRepository,
	products ProductLookupRepository,
	tx shared.Transactor,
) *Service {
	if tx == nil {
		tx = shared.NoopTransactor{}
	}

	return &Service{
		locations: locations,
		balances:  balances,
		movements: movements,
		products:  products,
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

func (s *Service) ListLocations(ctx context.Context, search string, trashed bool, page pagination.Page) (*pagination.Paginator[Location], error) {
	return s.locations.Search(ctx, search, trashed, page)
}

func (s *Service) ListActiveLocations(ctx context.Context) ([]Location, error) {
	return s.locations.ListActive(ctx)
}

func (s *Service) CountTrashedLocations(ctx context.Context) (int, error) {
	return s.locations.CountTrashed(ctx)
}

func (s *Service) FindLocation(ctx context.Context, id int64) (Location, error) {
	return s.locations.Find(ctx, id)
}

func (s *Service) CreateLocation(ctx context.Context, in LocationInput) (Location, error) {
	in = in.normalized()
	loc := Location{
		Code:     in.Code,
		Name:     in.Name,
		Zone:     in.Zone,
		IsActive: in.IsActive,
	}
	if err := s.locations.Create(ctx, &loc); err != nil {
		return Location{}, err
	}
	s.invalidateDashboard(ctx)
	return loc, nil
}

func (s *Service) UpdateLocation(ctx context.Context, loc *Location, in LocationInput) error {
	in = in.normalized()
	if err := s.locations.Update(ctx, loc, db.Values{
		"code":      in.Code,
		"name":      in.Name,
		"zone":      in.Zone,
		"is_active": in.IsActive,
	}); err != nil {
		return err
	}
	s.invalidateDashboard(ctx)
	return nil
}

func (s *Service) DeleteLocation(ctx context.Context, loc *Location) error {
	hasStock, err := s.balances.HasStock(ctx, loc.ID)
	if err != nil {
		return err
	}
	if hasStock {
		return ErrLocationHasStock
	}
	if err := s.locations.Delete(ctx, loc); err != nil {
		return err
	}
	s.invalidateDashboard(ctx)
	return nil
}

func (s *Service) RestoreLocation(ctx context.Context, id int64) (Location, error) {
	loc, err := s.locations.FindTrashed(ctx, id)
	if err != nil {
		return Location{}, err
	}
	if err := s.locations.Restore(ctx, &loc); err != nil {
		return Location{}, err
	}
	s.invalidateDashboard(ctx)
	return loc, nil
}

func (s *Service) ForceDeleteLocation(ctx context.Context, id int64) (Location, error) {
	loc, err := s.locations.FindTrashed(ctx, id)
	if err != nil {
		return Location{}, err
	}
	if err := s.locations.ForceDelete(ctx, &loc); err != nil {
		return Location{}, err
	}
	s.invalidateDashboard(ctx)
	return loc, nil
}

func (s *Service) ListBalances(ctx context.Context, search string, locationID int64, lowStockOnly bool, page pagination.Page) (*pagination.Paginator[Balance], error) {
	return s.balances.List(ctx, search, locationID, lowStockOnly, page)
}

func (s *Service) ListMovements(ctx context.Context, search string, locationID int64, movementType string, page pagination.Page) (*pagination.Paginator[Movement], error) {
	return s.movements.List(ctx, search, locationID, movementType, page)
}

func (s *Service) Summary(ctx context.Context) (Summary, error) {
	return s.balances.Summary(ctx)
}

func (s *Service) ListActiveProducts(ctx context.Context) ([]ProductRef, error) {
	return s.products.ListActiveProducts(ctx)
}

func (s *Service) Receive(ctx context.Context, in MutateInput) (Movement, error) {
	return s.mutate(ctx, in, MovementIn, func(b *Balance, qty int64) (int64, bool, error) {
		b.OnHand += qty
		return qty, true, nil
	})
}

func (s *Service) Deduct(ctx context.Context, in MutateInput) (Movement, error) {
	return s.mutate(ctx, in, MovementOut, func(b *Balance, qty int64) (int64, bool, error) {
		if b.Available() < qty {
			return 0, false, ErrInsufficientStock
		}
		b.OnHand -= qty
		return -qty, true, nil
	})
}

func (s *Service) Reserve(ctx context.Context, in MutateInput) (Movement, error) {
	return s.mutate(ctx, in, MovementReserve, func(b *Balance, qty int64) (int64, bool, error) {
		if b.Available() < qty {
			return 0, false, ErrInsufficientStock
		}
		b.Reserved += qty
		return qty, false, nil
	})
}

func (s *Service) Release(ctx context.Context, in MutateInput) (Movement, error) {
	return s.mutate(ctx, in, MovementRelease, func(b *Balance, qty int64) (int64, bool, error) {
		if b.Reserved < qty {
			return 0, false, ErrInvalidReserved
		}
		b.Reserved -= qty
		return -qty, false, nil
	})
}

func (s *Service) FulfillReserved(ctx context.Context, in MutateInput) (Movement, error) {
	return s.mutate(ctx, in, MovementOut, func(b *Balance, qty int64) (int64, bool, error) {
		if b.Reserved < qty {
			return 0, false, ErrInvalidReserved
		}
		if b.OnHand < qty {
			return 0, false, ErrInsufficientStock
		}
		b.Reserved -= qty
		b.OnHand -= qty
		return -qty, true, nil
	})
}

func (s *Service) Adjust(ctx context.Context, in AdjustInput) (Movement, error) {
	if in.NewOnHand < 0 {
		return Movement{}, ErrInvalidNewOnHand
	}
	if err := s.ensureProductAndLocation(ctx, in.ProductID, in.LocationID); err != nil {
		return Movement{}, err
	}
	if err := s.balances.EnsureRow(ctx, in.ProductID, in.LocationID); err != nil {
		return Movement{}, err
	}

	key := strings.TrimSpace(in.IdempotencyKey)
	var out Movement

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		// Lock balance row first so duplicate concurrent keys serialize deterministically.
		b, err := s.balances.LockOrCreate(txCtx, in.ProductID, in.LocationID)
		if err != nil {
			return err
		}

		if existing, found, err := s.existingMovement(txCtx, key); err != nil {
			return err
		} else if found {
			out = existing
			return nil
		}

		if in.NewOnHand < b.Reserved {
			return ErrInvalidNewOnHand
		}

		delta := in.NewOnHand - b.OnHand
		b.OnHand = in.NewOnHand
		if err := s.balances.SaveBalance(txCtx, &b); err != nil {
			return err
		}
		if err := s.balances.SyncProductStock(txCtx, in.ProductID); err != nil {
			return err
		}

		m := Movement{
			ProductID:      in.ProductID,
			LocationID:     in.LocationID,
			MovementType:   MovementAdjustment,
			QtyDelta:       delta,
			BalanceAfter:   b.OnHand,
			ReservedAfter:  b.Reserved,
			IdempotencyKey: nullableString(key),
			PerformedBy:    models.ActorID(ctx),
			Note:           nullableString(in.Note),
		}
		if err := s.movements.Create(txCtx, &m); err != nil {
			return err
		}
		out = m
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return out, err
}

func (s *Service) Transfer(ctx context.Context, in TransferInput) (TransferResult, error) {
	if in.Qty <= 0 {
		return TransferResult{}, ErrInvalidQty
	}
	if in.FromLocationID == in.ToLocationID {
		return TransferResult{}, ErrSameLocation
	}
	if err := s.ensureProductAndLocation(ctx, in.ProductID, in.FromLocationID); err != nil {
		return TransferResult{}, err
	}
	if _, err := s.locations.Find(ctx, in.ToLocationID); err != nil {
		return TransferResult{}, err
	}

	firstID, secondID := in.FromLocationID, in.ToLocationID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	if err := s.balances.EnsureRow(ctx, in.ProductID, firstID); err != nil {
		return TransferResult{}, err
	}
	if err := s.balances.EnsureRow(ctx, in.ProductID, secondID); err != nil {
		return TransferResult{}, err
	}

	baseKey := strings.TrimSpace(in.IdempotencyKey)
	outKey, inKey := "", ""
	if baseKey != "" {
		outKey = baseKey + ":out"
		inKey = baseKey + ":in"
	}

	var result TransferResult
	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		// Lock source and destination in ascending location_id order to prevent
		// deadlocks when two transfers move stock in opposite directions.
		firstBal, err := s.balances.LockOrCreate(txCtx, in.ProductID, firstID)
		if err != nil {
			return err
		}
		secondBal, err := s.balances.LockOrCreate(txCtx, in.ProductID, secondID)
		if err != nil {
			return err
		}

		fromBal, toBal := &firstBal, &secondBal
		if in.FromLocationID != firstID {
			fromBal, toBal = &secondBal, &firstBal
		}

		if existingOut, found, err := s.existingMovement(txCtx, outKey); err != nil {
			return err
		} else if found {
			result.Out = existingOut
			if existingIn, foundIn, err := s.existingMovement(txCtx, inKey); err == nil && foundIn {
				result.In = existingIn
			}
			return nil
		}

		if fromBal.Available() < in.Qty {
			return ErrInsufficientStock
		}

		fromBal.OnHand -= in.Qty
		toBal.OnHand += in.Qty

		if err := s.balances.SaveBalance(txCtx, fromBal); err != nil {
			return err
		}
		if err := s.balances.SaveBalance(txCtx, toBal); err != nil {
			return err
		}

		actorID := models.ActorID(ctx)
		outMove := Movement{
			ProductID:      in.ProductID,
			LocationID:     in.FromLocationID,
			MovementType:   MovementTransferOut,
			QtyDelta:       -in.Qty,
			BalanceAfter:   fromBal.OnHand,
			ReservedAfter:  fromBal.Reserved,
			ReferenceType:  nullableString("transfer"),
			IdempotencyKey: nullableString(outKey),
			PerformedBy:    actorID,
			Note:           nullableString(in.Note),
		}
		if err := s.movements.Create(txCtx, &outMove); err != nil {
			return err
		}

		inMove := Movement{
			ProductID:      in.ProductID,
			LocationID:     in.ToLocationID,
			MovementType:   MovementTransferIn,
			QtyDelta:       in.Qty,
			BalanceAfter:   toBal.OnHand,
			ReservedAfter:  toBal.Reserved,
			ReferenceType:  nullableString("transfer"),
			ReferenceID:    &outMove.ID,
			IdempotencyKey: nullableString(inKey),
			PerformedBy:    actorID,
			Note:           nullableString(in.Note),
		}
		if err := s.movements.Create(txCtx, &inMove); err != nil {
			return err
		}

		result = TransferResult{Out: outMove, In: inMove}
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return result, err
}

func (s *Service) mutate(
	ctx context.Context,
	in MutateInput,
	moveType string,
	apply func(b *Balance, qty int64) (delta int64, syncStock bool, err error),
) (Movement, error) {
	if in.Qty <= 0 {
		return Movement{}, ErrInvalidQty
	}
	if err := s.ensureProductAndLocation(ctx, in.ProductID, in.LocationID); err != nil {
		return Movement{}, err
	}
	if err := s.balances.EnsureRow(ctx, in.ProductID, in.LocationID); err != nil {
		return Movement{}, err
	}

	key := strings.TrimSpace(in.IdempotencyKey)
	var out Movement

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		b, err := s.balances.LockOrCreate(txCtx, in.ProductID, in.LocationID)
		if err != nil {
			return err
		}

		if existing, found, err := s.existingMovement(txCtx, key); err != nil {
			return err
		} else if found {
			out = existing
			return nil
		}

		delta, syncStock, err := apply(&b, in.Qty)
		if err != nil {
			return err
		}

		if err := s.balances.SaveBalance(txCtx, &b); err != nil {
			return err
		}
		if syncStock {
			if err := s.balances.SyncProductStock(txCtx, in.ProductID); err != nil {
				return err
			}
		}

		var refID *int64
		if in.ReferenceID > 0 {
			refID = &in.ReferenceID
		}

		m := Movement{
			ProductID:      in.ProductID,
			LocationID:     in.LocationID,
			MovementType:   moveType,
			QtyDelta:       delta,
			BalanceAfter:   b.OnHand,
			ReservedAfter:  b.Reserved,
			ReferenceType:  nullableString(in.ReferenceType),
			ReferenceID:    refID,
			IdempotencyKey: nullableString(key),
			PerformedBy:    models.ActorID(ctx),
			Note:           nullableString(in.Note),
		}
		if err := s.movements.Create(txCtx, &m); err != nil {
			return err
		}
		out = m
		return nil
	})

	if err == nil {
		s.invalidateDashboard(ctx)
	}
	return out, err
}

func (s *Service) ensureProductAndLocation(ctx context.Context, productID, locationID int64) error {
	exists, err := s.products.ProductExists(ctx, productID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	if _, err := s.locations.Find(ctx, locationID); err != nil {
		return err
	}
	return nil
}

func (s *Service) existingMovement(ctx context.Context, key string) (Movement, bool, error) {
	if key == "" {
		return Movement{}, false, nil
	}
	m, err := s.movements.FindByIdempotencyKey(ctx, key)
	if err == nil {
		return m, true, nil
	}
	if db.IsNotFound(err) || errors.Is(err, ErrNotFound) {
		return Movement{}, false, nil
	}
	return Movement{}, false, err
}

func nullableString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
