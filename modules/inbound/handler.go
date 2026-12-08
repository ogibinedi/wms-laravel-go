package inbound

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

func (h *Handler) SuppliersIndex(r *web.Request) *web.Response {
	search := r.URL.Query().Get("search")
	trashed := r.URL.Query().Get("trashed") == "1"
	svc := h.service(r)

	list, err := svc.ListSuppliers(r, search, trashed, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	trashedCount, err := svc.CountTrashedSuppliers(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Suppliers/Index", inertia.Props{
		"suppliers":    list.WithQueryString(),
		"trashedCount": trashedCount,
		"filters":      map[string]any{"search": search, "trashed": trashed},
	})
}

func (h *Handler) SuppliersCreate(r *web.Request) *web.Response {
	return inertia.Render("Suppliers/Form", inertia.Props{"supplier": nil})
}

func (h *Handler) SuppliersStore(r *web.Request) *web.Response {
	var form SupplierForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sup, err := h.service(r).CreateSupplier(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier \""+sup.Name+"\" berhasil ditambahkan.")

	return web.RedirectRoute("suppliers.index")
}

func (h *Handler) SuppliersEdit(r *web.Request) *web.Response {
	sup, res := h.findSupplier(r)
	if res != nil {
		return res
	}

	return inertia.Render("Suppliers/Form", inertia.Props{"supplier": sup})
}

func (h *Handler) SuppliersUpdate(r *web.Request) *web.Response {
	sup, res := h.findSupplier(r)
	if res != nil {
		return res
	}

	form := SupplierForm{ignoreID: sup.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := h.service(r).UpdateSupplier(r, &sup, form.input()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier \""+sup.Name+"\" berhasil diperbarui.")

	return web.RedirectRoute("suppliers.index")
}

func (h *Handler) SuppliersDestroy(r *web.Request) *web.Response {
	sup, res := h.findSupplier(r)
	if res != nil {
		return res
	}

	if err := h.service(r).DeleteSupplier(r, &sup); err != nil {
		if errors.Is(err, ErrSupplierHasReceipts) {
			inertia.Flash(r, "error", "Supplier \""+sup.Name+"\" sudah memiliki dokumen penerimaan.")
			return web.RedirectRoute("suppliers.index").WithStatus(http.StatusSeeOther)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Supplier \""+sup.Name+"\" dipindahkan ke sampah.")

	return web.RedirectRoute("suppliers.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) SuppliersRestore(r *web.Request) *web.Response {
	id, res := parseID(r, "supplier")
	if res != nil {
		return res
	}

	sup, err := h.service(r).RestoreSupplier(r, id)
	if err != nil {
		return failInbound(err)
	}

	inertia.Flash(r, "success", "Supplier \""+sup.Name+"\" berhasil dipulihkan.")

	return web.RedirectRoute("suppliers.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) SuppliersForceDestroy(r *web.Request) *web.Response {
	id, res := parseID(r, "supplier")
	if res != nil {
		return res
	}

	sup, err := h.service(r).ForceDeleteSupplier(r, id)
	if err != nil {
		return failInbound(err)
	}

	inertia.Flash(r, "success", "Supplier \""+sup.Name+"\" dihapus permanen.")

	return web.Redirect("/suppliers?trashed=1").WithStatus(http.StatusSeeOther)
}

func (h *Handler) Index(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	status := q.Get("status")

	list, err := h.service(r).ListReceipts(r, search, status, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inbound/Index", inertia.Props{
		"receipts": list.WithQueryString(),
		"statuses": ValidStatuses,
		"filters": map[string]any{
			"search": search,
			"status": status,
		},
	})
}

func (h *Handler) Create(r *web.Request) *web.Response {
	svc := h.service(r)
	suppliers, err := svc.ListActiveSuppliers(r)
	if err != nil {
		return web.Fail(err)
	}
	locations, err := svc.ListActiveLocations(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inbound/Create", inertia.Props{
		"suppliers": suppliers,
		"locations": locations,
	})
}

func (h *Handler) Store(r *web.Request) *web.Response {
	var form CreateReceiptForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	rec, err := h.service(r).CreateReceipt(r, form.input())
	if err != nil {
		if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
			return web.Invalid("supplier_id", "Supplier atau lokasi gudang tidak ditemukan.")
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Dokumen "+rec.ReceiptNumber+" siap untuk penerimaan & scan.")

	return web.RedirectRoute("inbound.show", "receipt", rec.ID)
}

func (h *Handler) Show(r *web.Request) *web.Response {
	id, res := parseID(r, "receipt")
	if res != nil {
		return res
	}

	svc := h.service(r)
	rec, err := svc.FindReceiptWithDetails(r, id)
	if err != nil {
		return failInbound(err)
	}
	scans, err := svc.ListRecentScans(r, id, 20)
	if err != nil {
		return web.Fail(err)
	}
	products, err := svc.ListActiveProducts(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inbound/Show", inertia.Props{
		"receipt":  rec,
		"scans":    scans,
		"products": products,
	})
}

func (h *Handler) SaveItem(r *web.Request) *web.Response {
	id, res := parseID(r, "receipt")
	if res != nil {
		return res
	}

	var form SaveItemForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := h.service(r).SaveItem(r, id, form.input()); err != nil {
		switch {
		case errors.Is(err, ErrReceiptNotDraft):
			inertia.Flash(r, "error", "Dokumen sudah selesai atau dibatalkan.")
			return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return failInbound(err)
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Item penerimaan disimpan.")

	return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) DestroyItem(r *web.Request) *web.Response {
	receiptID, res := parseID(r, "receipt")
	if res != nil {
		return res
	}
	itemID, res := parseID(r, "item")
	if res != nil {
		return res
	}

	if err := h.service(r).RemoveItem(r, receiptID, itemID); err != nil {
		if errors.Is(err, ErrReceiptNotDraft) {
			inertia.Flash(r, "error", "Dokumen sudah selesai atau dibatalkan.")
			return web.RedirectRoute("inbound.show", "receipt", receiptID).WithStatus(http.StatusSeeOther)
		}
		return failInbound(err)
	}

	inertia.Flash(r, "success", "Item dihapus dari dokumen.")

	return web.RedirectRoute("inbound.show", "receipt", receiptID).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Complete(r *web.Request) *web.Response {
	id, res := parseID(r, "receipt")
	if res != nil {
		return res
	}

	form, _ := r.Bind[VersionForm]()

	rec, err := h.service(r).CompleteReceipt(r, id, form.Version)
	if err != nil {
		switch {
		case errors.Is(err, ErrEmptyReceipt):
			inertia.Flash(r, "error", "Tambahkan atau scan minimal 1 item dengan jumlah diterima > 0.")
		case errors.Is(err, ErrReceiptNotDraft):
			inertia.Flash(r, "error", "Dokumen sudah diproses sebelumnya.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen baru saja diubah staf lain. Muat ulang halaman.")
		default:
			return failInbound(err)
		}
		return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Penerimaan "+rec.ReceiptNumber+" selesai. Stok gudang bertambah.")

	return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Cancel(r *web.Request) *web.Response {
	id, res := parseID(r, "receipt")
	if res != nil {
		return res
	}

	form, _ := r.Bind[VersionForm]()

	rec, err := h.service(r).CancelReceipt(r, id, form.Version)
	if err != nil {
		switch {
		case errors.Is(err, ErrReceiptNotDraft):
			inertia.Flash(r, "error", "Dokumen sudah diproses sebelumnya.")
		case errors.Is(err, ErrVersionConflict):
			inertia.Flash(r, "error", "Dokumen baru saja diubah staf lain.")
		default:
			return failInbound(err)
		}
		return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
	}

	inertia.Flash(r, "success", "Dokumen "+rec.ReceiptNumber+" dibatalkan.")

	return web.RedirectRoute("inbound.show", "receipt", id).WithStatus(http.StatusSeeOther)
}

func (h *Handler) Scan(r *web.Request) *web.Response {
	id, res := parseID(r, "receipt")
	if res != nil {
		return web.JSON(map[string]string{"message": "Dokumen tidak ditemukan."}).WithStatus(http.StatusNotFound)
	}

	var form ScanBarcodeForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	resScan, err := h.service(r).ScanBarcode(r, id, form.input())
	if err != nil {
		switch {
		case errors.Is(err, ErrBarcodeNotFound):
			return web.JSON(map[string]string{"message": "Barcode tidak terdaftar pada produk aktif."}).WithStatus(http.StatusNotFound)
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return web.JSON(map[string]string{"message": "Dokumen penerimaan tidak ditemukan."}).WithStatus(http.StatusNotFound)
		case errors.Is(err, ErrReceiptNotDraft):
			return web.JSON(map[string]string{"message": "Dokumen penerimaan sudah selesai atau dibatalkan."}).WithStatus(http.StatusConflict)
		default:
			return web.Fail(err)
		}
	}

	return web.JSON(resScan)
}

func (h *Handler) findSupplier(r *web.Request) (Supplier, *web.Response) {
	id, res := parseID(r, "supplier")
	if res != nil {
		return Supplier{}, res
	}

	sup, err := h.service(r).FindSupplier(r, id)
	if err != nil {
		return Supplier{}, failInbound(err)
	}
	return sup, nil
}

func parseID(r *web.Request, param string) (int64, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return 0, web.Abort(http.StatusNotFound)
	}
	return id, nil
}

func failInbound(err error) *web.Response {
	if errors.Is(err, ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}
