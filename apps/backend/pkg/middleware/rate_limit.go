package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/fahmialfareza/malanghub/backend/pkg/cache"
	newrelicpkg "github.com/fahmialfareza/malanghub/backend/pkg/newrelic"
)

// RateLimitByIP allows at most limit requests per client IP within each fixed
// window. Without Redis it counts in process memory (see cache.Incr).
func RateLimitByIP(prefix string, limit int, window time.Duration) gin.HandlerFunc {
	return rateLimit(prefix, limit, window, func(c *gin.Context) string { return c.ClientIP() })
}

// RateLimitByUser allows at most limit requests per signed-in user within each
// fixed window. Mount it after JWTMiddleware; requests without a user pass.
func RateLimitByUser(prefix string, limit int, window time.Duration) gin.HandlerFunc {
	return rateLimit(prefix, limit, window, func(c *gin.Context) string { return c.GetString("userID") })
}

func rateLimit(prefix string, limit int, window time.Duration, keyOf func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer newrelicpkg.EndSegment(c, "middleware.RateLimit")()

		id := keyOf(c)
		if limit <= 0 || id == "" {
			c.Next()
			return
		}

		bucket := time.Now().Unix() / int64(window.Seconds())
		key := fmt.Sprintf("ratelimit:%s:%s:%d", prefix, id, bucket)
		n, err := cache.Incr(c, key, window)
		if err == nil && n > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "Terlalu banyak permintaan. Silakan coba lagi nanti.",
			})
			return
		}
		c.Next()
	}
}
