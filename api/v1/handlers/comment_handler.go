package handlers

import (
	"strconv"

	"blog-backend/internal/services"
	"blog-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// CreateCommentRequest 创建评论请求
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
	PostID  uint   `json:"post_id" binding:"required"`
}

// CreateComment 创建评论
func CreateComment(c *gin.Context) {
	var req CreateCommentRequest

	// 1. 绑定并验证参数
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorBadRequest(c, "参数错误："+err.Error())
		return
	}

	// 2. 从Context获取当前登录用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	// 3. 调用Service
	err := services.CreateComment(req.Content, userID.(uint), req.PostID)
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 4. 返回成功响应
	response.SuccessWithMsg(c, "评论发表成功")
}

// GetComments 获取文章的评论列表
func GetComments(c *gin.Context) {
	// 1. 获取文章ID（从URL参数）
	postIDStr := c.Query("post_id")
	if postIDStr == "" {
		response.ErrorBadRequest(c, "缺少文章ID参数")
		return
	}

	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		response.ErrorBadRequest(c, "无效的文章ID")
		return
	}

	// 2. 调用Service
	comments, err := services.GetCommentsByPostID(uint(postID))
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 3. 返回评论列表
	response.Success(c, gin.H{
		"comments": comments,
		"total":    len(comments),
	})
}
