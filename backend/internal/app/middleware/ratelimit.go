package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	rateLimitKeyPrefix = "ratelimit:"
	defaultUserLimit   = 100 // 登录用户每小时
	defaultGuestLimit  = 20  // 游客每小时
	defaultWindowSec   = 3600
)

// RateLimit 返回全局限流中间件
// limit: 时间窗口内最大请求数
// windowSec: 时间窗口（秒）
func RateLimit(redisClient *redis.Client, limit, windowSec int) gin.HandlerFunc {
	return func(c *gin.Context) {
		var key string

		if userID, exists := c.Get("user_id"); exists {
			key = fmt.Sprintf("%suser:%s", rateLimitKeyPrefix, userID.(string))
		} else {
			key = fmt.Sprintf("%sip:%s", rateLimitKeyPrefix, c.ClientIP())
		}

		ctx := context.Background()
		count, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			// Redis 不可用时放行
			c.Next()
			return
		}

		if count == 1 {
			redisClient.Expire(ctx, key, time.Duration(windowSec)*time.Second)
		}

		if count > int64(limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": 429,
				"data": nil,
				"msg":  "请求过于频繁，请稍后再试",
			})
			return
		}

		c.Next()
	}
}
