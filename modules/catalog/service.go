package catalog

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/modules/shared"
)

const (
	PerPage         = 10
	barcodeCacheTTL = 5 * time.Minute
)

var ErrNotFound = errors.New("not found")

type ProductInput struct {
	Name        string
	SKU         string
	Price       int64
	Stock       int64
	Description string
}

func (in ProductInput) normalized() ProductInput {
	in.Name = strings.TrimSpace(in.Name)
	in.SKU = strings.ToUpper(strings.TrimSpace(in.SKU))
	in.Description = strings.TrimSpace(in.Description)

	return in
}

func (in ProductInput) description() *string {
	if in.Description == "" {
		return nil
	}

	return &in.Description
}

type BarcodeInput struct {
	Code      string
	Label     string
	PackQty   int
	IsPrimary bool
}

func (in BarcodeInput) normalized() BarcodeInput {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Label = strings.TrimSpace(in.Label)
	if in.Label == "" {
		in.Label = "Satuan"
	}
	if in.PackQty <= 0 {
		in.PackQty = 1
	}

	return in
}

type Service struct {
	products ProductRepository
	barcodes BarcodeRepository
	tx       shared.Transactor
	cache    shared.Cache
}

func NewService(products ProductRepository, barcodes BarcodeRepository, tx shared.Transactor) *Service {
	if tx == nil {
		tx = shared.NoopTransactor{}
	}

	return &Service{
		products: products,
		barcodes: barcodes,
		tx:       tx,
		cache:    shared.NoopCache{},
	}
}

func (s *Service) WithCache(c shared.Cache) *Service {
	if c != nil {
		s.cache = c
	}
	return s
}

func (s *Service) List(ctx context.Context, search string, trashed bool, page pagination.Page) (*pagination.Paginator[Product], error) {
	return s.products.Search(ctx, search, trashed, page)
}

func (s *Service) CountTrashed(ctx context.Context) (int, error) {
	return s.products.CountTrashed(ctx)
}

func (s *Service) Find(ctx context.Context, id int64) (Product, error) {
	return s.products.Find(ctx, id)
}

func (s *Service) FindWithBarcodes(ctx context.Context, id int64) (Product, error) {
	return s.products.FindWithBarcodes(ctx, id)
}

func (s *Service) Create(ctx context.Context, in ProductInput) (Product, error) {
	in = in.normalized()
	p := Product{
		Name:        in.Name,
		SKU:         in.SKU,
		Price:       in.Price,
		Stock:       in.Stock,
		Description: in.description(),
	}

	if err := s.products.Create(ctx, &p); err != nil {
		return Product{}, err
	}

	s.invalidateDashboard(ctx)
	return p, nil
}

func (s *Service) Update(ctx context.Context, p *Product, in ProductInput) error {
	in = in.normalized()

	if err := s.products.Update(ctx, p, db.Values{
		"name":        in.Name,
		"sku":         in.SKU,
		"price":       in.Price,
		"stock":       in.Stock,
		"description": in.description(),
	}); err != nil {
		return err
	}

	s.invalidateDashboard(ctx)
	s.invalidateProductBarcodes(ctx, p.ID)
	return nil
}

func (s *Service) Delete(ctx context.Context, p *Product) error {
	if err := s.products.Delete(ctx, p); err != nil {
		return err
	}

	s.invalidateDashboard(ctx)
	s.invalidateProductBarcodes(ctx, p.ID)
	return nil
}

func (s *Service) Restore(ctx context.Context, id int64) (Product, error) {
	p, err := s.products.FindTrashed(ctx, id)
	if err != nil {
		return Product{}, err
	}

	if err := s.products.Restore(ctx, &p); err != nil {
		return Product{}, err
	}

	s.invalidateDashboard(ctx)
	s.invalidateProductBarcodes(ctx, p.ID)
	return p, nil
}

func (s *Service) ForceDelete(ctx context.Context, id int64) (Product, error) {
	p, err := s.products.FindTrashed(ctx, id)
	if err != nil {
		return Product{}, err
	}

	codes := s.collectProductBarcodeCodes(ctx, p.ID)
	if err := s.products.ForceDelete(ctx, &p); err != nil {
		return Product{}, err
	}

	s.invalidateDashboard(ctx)
	s.invalidateBarcodeCodes(ctx, codes...)
	return p, nil
}

func (s *Service) SetImage(ctx context.Context, p *Product, imagePath *string) (string, error) {
	var oldPath string
	if p.ImagePath != nil {
		oldPath = *p.ImagePath
	}

	if err := s.products.Update(ctx, p, db.Values{
		"image_path": imagePath,
	}); err != nil {
		return "", err
	}
	p.ImagePath = imagePath

	s.invalidateDashboard(ctx)
	s.invalidateProductBarcodes(ctx, p.ID)

	if oldPath != "" && (imagePath == nil || *imagePath != oldPath) {
		return oldPath, nil
	}
	return "", nil
}

func (s *Service) AddBarcode(ctx context.Context, productID int64, in BarcodeInput) (Barcode, error) {
	in = in.normalized()
	var created Barcode

	err := s.tx.Transaction(ctx, func(txCtx context.Context) error {
		existing, err := s.barcodes.ListByProduct(txCtx, productID)
		if err != nil {
			return err
		}

		isPrimary := in.IsPrimary || len(existing) == 0
		if isPrimary && len(existing) > 0 {
			if err := s.barcodes.ClearPrimary(txCtx, productID); err != nil {
				return err
			}
		}

		b := Barcode{
			ProductID: productID,
			Code:      in.Code,
			Label:     in.Label,
			PackQty:   in.PackQty,
			IsPrimary: isPrimary,
		}
		if err := s.barcodes.Create(txCtx, &b); err != nil {
			return err
		}

		created = b
		return nil
	})
	if err != nil {
		return Barcode{}, err
	}

	s.invalidateDashboard(ctx)
	s.invalidateBarcodeCodes(ctx, created.Code)
	return created, nil
}

func (s *Service) SetPrimaryBarcode(ctx context.Context, productID, barcodeID int64) (Barcode, error) {
	b, err := s.barcodes.Find(ctx, barcodeID)
	if err != nil {
		return Barcode{}, err
	}
	if b.ProductID != productID {
		return Barcode{}, ErrNotFound
	}

	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		if err := s.barcodes.ClearPrimary(txCtx, productID); err != nil {
			return err
		}

		return s.barcodes.Update(txCtx, &b, db.Values{"is_primary": true})
	})
	if err != nil {
		return Barcode{}, err
	}

	s.invalidateDashboard(ctx)
	s.invalidateBarcodeCodes(ctx, b.Code)
	return b, nil
}

func (s *Service) DeleteBarcode(ctx context.Context, productID, barcodeID int64) (Barcode, error) {
	b, err := s.barcodes.Find(ctx, barcodeID)
	if err != nil {
		return Barcode{}, err
	}
	if b.ProductID != productID {
		return Barcode{}, ErrNotFound
	}

	err = s.tx.Transaction(ctx, func(txCtx context.Context) error {
		if err := s.barcodes.Delete(txCtx, &b); err != nil {
			return err
		}

		if !b.IsPrimary {
			return nil
		}

		rest, err := s.barcodes.ListByProduct(txCtx, productID)
		if err != nil {
			return err
		}
		if len(rest) > 0 {
			return s.barcodes.Update(txCtx, &rest[0], db.Values{"is_primary": true})
		}

		return nil
	})
	if err != nil {
		return Barcode{}, err
	}

	s.invalidateDashboard(ctx)
	s.invalidateBarcodeCodes(ctx, b.Code)
	return b, nil
}

func (s *Service) LookupBarcode(ctx context.Context, code string) (Barcode, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return Barcode{}, ErrNotFound
	}

	return shared.RememberJSON(ctx, s.cache, shared.CacheKeyBarcode(code), barcodeCacheTTL, func(ctx context.Context) (Barcode, error) {
		b, err := s.barcodes.FindByCode(ctx, code)
		if err != nil {
			return Barcode{}, err
		}
		if b.Product == nil || b.Product.DeletedAt != nil {
			return Barcode{}, ErrNotFound
		}
		return b, nil
	})
}

func (s *Service) invalidateDashboard(ctx context.Context) {
	shared.InvalidateOutsideTx(ctx, s.cache, shared.CacheKeyDashboardOverview)
}

func (s *Service) collectProductBarcodeCodes(ctx context.Context, productID int64) []string {
	barcodes, err := s.barcodes.ListByProduct(ctx, productID)
	if err != nil || len(barcodes) == 0 {
		return nil
	}
	codes := make([]string, 0, len(barcodes))
	for _, b := range barcodes {
		if b.Code != "" {
			codes = append(codes, b.Code)
		}
	}
	return codes
}

func (s *Service) invalidateProductBarcodes(ctx context.Context, productID int64) {
	codes := s.collectProductBarcodeCodes(ctx, productID)
	s.invalidateBarcodeCodes(ctx, codes...)
}

func (s *Service) invalidateBarcodeCodes(ctx context.Context, codes ...string) {
	if len(codes) == 0 {
		return
	}
	keys := make([]string, 0, len(codes))
	for _, code := range codes {
		if code != "" {
			keys = append(keys, shared.CacheKeyBarcode(code))
		}
	}
	shared.InvalidateOutsideTx(ctx, s.cache, keys...)
}
