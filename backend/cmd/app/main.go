package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/GTLordLL/CutinPage/backend/internal/app/controller"
	"github.com/GTLordLL/CutinPage/backend/internal/app/middleware"
	"github.com/GTLordLL/CutinPage/backend/internal/app/repository"
	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
	"github.com/GTLordLL/CutinPage/backend/internal/pkg/database"
)

func main() {
	// 加载 .env 文件（开发环境），生产环境由 systemd EnvironmentFile 注入
	if err := loadEnv("configs/.env"); err != nil {
		log.Printf("[WARN] 未找到 configs/.env 文件，使用系统环境变量: %v", err)
	}

	// 环境变量
	dbHost := envOrDefault("DB_HOST", "127.0.0.1")
	dbPort := envOrDefault("DB_PORT", "5432")
	dbUser := envOrDefault("DB_USER", "cutin")
	dbPassword := envOrDefault("DB_PASSWORD", "cutin_dev")
	dbName := envOrDefault("DB_NAME", "cutin_page")
	redisAddr := envOrDefault("REDIS_ADDR", "127.0.0.1:6379")
	jwtSecret := envOrDefault("JWT_SECRET", "cutin_dev_secret_key")
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	if deepseekKey == "" {
		log.Fatal("DEEPSEEK_API_KEY 未设置——请在 backend/.env 中配置或导出环境变量")
	}

	// 初始化数据库
	db, err := database.NewDB(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动迁移
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 初始化 Redis
	redisClient, err := database.NewRedis(redisAddr)
	if err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}

	// 验证 Redis 连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("[WARN] Redis Ping 失败（将跳过缓存功能）: %v", err)
	} else {
		log.Println("[OK] Redis 连接成功")
	}

	// 组装 Repository 层
	userRepo := repository.NewUserRepo(db)
	conversationRepo := repository.NewConversationRepo(db)
	messageRepo := repository.NewMessageRepo(db)

	// 组装 Service 层
	svc := &service.Service{
		UserRepo:         userRepo,
		ConversationRepo: conversationRepo,
		MessageRepo:      messageRepo,
		Redis:            redisClient,
		JWTSecret:        jwtSecret,
		DeepSeekKey:      deepseekKey,
		DeepSeekURL:      "https://api.deepseek.com/chat/completions",
	}

	r := gin.Default()

	// CORS 中间件 — 开发模式下允许 Next.js 直连
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// 健康检查
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"data": gin.H{"status": "ok"},
			"msg":  "",
		})
	})

	// 初始化 Controller
	authCtrl := controller.NewAuthController(svc)
	chatCtrl := controller.NewChatController(svc)
	convCtrl := controller.NewConversationController(svc)

	// API v1 路由组
	v1 := r.Group("/api/v1")

	// 全局限流中间件
	v1.Use(middleware.RateLimit(redisClient, 100, 3600))

	// JWT 鉴权（可选，不强制）
	v1.Use(middleware.JWTAuth(jwtSecret))

	// 公开路由
	v1.POST("/auth/register", authCtrl.Register)
	v1.POST("/auth/login", authCtrl.Login)

	// 聊天路由（支持游客，内部有游客限制）
	v1.POST("/chat", middleware.GuestLimit(redisClient), chatCtrl.HandleChat)

	// 受保护路由（需登录）
	protected := v1.Group("")
	protected.Use(func(c *gin.Context) {
		if _, exists := c.Get("user_id"); !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"data": nil,
				"msg":  "请先登录",
			})
			return
		}
		c.Next()
	})
	protected.GET("/conversations", convCtrl.List)
	protected.GET("/conversations/:id/messages", convCtrl.GetMessages)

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

// loadEnv 极简 .env 解析器，不引入第三方依赖
// 支持格式：KEY=value，忽略空行和 # 注释
func loadEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		// 仅当环境变量未设置时才覆盖（系统环境变量优先级更高）
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
	return scanner.Err()
}
