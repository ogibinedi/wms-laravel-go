package security_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/web"

	"app/modules/security"
)

func makeWebReq(target string) *web.Request {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	return &web.Request{Request: req}
}

func TestWAFInspectRequestCatchesAttacksWithoutFalsePositives(t *testing.T) {
	attacks := []struct {
		target string
		want   string
	}{
		{"/products?search=%27%20OR%20%271%27=%271", security.EventWAFSQLi},
		{"/products?search=UNION%20SELECT%201,password%20FROM%20users", security.EventWAFSQLi},
		{"/products?search=1;DROP%20TABLE%20products", security.EventWAFSQLi},
		{"/products?search=%3Cscript%3Ealert(1)%3C/script%3E", security.EventWAFXSS},
		{"/products?search=javascript:alert(document.cookie)", security.EventWAFXSS},
		{"/products?search=%3Csvg%20onload=alert(1)%3E", security.EventWAFXSS},
		{"/products?file=../../etc/passwd", security.EventWAFTraversal},
		{"/.env", security.EventWAFProbe},
		{"/.git/config", security.EventWAFProbe},
		{"/wp-admin/install.php", security.EventWAFProbe},
	}

	for _, tc := range attacks {
		match := security.InspectRequest(makeWebReq(tc.target))
		if match == nil {
			t.Fatalf("expected WAF match for %q (%s), got nil", tc.target, tc.want)
		}
		if match.EventType != tc.want {
			t.Fatalf("for %q expected event %s, got %s (%s)", tc.target, tc.want, match.EventType, match.Detail)
		}
	}

	legitimate := []string{
		"/dashboard",
		"/products?search=Kaos%20Polos%20Cotton%2030s",
		"/products?search=8991000000001",
		"/outbound?search=OUT-20261208-AB12CD&status=READY_TO_SHIP",
		"/inventory/movements?search=Transfer%20Rak%20A-01-01",
		"/shipping/create?order_id=12",
		"/suppliers?search=PT.%20Maju%20%26%20Sejahtera",
	}

	for _, target := range legitimate {
		if match := security.InspectRequest(makeWebReq(target)); match != nil {
			t.Fatalf("unexpected WAF false positive on %q: %+v", target, match)
		}
	}
}
