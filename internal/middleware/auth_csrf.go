package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

func IsAdminAuthenticated(c *gin.Context, store *config.Store) bool {
	if !store.IsInitialized() {
		return false
	}
	cookie, err := c.Cookie(service.AuthCookieName)
	if err != nil || strings.TrimSpace(cookie) == "" {
		return false
	}
	_, ok := service.VerifySessionToken(store, cookie, time.Now().UTC())
	return ok
}

func RequireAdminAuth(store *config.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !store.IsInitialized() {
			service.HandleError(c, service.ErrSetupRequired())
			c.Abort()
			return
		}
		cookie, err := c.Cookie(service.AuthCookieName)
		if err != nil || strings.TrimSpace(cookie) == "" {
			service.WriteProblem(c, http.StatusUnauthorized, "unauthorized", "Authentication required.", nil)
			c.Abort()
			return
		}
		exp, ok := service.VerifySessionToken(store, cookie, time.Now().UTC())
		if !ok {
			service.WriteProblem(c, http.StatusUnauthorized, "unauthorized", "Session is invalid or expired.", nil)
			c.Abort()
			return
		}
		c.Set("admin_session_exp", exp)
		c.Next()
	}
}

func CsrfMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		if !service.ValidateCSRFTokens(c.Request) {
			service.WriteProblem(c, http.StatusBadRequest, "csrf_invalid", "Invalid or missing CSRF token.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

// FixedWindowRateLimiter enforces per-IP fixed-window request limits.
type FixedWindowRateLimiter struct {
	limit  int
	window time.Duration
	mu     sync.Mutex
	buckets map[string]rateBucket
	lastPrune time.Time
}

type rateBucket struct {
	count int
	reset time.Time
}

func NewRateLimiter(limit int, window time.Duration) *FixedWindowRateLimiter {
	return &FixedWindowRateLimiter{
		limit:     limit,
		window:    window,
		buckets:   make(map[string]rateBucket),
		lastPrune: time.Now().UTC(),
	}
}

func (l *FixedWindowRateLimiter) Allow(key string, now time.Time) (bool, int) {
	const maxBuckets = 10000

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastPrune) > 5*time.Minute || len(l.buckets) >= maxBuckets {
		for k, b := range l.buckets {
			if !now.Before(b.reset) {
				delete(l.buckets, k)
			}
		}
		l.lastPrune = now
	}

	b, ok := l.buckets[key]
	if !ok || !now.Before(b.reset) {
		if !ok && len(l.buckets) >= maxBuckets {
			// Cap memory growth under distributed flood.
			return false, int(l.window.Seconds())
		}
		l.buckets[key] = rateBucket{count: 1, reset: now.Add(l.window)}
		return true, 0
	}
	if b.count >= l.limit {
		retryAfter := int(b.reset.Sub(now).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, retryAfter
	}
	b.count++
	l.buckets[key] = b
	return true, 0
}

func (l *FixedWindowRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := ClientIP(c.Request)
		ok, retryAfter := l.Allow(ip, time.Now().UTC())
		if !ok {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			service.WriteProblem(c, http.StatusTooManyRequests, "rate_limited", "Too many requests. Please slow down.", map[string]any{
				"retryAfterSeconds": retryAfter,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
