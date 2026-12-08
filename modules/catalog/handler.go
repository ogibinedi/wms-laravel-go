package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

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

func (h *Handler) Index(r *web.Request) *web.Response {
	search := r.URL.Query().Get("search")
	trashed := r.URL.Query().Get("trashed") == "1"
	svc := h.service(r)

	list, err := svc.List(r, search, trashed, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	trashedCount, err := svc.CountTrashed(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Index", inertia.Props{
		"products":     list.WithQueryString(),
		"trashedCount": trashedCount,
		"filters":      map[string]any{"search": search, "trashed": trashed},
	})
}

func (h *Handler) Create(r *web.Request) *web.Response {
	return inertia.Render("Products/Form", inertia.Props{"product": nil})
}

func (h *Handler) Store(r *web.Request) *web.Response {
	var form ProductForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	p, err := h.service(r).Create(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Produk \""+p.Name+"\" berhasil ditambahkan.")

	return web.RedirectRoute("products.index")
}

func (h *Handler) Show(r *web.Request) *web.Response {
	id, res := parseID(r, "product")
	if res != nil {
		return res
	}

	p, err := h.service(r).FindWithBarcodes(r, id)
	if err != nil {
		return failCatalog(err)
	}

	return inertia.Render("Products/Show", inertia.Props{"product": p})
}

func (h *Handler) Edit(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	return inertia.Render("Products/Form", inertia.Props{"product": p})
}

func (h *Handler) Update(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	form := ProductForm{ignoreID: p.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := h.service(r).Update(r, &p, form.input()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Produk \""+p.Name+"\" berhasil diperbarui.")

	return web.RedirectRoute("products.index")
}

func (h *Handler) Destroy(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	if err := h.service(r).Delete(r, &p); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Produk \""+p.Name+"\" dipindahkan ke sampah.")

	return web.RedirectRoute("products.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) Restore(r *web.Request) *web.Response {
	id, res := parseID(r, "product")
	if res != nil {
		return res
	}

	p, err := h.service(r).Restore(r, id)
	if err != nil {
		return failCatalog(err)
	}

	inertia.Flash(r, "success", "Produk \""+p.Name+"\" berhasil dipulihkan.")

	return web.RedirectRoute("products.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) ForceDestroy(r *web.Request) *web.Response {
	id, res := parseID(r, "product")
	if res != nil {
		return res
	}

	p, err := h.service(r).ForceDelete(r, id)
	if err != nil {
		return failCatalog(err)
	}
	if p.ImagePath != nil && *p.ImagePath != "" {
		_ = storage.Delete(r, *p.ImagePath)
	}

	inertia.Flash(r, "success", "Produk \""+p.Name+"\" dihapus permanen.")

	return web.Redirect("/products?trashed=1").WithStatus(http.StatusSeeOther)
}

func (h *Handler) ShowImage(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}
	if p.ImagePath == nil || *p.ImagePath == "" {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *p.ImagePath)
}

func (h *Handler) StoreImage(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	var form ProductImageForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	storedPath, err := form.Image.Store(r, storage.From(r), "products")
	if err != nil {
		return web.Fail(err)
	}

	oldPath, err := h.service(r).SetImage(r, &p, &storedPath)
	if err != nil {
		_ = storage.Delete(r, storedPath)
		return web.Fail(err)
	}
	if oldPath != "" {
		_ = storage.Delete(r, oldPath)
	}

	inertia.Flash(r, "success", "Foto produk \""+p.Name+"\" berhasil disimpan.")

	return web.RedirectRoute("products.show", "product", p.ID)
}

func (h *Handler) DestroyImage(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	oldPath, err := h.service(r).SetImage(r, &p, nil)
	if err != nil {
		return web.Fail(err)
	}
	if oldPath != "" {
		_ = storage.Delete(r, oldPath)
	}

	inertia.Flash(r, "success", "Foto produk \""+p.Name+"\" berhasil dihapus.")

	return web.RedirectRoute("products.show", "product", p.ID).WithStatus(http.StatusSeeOther)
}

func (h *Handler) StoreBarcode(r *web.Request) *web.Response {
	p, res := h.findProduct(r)
	if res != nil {
		return res
	}

	var form BarcodeForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	b, err := h.service(r).AddBarcode(r, p.ID, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Barcode \""+b.Code+"\" berhasil ditambahkan.")

	return web.RedirectRoute("products.show", "product", p.ID)
}

func (h *Handler) SetPrimaryBarcode(r *web.Request) *web.Response {
	productID, res := parseID(r, "product")
	if res != nil {
		return res
	}
	barcodeID, res := parseID(r, "barcode")
	if res != nil {
		return res
	}

	b, err := h.service(r).SetPrimaryBarcode(r, productID, barcodeID)
	if err != nil {
		return failCatalog(err)
	}

	inertia.Flash(r, "success", "Barcode \""+b.Code+"\" dijadikan barcode utama.")

	return web.RedirectRoute("products.show", "product", productID).WithStatus(http.StatusSeeOther)
}

func (h *Handler) DestroyBarcode(r *web.Request) *web.Response {
	productID, res := parseID(r, "product")
	if res != nil {
		return res
	}
	barcodeID, res := parseID(r, "barcode")
	if res != nil {
		return res
	}

	b, err := h.service(r).DeleteBarcode(r, productID, barcodeID)
	if err != nil {
		return failCatalog(err)
	}

	inertia.Flash(r, "success", "Barcode \""+b.Code+"\" berhasil dihapus.")

	return web.RedirectRoute("products.show", "product", productID).WithStatus(http.StatusSeeOther)
}

func (h *Handler) LookupBarcode(r *web.Request) *web.Response {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		return web.JSON(map[string]string{"message": "Kode barcode wajib diisi."}).WithStatus(http.StatusUnprocessableEntity)
	}

	b, err := h.service(r).LookupBarcode(r, code)
	if err != nil {
		if errors.Is(err, ErrNotFound) || db.IsNotFound(err) {
			return web.JSON(map[string]string{"message": "Barcode tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"barcode": b,
		"product": b.Product,
	})
}

func (h *Handler) findProduct(r *web.Request) (Product, *web.Response) {
	id, res := parseID(r, "product")
	if res != nil {
		return Product{}, res
	}

	p, err := h.service(r).Find(r, id)
	if err != nil {
		return Product{}, failCatalog(err)
	}

	return p, nil
}

func parseID(r *web.Request, param string) (int64, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return 0, web.Abort(http.StatusNotFound)
	}

	return id, nil
}

func failCatalog(err error) *web.Response {
	if errors.Is(err, ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}

	return web.Fail(err)
}
