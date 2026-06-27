package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse 统一 API 响应结构
type APIResponse struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Code: 200,
		Data: data,
		Msg:  "",
	})
}

// Error 返回错误响应
func Error(c *gin.Context, httpCode int, msg string) {
	c.JSON(httpCode, APIResponse{
		Code: httpCode,
		Data: nil,
		Msg:  msg,
	})
}
