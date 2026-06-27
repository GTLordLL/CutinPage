package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
)

// ConversationController 会话 HTTP 控制器
type ConversationController struct {
	Svc *service.Service
}

// NewConversationController 创建 ConversationController
func NewConversationController(svc *service.Service) *ConversationController {
	return &ConversationController{Svc: svc}
}

// List GET /api/v1/conversations — 获取当前用户的会话列表
func (h *ConversationController) List(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	uid, err := uuid.Parse(userID.(string))
	if err != nil {
		Error(c, http.StatusUnauthorized, "无效的用户标识")
		return
	}

	conversations, err := h.Svc.ConversationRepo.ListByUserID(uid)
	if err != nil {
		Error(c, http.StatusInternalServerError, "获取会话列表失败")
		return
	}

	Success(c, conversations)
}

// GetMessages GET /api/v1/conversations/:id/messages — 获取会话消息
func (h *ConversationController) GetMessages(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	convID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Error(c, http.StatusBadRequest, "无效的会话 ID")
		return
	}

	// 验证会话所有权
	conv, err := h.Svc.ConversationRepo.FindByID(convID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "查询会话失败")
		return
	}
	if conv == nil {
		Error(c, http.StatusNotFound, "会话不存在")
		return
	}

	if conv.UserID == nil || conv.UserID.String() != userID.(string) {
		Error(c, http.StatusForbidden, "无权访问该会话")
		return
	}

	// 获取消息列表
	messages, err := h.Svc.MessageRepo.FindByConversationID(convID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "获取消息失败")
		return
	}

	Success(c, messages)
}
