package router

import (
	"miyu/internal/config"
	"miyu/internal/handler"
	"miyu/internal/middleware"
	"miyu/internal/service"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(
	spotService *service.SpotService,
	catchService *service.CatchService,
	userService *service.UserService,
	guideService *service.GuideService,
	cfg *config.Config,
) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(cfg.Server.GinMode)
	
	// 创建 Gin 实例
	router := gin.New()

	// 使用中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.GlobalRateLimitMiddleware())

	// 创建 handlers
	spotHandler := handler.NewSpotHandler(spotService)
	catchHandler := handler.NewCatchHandler(catchService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(userService, cfg)
	guideHandler := handler.NewGuideHandler(guideService)

	// API 路由组
	api := router.Group("/api/v1")
	{
		// 健康检查 - 无需认证
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "Miyu API is running",
			})
		})

		// 认证路由 - 无需认证
		authRoutes := api.Group("/auth")
		{
			authRoutes.POST("/wechat-login", authHandler.WeChatLogin)
		}

		// 钓点相关路由 - 部分需要认证
		spotRoutes := api.Group("/spots")
		{
			// 无需认证的路由
			spotRoutes.GET("/nearby", spotHandler.GetNearbySpots)
			spotRoutes.GET("/search", spotHandler.SearchSpots)
			spotRoutes.GET("/:id", spotHandler.GetSpotByID)
			spotRoutes.GET("/:id/guide", guideHandler.GetGuideBySpotID)

			// 需要认证的路由
			authorized := spotRoutes.Group("")
			authorized.Use(middleware.AuthMiddleware(cfg))
			{
				authorized.POST("/:id/review", spotHandler.CreateSpotReview)
			}
		}

		// 钓获记录路由 - 需要认证
		catchRoutes := api.Group("/catches")
		catchRoutes.Use(middleware.AuthMiddleware(cfg))
		{
			catchRoutes.POST("", catchHandler.CreateCatchLog)
			catchRoutes.GET("/mine", catchHandler.GetMyCatchLogs)
		}

		// 用户相关路由 - 需要认证
		userRoutes := api.Group("/users")
		userRoutes.Use(middleware.AuthMiddleware(cfg))
		{
			userRoutes.GET("/me", userHandler.GetMe)
			userRoutes.PUT("/me", userHandler.UpdateMe)
			userRoutes.GET("/favorites", userHandler.GetUserFavorites)
			userRoutes.POST("/favorites/:spot_id", userHandler.AddFavorite)
			userRoutes.DELETE("/favorites/:spot_id", userHandler.RemoveFavorite)
		}
	}

	return router
}