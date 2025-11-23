package services

import (
	"errors"

	"blog-backend/internal/models"
	"blog-backend/internal/repository"
)

// CreateComment 创建评论
func CreateComment(content string, userID, postID uint) error {
	// 1. 参数验证
	if content == "" {
		return errors.New("评论内容不能为空")
	}

	// 2. 验证文章是否存在
	_, err := repository.GetPostByID(postID)
	if err != nil {
		return errors.New("文章不存在")
	}

	// 3. 创建评论对象
	comment := &models.Comment{
		Content: content,
		UserID:  userID,
		PostID:  postID,
	}

	// 4. 调用Repository创建
	return repository.CreateComment(comment)
}

// GetCommentsByPostID 获取某篇文章的所有评论
func GetCommentsByPostID(postID uint) ([]models.Comment, error) {
	// 验证文章是否存在
	_, err := repository.GetPostByID(postID)
	if err != nil {
		return nil, errors.New("文章不存在")
	}

	return repository.GetCommentsByPostID(postID)
}

// DeleteComment 删除评论
func DeleteComment(id, userID uint) error {
	// 这里可以添加权限验证：只有评论作者才能删除
	// 暂时简化处理
	return repository.DeleteComment(id)
}
