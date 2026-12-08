package shipping

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

type Handler struct {
	service func(context.Context) *Service
}

func NewHandler(resolve func(context.Context) *Service) *Handler {
	return &Handler{service: resolve}
}

func (h *Handler) CouriersIndex(r *web.Request) *web.Response {
	search := r.URL.Query().Get("search")
	trashed := r.URL.Query().Get("trashed") == "1"
	svc := h.service(r)

	list, err := svc.ListCouriers(r, search, trashed, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	trashedCount, err := svc.CountTrashedCouriers(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Couriers/Index", inertia.Props{
		"couriers":     list.WithQueryString(),
		"trashedCount": trashedCount,
		"filters":      map[string]any{"search": search, "trashed": trashed},
	})
}

func (h *Handler) CouriersCreate(r *web.Request) *web.Response {
	return inertia.Render("Couriers/Form", inertia.Props{"courier": nil})
}

func (h *Handler) CouriersStore(r *web.Request) *web.Response {
	var form CourierForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	c, err := h.service(r).CreateCourier(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kurir \""+c.Name+"\" berhasil ditambahkan.")

	return web.RedirectRoute("couriers.index")
}

func (h *Handler) CouriersEdit(r *web.Request) *web.Response {
	c, res := h.findCourier(r)
	if res != nil {
		return res
	}

	return inertia.Render("Couriers/Form", inertia.Props{"courier": c})
}

func (h *Handler) CouriersUpdate(r *web.Request) *web.Response {
	c, res := h.findCourier(r)
	if res != nil {
		return res
	}

	form := CourierForm{ignoreID: c.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := h.service(r).UpdateCourier(r, &c, form.input()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kurir \""+c.Name+"\" berhasil diperbarui.")

	return web.RedirectRoute("couriers.index")
}

func (h *Handler) CouriersDestroy(r *web.Request) *web.Response {
	c, res := h.findCourier(r)
	if res != nil {
		return res
	}

	if err := h.service(r).DeleteCourier(r, &c); err != nil {
		if errors.Is(err, ErrCourierHasShipments) {
			inertia.Flash(r, "error", "Kurir \""+c.Name+"\" sudah memiliki riwayat pengiriman.")
			return web.RedirectRoute("couriers.index").WithStatus(http.StatusSeeOther)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Kurir \""+c.Name+"\" dipindahkan ke sampah.")

	return web.RedirectRoute("couriers.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) CouriersRestore(r *web.Request) *web.Response {
	id, res := parseID(r, "courier")
	if res != nil {
		return res
	}

	c, err := h.service(r).RestoreCourier(r, id)
	if err != nil {
		return failShipping(err)
	}

	inertia.Flash(r, "success", "Kurir \""+c.Name+"\" berhasil dipulihkan.")

	return web.RedirectRoute("couriers.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) CouriersForceDestroy(r *web.Request) *web.Response {
	id, res := parseID(r, "courier")
	if res != nil {
		return res
	}

	c, err := h.service(r).ForceDeleteCourier(r, id)
	if err != nil {
		return failShipping(err)
	}

	inertia.Flash(r, "success", "Kurir \""+c.Name+"\" dihapus permanen.")

	return web.Redirect("/couriers?trashed=1").WithStatus(http.StatusSeeOther)
}

func (h *Handler) Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	status := q.Get("status")
	svc := h.service(r)

	list, err := svc.ListShipments(r, search, status, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	readyOrders, err := svc.ListReadyOrders(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Shipping/Index", inertia.Props{
		"shipments":        list.WithQueryString(),
		"statuses":         AllStatuses,
		"readyOrdersCount": len(readyOrders),
		"filters": map[string]any{
			"search": search,
			"status": status,
		},
	})
}

func (h *Handler) Create(r *web.Request) *web.Response {
	svc := h.service(r)
	orders, err := svc.ListReadyOrders(r)
	if err != nil {
		return web.Fail(err)
	}
	couriers, err := svc.ListActiveCouriers(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Shipping/Create", inertia.Props{
		"readyOrders":     orders,
		"couriers":        couriers,
		"selectedOrderId": r.URL.Query().Get("order_id"),
	})
}

func (h *Handler) Store(r *web.Request) *web.Response {
	var form CreateShipmentForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sh, err := h.service(r).CreateShipment(r, form.input())
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotReadyToShip):
			return web.Invalid("outbound_order_id", "Order belum berstatus READY_TO_SHIP.")
		case errors.Is(err, ErrOrderAlreadyHasShipment):
			return web.Invalid("outbound_order_id", "Order ini sudah memiliki dokumen pengiriman aktif.")
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return web.Invalid("outbound_order_id", "Order atau kurir aktif tidak ditemukan.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Pengiriman "+sh.ShipmentNumber+" dibuat. Siap cetak label & serah-terima kurir.")

	return web.RedirectRoute("shipping.show", "shipment", sh.ID)
}

func (h *Handler) Show(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	svc := h.service(r)
	sh, err := svc.FindShipmentWithDetails(r, id)
	if err != nil {
		return failShipping(err)
	}
	couriers, err := svc.ListActiveCouriers(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Shipping/Show", inertia.Props{
		"shipment": sh,
		"couriers": couriers,
	})
}

func (h *Handler) Update(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	form := UpdateShipmentForm{ignoreID: id}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sh, err := h.service(r).UpdateShipment(r, id, form.input())
	if err != nil {
		switch {
		case errors.Is(err, ErrShipmentNotPending):
			inertia.Flash(r, "error", "Pengiriman yang sudah diserahkan atau dibatalkan tidak bisa diubah.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen pengiriman baru saja diubah staf lain.")
		default:
			return failShipping(err)
		}
		return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Detail pengiriman "+sh.ShipmentNumber+" diperbarui.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Dispatch(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	var form DispatchForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sh, err := h.service(r).DispatchShipment(r, id, form.input())
	if err != nil {
		switch {
		case errors.Is(err, ErrShipmentNotPending):
			inertia.Flash(r, "error", "Pengiriman sudah diproses atau dibatalkan sebelumnya.")
		case errors.Is(err, ErrOrderNotReadyToShip):
			inertia.Flash(r, "error", "Order outbound terkait tidak siap kirim atau sudah dikirim.")
		case errors.Is(err, ErrInsufficientStock), errors.Is(err, ErrInvalidReserved):
			inertia.Flash(r, "error", "Saldo fisik / reservasi stok gudang tidak mencukupi untuk dipotong.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen baru saja diubah staf lain. Muat ulang halaman.")
		default:
			return failShipping(err)
		}
		return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Serah-terima "+sh.ShipmentNumber+" selesai. Stok fisik gudang terpotong.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Deliver(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	sh, err := h.service(r).MarkDelivered(r, id, form.Version)
	if err != nil {
		switch {
		case errors.Is(err, ErrShipmentNotDispatched):
			inertia.Flash(r, "error", "Pengiriman harus berstatus DISPATCHED sebelum ditandai selesai diterima.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen baru saja diubah staf lain.")
		default:
			return failShipping(err)
		}
		return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Pengiriman "+sh.ShipmentNumber+" ditandai DITERIMA pelanggan.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Cancel(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	sh, err := h.service(r).CancelShipment(r, id, form.Version)
	if err != nil {
		switch {
		case errors.Is(err, ErrShipmentNotPending):
			inertia.Flash(r, "error", "Pengiriman yang sudah diserahkan ke kurir tidak bisa dibatalkan.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen baru saja diubah staf lain.")
		default:
			return failShipping(err)
		}
		return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Pengiriman "+sh.ShipmentNumber+" dibatalkan. Order tetap READY_TO_SHIP.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) ShowPod(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	sh, err := h.service(r).FindShipmentWithDetails(r, id)
	if err != nil {
		return failShipping(err)
	}
	if sh.PodImagePath == nil || *sh.PodImagePath == "" {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *sh.PodImagePath)
}

func (h *Handler) StorePod(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	var form PodImageForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	storedPath, err := form.Photo.Store(r, storage.From(r), "pod")
	if err != nil {
		return web.Fail(err)
	}

	oldPath, sh, err := h.service(r).SetPodImage(r, id, &storedPath)
	if err != nil {
		_ = storage.Delete(r, storedPath)
		if errors.Is(err, ErrShipmentCancelled) {
			inertia.Flash(r, "error", "Pengiriman yang dibatalkan tidak bisa dilampiri bukti kirim.")
			return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
		}
		return failShipping(err)
	}
	if oldPath != "" {
		_ = storage.Delete(r, oldPath)
	}

	inertia.Flash(r, "success", "Bukti pengiriman (POD) "+sh.ShipmentNumber+" berhasil disimpan.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) DestroyPod(r *web.Request) *web.Response {
	id, res := parseID(r, "shipment")
	if res != nil {
		return res
	}

	oldPath, sh, err := h.service(r).SetPodImage(r, id, nil)
	if err != nil {
		if errors.Is(err, ErrShipmentCancelled) {
			inertia.Flash(r, "error", "Pengiriman yang dibatalkan tidak dapat diubah.")
			return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
		}
		return failShipping(err)
	}
	if oldPath != "" {
		_ = storage.Delete(r, oldPath)
	}

	inertia.Flash(r, "success", "Bukti pengiriman (POD) "+sh.ShipmentNumber+" berhasil dihapus.")

	return web.RedirectRoute("shipping.show", "shipment", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) findCourier(r *web.Request) (Courier, *web.Response) {
	id, res := parseID(r, "courier")
	if res != nil {
		return Courier{}, res
	}

	c, err := h.service(r).FindCourier(r, id)
	if err != nil {
		return Courier{}, failShipping(err)
	}
	return c, nil
}

func parseID(r *web.Request, param string) (int64, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return 0, web.Abort(http.StatusNotFound)
	}
	return id, nil
}

func failShipping(err error) *web.Response {
	if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}
