package service_test

import (
	"testing"

	"github.com/GTLordLL/CutinPage/backend/internal/database"
	"github.com/GTLordLL/CutinPage/backend/internal/model"
	"github.com/GTLordLL/CutinPage/backend/internal/service"
	"github.com/google/uuid"
)

func TestBuildContext_EmptyConversation(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	convID := uuid.New() // 不存在的会话
	svc := &service.Service{DB: db}

	messages, err := svc.BuildContext(convID)
	if err != nil {
		t.Fatalf("BuildContext 失败: %v", err)
	}
	// 应该只有 system prompt
	if len(messages) != 1 {
		t.Fatalf("空会话应有 1 条消息（仅 system prompt），得到 %d", len(messages))
	}
	if messages[0].Role != "system" {
		t.Fatalf("第一条应为 system，得到 %s", messages[0].Role)
	}
}

func TestBuildContext_WithMessages(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	convID := uuid.New()
	// 插入一些消息
	db.Create(&model.Message{
		ConversationID: convID,
		Role:           "user",
		Content:        "你好",
		TokenCount:     3,
	})
	db.Create(&model.Message{
		ConversationID: convID,
		Role:           "assistant",
		Content:        "你好！有什么可以帮助你的？",
		TokenCount:     8,
	})

	svc := &service.Service{DB: db}
	messages, err := svc.BuildContext(convID)
	if err != nil {
		t.Fatalf("BuildContext 失败: %v", err)
	}
	// system + user + assistant
	if len(messages) != 3 {
		t.Fatalf("期望 3 条消息，得到 %d", len(messages))
	}
	if messages[0].Role != "system" {
		t.Fatalf("第一条应为 system，得到 %s", messages[0].Role)
	}
	if messages[1].Role != "user" || messages[1].Content != "你好" {
		t.Fatalf("第二条应为 user:你好")
	}
	if messages[2].Role != "assistant" {
		t.Fatalf("第三条应为 assistant")
	}
}

func TestApproxTokens(t *testing.T) {
	tests := []struct {
		text     string
		expected int
	}{
		{"hello", 2},        // len(rune)=5 → 5/3+1=2
		{"你好世界", 2},      // len(rune)=4 → 4/3+1=2
		{"", 1},              // len(rune)=0 → 0/3+1=1
		{"0123456789", 4},    // len(rune)=10 → 10/3+1=4
	}

	for _, tt := range tests {
		got := service.ApproxTokens(tt.text)
		if got != tt.expected {
			t.Errorf("ApproxTokens(%q) = %d, want %d", tt.text, got, tt.expected)
		}
	}
}
