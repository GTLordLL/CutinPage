package service

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/GTLordLL/CutinPage/backend/internal/app/model"
)

// 错误定义
var (
	ErrInvalidEmail     = errors.New("邮箱格式无效")
	ErrPasswordTooShort = errors.New("密码长度至少为6位")
	ErrEmailAlreadyUsed = errors.New("该邮箱已被注册")
	ErrInvalidCredential = errors.New("邮箱或密码错误")
)

// Register 注册新用户，成功返回 JWT token
func (s *Service) Register(email, password string) (string, error) {
	// 校验
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") || len(email) < 5 {
		return "", ErrInvalidEmail
	}
	if len(password) < 6 {
		return "", ErrPasswordTooShort
	}

	// 查重
	exist, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", err
	}
	if exist != nil {
		return "", ErrEmailAlreadyUsed
	}

	// 哈希密码
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}

	user := model.User{
		Email:        email,
		PasswordHash: string(hash),
	}
	if err := s.UserRepo.Create(&user); err != nil {
		return "", err
	}

	// 签发 JWT
	return s.generateJWT(user.ID.String())
}

// Login 登录验证，成功返回 JWT token
func (s *Service) Login(email, password string) (string, error) {
	email = strings.TrimSpace(email)

	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrInvalidCredential
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredential
	}

	return s.generateJWT(user.ID.String())
}

// generateJWT 签发 HS256 JWT，24h 有效期
func (s *Service) generateJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}
