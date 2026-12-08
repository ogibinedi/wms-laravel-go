package outbound

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Handler struct {
	service func(context.Context) *Service
}

func NewHandler(resolve func(context.Context) *Service) *Handler {
	return &Handler{service: resolve}
}

func (h *Handler) Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	status := q.Get("status")

	list, err := h.service(r).ListOrders(r, search, status, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Outbound/Index", inertia.Props{
		"orders":   list.WithQueryString(),
		"statuses": AllStatuses,
		"filters": map[string]any{
			"search": search,
			"status": status,
		},
	})
}

func (h *Handler) Create(r *web.Request) *web.Response {
	return inertia.Render("Outbound/Create", inertia.Props{})
}

func (h *Handler) Store(r *web.Request) *web.Response {
	var form CreateOrderForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	order, err := h.service(r).CreateOrder(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Order "+order.OrderNumber+" dibuat. Tambahkan item yang dipesan.")

	return web.RedirectRoute("outbound.show", "order", order.ID)
}

func (h *Handler) Show(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}

	svc := h.service(r)
	order, err := svc.FindOrderWithDetails(r, id)
	if err != nil {
		return failOutbound(err)
	}
	scans, err := svc.ListRecentScans(r, id, 30)
	if err != nil {
		return web.Fail(err)
	}
	products, err := svc.ListActiveProducts(r)
	if err != nil {
		return web.Fail(err)
	}
	locations, err := svc.ListActiveLocations(r)
	if err != nil {
		return web.Fail(err)
	}
	balances, err := svc.ListAvailableBalances(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Outbound/Show", inertia.Props{
		"order":             order,
		"scans":             scans,
		"products":          products,
		"locations":         locations,
		"availableBalances": balances,
	})
}

func (h *Handler) SaveItem(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}

	var form SaveItemForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := h.service(r).SaveItem(r, id, form.input()); err != nil {
		switch {
		case errors.Is(err, ErrOrderNotDraft):
			inertia.Flash(r, "error", "Order bukan lagi berstatus DRAFT sehingga item tidak dapat diubah.")
			return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return failOutbound(err)
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Item order disimpan.")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) DestroyItem(r *web.Request) *web.Response {
	orderID, res := parseID(r, "order")
	if res != nil {
		return res
	}
	itemID, res := parseID(r, "item")
	if res != nil {
		return res
	}

	if err := h.service(r).RemoveItem(r, orderID, itemID); err != nil {
		if errors.Is(err, ErrOrderNotDraft) {
			inertia.Flash(r, "error", "Order bukan lagi berstatus DRAFT.")
			return web.RedirectRoute("outbound.show", "order", orderID).WithStatus(http.StatusSeeOther)
		}
		return failOutbound(err)
	}

	inertia.Flash(r, "success", "Item dihapus dari order.")

	return web.RedirectRoute("outbound.show", "order", orderID).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Reserve(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	order, err := h.service(r).ReserveOrder(r, id, form.Version)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmptyOrder):
			inertia.Flash(r, "error", "Tambahkan minimal 1 item dengan qty > 0 sebelum reservasi stok.")
		case errors.Is(err, ErrOrderNotDraft):
			inertia.Flash(r, "error", "Order sudah direservasi atau diproses sebelumnya.")
		case errors.Is(err, ErrInsufficientStock):
			inertia.Flash(r, "error", "Stok tersedia di rak tidak mencukupi untuk reservasi order ini.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Order baru saja diubah staf lain. Muat ulang halaman.")
		default:
			return failOutbound(err)
		}
		return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Stok untuk "+order.OrderNumber+" berhasil direservasi. Siap untuk picking.")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) StartPicking(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	order, err := h.service(r).StartPicking(r, id, form.Version)
	if err != nil {
		return handleTransitionError(r, id, err, "Order harus berstatus RESERVED untuk memulai picking.")
	}

	inertia.Flash(r, "success", "Picking dimulai untuk "+order.OrderNumber+".")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) CompletePicking(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	order, err := h.service(r).CompletePicking(r, id, form.Version)
	if err != nil {
		if errors.Is(err, ErrIncompletePicking) {
			inertia.Flash(r, "error", "Semua item harus selesai di-pick (picked_qty = ordered_qty) sebelum masuk Packing.")
			return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
		}
		return handleTransitionError(r, id, err, "Order harus berstatus PICKING.")
	}

	inertia.Flash(r, "success", "Picking "+order.OrderNumber+" selesai. Lanjut verifikasi Packing.")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) CompletePacking(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	order, err := h.service(r).CompletePacking(r, id, form.Version)
	if err != nil {
		if errors.Is(err, ErrIncompletePacking) {
			inertia.Flash(r, "error", "Semua item harus selesai di-pack (packed_qty = ordered_qty) sebelum siap kirim.")
			return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
		}
		return handleTransitionError(r, id, err, "Order harus berstatus PACKING.")
	}

	inertia.Flash(r, "success", "Packing "+order.OrderNumber+" selesai. Order siap dikirim (READY_TO_SHIP).")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Cancel(r *web.Request) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return res
	}
	form, _ := r.Bind[VersionForm]()

	order, err := h.service(r).CancelOrder(r, id, form.Version)
	if err != nil {
		return handleTransitionError(r, id, err, "Order yang sudah siap kirim atau dibatalkan tidak bisa dibatalkan lagi.")
	}

	inertia.Flash(r, "success", "Order "+order.OrderNumber+" dibatalkan dan reservasi stok dilepas.")

	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) ScanPick(r *web.Request) *web.Response {
	return h.handleScan(r, func(ctx context.Context, orderID int64, in ScanInput) (ScanResult, error) {
		return h.service(r).ScanPick(ctx, orderID, in)
	})
}

func (h *Handler) ScanPack(r *web.Request) *web.Response {
	return h.handleScan(r, func(ctx context.Context, orderID int64, in ScanInput) (ScanResult, error) {
		return h.service(r).ScanPack(ctx, orderID, in)
	})
}

func (h *Handler) handleScan(
	r *web.Request,
	fn func(ctx context.Context, orderID int64, in ScanInput) (ScanResult, error),
) *web.Response {
	id, res := parseID(r, "order")
	if res != nil {
		return web.JSON(map[string]string{"message": "Order tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}

	var form ScanBarcodeForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	resScan, err := fn(r, id, form.input())
	if err != nil {
		switch {
		case errors.Is(err, ErrBarcodeNotFound):
			return web.JSON(map[string]string{"message": "Barcode tidak terdaftar pada produk aktif."}).WithStatus(http.StatusNotFound)
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return web.JSON(map[string]string{"message": "Order outbound tidak ditemukan."}).WithStatus(http.StatusNotFound)
		case errors.Is(err, ErrItemNotInOrder):
			return web.JSON(map[string]string{"message": "Produk dari barcode tersebut tidak ada di dalam order ini."}).WithStatus(http.StatusUnprocessableEntity)
		case errors.Is(err, ErrExceedsOrderedQty):
			return web.JSON(map[string]string{"message": "Jumlah scan melebihi sisa qty pesanan untuk picking."}).WithStatus(http.StatusUnprocessableEntity)
		case errors.Is(err, ErrExceedsPickedQty):
			return web.JSON(map[string]string{"message": "Jumlah scan melebihi sisa qty yang sudah di-pick untuk packing."}).WithStatus(http.StatusUnprocessableEntity)
		case errors.Is(err, ErrInvalidStatusTransition), errors.Is(err, ErrVersionConflict):
			return web.JSON(map[string]string{"message": "Status order tidak sesuai atau baru diubah staf lain."}).WithStatus(http.StatusConflict)
		default:
			return web.Fail(err)
		}
	}

	return web.JSON(resScan)
}

func handleTransitionError(r *web.Request, id int64, err error, statusMsg string) *web.Response {
	switch {
	case errors.Is(err, ErrInvalidStatusTransition):
		inertia.Flash(r, "error", statusMsg)
	case errors.Is(err, ErrVersionConflict):
		inertia.Flash(r, "error", "Order baru saja diubah staf lain. Muat ulang halaman.")
	default:
		return failOutbound(err)
	}
	return web.RedirectRoute("outbound.show", "order", id).WithStatus(http.StatusSeeOther)
}

func parseID(r *web.Request, param string) (int64, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return 0, web.Abort(http.StatusNotFound)
	}
	return id, nil
}

func failOutbound(err error) *web.Response {
	if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}
