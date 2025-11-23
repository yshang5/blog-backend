package repository

import (
	"blog-backend/internal/models"
	"blog-backend/pkg/database"
	"errors"

	"gorm.io/gorm"
)

// CreatePost 创建文章
func CreatePost(post *models.Post) error {
	return database.DB.Create(post).Error
}

// GetPostByID 根据ID获取文章
func GetPostByID(id uint) (*models.Post, error) {
	var post models.Post
	err := database.DB.First(&post, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}
	return &post, nil
}

// GetAllPosts 获取所有文章（分页）
func GetAllPosts(page, pageSize int) ([]models.Post, int64, error) {
	var posts []models.Post
	var total int64

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 统计总数
	if err := database.DB.Model(&models.Post{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询（按创建时间倒序）
	err := database.DB.
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error

	if err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// GetPostsByUserID 获取某个用户的所有文章
func GetPostsByUserID(userID uint) ([]models.Post, error) {
	var posts []models.Post
	err := database.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&posts).Error

	if err != nil {
		return nil, err
	}

	return posts, nil
}

// UpdatePost 更新文章
func UpdatePost(post *models.Post) error {
	return database.DB.Save(post).Error
}

// DeletePost 删除文章（软删除）
func DeletePost(id uint) error {
	return database.DB.Delete(&models.Post{}, id).Error
}
