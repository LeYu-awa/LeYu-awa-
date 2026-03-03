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

	userGroup := r.Group("/api/user")
	userGroup.Use(middleware.JWTAuth())
	{
		userGroup.GET("", controller.ListUser)
		userGroup.GET("/:id", controller.GetUserByID)
		userGroup.POST("", controller.CreateUser)
		userGroup.PUT("/:id", controller.UpdateUser)
		userGroup.DELETE("/:id", controller.DeleteUser)
	}

	customerGroup := r.Group("/api/customer")
	customerGroup.Use(middleware.JWTAuth())
	{
		customerGroup.GET("", controller.ListCustomer)
		customerGroup.GET("/:id", controller.GetCustomerByID)
		customerGroup.POST("", controller.CreateCustomer)
		customerGroup.PUT("/:id", controller.UpdateCustomer)
		customerGroup.DELETE("/:id", controller.DeleteCustomer)
	}
}
