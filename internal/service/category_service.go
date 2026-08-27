package service

import (
	"errors"
	"ledger-app/internal/model"
	"ledger-app/internal/repository"
)

// CategoryService 分类服务层
type CategoryService struct {
	repo *repository.CategoryRepository
}

// NewCategoryService 创建分类服务
func NewCategoryService() *CategoryService {
	return &CategoryService{
		repo: repository.NewCategoryRepository(),
	}
}

// CategoryListRequest 分类列表请求
type CategoryListRequest struct {
	Type int `form:"type" binding:"omitempty,oneof=0 1 2"` // 0:全部 1:支出 2:收入
}

// CategoryCreateRequest 创建分类请求
type CategoryCreateRequest struct {
	Name string `json:"name" binding:"required,max=50"`
	Type int    `json:"type" binding:"required,oneof=1 2"`
	Icon string `json:"icon" binding:"max=50"`
	Color string `json:"color" binding:"max=20"`
	Sort int    `json:"sort"`
}

// CategoryUpdateRequest 更新分类请求
type CategoryUpdateRequest struct {
	Name string `json:"name" binding:"required,max=50"`
	Icon string `json:"icon" binding:"max=50"`
	Color string `json:"color" binding:"max=20"`
	Sort int    `json:"sort"`
}

// List 获取用户分类列表
func (s *CategoryService) List(userID uint, req CategoryListRequest) ([]model.Category, error) {
	return s.repo.ListByUser(userID, req.Type)
}

// GetByID 获取单个分类
func (s *CategoryService) GetByID(id, userID uint) (*model.Category, error) {
	return s.repo.GetByID(id, userID)
}

// Create 创建分类
func (s *CategoryService) Create(userID uint, req CategoryCreateRequest) (*model.Category, error) {
	category := &model.Category{
		UserID:  userID,
		Name:    req.Name,
		Type:    req.Type,
		Icon:    req.Icon,
		Color:   req.Color,
		Sort:    req.Sort,
		IsSystem: false,
	}

	if err := s.repo.Create(category); err != nil {
		return nil, err
	}
	return category, nil
}

// Update 更新分类
func (s *CategoryService) Update(id, userID uint, req CategoryUpdateRequest) (*model.Category, error) {
	category, err := s.repo.GetByID(id, userID)
	if err != nil {
		return nil, errors.New("分类不存在")
	}

	if category.IsSystem {
		return nil, errors.New("系统分类不可修改")
	}

	category.Name = req.Name
	category.Icon = req.Icon
	category.Color = req.Color
	category.Sort = req.Sort

	if err := s.repo.Update(category); err != nil {
		return nil, err
	}
	return category, nil
}

// Delete 删除分类
func (s *CategoryService) Delete(id, userID uint) error {
	category, err := s.repo.GetByID(id, userID)
	if err != nil {
		return errors.New("分类不存在")
	}

	if category.IsSystem {
		return errors.New("系统分类不可删除")
	}

	return s.repo.Delete(id, userID)
}
