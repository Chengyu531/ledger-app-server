package repository

import (
	"ledger-app/internal/model"

	"gorm.io/gorm"
)

// CategoryRepository 分类数据访问层
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 创建分类仓库
func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{
		db: model.GetDB(),
	}
}

// ListByUser 获取用户分类列表
func (r *CategoryRepository) ListByUser(userID uint, categoryType int) ([]model.Category, error) {
	var categories []model.Category
	query := r.db.Where("user_id = ? OR is_system = ?", userID, true)

	if categoryType > 0 {
		query = query.Where("type = ?", categoryType)
	}

	err := query.Order("sort ASC, id ASC").Find(&categories).Error
	return categories, err
}

// GetByID 根据ID获取分类
func (r *CategoryRepository) GetByID(id, userID uint) (*model.Category, error) {
	var category model.Category
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// Create 创建分类
func (r *CategoryRepository) Create(category *model.Category) error {
	return r.db.Create(category).Error
}

// Update 更新分类
func (r *CategoryRepository) Update(category *model.Category) error {
	return r.db.Save(category).Error
}

// Delete 删除分类
func (r *CategoryRepository) Delete(id, userID uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Category{}).Error
}

// InitSystemCategories 初始化系统默认分类
func (r *CategoryRepository) InitSystemCategories() error {
	var count int64
	r.db.Model(&model.Category{}).Where("is_system = ?", true).Count(&count)
	if count > 0 {
		return nil
	}

	systemCategories := []model.Category{
		// 支出分类
		{Name: "餐饮", Type: 1, Icon: "food", Color: "#FF6B6B", Sort: 1, IsSystem: true},
		{Name: "交通", Type: 1, Icon: "transport", Color: "#4ECDC4", Sort: 2, IsSystem: true},
		{Name: "购物", Type: 1, Icon: "shopping", Color: "#FFE66D", Sort: 3, IsSystem: true},
		{Name: "娱乐", Type: 1, Icon: "entertainment", Color: "#A8E6CF", Sort: 4, IsSystem: true},
		{Name: "居住", Type: 1, Icon: "home", Color: "#C7CEEA", Sort: 5, IsSystem: true},
		{Name: "医疗", Type: 1, Icon: "medical", Color: "#FFB7B2", Sort: 6, IsSystem: true},
		{Name: "教育", Type: 1, Icon: "education", Color: "#9DD3CC", Sort: 7, IsSystem: true},
		{Name: "其他", Type: 1, Icon: "other", Color: "#B5EAD7", Sort: 8, IsSystem: true},
		// 收入分类
		{Name: "工资", Type: 2, Icon: "salary", Color: "#70D6FF", Sort: 1, IsSystem: true},
		{Name: "奖金", Type: 2, Icon: "bonus", Color: "#FFD93D", Sort: 2, IsSystem: true},
		{Name: "投资", Type: 2, Icon: "investment", Color: "#6BCB77", Sort: 3, IsSystem: true},
		{Name: "其他", Type: 2, Icon: "other", Color: "#B5EAD7", Sort: 4, IsSystem: true},
	}

	return r.db.Create(&systemCategories).Error
}
