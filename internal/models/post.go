package models

import "gorm.io/gorm"

// Post 文章模型
// 对应数据库表: posts
type Post struct {
	gorm.Model           // 内嵌gorm.Model，包含ID、CreatedAt、UpdatedAt、DeletedAt
	Title      string    `gorm:"not null" json:"title"`             // 文章标题，非空
	Content    string    `gorm:"type:text;not null" json:"content"` // 文章内容，文本类型，非空
	UserID     uint      `gorm:"not null;index" json:"user_id"`     // 外键，关联用户ID，添加索引
	User       User      `gorm:"foreignKey:UserID" json:"user"`     // 关联用户对象
	Comments   []Comment `gorm:"foreignKey:PostID" json:"comments"` // 一对多：一篇文章有多条评论
}

// TableName 自定义表名（可选）
// 如果不定义，GORM会自动使用复数形式：posts
func (Post) TableName() string {
	return "posts"
}
