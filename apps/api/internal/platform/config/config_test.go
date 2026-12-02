package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name:    "missing DATABASE_URL",
			env:     map[string]string{},
			wantErr: "DATABASE_URL",
		},
		{
			name: "invalid HTTP_PORT",
			env: map[string]string{
				"DATABASE_URL": "postgres://user:secret@localhost:5432/kony",
				"HTTP_PORT":    "99999",
			},
			wantErr: "HTTP_PORT",
		},
		{
			name: "invalid boolean value",
			env: map[string]string{
				"DATABASE_URL":  "postgres://user:secret@localhost:5432/kony",
				"DB_REQUIRE_TLS": "maybe",
			},
			wantErr: "DB_REQUIRE_TLS",
		},
		{
			name: "google oauth enabled without client secret",
			env: map[string]string{
				"DATABASE_URL":           "postgres://user:secret@localhost:5432/kony",
				"GOOGLE_OAUTH_ENABLED":   "true",
				"GOOGLE_OAUTH_CLIENT_ID": "client-123",
			},
			wantErr: "GOOGLE_OAUTH_CLIENT_SECRET",
		},
		{
			name: "valid production config",
			env: map[string]string{
				"APP_ENV":                    "production",
				"DATABASE_URL":               "postgres://user:secret@db.example:5432/kony?sslmode=verify-full",
				"HTTP_PORT":                  "8080",
				"GOOGLE_OAUTH_ENABLED":       "true",
				"GOOGLE_OAUTH_CLIENT_ID":     "client-123",
				"GOOGLE_OAUTH_CLIENT_SECRET": "secret-xyz",
				"GOOGLE_OAUTH_REDIRECT_URL":  "https://kony.example.com/api/v1/auth/google/callback",
			},
		},
	}

	keysToReset := []string{
		"APP_ENV", "DATABASE_URL", "HTTP_PORT", "DB_REQUIRE_TLS",
		"SESSION_COOKIE_SECURE", "GOOGLE_OAUTH_ENABLED", "GOOGLE_OAUTH_CLIENT_ID",
		"GOOGLE_OAUTH_CLIENT_SECRET", "GOOGLE_OAUTH_REDIRECT_URL",
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range keysToReset {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				if strings.Contains(err.Error(), "secret") {
					t.Fatalf("error message leaked secret value: %q", err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !cfg.Session.Secure || !cfg.Database.RequireTLS {
				t.Fatalf("expected Secure cookie and RequireTLS in production")
			}
		})
	}
}
