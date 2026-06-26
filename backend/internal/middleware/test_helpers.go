package middleware

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// GenerateTestToken 生成用于测试的 JWT token
func GenerateTestToken(t *testing.T, userID, secret string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("生成测试 token 失败: %v", err)
	}
	return s
}
