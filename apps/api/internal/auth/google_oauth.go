package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"kony-dashboard/apps/api/internal/platform/config"
)

type GoogleAuthFlow interface {
	Enabled() bool
	AuthCodeURL(state, nonce, codeChallenge string) string
	ExchangeAndVerify(ctx context.Context, code, codeVerifier, expectedNonce string) (GoogleUserInfo, error)
}

type GoogleOIDCClient struct {
	enabled      bool
	oauthConfig  *oauth2.Config
	verifier     *oidc.IDTokenVerifier
}

func NewGoogleOIDCClient(ctx context.Context, cfg config.GoogleOAuthConfig) (*GoogleOIDCClient, error) {
	if !cfg.Enabled {
		return &GoogleOIDCClient{enabled: false}, nil
	}

	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, fmt.Errorf("init google oidc provider: %w", err)
	}

	oauthCfg := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
		Endpoint:     google.Endpoint,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	return &GoogleOIDCClient{
		enabled:     true,
		oauthConfig: oauthCfg,
		verifier:    verifier,
	}, nil
}

func (c *GoogleOIDCClient) Enabled() bool {
	return c != nil && c.enabled
}

func (c *GoogleOIDCClient) AuthCodeURL(state, nonce, codeChallenge string) string {
	return c.oauthConfig.AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	)
}

func (c *GoogleOIDCClient) ExchangeAndVerify(ctx context.Context, code, codeVerifier, expectedNonce string) (GoogleUserInfo, error) {
	token, err := c.oauthConfig.Exchange(
		ctx,
		code,
		oauth2.SetAuthURLParam("code_verifier", codeVerifier),
	)
	if err != nil {
		return GoogleUserInfo{}, fmt.Errorf("exchange google auth code: %w", err)
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return GoogleUserInfo{}, errors.New("missing id_token in google token response")
	}

	idToken, err := c.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return GoogleUserInfo{}, fmt.Errorf("verify google id token: %w", err)
	}

	if idToken.Nonce != expectedNonce {
		return GoogleUserInfo{}, errors.New("google id token nonce mismatch")
	}

	var claims struct {
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		HostedDomain  string `json:"hd"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return GoogleUserInfo{}, fmt.Errorf("parse google id token claims: %w", err)
	}

	return GoogleUserInfo{
		Subject:       claims.Subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		DisplayName:   claims.Name,
		HostedDomain:  claims.HostedDomain,
	}, nil
}

type oauthStatePayload struct {
	State        string `json:"s"`
	Nonce        string `json:"n"`
	CodeVerifier string `json:"v"`
	RedirectTo   string `json:"r"`
}

func generatePKCE() (verifier, challenge string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

func deriveOAuthStateKey(clientSecret string) []byte {
	if s := strings.TrimSpace(clientSecret); s != "" {
		sum := sha256.Sum256([]byte("kony_oauth_state_v1:" + s))
		return sum[:]
	}
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return buf
}

func signOAuthState(payloadB64 string, hmacKey []byte) string {
	mac := hmac.New(sha256.New, hmacKey)
	mac.Write([]byte(payloadB64))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func encodeOAuthStateCookie(p oauthStatePayload, hmacKey []byte) (string, error) {
	if len(hmacKey) == 0 {
		return "", errors.New("missing OAuth state signing key")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	payloadB64 := base64.RawURLEncoding.EncodeToString(raw)
	return payloadB64 + "." + signOAuthState(payloadB64, hmacKey), nil
}

func decodeOAuthStateCookie(val string, hmacKey []byte) (oauthStatePayload, error) {
	if len(hmacKey) == 0 {
		return oauthStatePayload{}, errors.New("missing OAuth state signing key")
	}
	parts := strings.Split(val, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return oauthStatePayload{}, errors.New("malformed OAuth state cookie")
	}
	expectedSig, err := base64.RawURLEncoding.DecodeString(signOAuthState(parts[0], hmacKey))
	if err != nil {
		return oauthStatePayload{}, err
	}
	actualSig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return oauthStatePayload{}, errors.New("invalid OAuth state signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return oauthStatePayload{}, err
	}
	var p oauthStatePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return oauthStatePayload{}, err
	}
	return p, nil
}

func sanitizeRelativeRedirect(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") || strings.Contains(trimmed, `\`) {
		return fallback
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f || unicode.IsControl(r) {
			return fallback
		}
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.User != nil {
		return fallback
	}
	return trimmed
}

func clearOAuthCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/api/v1/auth/google",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}
