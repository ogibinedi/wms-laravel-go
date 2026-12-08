package factories

import (
	"strconv"

	"go.laravel.com/factory"

	"app/modules/outbound"
)

var OutboundOrder = factory.New(func(fake *factory.Faker) outbound.OutboundOrder {
	return outbound.OutboundOrder{
		OrderNumber:  "OUT-" + strconv.Itoa(fake.Unique().Number(100000, 999999)),
		CustomerName: fake.Name(),
		Status:       outbound.StatusDraft,
		Version:      1,
	}
})
