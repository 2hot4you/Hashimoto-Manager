package main

import (
	"healthy-backend/database"
	"healthy-backend/routes"
	"log"
)

func main() {
	// 初始化数据库
	database.InitDatabase()

	// 设置路由
	r := routes.SetupRoutes()

	// 启动服务器
	log.Println("甲功七项可视化工具后端服务启动中...")
	log.Println("服务地址: http://localhost:8080")
	log.Println("健康检查: http://localhost:8080/health")
	log.Println("API文档: http://localhost:8080/api/v1/thyroid/references")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
