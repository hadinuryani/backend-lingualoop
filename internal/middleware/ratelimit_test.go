package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterAllowAndReset(t *testing.T) {
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(2, time.Minute)
	rl.nowFunc = func() time.Time { return now }

	if ok, rem, _ := rl.Allow("1.2.3.4"); !ok || rem != 1 {
		t.Fatalf("expected 1st request allowed with remaining=1, got ok=%v rem=%d", ok, rem)
	}
	if ok, rem, _ := rl.Allow("1.2.3.4"); !ok || rem != 0 {
		t.Fatalf("expected 2nd request allowed with remaining=0, got ok=%v rem=%d", ok, rem)
	}
	if ok, rem, retry := rl.Allow("1.2.3.4"); ok || rem != 0 || retry <= 0 {
		t.Fatalf("expected 3rd request blocked, got ok=%v rem=%d retry=%v", ok, rem, retry)
	}

	// IP berbeda tetap punya kuota sendiri.
	if ok, rem, _ := rl.Allow("5.6.7.8"); !ok || rem != 1 {
		t.Fatalf("expected different IP allowed, got ok=%v rem=%d", ok, rem)
	}

	// Setelah melewati window, kuota pulih kembali.
	now = now.Add(time.Minute + time.Second)
	if ok, rem, _ := rl.Allow("1.2.3.4"); !ok || rem != 1 {
		t.Fatalf("expected request allowed after window reset, got ok=%v rem=%d", ok, rem)
	}
}

func TestRateLimiterMiddlewareReturns429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(1, time.Minute)

	r := gin.New()
	r.Use(rl.Middleware())
	r.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req1 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req1.RemoteAddr = "10.0.0.1:12345"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 on first request, got %d", w1.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req2.RemoteAddr = "10.0.0.1:12345"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on second request, got %d", w2.Code)
	}
	if w2.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}
}
