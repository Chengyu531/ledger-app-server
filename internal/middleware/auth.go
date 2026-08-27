package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"ledger-app/internal/config"
	"ledger-app/internal/response"
	jwtpkg "ledger-app/pkg/jwt"
)

// Auth JWT认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从Header或Query获取token
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			tokenString = c.Query("token")
		}

		// 去掉Bearer前缀
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		if tokenString == "" {
			response.Unauthorized(c, "请先登录")
			c.Abort()
			return
		}

		// 解析token
		claims, err := jwtpkg.ParseToken(tokenString, config.AppConfig.JWT.Secret)
		if err != nil {
			response.Unauthorized(c, "token无效或已过期")
			c.Abort()
			return
		}

		// 设置用户信息到上下文
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}

// OptionalAuth 可选认证中间件（不强制登录）
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			tokenString = c.Query("token")
		}
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		if tokenString != "" {
			claims, err := jwtpkg.ParseToken(tokenString, config.AppConfig.JWT.Secret)
			if err == nil {
				c.Set("userID", claims.UserID)
				c.Set("username", claims.Username)
			}
		}
		c.Next()
	}
}
