package service

import (
	"github.com/redis/go-redis/v9"

	"github.com/GTLordLL/CutinPage/backend/internal/app/repository"
)

// Service 聚合所有业务依赖（依赖注入容器）
type Service struct {
	UserRepo         *repository.UserRepo
	ConversationRepo *repository.ConversationRepo
	MessageRepo      *repository.MessageRepo
	Redis            *redis.Client
	JWTSecret        string
	DeepSeekKey      string
	DeepSeekURL      string
}
