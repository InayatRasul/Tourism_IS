package httpx

import (
	"math"
	"net"
	"net/http"
	"strconv"

	"tourism-is/backend/internal/platform/ratelimit"
)

// SecurityHeaders adds defensive response headers. The API only returns JSON,
// so the Content-Security-Policy can be fully locked down. HSTS is sent only
// when hsts is true (production behind HTTPS).
func SecurityHeaders(hsts bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "no-referrer")
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			h.Set("Cache-Control", "no-store")
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimit rejects requests with 429 once a client IP exceeds the limiter's quota.
func RateLimit(l *ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ok, wait := l.Allow("ip:" + clientIP(r))
			if !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
				WriteError(w, NewError(http.StatusTooManyRequests, CodeTooManyRequests,
					"Too many requests. Please slow down and try again shortly"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP uses RemoteAddr. chi's RealIP middleware (see router.go) has
// already replaced it with X-Forwarded-For / X-Real-IP, which is only safe
// when the API is reachable exclusively through the trusted nginx proxy.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
