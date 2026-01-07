package main

import (
	"fmt"
	"html/template"
	"os"

	"ops_manager/handlers"
	"ops_manager/models"
	"ops_manager/routes"
)

// 全局模板变量
var templates *template.Template

func init() {
	// 初始化数据库
	if err := models.InitDB(); err != nil {
		fmt.Printf("Failed to initialize database: %v\n", err)
		os.Exit(1)
	}

	// 创建表结构
	if err := models.CreateTables(); err != nil {
		fmt.Printf("Failed to create tables: %v\n", err)
		os.Exit(1)
	}

	// 初始化示例数据
	handlers.InitSampleData()

	// 加载模板
	templates = template.Must(template.ParseGlob("./templates/*.html"))
}

func main() {
	// 设置路由
	r := routes.SetupRoutes(templates)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server running on port %s...\n", port)
	r.Run(":" + port)
}
