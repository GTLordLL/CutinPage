package service

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Service 聚合所有业务依赖
type Service struct {
	DB           *gorm.DB
	Redis        *redis.Client
	JWTSecret    string
	DeepSeekKey  string
	DeepSeekURL  string
}
