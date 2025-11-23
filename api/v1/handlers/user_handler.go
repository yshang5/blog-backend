package handlers

import (
	"blog-backend/internal/services"
	"blog-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorBadRequest(c, "参数错误："+err.Error())
		return
	}
	err := services.Register(req.Username, req.Password, req.Email)
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	response.SuccessWithMsg(c, "注册成功")
}

// Login 用户登录
func Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorBadRequest(c, "参数错误："+err.Error())
		return
	}

	token, err := services.Login(req.Username, req.Password)
	if err != nil {
		response.ErrorUnauthorized(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"token": token,
	})
}
