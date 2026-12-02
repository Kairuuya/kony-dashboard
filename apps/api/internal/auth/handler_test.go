package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type fakeGoogleFlow struct {
	enabled bool
	info    GoogleUserInfo
}

func (f fakeGoogleFlow) Enabled() bool { return f.enabled }

func (f fakeGoogleFlow) AuthCodeURL(state, nonce, challenge string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + url.QueryEscape(state) +
		"&nonce=" + url.QueryEscape(nonce) + "&code_challenge=" + url.QueryEscape(challenge)
}

func (f fakeGoogleFlow) ExchangeAndVerify(_ context.Context, _, _, _ string) (GoogleUserInfo, error) {
	return f.info, nil
}

func TestHandler_LoginMeLogoutAndGoogleFlow(t *testing.T) {
	store := newFakeStore()
	hash, _ := HashPassword("StrongPassword#1")
	uid := uuid.New()
	store.users[uid] = UserRecord{
		ID:           uid,
		Email:        "admin@kony.co.id",
		DisplayName:  "Admin",
		PasswordHash: &hash,
		Role:         RoleAdmin,
		IsActive:     true,
	}

	svc := NewService(store, time.Hour)
	sessionCfg := config.SessionConfig{CookieName: "kony_session", TTL: time.Hour, Secure: false}
	googleCfg := config.GoogleOAuthConfig{Enabled: true, PostLoginPath: "/"}
	handler := NewHandler(svc, fakeGoogleFlow{
		enabled: true,
		info:    GoogleUserInfo{Subject: "g-123", Email: "admin@kony.co.id", EmailVerified: true},
	}, sessionCfg, googleCfg, NewRateLimiter(10, time.Minute))

	srv := httpserver.NewServer(httpserver.Dependencies{
		RegisterV1: func(r chi.Router) {
			r.Use(CSRFOriginMiddleware())
			r.Use(AuthenticateMiddleware(svc, sessionCfg.CookieName))
			handler.RegisterRoutes(r)
		},
	})

	// Unauthenticated /auth/me -> 401
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 before login, got %d", rec.Code)
	}

	// Local login
	body, _ := json.Marshal(map[string]string{"identifier": "admin@kony.co.id", "password": "StrongPassword#1"})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	loginReq.Header.Set("Origin", "http://example.com")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, loginReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d (%s)", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly {
		t.Fatal("expected HttpOnly session cookie")
	}

	// Authenticated /auth/me
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /auth/me, got %d", rec.Code)
	}

	// Google OAuth Start -> sets ephemeral state cookie & redirects
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/start?redirectTo=/orders", nil))
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302 from google start, got %d", rec.Code)
	}
	oauthCookies := rec.Result().Cookies()
	loc, _ := url.Parse(rec.Header().Get("Location"))
	stateParam := loc.Query().Get("state")

	// Google OAuth Callback -> issues session cookie & redirects to /orders
	cbReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google/callback?code=authcode&state="+url.QueryEscape(stateParam), nil)
	cbReq.AddCookie(oauthCookies[0])
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, cbReq)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/orders" {
		t.Fatalf("expected 302 to /orders, got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestHandler_FirstTimeWebSetupLifecycleAndLocks(t *testing.T) {
	store := newFakeStore()
	svc := NewService(store, time.Hour)

	// Production without token -> webSetupEnabled false
	prodNoToken := NewHandler(svc, fakeGoogleFlow{}, config.SessionConfig{CookieName: "kony_session"}, config.GoogleOAuthConfig{}, nil).
		WithSetup("production", "")
	srvProd := httpserver.NewServer(httpserver.Dependencies{RegisterV1: prodNoToken.RegisterRoutes})

	rec := httptest.NewRequest(http.MethodGet, "/api/v1/auth/setup", nil)
	rr := httptest.NewRecorder()
	srvProd.ServeHTTP(rr, rec)
	if rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"webSetupEnabled":false`)) {
		t.Fatalf("expected webSetupEnabled=false in prod without token, got %d %s", rr.Code, rr.Body.String())
	}

	// Production WITH token -> requires valid token, creates first admin, then locks permanently
	prodWithToken := NewHandler(svc, fakeGoogleFlow{}, config.SessionConfig{CookieName: "kony_session"}, config.GoogleOAuthConfig{}, nil).
		WithSetup("production", "secret-setup-2026")
	srvToken := httpserver.NewServer(httpserver.Dependencies{RegisterV1: prodWithToken.RegisterRoutes})

	// Wrong token -> 403
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewBufferString(`{"email":"a@kony.local","displayName":"Admin","password":"Password#2026","setupToken":"wrong"}`))
	badReq.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	srvToken.ServeHTTP(rr, badReq)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong setup token, got %d", rr.Code)
	}

	// Valid token -> 201 + session cookie
	okReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewBufferString(`{"email":"a@kony.local","username":"admin","displayName":"Admin","password":"Password#2026","setupToken":"secret-setup-2026"}`))
	okReq.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	srvToken.ServeHTTP(rr, okReq)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid setup, got %d %s", rr.Code, rr.Body.String())
	}

	// Second attempt -> 409 setup_completed
	okReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewBufferString(`{"email":"b@kony.local","displayName":"Admin2","password":"Password#2026","setupToken":"secret-setup-2026"}`))
	okReq2.Header.Set("Content-Type", "application/json")
	rr = httptest.NewRecorder()
	srvToken.ServeHTTP(rr, okReq2)
	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409 after setup completed, got %d %s", rr.Code, rr.Body.String())
	}
}
