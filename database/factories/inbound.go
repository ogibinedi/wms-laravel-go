package factories

import (
	"strconv"

	"go.laravel.com/factory"

	"app/modules/inbound"
)

var Supplier = factory.New(func(fake *factory.Faker) inbound.Supplier {
	return inbound.Supplier{
		Code: "SUP-" + strconv.Itoa(fake.Unique().Number(100, 999)),
		Name: "PT " + fake.Company(),
	}
})
