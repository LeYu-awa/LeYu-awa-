package routes

import (
	"erp-new/backend/controller"
	"erp-new/backend/middleware"
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/api/login", controller.Login)

	group := r.Group("/api/user")
	group.Use(middleware.JWTAuth())
	{
		group.GET("", controller.ListUser)
		group.GET("/:id", controller.GetUserByID)
		group.POST("", controller.CreateUser)
		group.PUT("/:id", controller.UpdateUser)
		group.DELETE("/:id", controller.DeleteUser)
	}
}
