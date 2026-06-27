package controller_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/GTLordLL/CutinPage/backend/internal/app/controller"
	"github.com/GTLordLL/CutinPage/backend/internal/app/repository"
	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
	"github.com/GTLordLL/CutinPage/backend/internal/pkg/database"
)

func setupAuthController(t *testing.T) *controller.AuthController {
	t.Helper()
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过集成测试: 数据库不可用: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	svc := &service.Service{
		UserRepo:  repository.NewUserRepo(db),
		JWTSecret: "test_secret",
	}
	return controller.NewAuthController(svc)
}

func TestAuthController_Register(t *testing.T) {
	h := setupAuthController(t)
	h.Svc.UserRepo.DeleteByEmail("apitest@example.com")

	body, _ := json.Marshal(map[string]string{
		"email":    "apitest@example.com",
		"password": "password123",
	})

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Register(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200, 得到 %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["code"].(float64) != 200 {
		t.Fatalf("期望 code=200, 得到 %v: %s", resp["code"], w.Body.String())
	}
	data := resp["data"].(map[string]interface{})
	if data["token"].(string) == "" {
		t.Fatal("token 不应为空")
	}
}

func TestAuthController_Register_MissingFields(t *testing.T) {
	h := setupAuthController(t)

	body, _ := json.Marshal(map[string]string{
		"email": "no@password.com",
	})

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Register(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("缺少密码应返回 400, 得到 %d", w.Code)
	}
}

func TestAuthController_Login(t *testing.T) {
	h := setupAuthController(t)
	email := "logintest@example.com"
	password := "password123"
	h.Svc.UserRepo.DeleteByEmail(email)

	// 先注册
	h.Svc.Register(email, password)

	body, _ := json.Marshal(map[string]string{
		"email":    email,
		"password": password,
	})

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200, 得到 %d: %s", w.Code, w.Body.String())
	}
}

func TestAuthController_Login_WrongPassword(t *testing.T) {
	h := setupAuthController(t)
	email := "badlogin@example.com"
	h.Svc.UserRepo.DeleteByEmail(email)
	h.Svc.Register(email, "password123")

	body, _ := json.Marshal(map[string]string{
		"email":    email,
		"password": "wrong_password",
	})

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	h.Login(c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("错误密码应返回 401, 得到 %d", w.Code)
	}
}
