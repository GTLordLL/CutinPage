package controller_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/GTLordLL/CutinPage/backend/internal/app/controller"
	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
	"github.com/GTLordLL/CutinPage/backend/internal/app/repository"
	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
	"github.com/GTLordLL/CutinPage/backend/internal/pkg/database"
)

func setupConvController(t *testing.T) *controller.ConversationController {
	t.Helper()
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过: 数据库不可用: %v", err)
	}
	database.AutoMigrate(db)

	svc := &service.Service{
		ConversationRepo: repository.NewConversationRepo(db),
		MessageRepo:      repository.NewMessageRepo(db),
		JWTSecret:        "test_secret",
	}
	return controller.NewConversationController(svc)
}

func TestListConversations_NoAuth(t *testing.T) {
	h := setupConvController(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/conversations", nil)

	h.List(c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应返回 401, 得到 %d", w.Code)
	}
}

func TestListConversations_WithAuth(t *testing.T) {
	h := setupConvController(t)

	userID := uuid.New()
	// 创建几条测试会话
	for i := 0; i < 3; i++ {
		h.Svc.ConversationRepo.Create(&model.Conversation{
			UserID: &userID,
			Title:  "测试会话",
		})
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/conversations", nil)
	c.Set("user_id", userID.String())

	h.List(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200, 得到 %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["code"].(float64) != 200 {
		t.Fatalf("code 应为 200: %v", resp)
	}

	convs, ok := resp["data"].([]interface{})
	if !ok {
		t.Fatalf("data 应为数组: %v", resp["data"])
	}
	if len(convs) < 3 {
		t.Fatalf("至少应有 3 条会话, 得到 %d", len(convs))
	}
}

func TestGetMessages_NoAuth(t *testing.T) {
	h := setupConvController(t)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/conversations/some-id/messages", nil)

	h.GetMessages(c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应返回 401, 得到 %d", w.Code)
	}
}

func TestGetMessages_OwnConversation(t *testing.T) {
	h := setupConvController(t)

	userID := uuid.New()
	conv := model.Conversation{
		UserID: &userID,
		Title:  "我的会话",
	}
	h.Svc.ConversationRepo.Create(&conv)

	// 插入几条消息
	h.Svc.MessageRepo.Create(&model.Message{ConversationID: conv.ID, Role: "user", Content: "你好"})
	h.Svc.MessageRepo.Create(&model.Message{ConversationID: conv.ID, Role: "assistant", Content: "你好！"})

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/conversations/"+conv.ID.String()+"/messages", nil)
	c.AddParam("id", conv.ID.String())
	c.Set("user_id", userID.String())

	h.GetMessages(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200, 得到 %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["code"].(float64) != 200 {
		t.Fatalf("code 应为 200: %v", resp)
	}
	msgs, ok := resp["data"].([]interface{})
	if !ok {
		t.Fatalf("data 应为消息数组: %v", resp["data"])
	}
	if len(msgs) != 2 {
		t.Fatalf("应有 2 条消息, 得到 %d", len(msgs))
	}
}

func TestGetMessages_OthersConversation(t *testing.T) {
	h := setupConvController(t)

	ownerID := uuid.New()
	conv := model.Conversation{
		UserID: &ownerID,
		Title:  "别人的会话",
	}
	h.Svc.ConversationRepo.Create(&conv)

	otherUserID := uuid.New()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/conversations/"+conv.ID.String()+"/messages", nil)
	c.AddParam("id", conv.ID.String())
	c.Set("user_id", otherUserID.String())

	h.GetMessages(c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("查看他人会话应返回 403, 得到 %d", w.Code)
	}
}
