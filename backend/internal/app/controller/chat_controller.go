package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
)

// ChatController 聊天 HTTP 控制器
type ChatController struct {
	Svc *service.Service
}

// NewChatController 创建 ChatController
func NewChatController(svc *service.Service) *ChatController {
	return &ChatController{Svc: svc}
}

type chatRequest struct {
	ConversationID *string `json:"conversation_id"` // 可选，继续已有会话
	Message        string  `json:"message" binding:"required"`
}

// HandleChat POST /api/v1/chat (SSE)
func (h *ChatController) HandleChat(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "请提供有效的消息内容")
		return
	}

	if len(req.Message) == 0 {
		Error(c, http.StatusBadRequest, "消息不能为空")
		return
	}

	var convIDPtr *uuid.UUID
	if req.ConversationID != nil && *req.ConversationID != "" {
		parsed, err := uuid.Parse(*req.ConversationID)
		if err != nil {
			Error(c, http.StatusBadRequest, "无效的 conversation_id")
			return
		}
		convIDPtr = &parsed
	}

	var userIDPtr *uuid.UUID
	if uidStr, exists := c.Get("user_id"); exists {
		if uidStr, ok := uidStr.(string); ok {
			parsed, err := uuid.Parse(uidStr)
			if err == nil {
				userIDPtr = &parsed
			}
		}
	}

	// SSE 响应头
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return
	}

	ch := make(chan string)
	var convID uuid.UUID
	var chatErr error

	go func() {
		convID, chatErr = h.Svc.Chat(convIDPtr, userIDPtr, req.Message, ch)
	}()

	// 流式输出所有增量
	for delta := range ch {
		if strings.HasPrefix(delta, "[错误]") {
			eventData, _ := json.Marshal(map[string]string{
				"error": delta,
			})
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", string(eventData))
			flusher.Flush()
			return
		}
		eventData, _ := json.Marshal(map[string]string{"content": delta})
		fmt.Fprintf(c.Writer, "event: delta\ndata: %s\n\n", string(eventData))
		flusher.Flush()
	}

	// 发送结束事件
	doneData := map[string]interface{}{
		"conversation_id": convID.String(),
	}
	if chatErr != nil {
		doneData["error"] = chatErr.Error()
	} else {
		doneData["status"] = "completed"
	}
	doneJSON, _ := json.Marshal(doneData)
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", string(doneJSON))
	flusher.Flush()
}
