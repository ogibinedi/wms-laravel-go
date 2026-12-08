package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "products", Run: products, WithoutEvents: true},
	{Name: "inventory", Run: inventorySeeder, WithoutEvents: true},
	{Name: "inbound", Run: inboundSeeder, WithoutEvents: true},
	{Name: "outbound", Run: outboundSeeder, WithoutEvents: true},
	{Name: "shipping", Run: shippingSeeder, WithoutEvents: true},
}

func database(ctx context.Context) error {
	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}
	now := time.Now().UTC()

	accounts := []struct {
		Name  string
		Email string
		Role  string
	}{
		{Name: "Test User", Email: "test@example.com", Role: models.RoleAdmin},
		{Name: "Admin Gudang", Email: "admin@wms.test", Role: models.RoleAdmin},
		{Name: "Staf Inbound", Email: "inbound@wms.test", Role: models.RoleInbound},
		{Name: "Staf Picker", Email: "picker@wms.test", Role: models.RolePicker},
		{Name: "Staf Packer", Email: "packer@wms.test", Role: models.RolePacker},
		{Name: "Staf Shipping", Email: "shipping@wms.test", Role: models.RoleShipping},
	}

	for _, acc := range accounts {
		exists, err := model.Query[models.User]().
			WhereEq("email", acc.Email).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			if _, err := db.Table("users").
				WhereEq("email", acc.Email).
				Update(ctx, db.Values{"role": acc.Role, "is_active": true}); err != nil {
				return err
			}
			continue
		}

		u := models.User{
			Name:            acc.Name,
			Email:           acc.Email,
			Role:            acc.Role,
			IsActive:        true,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
	}

	return nil
}
