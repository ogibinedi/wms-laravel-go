package factories

import (
	"strconv"

	"go.laravel.com/factory"

	"app/modules/inventory"
)

var Location = factory.New(func(fake *factory.Faker) inventory.Location {
	return inventory.Location{
		Code:     "RACK-" + strconv.Itoa(fake.Unique().Number(100, 999)),
		Name:     "Rak " + fake.Words(2),
		Zone:     inventory.ZoneStorage,
		IsActive: true,
	}
})
