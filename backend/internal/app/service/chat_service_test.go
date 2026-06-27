package service_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/GTLordLL/CutinPage/backend/internal/app/repository"
	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
	"github.com/GTLordLL/CutinPage/backend/internal/pkg/database"
)

// drainChannel 在 goroutine 中消费 channel 以避免阻塞
func drainChannel(ch <-chan string) []string {
	var result []string
	for s := range ch {
		result = append(result, s)
	}
	return result
}

// mockDeepSeekServer 创建一个返回 500 错误的 mock 服务器
func mockDeepSeekServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"mock error"}`))
	}))
}

func TestChat_NewConversation(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	mockSrv := mockDeepSeekServer()
	defer mockSrv.Close()

	svc := &service.Service{
		ConversationRepo: repository.NewConversationRepo(db),
		MessageRepo:      repository.NewMessageRepo(db),
		Redis:            nil,
		JWTSecret:        "test",
		DeepSeekKey:      "test_key",
		DeepSeekURL:      mockSrv.URL + "/v1/chat/completions",
	}

	ch := make(chan string)
	var convID uuid.UUID
	var chatErr error

	go func() {
		convID, chatErr = svc.Chat(nil, nil, "你好，请介绍你自己", ch)
	}()
	drainChannel(ch)

	if chatErr == nil {
		t.Fatal("期望 API 错误（mock 返回 500），但未返回错误")
	}
	if convID == uuid.Nil {
		t.Fatal("即使 AI 调用失败，也应返回新创建的 conversation_id")
	}
}

func TestChat_WithUserID(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	mockSrv := mockDeepSeekServer()
	defer mockSrv.Close()

	svc := &service.Service{
		ConversationRepo: repository.NewConversationRepo(db),
		MessageRepo:      repository.NewMessageRepo(db),
		Redis:            nil,
		JWTSecret:        "test",
		DeepSeekKey:      "test_key",
		DeepSeekURL:      mockSrv.URL + "/v1/chat/completions",
	}

	uid := uuid.New()
	ch := make(chan string)
	var convID uuid.UUID
	var chatErr error

	go func() {
		convID, chatErr = svc.Chat(nil, &uid, "测试消息", ch)
	}()
	drainChannel(ch)

	if chatErr == nil {
		t.Fatal("期望 API 错误")
	}
	// 验证会话关联了 user_id
	var convCount int64
	db.Table("conversations").Where("id = ? AND user_id = ?", convID, uid).Count(&convCount)
	if convCount != 1 {
		t.Fatalf("会话应与 user_id 关联, convID=%v, uid=%v", convID, uid)
	}
}

func TestChat_ContinueConversation(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	mockSrv := mockDeepSeekServer()
	defer mockSrv.Close()

	svc := &service.Service{
		ConversationRepo: repository.NewConversationRepo(db),
		MessageRepo:      repository.NewMessageRepo(db),
		Redis:            nil,
		JWTSecret:        "test",
		DeepSeekKey:      "test_key",
		DeepSeekURL:      mockSrv.URL + "/v1/chat/completions",
	}

	// 先创建会话
	ch1 := make(chan string)
	var convID uuid.UUID
	go func() {
		convID, _ = svc.Chat(nil, nil, "第一条消息", ch1)
	}()
	drainChannel(ch1)

	// 继续同一会话
	ch2 := make(chan string)
	go func() {
		convID, _ = svc.Chat(&convID, nil, "第二条消息", ch2)
	}()
	drainChannel(ch2)

	// 验证两条用户消息都已保存
	var count int64
	db.Table("messages").Where("conversation_id = ? AND role = 'user'", convID).Count(&count)
	if count != 2 {
		t.Fatalf("应有 2 条用户消息，实际 %d", count)
	}
}

func TestChat_ConversationNotFound(t *testing.T) {
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	mockSrv := mockDeepSeekServer()
	defer mockSrv.Close()

	svc := &service.Service{
		ConversationRepo: repository.NewConversationRepo(db),
		MessageRepo:      repository.NewMessageRepo(db),
		Redis:            nil,
		JWTSecret:        "test",
		DeepSeekKey:      "test_key",
		DeepSeekURL:      mockSrv.URL + "/v1/chat/completions",
	}

	inputID := uuid.New()
	ch := make(chan string)
	var chatErr error
	go func() {
		_, chatErr = svc.Chat(&inputID, nil, "继续聊天", ch)
	}()
	drainChannel(ch)

	if chatErr == nil {
		t.Fatal("期望'会话不存在'错误")
	}
}
