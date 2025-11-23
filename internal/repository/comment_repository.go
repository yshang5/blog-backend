package repository

import (
	"blog-backend/internal/models"
	"blog-backend/pkg/database"
)

// CreateComment 创建评论
func CreateComment(comment *models.Comment) error {
	return database.DB.Create(comment).Error
}

// GetCommentsByPostID 获取某篇文章的所有评论
func GetCommentsByPostID(postID uint) ([]models.Comment, error) {
	var comments []models.Comment
	err := database.DB.
		Where("post_id = ?", postID).
		Order("created_at DESC").
		Find(&comments).Error

	if err != nil {
		return nil, err
	}

	return comments, nil
}

// DeleteComment 删除评论（软删除）
func DeleteComment(id uint) error {
	return database.DB.Delete(&models.Comment{}, id).Error
}
