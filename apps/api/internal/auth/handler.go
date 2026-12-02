package auth

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/httpserver"
)

const oauthStateCookieName = "kony_oauth_state"

type Handler struct {
	service       Service
	google        GoogleAuthFlow
	sessionCfg    config.SessionConfig
	googleCfg     config.GoogleOAuthConfig
	loginLimiter  *RateLimiter
	setupEnv      string
	setupToken    string
	oauthStateKey []byte
}

func NewHandler(svc Service, google GoogleAuthFlow, sessionCfg config.SessionConfig, googleCfg config.GoogleOAuthConfig, limiter *RateLimiter) *Handler {
	return &Handler{
		service:       svc,
		google:        google,
		sessionCfg:    sessionCfg,
		googleCfg:     googleCfg,
		loginLimiter:  limiter,
		setupEnv:      "development",
		oauthStateKey: deriveOAuthStateKey(googleCfg.ClientSecret),
	}
}

func (h *Handler) WithSetup(env, token string) *Handler {
	h.setupEnv = strings.TrimSpace(env)
	if h.setupEnv == "" {
		h.setupEnv = "development"
	}
	h.setupToken = strings.TrimSpace(token)
	return h
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/auth/providers", h.Providers)
	r.Get("/auth/setup", h.SetupStatus)
	r.Post("/auth/setup", h.SetupCreate)
	r.Post("/auth/login", h.Login)
	r.Get("/auth/google/start", h.GoogleStart)
	r.Get("/auth/google/callback", h.GoogleCallback)

	r.Group(func(authed chi.Router) {
		authed.Use(RequireAuth())
		authed.Post("/auth/logout", h.Logout)
		authed.Get("/auth/me", h.Me)
		authed.Post("/auth/change-password", h.ChangePassword)
	})
}

func (h *Handler) webSetupEnabled() bool {
	if h.setupToken != "" {
		return true
	}
	return !strings.EqualFold(h.setupEnv, "production")
}

func (h *Handler) SetupStatus(w http.ResponseWriter, r *http.Request) {
	needsSetup, err := h.service.NeedsInitialSetup(r.Context())
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to check setup status", nil)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]bool{
		"needsSetup":      needsSetup,
		"requiresToken":   h.setupToken != "",
		"webSetupEnabled": needsSetup && h.webSetupEnabled(),
	})
}

type setupRequest struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	SetupToken  string `json:"setupToken"`
}

func (h *Handler) SetupCreate(w http.ResponseWriter, r *http.Request) {
	if !h.webSetupEnabled() {
		httpserver.WriteError(w, http.StatusForbidden, "setup_disabled", "web setup is disabled in production without INITIAL_SETUP_TOKEN; use bootstrap-admin CLI", nil)
		return
	}
	if h.loginLimiter != nil && !h.loginLimiter.Allow(clientIPKey(r)) {
		httpserver.WriteError(w, http.StatusTooManyRequests, "rate_limited", "too many attempts, please try again later", nil)
		return
	}

	var req setupRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid setup payload", nil)
		return
	}

	if h.setupToken != "" {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.SetupToken)), []byte(h.setupToken)) != 1 {
			httpserver.WriteError(w, http.StatusForbidden, "invalid_setup_token", "invalid initial setup token", nil)
			return
		}
	}

	sess, err := h.service.SetupInitialAdmin(r.Context(), SetupInput{
		Email:       req.Email,
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Password:    req.Password,
	})
	if err != nil {
		if errors.Is(err, ErrSetupAlreadyCompleted) {
			httpserver.WriteError(w, http.StatusConflict, "setup_completed", "initial setup has already been completed", nil)
			return
		}
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_setup", "invalid initial setup request", nil)
		return
	}

	h.setSessionCookie(w, sess.RawToken, sess.ExpiresAt)
	httpserver.WriteJSON(w, http.StatusCreated, map[string]Principal{"user": sess.Principal})
}

func (h *Handler) Providers(w http.ResponseWriter, _ *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, map[string]bool{
		"localEnabled":  true,
		"googleEnabled": h.google != nil && h.google.Enabled(),
	})
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.loginLimiter != nil && !h.loginLimiter.Allow(clientIPKey(r)) {
		httpserver.WriteError(w, http.StatusTooManyRequests, "rate_limited", "too many login attempts, please try again later", nil)
		return
	}

	var req loginRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid login payload", nil)
		return
	}

	var fields []httpserver.FieldError
	if strings.TrimSpace(req.Identifier) == "" {
		fields = append(fields, httpserver.FieldError{Field: "identifier", Message: "email or username is required"})
	}
	if req.Password == "" {
		fields = append(fields, httpserver.FieldError{Field: "password", Message: "password is required"})
	}
	if len(fields) > 0 {
		httpserver.WriteError(w, http.StatusBadRequest, "validation_error", "missing required login fields", fields)
		return
	}

	sess, err := h.service.Login(r.Context(), req.Identifier, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrAccountDisabled):
			// Never reveal whether the account exists or is disabled.
			httpserver.WriteError(w, http.StatusUnauthorized, "invalid_credentials", "invalid username/email or password", nil)
		default:
			httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "authentication failed", nil)
		}
		return
	}

	h.setSessionCookie(w, sess.RawToken, sess.ExpiresAt)
	httpserver.WriteJSON(w, http.StatusOK, map[string]Principal{"user": sess.Principal})
}

func (h *Handler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	if h.loginLimiter != nil && !h.loginLimiter.Allow(clientIPKey(r)) {
		httpserver.WriteError(w, http.StatusTooManyRequests, "rate_limited", "too many login attempts; please wait before trying again", nil)
		return
	}
	if h.google == nil || !h.google.Enabled() {
		httpserver.WriteError(w, http.StatusServiceUnavailable, "google_oauth_disabled", "Google sign-in is not configured", nil)
		return
	}

	state, err := generateOpaqueToken()
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to start Google login", nil)
		return
	}
	nonce, err := generateOpaqueToken()
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to start Google login", nil)
		return
	}
	verifier, challenge, err := generatePKCE()
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to start Google login", nil)
		return
	}

	redirectTo := sanitizeRelativeRedirect(r.URL.Query().Get("redirectTo"), sanitizeRelativeRedirect(h.googleCfg.PostLoginPath, "/"))
	cookieVal, err := encodeOAuthStateCookie(oauthStatePayload{
		State:        state,
		Nonce:        nonce,
		CodeVerifier: verifier,
		RedirectTo:   redirectTo,
	}, h.oauthStateKey)
	if err != nil {
		httpserver.WriteError(w, http.StatusInternalServerError, "internal_error", "failed to encode OAuth state", nil)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    cookieVal,
		Path:     "/api/v1/auth/google",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   h.sessionCfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, h.google.AuthCodeURL(state, nonce, challenge), http.StatusFound)
}

func (h *Handler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	clearOAuthCookie(w, h.sessionCfg.Secure)

	if h.loginLimiter != nil && !h.loginLimiter.Allow(clientIPKey(r)) {
		http.Redirect(w, r, "/login?error=rate_limited", http.StatusFound)
		return
	}

	if h.google == nil || !h.google.Enabled() {
		http.Redirect(w, r, "/login?error=google_disabled", http.StatusFound)
		return
	}

	if errParam := strings.TrimSpace(r.URL.Query().Get("error")); errParam != "" {
		http.Redirect(w, r, "/login?error="+url.QueryEscape("google_oauth_cancelled"), http.StatusFound)
		return
	}

	stateCookie, err := r.Cookie(oauthStateCookieName)
	if err != nil {
		http.Redirect(w, r, "/login?error=invalid_oauth_state", http.StatusFound)
		return
	}
	payload, err := decodeOAuthStateCookie(stateCookie.Value, h.oauthStateKey)
	if err != nil {
		http.Redirect(w, r, "/login?error=invalid_oauth_state", http.StatusFound)
		return
	}

	queryState := r.URL.Query().Get("state")
	if queryState == "" || subtle.ConstantTimeCompare([]byte(queryState), []byte(payload.State)) != 1 {
		http.Redirect(w, r, "/login?error=invalid_oauth_state", http.StatusFound)
		return
	}

	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		http.Redirect(w, r, "/login?error=missing_oauth_code", http.StatusFound)
		return
	}

	info, err := h.google.ExchangeAndVerify(r.Context(), code, payload.CodeVerifier, payload.Nonce)
	if err != nil {
		http.Redirect(w, r, "/login?error=google_verification_failed", http.StatusFound)
		return
	}

	sess, err := h.service.CompleteGoogleLogin(r.Context(), info, h.googleCfg.AllowedDomain)
	if err != nil {
		switch {
		case errors.Is(err, ErrAccountNotProvision):
			http.Redirect(w, r, "/login?error=account_not_provisioned", http.StatusFound)
		case errors.Is(err, ErrAccountDisabled):
			http.Redirect(w, r, "/login?error=account_disabled", http.StatusFound)
		default:
			http.Redirect(w, r, "/login?error=google_login_failed", http.StatusFound)
		}
		return
	}

	h.setSessionCookie(w, sess.RawToken, sess.ExpiresAt)
	target := sanitizeRelativeRedirect(payload.RedirectTo, "/")
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(h.sessionCfg.CookieName); err == nil && cookie.Value != "" {
		_ = h.service.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.sessionCfg.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.sessionCfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	if enriched, err := h.service.GetAccountInfo(r.Context(), principal.UserID); err == nil {
		principal = enriched
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]Principal{"user": principal})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
		return
	}
	var req changePasswordRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid password payload", nil)
		return
	}
	if err := h.service.ChangePassword(r.Context(), principal.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, ErrInvalidCurrentPassword):
			httpserver.WriteError(w, http.StatusForbidden, "invalid_current_password", "current password is incorrect", nil)
		default:
			httpserver.WriteError(w, http.StatusBadRequest, "invalid_password", err.Error(), nil)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, rawToken string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.sessionCfg.CookieName,
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   h.sessionCfg.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}
