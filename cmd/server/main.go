package main

import (
	"fmt"
	"log"

	"ledger-app/internal/config"
	"ledger-app/internal/model"
	"ledger-app/internal/router"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库
	db, err := model.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 自动迁移表结构（确保新增字段同步到数据库）
	if err := db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Bill{},
		&model.Template{},
		&model.Budget{},
	); err != nil {
		log.Printf("数据库迁移提示: %v", err)
	} else {
		log.Println("数据库表结构已同步")
	}

	// 初始化系统分类
	categoryRepo := model.GetDB()
	if categoryRepo != nil {
		// 初始化系统默认分类
		result := categoryRepo.Raw(`
			INSERT INTO categories (name, type, icon, color, sort, is_system, created_at, updated_at)
			SELECT '餐饮', 1, 'food', '#FF6B6B', 1, true, NOW(), NOW()
			WHERE NOT EXISTS (SELECT 1 FROM categories WHERE is_system = true AND name = '餐饮')
		`).Error
		if result != nil {
			log.Printf("初始化系统分类提示: %v", result)
		} else {
			log.Println("系统分类初始化完成")
		}
	}

	// 设置路由
	r := router.SetupRouter()

	// 启动服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务器启动成功，监听端口 %s", addr)
	log.Printf("API文档: http://localhost%s/api/health", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}
}
