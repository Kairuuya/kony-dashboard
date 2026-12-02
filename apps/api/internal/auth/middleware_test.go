package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRequireRole_ThreeApprovedRoles(t *testing.T) {
	protected := RequireRole(RoleAdmin, RoleProductionManager)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Unauthenticated -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated request, got %d", rec.Code)
	}

	// Viewer -> 403
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil).WithContext(
		WithPrincipal(req.Context(), Principal{UserID: uuid.New(), Role: RoleViewer}),
	)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for viewer role, got %d", rec.Code)
	}

	// Production Manager -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil).WithContext(
		WithPrincipal(req.Context(), Principal{UserID: uuid.New(), Role: RoleProductionManager}),
	)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for production_manager role, got %d", rec.Code)
	}

	// Admin -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil).WithContext(
		WithPrincipal(req.Context(), Principal{UserID: uuid.New(), Role: RoleAdmin}),
	)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin role, got %d", rec.Code)
	}
}

func TestCSRFOriginMiddleware(t *testing.T) {
	mw := CSRFOriginMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Cross-site Origin -> 403
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/imports", nil)
	req.Host = "kony.example.com"
	req.Header.Set("Origin", "https://evil.example")
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin POST, got %d", rec.Code)
	}

	// Same-origin POST -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/imports", nil)
	req.Host = "kony.example.com"
	req.Header.Set("Origin", "https://kony.example.com")
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for same-origin POST, got %d", rec.Code)
	}

	// Missing Origin, Sec-Fetch-Site, and Referer -> 403
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/imports", nil)
	req.Host = "kony.example.com"
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when origin context is missing, got %d", rec.Code)
	}

	// Same-origin Referer fallback -> 200
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/imports", nil)
	req.Host = "kony.example.com"
	req.Header.Set("Referer", "https://kony.example.com/imports")
	mw.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for same-origin Referer fallback, got %d", rec.Code)
	}
}

func TestClientIPKey_TrustedProxy(t *testing.T) {
	trustedReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	trustedReq.RemoteAddr = "172.18.0.2:41234"
	trustedReq.Header.Set("X-Forwarded-For", "203.0.113.9, 172.18.0.1")
	if got := clientIPKey(trustedReq); got != "203.0.113.9" {
		t.Fatalf("expected client IP 203.0.113.9 behind trusted proxy, got %q", got)
	}

	untrustedReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	untrustedReq.RemoteAddr = "198.51.100.4:5555"
	untrustedReq.Header.Set("X-Forwarded-For", "203.0.113.9")
	if got := clientIPKey(untrustedReq); got != "198.51.100.4" {
		t.Fatalf("expected untrusted RemoteAddr 198.51.100.4, got %q", got)
	}
}

func TestRateLimiter(t *testing.T) {
	current := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(2, time.Minute)
	rl.now = func() time.Time { return current }

	if !rl.Allow("10.0.0.1") {
		t.Fatal("expected 1st attempt to pass")
	}
	if !rl.Allow("10.0.0.1") {
		t.Fatal("expected 2nd attempt to pass")
	}
	if rl.Allow("10.0.0.1") {
		t.Fatal("expected 3rd attempt within burst to be blocked")
	}

	// After half window (30s for 2 tokens/60s), 1 token refills.
	current = current.Add(30 * time.Second)
	if !rl.Allow("10.0.0.1") {
		t.Fatal("expected attempt after 1 token refill to pass")
	}
	if rl.Allow("10.0.0.1") {
		t.Fatal("expected immediate follow-up attempt to be blocked")
	}

	// After full window idle, bucket caps at capacity (2 tokens).
	current = current.Add(5 * time.Minute)
	if !rl.Allow("10.0.0.1") || !rl.Allow("10.0.0.1") {
		t.Fatal("expected full capacity burst after idle refill")
	}
	if rl.Allow("10.0.0.1") {
		t.Fatal("expected capacity cap to block 3rd burst attempt")
	}
}
