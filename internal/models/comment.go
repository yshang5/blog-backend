package models

import "gorm.io/gorm"

// Comment 评论模型
// 对应数据库表: comments
type Comment struct {
	gorm.Model        // 内嵌gorm.Model，包含ID、CreatedAt、UpdatedAt、DeletedAt
	Content    string `gorm:"not null" json:"content"`       // 评论内容，非空
	UserID     uint   `gorm:"not null;index" json:"user_id"` // 外键，关联用户ID，添加索引
	User       User   `gorm:"foreignKey:UserID" json:"user"` // 关联用户对象
	PostID     uint   `gorm:"not null;index" json:"post_id"` // 外键，关联文章ID，添加索引
	Post       Post   `gorm:"foreignKey:PostID" json:"post"` // 关联文章对象
}

// TableName 自定义表名（可选）
// 如果不定义，GORM会自动使用复数形式：comments
func (Comment) TableName() string {
	return "comments"
}
