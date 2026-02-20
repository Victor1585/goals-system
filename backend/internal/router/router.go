package router

import (
	"net/http"

	"goals-system/backend/internal/config"
	"goals-system/backend/internal/handler"
	"goals-system/backend/internal/middleware"
	"goals-system/backend/internal/repository"
	"goals-system/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(cfg *config.Config, db *gorm.DB) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(corsMiddleware(cfg.FrontendOrigin))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Repositories
	userRepo := repository.NewUserRepository(db)
	goalRepo := repository.NewGoalRepository(db)

	// Services
	authSvc := service.NewAuthService(userRepo, cfg)
	goalSvc := service.NewGoalService(goalRepo, db)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	goalHandler := handler.NewGoalHandler(goalSvc)

	// Auth middleware (requires authSvc)
	authMW := middleware.Auth(authSvc)

	api := r.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
	}

	// Goal routes (protected)
	goals := api.Group("/goals", authMW)
	{
		goals.GET("", goalHandler.ListGoals)
		goals.POST("", goalHandler.CreateGoal)
		goals.GET("/stats", goalHandler.GetStats)
		goals.GET("/:id", goalHandler.GetGoal)
		goals.PATCH("/:id", goalHandler.UpdateGoal)
		goals.DELETE("/:id", goalHandler.DeleteGoal)
	}

	return r
}

func corsMiddleware(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
