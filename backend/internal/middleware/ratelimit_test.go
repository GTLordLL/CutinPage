package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/GTLordLL/CutinPage/backend/internal/middleware"
)

func setupRedis(t *testing.T) *redis.Client {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
		DB:   1, // 使用独立 DB 测试
	})
	// 清理测试数据
	rdb.FlushDB(context.Background())
	return rdb
}

func TestRateLimit_AllowsFirstRequest(t *testing.T) {
	rdb := setupRedis(t)
	defer rdb.Close()

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	mw := middleware.RateLimit(rdb, 5, 3600) // 5次/小时
	mw(c)

	if c.IsAborted() {
		t.Fatal("首次请求不应被限流")
	}
}

func TestRateLimit_BlocksWhenExceeded(t *testing.T) {
	rdb := setupRedis(t)
	defer rdb.Close()

	limit := 3
	mw := middleware.RateLimit(rdb, limit, 3600)

	// 前 3 次应通过
	for i := 0; i < limit; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
		mw(c)
		if c.IsAborted() {
			t.Fatalf("第 %d 次请求不应被限流", i+1)
		}
	}

	// 第 4 次应被拦截
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	mw(c)

	if !c.IsAborted() {
		t.Fatal("第 4 次请求应被限流（429）")
	}
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("期望 429, 得到 %d", w.Code)
	}
}

func TestRateLimit_UserRateLimit(t *testing.T) {
	rdb := setupRedis(t)
	defer rdb.Close()

	mw := middleware.RateLimit(rdb, 2, 3600)

	// 已登录用户请求——使用不同的 key
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
		c.Set("user_id", "user-123")
		mw(c)
		if c.IsAborted() {
			t.Fatalf("用户第 %d 次请求不应被限流", i+1)
		}
	}

	// 第 3 次应被拦截
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c.Set("user_id", "user-123")
	mw(c)

	if !c.IsAborted() {
		t.Fatal("用户第 3 次请求应被限流")
	}
}

func TestRateLimit_DifferentUsersSeparate(t *testing.T) {
	rdb := setupRedis(t)
	defer rdb.Close()

	mw := middleware.RateLimit(rdb, 1, 3600)

	// 用户 A 用完限额
	w1 := httptest.NewRecorder()
	c1, _ := gin.CreateTestContext(w1)
	c1.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c1.Set("user_id", "user-A")
	mw(c1)
	if c1.IsAborted() {
		t.Fatal("用户A不应被限流")
	}

	// 用户 B 应该不受影响
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	c2.Set("user_id", "user-B")
	mw(c2)
	if c2.IsAborted() {
		t.Fatal("用户B不应受用户A限制影响")
	}
}
