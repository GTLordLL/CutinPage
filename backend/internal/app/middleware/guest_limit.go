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
	guestLimitKeyPrefix = "guest:chat:"
	guestMaxRounds      = 3
	guestWindowTTL      = time.Hour
)

// GuestLimit 游客聊天轮次限制中间件
// 仅当请求中没有 user_id（即未登录/游客）时生效
// 通过 Redis 计数，每 IP 每小时内最多 3 轮
func GuestLimit(redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 已登录用户跳过游客限制
		if _, exists := c.Get("user_id"); exists {
			c.Next()
			return
		}

		ip := c.ClientIP()
		key := fmt.Sprintf("%s%s", guestLimitKeyPrefix, ip)
		ctx := context.Background()

		count, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			// Redis 不可用时放行（降级策略）
			c.Next()
			return
		}

		// 首次访问设置 1 小时 TTL
		if count == 1 {
			redisClient.Expire(ctx, key, guestWindowTTL)
		}

		if count > guestMaxRounds {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": 429,
				"data": nil,
				"msg":  fmt.Sprintf("游客聊天次数已达上限（%d次/小时），请登录后继续使用", guestMaxRounds),
			})
			return
		}

		c.Next()
	}
}
