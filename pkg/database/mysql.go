package database

import (
	"blog-backend/configs"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(config *configs.Config) (*gorm.DB, error) {
	dsn := config.Database.GetDSN()
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 日志级别
	}
	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("连接失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库实例失败: %w", err)
	}
	// 设置最大空闲连接数
	sqlDB.SetMaxIdleConns(config.Database.MaxIdleConns)
	// 设置最大打开连接数
	sqlDB.SetMaxOpenConns(config.Database.MaxOpenConns)
	// 设置连接最大生命周期
	sqlDB.SetConnMaxLifetime(time.Duration(config.Database.ConnMaxLifetime) * time.Second)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("连接测试失败: %w", err)
	}

	DB = db
	return db, nil
}

func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

func GetDB() *gorm.DB {
	return DB
}
