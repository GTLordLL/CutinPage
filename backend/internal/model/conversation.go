package model

import (
	"time"

	"github.com/google/uuid"
)

// Conversation 会话模型
type Conversation struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    *uuid.UUID `json:"user_id" gorm:"type:uuid;index"` // nullable: 游客为 null
	Title     string     `json:"title" gorm:"default:'新对话';size:255"`
	Model     string     `json:"model" gorm:"default:'deepseek-v4';size:64"`
	CreatedAt time.Time  `json:"created_at" gorm:"default:NOW()"`
}
