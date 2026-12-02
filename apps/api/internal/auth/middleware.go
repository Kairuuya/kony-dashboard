package auth

import (
	"context"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"kony-dashboard/apps/api/internal/platform/httpserver"
)

type contextKey string

const principalContextKey contextKey = "auth_principal"

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalContextKey).(Principal)
	return p, ok
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalContextKey, p)
}

func AuthenticateMiddleware(svc Service, cookieName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName)
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				next.ServeHTTP(w, r)
				return
			}

			principal, err := svc.ResolveSession(r.Context(), cookie.Value)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
		})
	}
}

func RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := PrincipalFromContext(r.Context()); !ok {
				httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireRole(allowed ...Role) func(http.Handler) http.Handler {
	allowedSet := make(map[Role]struct{}, len(allowed))
	for _, role := range allowed {
		allowedSet[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFromContext(r.Context())
			if !ok {
				httpserver.WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
				return
			}
			if _, permitted := allowedSet[principal.Role]; !permitted {
				httpserver.WriteError(w, http.StatusForbidden, "forbidden", "insufficient permissions", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// CSRFOriginMiddleware blocks cross-site mutating requests on cookie-authenticated routes.
func CSRFOriginMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}

			secFetch := strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))
			if secFetch != "" {
				if secFetch != "same-origin" && secFetch != "same-site" && secFetch != "none" {
					httpserver.WriteError(w, http.StatusForbidden, "csrf_rejected", "cross-site request blocked", nil)
					return
				}
			}

			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin != "" {
				parsedOrigin, err := url.Parse(origin)
				if err != nil || !strings.EqualFold(parsedOrigin.Host, r.Host) {
					httpserver.WriteError(w, http.StatusForbidden, "csrf_rejected", "origin mismatch", nil)
					return
				}
			}

			if secFetch == "" && origin == "" {
				referer := strings.TrimSpace(r.Header.Get("Referer"))
				if referer == "" {
					httpserver.WriteError(w, http.StatusForbidden, "csrf_rejected", "missing origin context", nil)
					return
				}
				parsedRef, err := url.Parse(referer)
				if err != nil || !strings.EqualFold(parsedRef.Host, r.Host) {
					httpserver.WriteError(w, http.StatusForbidden, "csrf_rejected", "referer mismatch", nil)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
}

// RateLimiter enforces per-key request limits using an in-memory token bucket.
type RateLimiter struct {
	mu         sync.Mutex
	capacity   float64
	refillRate float64
	window     time.Duration
	buckets    map[string]*tokenBucket
	now        func() time.Time
}

// NewRateLimiter creates a token bucket limiter allowing a burst of `limit`
// requests and refilling at `limit / window` tokens per second.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	var refillRate float64
	if limit > 0 && window > 0 {
		refillRate = float64(limit) / window.Seconds()
	}
	return &RateLimiter{
		capacity:   float64(limit),
		refillRate: refillRate,
		window:     window,
		buckets:    make(map[string]*tokenBucket),
		now:        time.Now,
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	if rl == nil || rl.capacity <= 0 || rl.window <= 0 {
		return true
	}

	now := rl.now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[key]
	if !exists {
		if len(rl.buckets) > 1000 {
			for k, existing := range rl.buckets {
				if now.Sub(existing.lastRefill) >= rl.window {
					delete(rl.buckets, k)
				}
			}
		}
		b = &tokenBucket{
			tokens:     rl.capacity,
			lastRefill: now,
		}
		rl.buckets[key] = b
	} else {
		elapsed := now.Sub(b.lastRefill).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(rl.capacity, b.tokens+elapsed*rl.refillRate)
			b.lastRefill = now
		}
	}

	if b.tokens < 1.0 {
		return false
	}
	b.tokens -= 1.0
	return true
}

var trustedProxyNets = func() []*net.IPNet {
	cidrs := []string{
		"127.0.0.0/8",
		"::1/128",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		if _, ipNet, err := net.ParseCIDR(c); err == nil {
			nets = append(nets, ipNet)
		}
	}
	return nets
}()

func isTrustedProxyIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, n := range trustedProxyNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIPKey(r *http.Request) string {
	remoteHost := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(remoteHost); err == nil && host != "" {
		remoteHost = host
	}
	remoteIP := net.ParseIP(remoteHost)
	if !isTrustedProxyIP(remoteIP) {
		return remoteHost
	}

	if cfIP := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cfIP != "" {
		if parsed := net.ParseIP(cfIP); parsed != nil {
			return parsed.String()
		}
	}

	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			candidate := strings.TrimSpace(parts[i])
			if parsed := net.ParseIP(candidate); parsed != nil {
				if !isTrustedProxyIP(parsed) {
					return parsed.String()
				}
			}
		}
		for _, p := range parts {
			if parsed := net.ParseIP(strings.TrimSpace(p)); parsed != nil {
				return parsed.String()
			}
		}
	}

	return remoteHost
}
