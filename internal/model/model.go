package model

import (
	"time"

	"gorm.io/gorm"
)

// Model 基础模型
type Model struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User 用户模型
type User struct {
	Model
	Username string `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"`
	Nickname string `gorm:"size:50" json:"nickname"`
	Avatar   string `gorm:"size:255" json:"avatar"`
}

// Category 分类模型
type Category struct {
	Model
	UserID   uint   `gorm:"index;not null" json:"user_id"`
	Name     string `gorm:"size:50;not null" json:"name"`
	Type     int    `gorm:"size:1;not null;default:1" json:"type"` // 1:支出 2:收入
	Icon     string `gorm:"size:50" json:"icon"`
	Color    string `gorm:"size:20" json:"color"`
	Sort     int    `gorm:"default:0" json:"sort"`
	IsSystem bool   `gorm:"default:false" json:"is_system"`
}

// Bill 账单模型
type Bill struct {
	Model
	UserID     uint     `gorm:"index;not null" json:"user_id"`
	CategoryID uint     `gorm:"index;not null" json:"category_id"`
	Amount     float64  `gorm:"type:decimal(12,2);not null" json:"amount"`
	Type       int      `gorm:"size:1;not null" json:"type"`             // 1:支出 2:收入
	Source     int      `gorm:"size:1;not null;default:1" json:"source"` // 1:日常 2:模板生成
	BillDate   string   `gorm:"size:10;not null;index" json:"bill_date"`
	Remark     string   `gorm:"size:500" json:"remark"`
	TemplateID *uint    `gorm:"index" json:"template_id,omitempty"`
	Category   Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

// Template 固定模板模型
type Template struct {
	Model
	UserID             uint     `gorm:"index;not null" json:"user_id"`
	Name               string   `gorm:"size:100;not null" json:"name"`
	CategoryID         uint     `gorm:"index;not null" json:"category_id"`
	Amount             float64  `gorm:"type:decimal(12,2);not null" json:"amount"`
	Type               int      `gorm:"size:1;not null" json:"type"` // 1:支出 2:收入
	BillDay            int      `gorm:"not null" json:"bill_day"`    // 每月几号生成
	Remark             string   `gorm:"size:500" json:"remark"`
	IsEnabled          bool     `gorm:"default:true" json:"is_enabled"`
	LastGeneratedMonth string   `gorm:"size:7" json:"last_generated_month"` // 上次生成月份 YYYY-MM
	Category           Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

// Budget 预算模型
type Budget struct {
	Model
	UserID       uint     `gorm:"index;not null" json:"user_id"`
	CategoryID   uint     `gorm:"index;not null" json:"category_id"`
	LimitAmount  float64  `gorm:"type:decimal(12,2);not null" json:"limit_amount"`
	SpentAmount  float64  `gorm:"type:decimal(12,2);default:0" json:"spent_amount"`
	IncomeAmount float64  `gorm:"type:decimal(12,2);default:0" json:"income_amount"`
	Month        string   `gorm:"size:7;not null;index" json:"month"` // YYYY-MM
	Category     Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}
