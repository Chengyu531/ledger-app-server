package model

import (
	"fmt"
	"log"

	"ledger-app/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	// 先连接默认数据库以创建目标数据库
	defaultDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/mysql?charset=%s&parseTime=True&loc=Local",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Charset,
	)

	tempDB, err := gorm.Open(mysql.Open(defaultDSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %v", err)
	}

	// 创建目标数据库（如果不存在）
	createDB := fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET %s DEFAULT COLLATE %s_unicode_ci",
		cfg.Database.Database,
		cfg.Database.Charset,
		cfg.Database.Charset,
	)
	if err := tempDB.Exec(createDB).Error; err != nil {
		return nil, fmt.Errorf("创建数据库失败: %v", err)
	}
	tempSQLDB, _ := tempDB.DB()
	tempSQLDB.Close()

	// 连接到目标数据库
	dsn := cfg.GetDatabaseDSN()
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %v", err)
	}

	// 设置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库实例失败: %v", err)
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)

	log.Println("数据库连接成功")
	return DB, nil
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}
