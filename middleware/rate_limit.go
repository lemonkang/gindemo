package middleware

import (
	"demo2/db"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// QueryRateLimitByIP 限制同一 IP 在窗口期内访问查询接口的次数。
func QueryRateLimitByIP(limit int64, window time.Duration) gin.HandlerFunc {
	if limit <= 0 {
		limit = 5
	}
	if window <= 0 {
		window = time.Minute
	}

	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:query:ip:%s", ip)
		ctx := c.Request.Context()

		count, err := db.Rdb.Incr(ctx, key).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limiter unavailable"})
			c.Abort()
			return
		}

		if count == 1 {
			db.Rdb.Expire(ctx, key, window)
		}

		if count > limit {
			ttlSeconds, _ := db.Rdb.TTL(ctx, key).Result()
			retryAfter := int64(ttlSeconds.Seconds())
			if retryAfter < 0 {
				retryAfter = int64(window.Seconds())
			}

			c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "too many requests",
				"retry_after": retryAfter,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
func RateLimit(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		api := c.FullPath()
		key := fmt.Sprintf("rate_limit:%s:%s", ip, api)
		ctx := c.Request.Context()
		fmt.Printf("RateLimit middleware: IP=%s, API=%s\n", ip, api)

		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "限流服务异常"})
			return
		}

		if count == 1 {
			rdb.Expire(ctx, key, 60*time.Second)
		}

		if count > 5 {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"msg": "请求太频繁",
			})
			return
		}

		c.Next()
	}
}
