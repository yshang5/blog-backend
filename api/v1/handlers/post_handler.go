package handlers

import (
	"strconv"

	"blog-backend/internal/services"
	"blog-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// CreatePostRequest 创建文章请求
type CreatePostRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// UpdatePostRequest 更新文章请求
type UpdatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// CreatePost 创建文章
func CreatePost(c *gin.Context) {
	var req CreatePostRequest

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
	err := services.CreatePost(req.Title, req.Content, userID.(uint))
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 4. 返回成功响应
	response.SuccessWithMsg(c, "文章创建成功")
}

// GetPost 获取文章详情
func GetPost(c *gin.Context) {
	// 1. 获取文章ID（从URL参数）
	idStr := c.Query("id")
	if idStr == "" {
		response.ErrorBadRequest(c, "缺少文章ID参数")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorBadRequest(c, "无效的文章ID")
		return
	}

	// 2. 调用Service
	post, err := services.GetPostByID(uint(id))
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 3. 返回文章数据
	response.Success(c, post)
}

// GetPosts 获取文章列表
func GetPosts(c *gin.Context) {
	// 1. 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 2. 调用Service
	posts, total, err := services.GetAllPosts(page, pageSize)
	if err != nil {
		response.ErrorServerError(c, err.Error())
		return
	}

	// 3. 返回数据
	response.Success(c, gin.H{
		"list":      posts,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// UpdatePost 更新文章
func UpdatePost(c *gin.Context) {
	// 1. 获取文章ID（从URL参数）
	idStr := c.Query("id")
	if idStr == "" {
		response.ErrorBadRequest(c, "缺少文章ID参数")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorBadRequest(c, "无效的文章ID")
		return
	}

	// 2. 绑定请求参数
	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorBadRequest(c, "参数错误："+err.Error())
		return
	}

	// 3. 获取当前登录用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	// 4. 调用Service
	err = services.UpdatePost(uint(id), req.Title, req.Content, userID.(uint))
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 5. 返回成功响应
	response.SuccessWithMsg(c, "文章更新成功")
}

// DeletePost 删除文章
func DeletePost(c *gin.Context) {
	// 1. 获取文章ID（从URL参数）
	idStr := c.Query("id")
	if idStr == "" {
		response.ErrorBadRequest(c, "缺少文章ID参数")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.ErrorBadRequest(c, "无效的文章ID")
		return
	}

	// 2. 获取当前登录用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		response.ErrorUnauthorized(c, "请先登录")
		return
	}

	// 3. 调用Service
	err = services.DeletePost(uint(id), userID.(uint))
	if err != nil {
		response.ErrorBadRequest(c, err.Error())
		return
	}

	// 4. 返回成功响应
	response.SuccessWithMsg(c, "文章删除成功")
}
