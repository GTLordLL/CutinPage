package service

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
)

// Chat 处理一轮聊天：保存用户消息 → 构建上下文 → 调用 AI → 保存回复
// conversationID: nil 创建新会话
// userID: nil 表示游客
// 返回 conversationID 和错误。AI 回复通过 channel 流式返回。
func (s *Service) Chat(conversationID *uuid.UUID, userID *uuid.UUID, userMessage string, ch chan<- string) (uuid.UUID, error) {
	defer close(ch)

	// 1. 获取或创建会话
	var conv model.Conversation
	if conversationID != nil {
		found, err := s.ConversationRepo.FindByID(*conversationID)
		if err != nil {
			return uuid.Nil, fmt.Errorf("查询会话失败: %w", err)
		}
		if found == nil {
			return uuid.Nil, fmt.Errorf("会话不存在")
		}
		conv = *found
	} else {
		conv = model.Conversation{
			UserID: userID,
		}
		if err := s.ConversationRepo.Create(&conv); err != nil {
			return uuid.Nil, fmt.Errorf("创建会话失败: %w", err)
		}
	}

	// 2. 保存用户消息
	userMsg := model.Message{
		ConversationID: conv.ID,
		Role:           "user",
		Content:        userMessage,
		TokenCount:     ApproxTokens(userMessage),
	}
	if err := s.MessageRepo.Create(&userMsg); err != nil {
		return conv.ID, fmt.Errorf("保存消息失败: %w", err)
	}

	// 首条消息时设置标题（截取前 30 个字符）
	if conv.Title == "新对话" {
		title := userMessage
		runes := []rune(title)
		if len(runes) > 30 {
			title = string(runes[:30])
		}
		_ = s.ConversationRepo.UpdateTitle(conv.ID, title)
	}

	// 3. 构建上下文
	messages, err := s.BuildContext(conv.ID)
	if err != nil {
		ch <- fmt.Sprintf("[错误] 构建上下文失败: %v", err)
		return conv.ID, err
	}

	// 4. 调用 DeepSeek 流式
	var fullResponse strings.Builder
	streamCh := make(chan string)
	go s.StreamChat(messages, streamCh)

	for delta := range streamCh {
		fullResponse.WriteString(delta)
		ch <- delta
	}

	responseText := fullResponse.String()

	// 5. 保存 AI 回复
	if strings.HasPrefix(responseText, "[错误]") {
		return conv.ID, fmt.Errorf("AI 调用失败: %s", responseText)
	}

	aiMsg := model.Message{
		ConversationID: conv.ID,
		Role:           "assistant",
		Content:        responseText,
		TokenCount:     ApproxTokens(responseText),
	}
	if err := s.MessageRepo.Create(&aiMsg); err != nil {
		return conv.ID, fmt.Errorf("保存 AI 回复失败: %w", err)
	}

	return conv.ID, nil
}
