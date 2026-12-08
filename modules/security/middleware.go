package security

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// HardenedHeaders enforces strict browser security headers (anti-clickjacking,
// MIME-sniff protection, strict script CSP, COOP/CORP, Referrer & Permissions policy).
type HardenedHeaders struct{}

func (HardenedHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil {
		return nil
	}
	if res.Header == nil {
		res.Header = make(http.Header)
	}

	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	res.Header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	res.Header.Set("Cross-Origin-Opener-Policy", "same-origin")
	res.Header.Set("Cross-Origin-Resource-Policy", "same-origin")

	if isLocalEnvironment(r) {
		res.Header.Set(
			"Content-Security-Policy",
			"default-src 'self'; script-src 'self' http://127.0.0.1:* http://localhost:*; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com http://127.0.0.1:* http://localhost:*; font-src 'self' https://fonts.gstatic.com data:; img-src 'self' data: blob:; connect-src 'self' http://127.0.0.1:* http://localhost:* ws://127.0.0.1:* ws://localhost:*; frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'",
		)
	} else {
		res.Header.Set(
			"Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com data:; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'",
		)
	}

	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		res.Header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	}

	if !strings.HasPrefix(r.URL.Path, "/build/") && r.URL.Path != "/favicon.ico" {
		if res.Header.Get("Cache-Control") == "" {
			res.Header.Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
		}
	}

	return res
}

func isLocalEnvironment(ctx context.Context) (local bool) {
	defer func() {
		if recover() != nil {
			local = false
		}
	}()
	return config.From(ctx).App.Env == "local"
}

// BodyLimit protects the server against oversized payload DoS requests.
type BodyLimit struct {
	MaxBytes       int64
	UploadMaxBytes int64
}

func (m BodyLimit) Handle(r *web.Request, next web.Next) *web.Response {
	limit := m.MaxBytes
	if limit <= 0 {
		limit = 1 << 20 // 1 MB default
	}
	if m.UploadMaxBytes > 0 && strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		limit = m.UploadMaxBytes
	}

	if r.ContentLength > limit {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{"message": "Payload request terlalu besar."}).WithStatus(http.StatusRequestEntityTooLarge)
		}
		return web.Abort(http.StatusRequestEntityTooLarge)
	}

	if r.Body != nil {
		r.Body = http.MaxBytesReader(nil, r.Body, limit)
	}

	return next(r)
}

// IPBlockAndWAF enforces active IP blocks and inspects inbound requests for
// SQLi, XSS, path traversal, and vulnerability scanner probes.
type IPBlockAndWAF struct {
	Resolve func(context.Context) *Service
}

func (m IPBlockAndWAF) Handle(r *web.Request, next web.Next) *web.Response {
	if strings.HasPrefix(r.URL.Path, "/build/") || r.URL.Path == "/favicon.ico" || r.URL.Path == "/up" {
		return next(r)
	}

	svc := m.Resolve(r)
	ip := r.IP()

	if svc != nil {
		if blocked, rec, err := svc.IsBlocked(r, ip); err == nil && blocked {
			svc.RecordBlockedHit(r, rec.ID)
			return denyBlocked(r, "Akses IP Anda diblokir sementara oleh sistem keamanan.")
		}
	}

	if match := InspectRequest(r); match != nil {
		if svc != nil {
			svc.RecordStrikeAndMaybeBan(
				r,
				ip,
				match.EventType,
				r.Method,
				r.URL.Path,
				r.UserAgent(),
				match.Detail,
				nil,
				3,
				30*time.Minute,
				EventWAFSQLi,
				EventWAFXSS,
				EventWAFTraversal,
				EventWAFProbe,
			)
		}
		return denyBlocked(r, "Permintaan ditolak oleh Web Application Firewall.")
	}

	return next(r)
}

func denyBlocked(r *web.Request, message string) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusForbidden)
	}
	return web.Abort(http.StatusForbidden)
}
