package factories

import (
	"strconv"

	"go.laravel.com/factory"

	"app/modules/shipping"
)

var Courier = factory.New(func(fake *factory.Faker) shipping.Courier {
	return shipping.Courier{
		Code:     "KUR-" + strconv.Itoa(fake.Unique().Number(100, 999)),
		Name:     fake.Company() + " Express",
		IsActive: true,
	}
})
