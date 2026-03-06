package middleware

import (
	"net/http"
	"sync"

	"github.com/bestows-Z/fly"
	"golang.org/x/time/rate"
)

func RateLimit(capacity int, refillRate float64) fly.HandleFunc {
	var limiters = make(map[string]*rate.Limiter)
	var mu sync.Mutex
	getLimiter := func(ip string) *rate.Limiter {
		mu.Lock()
		limiter, ok := limiters[ip]
		mu.Unlock()
		if !ok {
			mu.Lock()
			defer mu.Unlock()
			limiter = rate.NewLimiter(rate.Limit(refillRate), capacity)
			limiters[ip] = limiter
		}
		return limiter
	}
	return func(c *fly.Context) error {
		ip := c.Req.RemoteAddr
		limiter := getLimiter(ip)
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, fly.Z{
				"code":  429,
				"error": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return nil
		}
		return c.Next()
	}
}
