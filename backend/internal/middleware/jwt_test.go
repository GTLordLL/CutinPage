package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/GTLordLL/CutinPage/backend/internal/middleware"
)

func TestJWTAuth_ValidToken(t *testing.T) {
	secret := "test_secret"
	// 生成一个有效 token
	token := middleware.GenerateTestToken(t, "user-123", secret)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c.Request.Header.Set("Authorization", "Bearer "+token)

	mw := middleware.JWTAuth(secret)
	mw(c)

	if c.IsAborted() {
		t.Fatal("有效 token 不应被拒绝")
	}

	uid, exists := c.Get("user_id")
	if !exists {
		t.Fatal("user_id 未设置到 context")
	}
	if uid.(string) != "user-123" {
		t.Fatalf("期望 user_id=user-123, 得到 %v", uid)
	}
}

func TestJWTAuth_NoToken_Allowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	mw := middleware.JWTAuth("test_secret")
	mw(c)

	if c.IsAborted() {
		t.Fatal("无 token 的请求应作为游客放行")
	}
	_, exists := c.Get("user_id")
	if exists {
		t.Fatal("游客请求不应有 user_id")
	}
}

func TestJWTAuth_InvalidToken_AllowedAsGuest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c.Request.Header.Set("Authorization", "Bearer invalid_token_here")

	mw := middleware.JWTAuth("test_secret")
	mw(c)

	if c.IsAborted() {
		t.Fatal("无效 token 应作为游客放行")
	}
	_, exists := c.Get("user_id")
	if exists {
		t.Fatal("无效 token 不应设置 user_id")
	}
}

func TestJWTAuth_WrongSecret(t *testing.T) {
	token := middleware.GenerateTestToken(t, "user-456", "correct_secret")

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c.Request.Header.Set("Authorization", "Bearer "+token)

	// 用不同的 secret 验证
	mw := middleware.JWTAuth("different_secret")
	mw(c)

	if c.IsAborted() {
		t.Fatal("错误 secret 的 token 应作为游客放行")
	}
	_, exists := c.Get("user_id")
	if exists {
		t.Fatal("错误 secret 解析出的 token 不应设置 user_id")
	}
}
