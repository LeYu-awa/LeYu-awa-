package routes

// @title           ERP API
// @version         1.0
// @description     ERP System API Documentation
// @host            localhost:8080
// @BasePath        /

import (
	"erp-new/backend/controller"
	"erp-new/backend/global"
	"erp-new/backend/middleware"
	"erp-new/backend/models"
	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func InitRoutes(r *gin.Engine) {
	// 全局应用CORS中间件
	r.Use(middleware.Cors())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 测试路由：直接查询用户
	r.GET("/test-user/:name", func(c *gin.Context) {
		name := c.Param("name")
		var user models.User
		if err := global.DB.Where("username = ?", name).First(&user).Error; err != nil {
			c.JSON(404, gin.H{"message": "user not found", "error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"user": user})
	})

	r.POST("/api/login", controller.Login)

	// @Summary List users
	// @Tags users
	// @Security BearerAuth
	// @Success 200 {array} model.User
	userGroup := r.Group("/api/user")
	userGroup.Use(middleware.JWTAuth())
	{
		userGroup.GET("", controller.ListUser)
		userGroup.GET("/:id", controller.GetUserByID)
		userGroup.POST("", controller.CreateUser)
		userGroup.PUT("/:id", controller.UpdateUser)
		userGroup.DELETE("/:id", controller.DeleteUser)
		userGroup.POST("/set_password", controller.SetPassword) // 新增修改密码接口
	}

	statisticGroup := r.Group("/api/statistic")
	statisticGroup.Use(middleware.JWTAuth())
	{
		statisticGroup.GET("/home/overview", controller.HomeOverview)
		statisticGroup.GET("/sales_trend", controller.SalesTrend)
		statisticGroup.GET("/sales_top_ten", controller.SalesTopTen)
	}

	// @Summary List customers
	// @Tags customers
	// @Security BearerAuth
	// @Success 200 {array} model.Customer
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
