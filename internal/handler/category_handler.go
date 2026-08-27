package handler

import (
	"ledger-app/internal/response"
	"ledger-app/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CategoryHandler 分类处理器
type CategoryHandler struct {
	service *service.CategoryService
}

// NewCategoryHandler 创建分类处理器
func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{
		service: service.NewCategoryService(),
	}
}

// List 获取分类列表
func (h *CategoryHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")

	var req service.CategoryListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	categories, err := h.service.List(userID, req)
	if err != nil {
		response.ServerError(c, "获取分类列表失败")
		return
	}

	response.Success(c, categories)
}

// GetByID 获取单个分类
func (h *CategoryHandler) GetByID(c *gin.Context) {
	userID := c.GetUint("userID")
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "ID参数错误")
		return
	}

	category, err := h.service.GetByID(uint(id), userID)
	if err != nil {
		response.NotFound(c, "分类不存在")
		return
	}

	response.Success(c, category)
}

// Create 创建分类
func (h *CategoryHandler) Create(c *gin.Context) {
	userID := c.GetUint("userID")

	var req service.CategoryCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	category, err := h.service.Create(userID, req)
	if err != nil {
		response.ServerError(c, "创建分类失败")
		return
	}

	response.Success(c, category)
}

// Update 更新分类
func (h *CategoryHandler) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "ID参数错误")
		return
	}

	var req service.CategoryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	category, err := h.service.Update(uint(id), userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, category)
}

// Delete 删除分类
func (h *CategoryHandler) Delete(c *gin.Context) {
	userID := c.GetUint("userID")
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "ID参数错误")
		return
	}

	if err := h.service.Delete(uint(id), userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessMessage(c, "删除成功", nil)
}
