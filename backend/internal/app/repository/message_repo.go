package repository

import (
	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MessageRepo 消息数据访问
type MessageRepo struct {
	DB *gorm.DB
}

// NewMessageRepo 创建 MessageRepo
func NewMessageRepo(db *gorm.DB) *MessageRepo {
	return &MessageRepo{DB: db}
}

// Create 创建消息
func (r *MessageRepo) Create(msg *model.Message) error {
	return r.DB.Create(msg).Error
}

// FindByConversationID 查询会话的所有消息（按创建时间正序）
func (r *MessageRepo) FindByConversationID(convID uuid.UUID) ([]model.Message, error) {
	var messages []model.Message
	if err := r.DB.Where("conversation_id = ?", convID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		return nil, err
	}
	if messages == nil {
		messages = []model.Message{}
	}
	return messages, nil
}

// FindHistoryByConversationID 查询会话历史消息（按创建时间倒序，用于构建上下文）
func (r *MessageRepo) FindHistoryByConversationID(convID uuid.UUID) ([]model.Message, error) {
	var history []model.Message
	if err := r.DB.Where("conversation_id = ?", convID).
		Order("created_at DESC").
		Find(&history).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return history, nil
}

// CountUserMessagesByConversation 统计会话中用户消息数量
func (r *MessageRepo) CountUserMessagesByConversation(convID uuid.UUID) (int64, error) {
	var count int64
	err := r.DB.Table("messages").
		Where("conversation_id = ? AND role = 'user'", convID).
		Count(&count).Error
	return count, err
}
