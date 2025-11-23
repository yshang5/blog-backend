package routes

import (
	"blog-backend/api/v1/handlers"
	"blog-backend/api/v1/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter() *gin.Engine {
	// 1. 创建路由器
	router := gin.Default()

	// 2. API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// ============ 公开路由（不需要认证）============
		v1.POST("/register", handlers.Register)
		v1.POST("/login", handlers.Login)

		// 文章相关（公开）
		v1.GET("/posts/list", handlers.GetPosts)  // 获取文章列表
		v1.GET("/posts/detail", handlers.GetPost) // 获取文章详情

		// 评论相关（公开）
		v1.GET("/comments/list", handlers.GetComments) // 获取文章评论列表

		// ============ 需要认证的路由 ============
		auth := v1.Group("")
		auth.Use(middleware.AuthMiddleware()) // 应用认证中间件
		{
			// 文章相关（需要认证）
			auth.POST("/posts/create", handlers.CreatePost) // 创建文章
			auth.POST("/posts/update", handlers.UpdatePost) // 更新文章
			auth.POST("/posts/delete", handlers.DeletePost) // 删除文章

			// 评论相关（需要认证）
			auth.POST("/comments/create", handlers.CreateComment) // 发表评论
		}
	}

	return router
}
