package router

import (
	"github.com/gin-gonic/gin"
	"user-record-app/internal/api/handlers"
	"user-record-app/internal/api/middleware"
)

func SetupRoutes(r *gin.Engine, handlers *handlers.AppHandlers) {
	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/register", handlers.AuthHandler.Register)
	auth.POST("/login", handlers.AuthHandler.Login)
	auth.POST("/logout", handlers.AuthHandler.Logout)
	auth.POST("/forgot-password", handlers.AuthHandler.ForgotPassword)
	auth.POST("/reset-password", handlers.AuthHandler.ResetPassword)

	protected := api.Group("", middleware.AuthMiddleware())

	user := protected.Group("/user")
	user.POST("", handlers.UserHandler.Create)
	user.GET("/:id", handlers.UserHandler.Get)
	user.GET("/me", handlers.UserHandler.GetMe)
	user.PUT("/:id", handlers.UserHandler.Update)
	user.DELETE("/:id", handlers.UserHandler.Delete)
	user.GET("", handlers.UserHandler.List)

	userLog := protected.Group("/user-log")
	userLog.GET("", handlers.UserLogHandler.List)
}
