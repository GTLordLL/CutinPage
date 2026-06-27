package repository

import (
	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ConversationRepo 会话数据访问
type ConversationRepo struct {
	DB *gorm.DB
}

// NewConversationRepo 创建 ConversationRepo
func NewConversationRepo(db *gorm.DB) *ConversationRepo {
	return &ConversationRepo{DB: db}
}

// FindByID 按 ID 查找会话
func (r *ConversationRepo) FindByID(id uuid.UUID) (*model.Conversation, error) {
	var conv model.Conversation
	if err := r.DB.First(&conv, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &conv, nil
}

// Create 创建会话
func (r *ConversationRepo) Create(conv *model.Conversation) error {
	return r.DB.Create(conv).Error
}

// UpdateTitle 更新会话标题
func (r *ConversationRepo) UpdateTitle(id uuid.UUID, title string) error {
	return r.DB.Model(&model.Conversation{}).Where("id = ?", id).Update("title", title).Error
}

// ListByUserID 查询用户的会话列表（按创建时间倒序）
func (r *ConversationRepo) ListByUserID(userID uuid.UUID) ([]model.Conversation, error) {
	var conversations []model.Conversation
	if err := r.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&conversations).Error; err != nil {
		return nil, err
	}
	if conversations == nil {
		conversations = []model.Conversation{}
	}
	return conversations, nil
}
