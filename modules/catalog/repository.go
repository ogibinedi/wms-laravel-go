package catalog

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

type ProductRepository interface {
	shared.SoftDeletableRepository[Product]
	Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Product], error)
	FindWithBarcodes(ctx context.Context, id int64) (Product, error)
}

type BarcodeRepository interface {
	shared.Repository[Barcode]
	ListByProduct(ctx context.Context, productID int64) ([]Barcode, error)
	FindByCode(ctx context.Context, code string) (Barcode, error)
	ClearPrimary(ctx context.Context, productID int64) error
}

type productRepository struct {
	shared.SoftDeleteBase[Product]
}

func NewProductRepository() ProductRepository {
	return productRepository{
		SoftDeleteBase: shared.SoftDeleteBase[Product]{
			Base: shared.Base[Product]{DefaultOrder: "id"},
		},
	}
}

func (r productRepository) Search(ctx context.Context, term string, trashed bool, page pagination.Page) (*pagination.Paginator[Product], error) {
	scopes := []shared.Scope[Product]{withOrderedBarcodes}
	if trashed {
		scopes = append(scopes, shared.OnlyDeleted[Product], func(q *model.Builder[Product]) *model.Builder[Product] {
			return q.Latest("deleted_at")
		})
	} else {
		scopes = append(scopes, shared.NotDeleted[Product])
	}

	if term = strings.TrimSpace(term); term != "" {
		scopes = append(scopes, matchingProductOrBarcode(term))
	}

	return r.Paginate(ctx, page, scopes...)
}

func (productRepository) FindWithBarcodes(ctx context.Context, id int64) (Product, error) {
	return model.Query[Product]().
		Scope(shared.NotDeleted[Product]).
		Scope(withOrderedBarcodes).
		Find(ctx, id)
}

func withOrderedBarcodes(q *model.Builder[Product]) *model.Builder[Product] {
	return q.WithQuery("barcodes", orderedBarcodes)
}

func orderedBarcodes(q *model.Builder[Barcode]) *model.Builder[Barcode] {
	return q.OrderByDesc("is_primary").OrderBy("id")
}

func matchingProductOrBarcode(term string) shared.Scope[Product] {
	pattern := "%" + term + "%"

	return func(q *model.Builder[Product]) *model.Builder[Product] {
		return q.WhereGroup(func(g *model.Builder[Product]) *model.Builder[Product] {
			return g.WhereLike("name", pattern, false).
				OrWhereLike("sku", pattern, false).
				OrWhereHas("barcodes", func(bq *model.Builder[Barcode]) *model.Builder[Barcode] {
					return bq.WhereLike("code", pattern, false)
				})
		})
	}
}

type barcodeRepository struct {
	shared.Base[Barcode]
}

func NewBarcodeRepository() BarcodeRepository {
	return barcodeRepository{shared.Base[Barcode]{DefaultOrder: "id"}}
}

func (barcodeRepository) ListByProduct(ctx context.Context, productID int64) ([]Barcode, error) {
	return model.Query[Barcode]().
		WhereEq("product_id", productID).
		Scope(orderedBarcodes).
		Get(ctx)
}

func (barcodeRepository) FindByCode(ctx context.Context, code string) (Barcode, error) {
	return model.Query[Barcode]().
		With("product").
		WhereEq("code", code).
		First(ctx)
}

func (barcodeRepository) ClearPrimary(ctx context.Context, productID int64) error {
	_, err := model.Query[Barcode]().
		WhereEq("product_id", productID).
		WhereEq("is_primary", true).
		Update(ctx, db.Values{"is_primary": false})

	return err
}
