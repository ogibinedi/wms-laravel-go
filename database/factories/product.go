package factories

import (
	"strconv"

	"go.laravel.com/factory"

	"app/modules/catalog"
)

var Product = factory.New(func(fake *factory.Faker) catalog.Product {
	return catalog.Product{
		Name:  fake.Words(2),
		SKU:   "SKU-" + strconv.Itoa(fake.Unique().Number(10000, 99999)),
		Price: int64(fake.Number(1_000, 1_000_000)),
		Stock: int64(fake.Number(0, 100)),
	}
})

var Barcode = factory.New(func(fake *factory.Faker) catalog.Barcode {
	return catalog.Barcode{
		Code:      "899" + strconv.Itoa(fake.Unique().Number(1000000000, 9999999999)),
		Label:     "Satuan",
		PackQty:   1,
		IsPrimary: false,
	}
})
