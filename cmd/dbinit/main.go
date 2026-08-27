package main

import (
	"fmt"
	"log"

	"ledger-app/internal/config"
	"ledger-app/internal/model"

	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	fmt.Println("正在连接数据库...")
	db, err := model.InitDB(cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	fmt.Println("✅ 数据库连接成功")

	// 自动迁移
	err = db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Bill{},
		&model.Template{},
		&model.Budget{},
	)
	if err != nil {
		log.Fatalf("建表失败: %v", err)
	}
	fmt.Println("✅ 数据表创建/更新成功")

	// 初始化系统默认分类
	initSystemCategories(db)

	fmt.Println("\n🎉 数据库初始化完成！")
	fmt.Println("\n已创建的表：")
	tables := []string{"users", "categories", "bills", "templates", "budgets"}
	for _, table := range tables {
		fmt.Printf("  ✅ %s\n", table)
	}
}

// initSystemCategories 初始化系统默认分类
func initSystemCategories(db *gorm.DB) {
	var count int64
	db.Model(&model.Category{}).Where("is_system = ?", true).Count(&count)
	if count > 0 {
		fmt.Printf("⚠️  系统分类已存在（%d条），跳过初始化\n", count)
		return
	}

	systemCategories := []model.Category{
		// 支出分类
		{UserID: 0, Name: "餐饮", Type: 1, Icon: "food", Color: "#FF6B6B", Sort: 1, IsSystem: true},
		{UserID: 0, Name: "交通", Type: 1, Icon: "transport", Color: "#4ECDC4", Sort: 2, IsSystem: true},
		{UserID: 0, Name: "购物", Type: 1, Icon: "shopping", Color: "#FFE66D", Sort: 3, IsSystem: true},
		{UserID: 0, Name: "娱乐", Type: 1, Icon: "entertainment", Color: "#A8E6CF", Sort: 4, IsSystem: true},
		{UserID: 0, Name: "居住", Type: 1, Icon: "home", Color: "#C7CEEA", Sort: 5, IsSystem: true},
		{UserID: 0, Name: "医疗", Type: 1, Icon: "medical", Color: "#FFB7B2", Sort: 6, IsSystem: true},
		{UserID: 0, Name: "教育", Type: 1, Icon: "education", Color: "#9DD3CC", Sort: 7, IsSystem: true},
		{UserID: 0, Name: "其他", Type: 1, Icon: "other", Color: "#B5EAD7", Sort: 8, IsSystem: true},
		// 收入分类
		{UserID: 0, Name: "工资", Type: 2, Icon: "salary", Color: "#70D6FF", Sort: 1, IsSystem: true},
		{UserID: 0, Name: "奖金", Type: 2, Icon: "bonus", Color: "#FFD93D", Sort: 2, IsSystem: true},
		{UserID: 0, Name: "投资", Type: 2, Icon: "investment", Color: "#6BCB77", Sort: 3, IsSystem: true},
		{UserID: 0, Name: "其他", Type: 2, Icon: "other", Color: "#B5EAD7", Sort: 4, IsSystem: true},
	}

	if err := db.Create(&systemCategories).Error; err != nil {
		fmt.Printf("⚠️  系统分类初始化失败: %v\n", err)
		return
	}
	fmt.Printf("✅ 系统默认分类已初始化（%d条）\n", len(systemCategories))
}
