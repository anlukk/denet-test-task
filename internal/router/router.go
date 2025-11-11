package router

import (
	"github.com/anlukk/denet-test-task/internal/handler"
	"github.com/anlukk/denet-test-task/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine, 
	uh *handler.UserHandler, 
	ah *handler.AuthHandler, 
	authMiddleware *middleware.AuthMiddleware) error {

	publicGroup := router.Group("/users")
	publicGroup.POST("", uh.CreateUser)
	publicGroup.POST("/login", ah.Login)

	protectedGroup := router.Group("/users")
	protectedGroup.Use(authMiddleware.AuthRequired())
	{
		protectedGroup.GET("/:id/status", uh.GetUserStatus)
		protectedGroup.GET("/leaderboard", uh.GetLeaderboard)
		protectedGroup.POST("/:id/task/complete", uh.CompleteTask)
		protectedGroup.POST("/:id/referrer", uh.SetReferrer)
		protectedGroup.GET("/:username", uh.GetUserByUsername)
		protectedGroup.PUT("", uh.UpdateUser)
		protectedGroup.DELETE("/:username", uh.DeleteUser)
		protectedGroup.POST("/logout", ah.Logout)
	}

	return nil
}