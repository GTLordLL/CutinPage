package service

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/GTLordLL/CutinPage/backend/internal/model"
)

const maxContextTokens = 4096

// ApproxTokens 近似计算文本 token 数
// 公式：len([]rune(text)) / 3 + 1
func ApproxTokens(text string) int {
	return len([]rune(text))/3 + 1
}

// BuildContext 从数据库构建上下文消息数组
// 返回 [system_prompt, ...历史消息]，总 token 数 ≤ 4096
func (s *Service) BuildContext(conversationID uuid.UUID) ([]ChatMessage, error) {
	messages := []ChatMessage{
		{Role: "system", Content: SystemPrompt},
	}
	tokens := ApproxTokens(SystemPrompt)

	// 查询历史消息，按时间倒序
	var history []model.Message
	if err := s.DB.Where("conversation_id = ?", conversationID).
		Order("created_at DESC").
		Find(&history).Error; err != nil {
		// 会话不存在或无消息不算错误
		if err == gorm.ErrRecordNotFound {
			return messages, nil
		}
		return messages, err
	}

	// 从旧到新排列
	reversed := make([]model.Message, len(history))
	for i, m := range history {
		reversed[len(history)-1-i] = m
	}

	// 从最新的消息开始，向前累加直到达到 token 上限
	selected := make([]ChatMessage, 0, len(history))
	for i := len(reversed) - 1; i >= 0; i-- {
		msg := reversed[i]
		msgTokens := ApproxTokens(msg.Content)
		if tokens+msgTokens > maxContextTokens {
			break
		}
		tokens += msgTokens
		selected = append(selected, ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// 反转 selected 为时间正序
	for i, j := 0, len(selected)-1; i < j; i, j = i+1, j-1 {
		selected[i], selected[j] = selected[j], selected[i]
	}

	return append(messages, selected...), nil
}
