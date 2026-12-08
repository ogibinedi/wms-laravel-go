package inventory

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
	locationID, _ := strconv.ParseInt(q.Get("location_id"), 10, 64)
	lowStock := q.Get("low_stock") == "1"

	svc := h.service(r)
	balances, err := svc.ListBalances(r, search, locationID, lowStock, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	summary, err := svc.Summary(r)
	if err != nil {
		return web.Fail(err)
	}
	locations, err := svc.ListActiveLocations(r)
	if err != nil {
		return web.Fail(err)
	}
	products, err := svc.ListActiveProducts(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inventory/Index", inertia.Props{
		"balances":  balances.WithQueryString(),
		"summary":   summary,
		"locations": locations,
		"products":  products,
		"filters": map[string]any{
			"search":      search,
			"location_id": locationID,
			"low_stock":   lowStock,
		},
	})
}

func (h *Handler) Adjust(r *web.Request) *web.Response {
	var form AdjustForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := h.service(r).Adjust(r, form.input()); err != nil {
		switch {
		case errors.Is(err, ErrInvalidNewOnHand):
			return web.Invalid("new_on_hand", "Stok fisik baru tidak boleh kurang dari stok reserved.")
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return web.Invalid("product_id", "Produk atau lokasi rak tidak ditemukan.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Stock opname berhasil disimpan.")

	return web.RedirectRoute("inventory.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) Transfer(r *web.Request) *web.Response {
	var form TransferForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := h.service(r).Transfer(r, form.input()); err != nil {
		switch {
		case errors.Is(err, ErrSameLocation):
			return web.Invalid("to_location_id", "Lokasi tujuan harus berbeda dengan lokasi asal.")
		case errors.Is(err, ErrInsufficientStock):
			return web.Invalid("qty", "Stok tersedia di lokasi asal tidak mencukupi.")
		case errors.Is(err, ErrInvalidQty):
			return web.Invalid("qty", "Jumlah transfer minimal 1.")
		case errors.Is(err, ErrNotFound) || db.IsNotFound(err):
			return web.Invalid("product_id", "Produk atau lokasi rak tidak ditemukan.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Transfer stok antar rak berhasil.")

	return web.RedirectRoute("inventory.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) Movements(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	locationID, _ := strconv.ParseInt(q.Get("location_id"), 10, 64)
	movementType := q.Get("movement_type")

	svc := h.service(r)
	list, err := svc.ListMovements(r, search, locationID, movementType, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	locations, err := svc.ListActiveLocations(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inventory/Movements", inertia.Props{
		"movements":     list.WithQueryString(),
		"locations":     locations,
		"movementTypes": ValidMovementTypes,
		"filters": map[string]any{
			"search":        search,
			"location_id":   locationID,
			"movement_type": movementType,
		},
	})
}

func (h *Handler) LocationsIndex(r *web.Request) *web.Response {
	search := r.URL.Query().Get("search")
	trashed := r.URL.Query().Get("trashed") == "1"
	svc := h.service(r)

	list, err := svc.ListLocations(r, search, trashed, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}
	trashedCount, err := svc.CountTrashedLocations(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Locations/Index", inertia.Props{
		"locations":    list.WithQueryString(),
		"trashedCount": trashedCount,
		"filters":      map[string]any{"search": search, "trashed": trashed},
	})
}

func (h *Handler) LocationsCreate(r *web.Request) *web.Response {
	return inertia.Render("Locations/Form", inertia.Props{
		"location": nil,
		"zones":    ValidZones,
	})
}

func (h *Handler) LocationsStore(r *web.Request) *web.Response {
	var form LocationForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	loc, err := h.service(r).CreateLocation(r, form.input())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Lokasi rak \""+loc.Code+"\" berhasil ditambahkan.")

	return web.RedirectRoute("locations.index")
}

func (h *Handler) LocationsEdit(r *web.Request) *web.Response {
	loc, res := h.findLocation(r)
	if res != nil {
		return res
	}

	return inertia.Render("Locations/Form", inertia.Props{
		"location": loc,
		"zones":    ValidZones,
	})
}

func (h *Handler) LocationsUpdate(r *web.Request) *web.Response {
	loc, res := h.findLocation(r)
	if res != nil {
		return res
	}

	form := LocationForm{ignoreID: loc.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := h.service(r).UpdateLocation(r, &loc, form.input()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Lokasi rak \""+loc.Code+"\" berhasil diperbarui.")

	return web.RedirectRoute("locations.index")
}

func (h *Handler) LocationsDestroy(r *web.Request) *web.Response {
	loc, res := h.findLocation(r)
	if res != nil {
		return res
	}

	if err := h.service(r).DeleteLocation(r, &loc); err != nil {
		if errors.Is(err, ErrLocationHasStock) {
			inertia.Flash(r, "error", "Lokasi rak \""+loc.Code+"\" masih memiliki stok. Pindahkan stok terlebih dahulu.")
			return web.RedirectRoute("locations.index").WithStatus(http.StatusSeeOther)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Lokasi rak \""+loc.Code+"\" dipindahkan ke sampah.")

	return web.RedirectRoute("locations.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) LocationsRestore(r *web.Request) *web.Response {
	id, res := parseID(r, "location")
	if res != nil {
		return res
	}

	loc, err := h.service(r).RestoreLocation(r, id)
	if err != nil {
		return failInventory(err)
	}

	inertia.Flash(r, "success", "Lokasi rak \""+loc.Code+"\" berhasil dipulihkan.")

	return web.RedirectRoute("locations.index").WithStatus(http.StatusSeeOther)
}

func (h *Handler) LocationsForceDestroy(r *web.Request) *web.Response {
	id, res := parseID(r, "location")
	if res != nil {
		return res
	}

	loc, err := h.service(r).ForceDeleteLocation(r, id)
	if err != nil {
		return failInventory(err)
	}

	inertia.Flash(r, "success", "Lokasi rak \""+loc.Code+"\" dihapus permanen.")

	return web.Redirect("/locations?trashed=1").WithStatus(http.StatusSeeOther)
}

func (h *Handler) findLocation(r *web.Request) (Location, *web.Response) {
	id, res := parseID(r, "location")
	if res != nil {
		return Location{}, res
	}

	loc, err := h.service(r).FindLocation(r, id)
	if err != nil {
		return Location{}, failInventory(err)
	}

	return loc, nil
}

func parseID(r *web.Request, param string) (int64, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return 0, web.Abort(http.StatusNotFound)
	}
	return id, nil
}

func failInventory(err error) *web.Response {
	if errors.Is(err, ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}
