package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"ledger-app/internal/config"
	"ledger-app/internal/model"
	"ledger-app/internal/response"
	jwtpkg "ledger-app/pkg/jwt"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct{}

// NewAuthHandler 创建认证处理器
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6,max=100"`
	Nickname string `json:"nickname"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

// hashPassword 使用 SHA256 对密码进行哈希
func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误: "+err.Error())
		return
	}

	db := model.GetDB()

	// 检查用户名是否已存在
	var existing model.User
	if err := db.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		response.Error(c, 409, "用户名已存在")
		return
	}

	// 创建用户
	user := model.User{
		Username: req.Username,
		Password: hashPassword(req.Password),
		Nickname: req.Nickname,
	}

	if err := db.Create(&user).Error; err != nil {
		response.ServerError(c, "注册失败")
		return
	}

	// 返回用户信息（不含密码）
	response.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
	})
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "参数错误")
		return
	}

	db := model.GetDB()

	// 查找用户
	var user model.User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		response.Error(c, 401, "用户名或密码错误")
		return
	}

	// 验证密码
	if user.Password != hashPassword(req.Password) {
		response.Error(c, 401, "用户名或密码错误")
		return
	}

	// 生成 JWT
	secret := config.AppConfig.JWT.Secret
	expireHours := config.AppConfig.JWT.ExpireHours
	if expireHours <= 0 {
		expireHours = 72 // 默认 72 小时
	}

	token, err := jwtpkg.GenerateToken(user.ID, user.Username, secret, expireHours)
	if err != nil {
		response.ServerError(c, "生成令牌失败")
		return
	}

	// 返回 token + 用户信息
	c.JSON(http.StatusOK, response.Response{
		Code:    0,
		Message: "success",
		Data: LoginResponse{
			Token: token,
			User:  user,
		},
	})
}
