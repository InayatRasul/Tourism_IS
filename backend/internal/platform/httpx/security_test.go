package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tourism-is/backend/internal/platform/ratelimit"
)

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	SecurityHeaders(false)(okHandler).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	for k, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
		"Cache-Control":          "no-store",
	} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("missing CSP")
	}
	if rec.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS must be off when hsts=false")
	}

	rec = httptest.NewRecorder()
	SecurityHeaders(true)(okHandler).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Header().Get("Strict-Transport-Security") == "" {
		t.Error("HSTS must be set when hsts=true")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	h := RateLimit(ratelimit.New(2, time.Minute))(okHandler)
	do := func(addr string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/auth/login", nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if do("1.1.1.1:5000").Code != 200 || do("1.1.1.1:5001").Code != 200 {
		t.Fatal("first two requests from one IP (any port) must pass")
	}
	rec := do("1.1.1.1:5002")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("3rd request: code=%d retry-after=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if do("2.2.2.2:5000").Code != 200 {
		t.Fatal("another IP must not be limited")
	}
}
