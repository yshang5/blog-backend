package models

import "gorm.io/gorm"

// User 用户模型
// 对应数据库表: users
type User struct {
	gorm.Model           // 内嵌gorm.Model，包含ID、CreatedAt、UpdatedAt、DeletedAt
	Username   string    `gorm:"unique;not null" json:"username"`   // 用户名，唯一且非空
	Password   string    `gorm:"not null" json:"-"`                 // 密码，非空，json序列化时忽略
	Email      string    `gorm:"unique;not null" json:"email"`      // 邮箱，唯一且非空
	Posts      []Post    `gorm:"foreignKey:UserID" json:"posts"`    // 一对多：一个用户有多篇文章
	Comments   []Comment `gorm:"foreignKey:UserID" json:"comments"` // 一对多：一个用户有多条评论
}

// TableName 自定义表名（可选）
// 如果不定义，GORM会自动使用复数形式：users
func (User) TableName() string {
	return "users"
}
