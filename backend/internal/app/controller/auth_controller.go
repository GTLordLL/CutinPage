package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/GTLordLL/CutinPage/backend/internal/app/service"
)

// AuthController 认证 HTTP 控制器
type AuthController struct {
	Svc *service.Service
}

// NewAuthController 创建 AuthController
func NewAuthController(svc *service.Service) *AuthController {
	return &AuthController{Svc: svc}
}

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// Register POST /api/v1/auth/register
func (h *AuthController) Register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "请提供有效的邮箱和密码（密码至少6位）")
		return
	}

	token, err := h.Svc.Register(req.Email, req.Password)
	if err != nil {
		switch err {
		case service.ErrEmailAlreadyUsed:
			Error(c, http.StatusConflict, "该邮箱已被注册")
		case service.ErrInvalidEmail:
			Error(c, http.StatusBadRequest, "邮箱格式无效")
		case service.ErrPasswordTooShort:
			Error(c, http.StatusBadRequest, "密码长度至少为6位")
		default:
			Error(c, http.StatusInternalServerError, "注册失败，请稍后重试")
		}
		return
	}

	Success(c, gin.H{"token": token})
}

// Login POST /api/v1/auth/login
func (h *AuthController) Login(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "请提供有效的邮箱和密码")
		return
	}

	token, err := h.Svc.Login(req.Email, req.Password)
	if err != nil {
		if err == service.ErrInvalidCredential {
			Error(c, http.StatusUnauthorized, "邮箱或密码错误")
			return
		}
		Error(c, http.StatusInternalServerError, "登录失败，请稍后重试")
		return
	}

	Success(c, gin.H{"token": token})
}
