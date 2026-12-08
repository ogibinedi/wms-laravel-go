package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/modules/security"
	"app/tests"
)

func TestSecurityHeadersAreStrictOnResponses(t *testing.T) {
	guest := tests.NewGuest(t)

	res := guest.Get("/login").AssertOK()
	res.AssertHeader("X-Frame-Options", "DENY")
	res.AssertHeader("X-Content-Type-Options", "nosniff")
	res.AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin")
	res.AssertHeader("Cross-Origin-Opener-Policy", "same-origin")
	res.AssertHeader("Cross-Origin-Resource-Policy", "same-origin")

	csp := res.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-eval") {
		t.Fatalf("unexpected Content-Security-Policy header: %q", csp)
	}
	if !strings.Contains(res.Header.Get("Cache-Control"), "no-store") {
		t.Fatalf("expected Cache-Control no-store, got %q", res.Header.Get("Cache-Control"))
	}
}

func TestWAFBlocksSQLiXSSProbesAndAutoBansRepeatOffender(t *testing.T) {
	client := tests.New(t)

	// 1st strike: SQL injection query -> 403.
	client.Get("/products?search=" + url.QueryEscape("' OR '1'='1")).
		AssertStatus(http.StatusForbidden)
	client.AssertDatabaseHas("security_events", db.Values{"event_type": security.EventWAFSQLi})

	// 2nd strike: XSS query -> 403.
	client.Get("/products?search=" + url.QueryEscape("<script>alert(1)</script>")).
		AssertStatus(http.StatusForbidden)
	client.AssertDatabaseHas("security_events", db.Values{"event_type": security.EventWAFXSS})

	// 3rd strike: sensitive probe -> 403 AND triggers automatic IP ban!
	client.Get("/.env").AssertStatus(http.StatusForbidden)
	client.AssertDatabaseHas("security_events", db.Values{"event_type": security.EventWAFProbe})
	client.AssertDatabaseHas("security_events", db.Values{"event_type": security.EventAutoBan})
	client.AssertDatabaseHas("blocked_ips", db.Values{"source": security.SourceAuto})

	// Subsequent completely clean request from same banned IP is now blocked -> 403.
	client.Get("/dashboard").AssertStatus(http.StatusForbidden)
}

func TestAdminManualIPBlockUnblockAndNonAdminForbidden(t *testing.T) {
	adminClient := tests.New(t)
	picker := adminClient.Create(factories.User, func(u *models.User) { u.Role = models.RolePicker })

	// Non-admin denied /security.
	adminClient.ActingAs(&picker).Get("/security").AssertStatus(http.StatusForbidden)

	adminClient.Get("/security").AssertOK().AssertInertia("Security/Index")

	// Manual block arbitrary external attacker IP.
	adminClient.Post("/security/block-ip", url.Values{
		"ip_address":       {"198.51.100.42"},
		"reason":           {"Scanner port berbahaya"},
		"duration_minutes": {"120"},
	}).AssertRedirect("/security")

	adminClient.AssertDatabaseHas("blocked_ips", db.Values{
		"ip_address": "198.51.100.42",
		"source":     security.SourceManual,
	})

	blocks := adminClient.Get("/security").Prop[[]security.BlockedIP]("blocks")
	if len(blocks) == 0 {
		t.Fatal("expected blocked IP in /security props")
	}

	adminClient.Delete(fmt.Sprintf("/security/block-ip/%d", blocks[0].ID)).
		AssertRedirect("/security")

	adminClient.AssertDatabaseMissing("blocked_ips", db.Values{"id": blocks[0].ID})
}

func TestOversizedRequestBodyReturns413AndLoginBruteForceAutoBans(t *testing.T) {
	guest := tests.NewGuest(t)

	// 1. Oversized body (> 1 MB) rejected cleanly with 413.
	bigPayload := strings.Repeat("A", (1<<20)+1024)
	guest.PostJSON("/api/version", map[string]string{"blob": bigPayload}).
		AssertStatus(http.StatusRequestEntityTooLarge)

	// 2. 8 failed logins from same IP trigger automatic ban on attempt #9.
	for range 8 {
		guest.From("/login").
			Post("/login", url.Values{"email": {"attacker@wms.test"}, "password": {"wrong"}})
	}
	guest.AssertDatabaseHas("blocked_ips", db.Values{"source": security.SourceAuto})
	guest.Get("/login").AssertStatus(http.StatusForbidden)
}
