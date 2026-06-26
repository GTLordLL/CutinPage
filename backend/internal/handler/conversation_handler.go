package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/GTLordLL/CutinPage/backend/internal/model"
	"github.com/GTLordLL/CutinPage/backend/internal/service"
)

// ConversationHandler 会话 HTTP 处理器
type ConversationHandler struct {
	Svc *service.Service
}

// NewConversationHandler 创建 ConversationHandler
func NewConversationHandler(svc *service.Service) *ConversationHandler {
	return &ConversationHandler{Svc: svc}
}

// List GET /api/v1/conversations — 获取当前用户的会话列表
func (h *ConversationHandler) List(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	var conversations []model.Conversation
	if err := h.Svc.DB.Where("user_id = ?", userID.(string)).
		Order("created_at DESC").
		Find(&conversations).Error; err != nil {
		Error(c, http.StatusInternalServerError, "获取会话列表失败")
		return
	}

	// 避免返回 null（确保返回空数组）
	if conversations == nil {
		conversations = []model.Conversation{}
	}

	Success(c, conversations)
}

// GetMessages GET /api/v1/conversations/:id/messages — 获取会话消息
func (h *ConversationHandler) GetMessages(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	convID := c.Param("id")

	// 验证会话所有权
	var conv model.Conversation
	if err := h.Svc.DB.First(&conv, "id = ?", convID).Error; err != nil {
		Error(c, http.StatusNotFound, "会话不存在")
		return
	}

	if conv.UserID == nil || conv.UserID.String() != userID.(string) {
		Error(c, http.StatusForbidden, "无权访问该会话")
		return
	}

	// 获取消息列表
	var messages []model.Message
	if err := h.Svc.DB.Where("conversation_id = ?", convID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		Error(c, http.StatusInternalServerError, "获取消息失败")
		return
	}

	if messages == nil {
		messages = []model.Message{}
	}

	Success(c, messages)
}
