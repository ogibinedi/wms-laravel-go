package tests

import (
	"fmt"
	"sync/atomic"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/models"
)

var adminSeq atomic.Int64

func NewGuest(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// New returns a client authenticated as an admin user so existing feature tests
// can exercise domain behavior cleanly while RBAC tests use NewGuest / ActingAs.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client := NewGuest(t, with...)

	admin := models.User{
		Name:     "Test Admin",
		Email:    fmt.Sprintf("admin-%d@wms.test", adminSeq.Add(1)),
		Role:     models.RoleAdmin,
		IsActive: true,
		Password: "password-hash-placeholder",
	}
	if err := model.Create(client.Context(), &admin); err != nil {
		t.Fatalf("create default test admin: %v", err)
	}

	return client.ActingAs(&admin)
}
