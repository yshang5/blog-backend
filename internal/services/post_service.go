package services

import (
	"errors"

	"blog-backend/internal/models"
	"blog-backend/internal/repository"
)

// CreatePost 创建文章
func CreatePost(title, content string, userID uint) error {
	// 参数验证
	if title == "" || content == "" {
		return errors.New("标题和内容不能为空")
	}

	// 创建文章对象
	post := &models.Post{
		Title:   title,
		Content: content,
		UserID:  userID,
	}

	// 调用Repository创建
	return repository.CreatePost(post)
}

// GetPostByID 获取文章详情
func GetPostByID(id uint) (*models.Post, error) {
	return repository.GetPostByID(id)
}

// GetAllPosts 获取文章列表（分页）
func GetAllPosts(page, pageSize int) ([]models.Post, int64, error) {
	// 设置默认值
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10 // 默认每页10条
	}

	return repository.GetAllPosts(page, pageSize)
}

// UpdatePost 更新文章
func UpdatePost(id uint, title, content string, userID uint) error {
	// 1. 查询文章
	post, err := repository.GetPostByID(id)
	if err != nil {
		return err
	}

	// 2. 验证是否是作者
	if post.UserID != userID {
		return errors.New("无权修改此文章")
	}

	// 3. 更新字段
	if title != "" {
		post.Title = title
	}
	if content != "" {
		post.Content = content
	}

	// 4. 调用Repository更新
	return repository.UpdatePost(post)
}

// DeletePost 删除文章
func DeletePost(id uint, userID uint) error {
	// 1. 查询文章
	post, err := repository.GetPostByID(id)
	if err != nil {
		return err
	}

	// 2. 验证是否是作者
	if post.UserID != userID {
		return errors.New("无权删除此文章")
	}

	// 3. 调用Repository删除
	return repository.DeletePost(id)
}
