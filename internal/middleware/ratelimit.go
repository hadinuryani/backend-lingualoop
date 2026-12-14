package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"backend-lingualoop/pkg/response"
	"github.com/gin-gonic/gin"
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

// RateLimiter membatasi jumlah request per IP dalam satu jendela waktu tetap.
type RateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]*rateBucket
	limit       int
	window      time.Duration
	lastCleanup time.Time
	nowFunc     func() time.Time
}

// NewRateLimiter membuat instance RateLimiter baru dengan batas request per window.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	now := time.Now()
	return &RateLimiter{
		buckets:     make(map[string]*rateBucket),
		limit:       limit,
		window:      window,
		lastCleanup: now,
		nowFunc:     time.Now,
	}
}

// Allow memeriksa apakah key (mis. IP klien) masih memiliki kuota pada window saat ini.
func (rl *RateLimiter) Allow(key string) (allowed bool, remaining int, retryAfter time.Duration) {
	now := rl.nowFunc()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) >= rl.window {
		for k, b := range rl.buckets {
			if !now.Before(b.resetAt) {
				delete(rl.buckets, k)
			}
		}
		rl.lastCleanup = now
	}

	b, exists := rl.buckets[key]
	if !exists || !now.Before(b.resetAt) {
		rl.buckets[key] = &rateBucket{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, rl.limit - 1, 0
	}

	if b.count >= rl.limit {
		wait := b.resetAt.Sub(now)
		if wait < time.Second {
			wait = time.Second
		}
		return false, 0, wait
	}

	b.count++
	return true, rl.limit - b.count, 0
}

// Middleware mengembalikan Gin handler yang membatasi request berdasarkan ClientIP.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, remaining, retryAfter := rl.Allow(c.ClientIP())
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if !allowed {
			secs := int(retryAfter.Seconds())
			if secs < 1 {
				secs = 1
			}
			c.Header("Retry-After", strconv.Itoa(secs))
			response.Error(c, http.StatusTooManyRequests, "Terlalu banyak permintaan, silakan coba lagi beberapa saat.", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
