package service_test

import (
	"testing"

	"github.com/GTLordLL/CutinPage/backend/internal/database"
	"github.com/GTLordLL/CutinPage/backend/internal/service"
)

func setupTestService(t *testing.T) *service.Service {
	t.Helper()
	db, err := database.NewDB("127.0.0.1", "5432", "cutin", "cutin_dev", "cutin_page")
	if err != nil {
		t.Skipf("跳过集成测试: 数据库不可用: %v", err)
	}
	// 使用独立测试库需先创建...
	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return &service.Service{
		DB:          db,
		JWTSecret:   "test_secret",
		DeepSeekKey: "test_key",
		DeepSeekURL: "http://localhost:9999",
	}
}

func TestRegister_Success(t *testing.T) {
	svc := setupTestService(t)
	// 清理
	svc.DB.Exec("DELETE FROM users WHERE email = 'test@example.com'")

	token, err := svc.Register("test@example.com", "password123")
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if token == "" {
		t.Fatal("期望返回 JWT token，得到空字符串")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc := setupTestService(t)
	email := "duplicate@example.com"
	svc.DB.Exec("DELETE FROM users WHERE email = ?", email)

	_, err := svc.Register(email, "password123")
	if err != nil {
		t.Fatalf("首次注册失败: %v", err)
	}

	_, err = svc.Register(email, "another_password")
	if err == nil {
		t.Fatal("期望重复邮箱错误，但返回了 nil")
	}
}

func TestRegister_InvalidEmail(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.Register("invalid", "password123")
	if err == nil {
		t.Fatal("期望无效邮箱错误，但返回了 nil")
	}
}

func TestRegister_ShortPassword(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.Register("shortpw@example.com", "12345")
	if err == nil {
		t.Fatal("期望短密码错误，但返回了 nil")
	}
}

func TestLogin_Success(t *testing.T) {
	svc := setupTestService(t)
	email := "login@example.com"
	password := "password123"
	svc.DB.Exec("DELETE FROM users WHERE email = ?", email)

	// 先注册
	_, err := svc.Register(email, password)
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}

	// 再登录
	token, err := svc.Login(email, password)
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	if token == "" {
		t.Fatal("期望返回 JWT token，得到空字符串")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := setupTestService(t)
	email := "wrongpw@example.com"
	svc.DB.Exec("DELETE FROM users WHERE email = ?", email)

	_, err := svc.Register(email, "password123")
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}

	_, err = svc.Login(email, "wrong_password")
	if err == nil {
		t.Fatal("期望错误密码错误，但返回了 nil")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.Login("nobody@example.com", "password123")
	if err == nil {
		t.Fatal("期望用户不存在错误，但返回了 nil")
	}
}
