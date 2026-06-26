package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// 环境变量默认值（开发环境）
	dbHost := envOrDefault("DB_HOST", "127.0.0.1")
	dbPort := envOrDefault("DB_PORT", "5432")
	dbUser := envOrDefault("DB_USER", "cutin")
	dbPassword := envOrDefault("DB_PASSWORD", "cutin_dev")
	dbName := envOrDefault("DB_NAME", "cutin_page")
	redisAddr := envOrDefault("REDIS_ADDR", "127.0.0.1:6379")
	_ = dbHost + ":" + dbPort   // TODO: 初始化 GORM
	_ = dbUser + ":" + dbPassword
	_ = dbName
	_ = redisAddr               // TODO: 初始化 Redis 客户端

	r := gin.Default()

	// 健康检查
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"data": gin.H{"status": "ok"},
			"msg":  "",
		})
	})

	// TODO: 注册路由
	// v1 := r.Group("/api/v1")
	// handler.RegisterChatRoutes(v1)
	// handler.RegisterAuthRoutes(v1)

	port := envOrDefault("PORT", "8080")
	log.Printf("CutinPage API 启动于 :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
