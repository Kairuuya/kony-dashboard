package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestGeneratePKCE(t *testing.T) {
	verifier, challenge, err := generatePKCE()
	if err != nil {
		t.Fatalf("generatePKCE failed: %v", err)
	}
	if len(verifier) < 32 {
		t.Fatalf("expected verifier >= 32 chars, got %d", len(verifier))
	}

	sum := sha256.Sum256([]byte(verifier))
	expectedChallenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if challenge != expectedChallenge {
		t.Fatalf("expected S256 challenge %q, got %q", expectedChallenge, challenge)
	}
}

func TestSanitizeRelativeRedirect(t *testing.T) {
	if got := sanitizeRelativeRedirect("https://evil.example", "/"); got != "/" {
		t.Fatalf("expected fallback '/', got %q", got)
	}
	if got := sanitizeRelativeRedirect("//evil.example", "/"); got != "/" {
		t.Fatalf("expected fallback '/' for protocol-relative URL, got %q", got)
	}
	if got := sanitizeRelativeRedirect(`/\evil.example`, "/"); got != "/" {
		t.Fatalf("expected fallback '/' for backslash URL, got %q", got)
	}
	if got := sanitizeRelativeRedirect("/orders\r\nSet-Cookie: a=b", "/"); got != "/" {
		t.Fatalf("expected fallback '/' for control chars, got %q", got)
	}
	if got := sanitizeRelativeRedirect("/orders?status=Estimated", "/"); got != "/orders?status=Estimated" {
		t.Fatalf("expected safe path preserved, got %q", got)
	}

	key := deriveOAuthStateKey("test-secret")
	cookie, err := encodeOAuthStateCookie(oauthStatePayload{State: "s1", Nonce: "n1", CodeVerifier: "v1", RedirectTo: "/orders"}, key)
	if err != nil {
		t.Fatalf("encodeOAuthStateCookie failed: %v", err)
	}
	if _, err := decodeOAuthStateCookie(cookie+"tamper", key); err == nil {
		t.Fatal("expected tampered state cookie to be rejected")
	}
	decoded, err := decodeOAuthStateCookie(cookie, key)
	if err != nil || decoded.State != "s1" || decoded.RedirectTo != "/orders" {
		t.Fatalf("expected valid decode, got %+v, err=%v", decoded, err)
	}
}
