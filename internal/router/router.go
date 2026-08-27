package router

import (
	"ledger-app/internal/handler"
	"ledger-app/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// CORS 跨域中间件
	r.Use(middleware.CORS())

	// 公共路由
	public := r.Group("/api")
	{
		// 健康检查
		public.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
			})
		})

		// 用户注册/登录
		authHandler := handler.NewAuthHandler()
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
	}

	// 需要认证的路由
	authorized := r.Group("/api")
	authorized.Use(middleware.Auth())
	{
		// 分类管理
		categoryHandler := handler.NewCategoryHandler()
		categories := authorized.Group("/categories")
		{
			categories.GET("", categoryHandler.List)
			categories.GET("/:id", categoryHandler.GetByID)
			categories.POST("", categoryHandler.Create)
			categories.PUT("/:id", categoryHandler.Update)
			categories.DELETE("/:id", categoryHandler.Delete)
		}

		// 账单管理（后续实现）
		// bills := authorized.Group("/bills")
		// {
		// 	bills.GET("", ...)
		// 	bills.POST("", ...)
		// 	bills.PUT("/:id", ...)
		// 	bills.DELETE("/:id", ...)
		// }

		// 固定模板（后续实现）
		// templates := authorized.Group("/templates")
		// {
		// 	templates.GET("", ...)
		// 	templates.POST("", ...)
		// 	templates.PUT("/:id", ...)
		// 	templates.DELETE("/:id", ...)
		// 	templates.POST("/generate/:id", ...) // 手动生成账单
		// }

		// 预算管理（后续实现）
		// budgets := authorized.Group("/budgets")
		// {
		// 	budgets.GET("", ...)
		// 	budgets.POST("", ...)
		// 	budgets.PUT("/:id", ...)
		// 	budgets.DELETE("/:id", ...)
		// }
	}

	return r
}
