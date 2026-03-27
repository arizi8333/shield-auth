package middleware

import (
	"net/http"
	"strconv"
	"time"

	"shield-auth/internal/infrastructure/cache"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	Redis *redis.Client
	Limit int
	TTL   time.Duration
}

func NewRateLimiter(rdb *redis.Client, limit int, ttl time.Duration) *RateLimiter {
	return &RateLimiter{
		Redis: rdb,
		Limit: limit,
		TTL:   ttl,
	}
}

// LimitByUser limits requests per user based on user_id from JWT claims, ensuring that authenticated users are rate limited based on their unique identifier rather than their IP address. This helps prevent abuse while allowing legitimate users to access the service without being blocked by shared IP rate limits.
func (rl *RateLimiter) LimitByUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
			c.Abort()
			return
		}

		key := "rate_limit:user:" + userID.(string)

		count, err := rl.Redis.Incr(cache.Ctx, key).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "rate limiter error"})
			c.Abort()
			return
		}

		if count == 1 {
			rl.Redis.Expire(cache.Ctx, key, rl.TTL)
		}

		if count > int64(rl.Limit) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"message": "too many requests",
			})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(rl.Limit-int(count)))

		c.Next()
	}
}
