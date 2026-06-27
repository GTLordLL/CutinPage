package model

import (
	"time"

	"github.com/google/uuid"
)

// Message 消息模型
type Message struct {
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ConversationID uuid.UUID    `json:"conversation_id" gorm:"type:uuid;not null;index"`
	Role           string       `json:"role" gorm:"not null;size:16;check:role IN ('user','assistant','system')"`
	Content        string       `json:"content" gorm:"not null;type:text"`
	TokenCount     int          `json:"token_count" gorm:"default:0"`
	CreatedAt      time.Time    `json:"created_at" gorm:"default:NOW()"`
	Conversation   Conversation `json:"-" gorm:"foreignKey:ConversationID;constraint:OnDelete:CASCADE"`
}
