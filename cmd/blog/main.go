package main

import (
	"blog-backend/api/v1/routes" // 新增
	"blog-backend/configs"
	"blog-backend/pkg/database"
	"log"
)

func main() {
	// 1. 加载配置
	config, err := configs.LoadConfig("./configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	log.Println("✅ 配置加载成功")

	// 2. 初始化数据库
	_, err = database.InitDB(config)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	log.Println("✅ 数据库连接成功")
	defer database.CloseDB()

	// 3. 设置路由
	router := routes.SetupRouter()
	log.Println("✅ 路由配置成功")

	// 4. 启动HTTP服务器
	addr := config.Server.GetServerAddr()
	log.Printf("🚀 服务器启动成功！监听地址: http://%s", addr)
	log.Printf("📋 注册接口: POST http://%s/api/v1/register", addr)
	log.Printf("📋 登录接口: POST http://%s/api/v1/login", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("❌ 服务器启动失败: %v", err)
	}
}
