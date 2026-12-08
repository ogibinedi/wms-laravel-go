package shipping

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

type CourierRepository interface {
	shared.SoftDeletableRepository[Courier]
	Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Courier], error)
	ListActive(ctx context.Context) ([]Courier, error)
	HasShipments(ctx context.Context, courierID int64) (bool, error)
}

type ShipmentRepository interface {
	List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[Shipment], error)
	FindWithDetails(ctx context.Context, id int64) (Shipment, error)
	LockByID(ctx context.Context, id int64) (Shipment, error)
	HasActiveForOrder(ctx context.Context, orderID int64) (bool, error)
	Create(ctx context.Context, s *Shipment) error
	UpdatePending(ctx context.Context, id, expectedVersion int64, values db.Values) (bool, error)
	UpdatePodImage(ctx context.Context, id int64, path *string) error
	TransitionOptimistic(ctx context.Context, id int64, expectedStatus, nextStatus string, expectedVersion int64, extra db.Values) (bool, error)
}

type ReferenceRepository interface {
	ListReadyOrders(ctx context.Context) ([]ReadyOrderRef, error)
	FindOrder(ctx context.Context, orderID int64) (OrderRef, error)
}

type courierRepository struct {
	shared.SoftDeleteBase[Courier]
}

func NewCourierRepository() CourierRepository {
	return courierRepository{
		SoftDeleteBase: shared.SoftDeleteBase[Courier]{
			Base: shared.Base[Courier]{DefaultOrder: "id"},
		},
	}
}

func (r courierRepository) Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Courier], error) {
	var scopes []shared.Scope[Courier]
	if trashed {
		scopes = append(scopes, shared.OnlyDeleted[Courier], func(q *model.Builder[Courier]) *model.Builder[Courier] {
			return q.Latest("deleted_at")
		})
	} else {
		scopes = append(scopes, shared.NotDeleted[Courier])
	}

	if term = strings.TrimSpace(term); term != "" {
		pattern := "%" + term + "%"
		scopes = append(scopes, func(q *model.Builder[Courier]) *model.Builder[Courier] {
			return q.WhereGroup(func(g *model.Builder[Courier]) *model.Builder[Courier] {
				return g.WhereLike("code", pattern, false).
					OrWhereLike("name", pattern, false).
					OrWhereLike("service_type", pattern, false)
			})
		})
	}

	return r.Paginate(ctx, page, scopes...)
}

func (courierRepository) ListActive(ctx context.Context) ([]Courier, error) {
	return model.Query[Courier]().
		Scope(shared.NotDeleted[Courier]).
		WhereEq("is_active", true).
		OrderBy("name").
		Get(ctx)
}

func (courierRepository) HasShipments(ctx context.Context, courierID int64) (bool, error) {
	return model.Query[Shipment]().
		WhereEq("courier_id", courierID).
		Exists(ctx)
}

type shipmentRepository struct{}

func NewShipmentRepository() ShipmentRepository {
	return shipmentRepository{}
}

func (shipmentRepository) List(ctx context.Context, search, status string, page pagination.Page) (*pagination.Paginator[Shipment], error) {
	q := model.Query[Shipment]().With("courier", "order")

	if status = strings.ToUpper(strings.TrimSpace(status)); status != "" {
		q = q.WhereEq("status", status)
	}
	if term := strings.TrimSpace(search); term != "" {
		pattern := "%" + term + "%"
		q = q.WhereGroup(func(g *model.Builder[Shipment]) *model.Builder[Shipment] {
			return g.WhereLike("shipment_number", pattern, false).
				OrWhereLike("tracking_number", pattern, false).
				OrWhereLike("note", pattern, false).
				OrWhereHas("order", func(oq *model.Builder[OrderRef]) *model.Builder[OrderRef] {
					return oq.WhereLike("order_number", pattern, false).OrWhereLike("customer_name", pattern, false)
				})
		})
	}

	return q.Latest("id").Paginate(ctx, page)
}

func (shipmentRepository) FindWithDetails(ctx context.Context, id int64) (Shipment, error) {
	return model.Query[Shipment]().
		With("courier", "order", "order.items", "order.items.product", "order.items.location").
		Find(ctx, id)
}

func (shipmentRepository) LockByID(ctx context.Context, id int64) (Shipment, error) {
	return model.Query[Shipment]().
		WhereEq("id", id).
		LockForUpdate().
		First(ctx)
}

func (shipmentRepository) HasActiveForOrder(ctx context.Context, orderID int64) (bool, error) {
	return model.Query[Shipment]().
		WhereEq("outbound_order_id", orderID).
		WhereNe("status", StatusCancelled).
		Exists(ctx)
}

func (shipmentRepository) Create(ctx context.Context, s *Shipment) error {
	return model.Create(ctx, s)
}

func (shipmentRepository) UpdatePending(ctx context.Context, id, expectedVersion int64, values db.Values) (bool, error) {
	v := db.Values{
		"version":    expectedVersion + 1,
		"updated_at": date.Now(ctx),
	}
	for k, val := range values {
		v[k] = val
	}

	affected, err := db.Table("shipments").
		WhereEq("id", id).
		WhereEq("status", StatusPending).
		WhereEq("version", expectedVersion).
		Update(ctx, v)
	return affected > 0, err
}

func (shipmentRepository) TransitionOptimistic(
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

	affected, err := db.Table("shipments").
		WhereEq("id", id).
		WhereEq("status", expectedStatus).
		WhereEq("version", expectedVersion).
		Update(ctx, values)
	return affected > 0, err
}

func (shipmentRepository) UpdatePodImage(ctx context.Context, id int64, path *string) error {
	_, err := db.Table("shipments").
		WhereEq("id", id).
		Update(ctx, db.Values{
			"pod_image_path": path,
			"updated_at":     date.Now(ctx),
		})
	return err
}

type referenceRepository struct{}

func NewReferenceRepository() ReferenceRepository {
	return referenceRepository{}
}

func (referenceRepository) ListReadyOrders(ctx context.Context) ([]ReadyOrderRef, error) {
	return db.Select[ReadyOrderRef](ctx, `
		SELECT
			o.id,
			o.order_number,
			o.customer_name,
			COALESCE(o.customer_phone, '') AS customer_phone,
			COUNT(oi.id) AS item_count,
			COALESCE(SUM(oi.ordered_qty), 0) AS total_units
		FROM outbound_orders o
		LEFT JOIN outbound_items oi ON oi.outbound_order_id = o.id
		WHERE o.status = 'READY_TO_SHIP'
			AND NOT EXISTS (
				SELECT 1 FROM shipments s
				WHERE s.outbound_order_id = o.id AND s.status <> 'CANCELLED'
			)
		GROUP BY o.id, o.order_number, o.customer_name, o.customer_phone
		ORDER BY o.packed_at DESC, o.id DESC
	`)
}

func (referenceRepository) FindOrder(ctx context.Context, orderID int64) (OrderRef, error) {
	return model.Query[OrderRef]().
		WhereEq("id", orderID).
		First(ctx)
}
