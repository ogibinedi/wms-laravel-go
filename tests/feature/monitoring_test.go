package feature_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/factories"
	"app/models"
	"app/modules/monitoring"
	"app/tests"
)

func TestMonitoringRoutesRequireAdmin(t *testing.T) {
	guest := tests.NewGuest(t)
	staff := guest.Create(factories.User, func(u *models.User) {
		u.Email = "picker-mon@wms.test"
		u.Role = models.RolePicker
	})

	staffClient := guest.ActingAs(&staff)
	staffClient.Get("/monitoring/errors").AssertStatus(http.StatusForbidden)
	staffClient.Post("/monitoring/errors/1/resolve", nil).AssertStatus(http.StatusForbidden)
	staffClient.Delete("/monitoring/errors/resolved").AssertStatus(http.StatusForbidden)
	staffClient.Post("/monitoring/cache/flush", nil).AssertStatus(http.StatusForbidden)
}

func TestErrorReportingPersistsDeduplicatesAndAdminResolves(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	laravel.Report(ctx, errors.New("inventory sync failed"))
	laravel.Report(ctx, errors.New("inventory sync failed"))
	laravel.Report(ctx, &web.PanicError{
		Value: "unexpected nil",
		Stack: []byte("goroutine 1 [running]:\nhandler.go:88"),
	})

	entries, err := model.Query[monitoring.ErrorLog]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 grouped error_logs rows, got %d", len(entries))
	}
	if entries[0].Occurrences != 2 || entries[0].Level != monitoring.LevelError {
		t.Fatalf("expected occurrences=2 level=error, got %+v", entries[0])
	}
	if entries[1].Level != monitoring.LevelPanic || entries[1].StackTrace == nil {
		t.Fatalf("expected panic entry with stack trace, got %+v", entries[1])
	}

	client.Get("/monitoring/errors").
		AssertOK().
		AssertInertia("Monitoring/Errors").
		AssertProp("summary.open_count", 2).
		AssertProp("summary.total_occurrences", 3).
		AssertProp("summary.panic_count", 1)

	client.Post(fmt.Sprintf("/monitoring/errors/%d/resolve", entries[0].ID), nil).
		AssertRedirect("/monitoring/errors")

	client.AssertDatabaseHas("error_logs", db.Values{
		"id": entries[0].ID,
	})
	resolvedRow, err := model.Find[monitoring.ErrorLog](ctx, entries[0].ID)
	if err != nil || resolvedRow.ResolvedAt == nil {
		t.Fatalf("expected resolved_at to be set, got %+v (err=%v)", resolvedRow, err)
	}

	client.Delete("/monitoring/errors/resolved").
		AssertRedirect("/monitoring/errors")

	client.AssertDatabaseMissing("error_logs", db.Values{"id": entries[0].ID})
	client.AssertDatabaseHas("error_logs", db.Values{"id": entries[1].ID})
}
