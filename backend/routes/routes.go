package routes

// @title           ERP API
// @version         1.0
// @description     ERP System API Documentation
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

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

	teamGroup := r.Group("/api/team")
	teamGroup.Use(middleware.JWTAuth())
	{
		teamGroup.GET("", controller.ListTeam)
		teamGroup.POST("", controller.CreateTeam)
		teamGroup.GET("/:id/members", controller.ListTeamMembers)
	}

	employeeGroup := r.Group("/api/employee")
	employeeGroup.Use(middleware.JWTAuth())
	{
		employeeGroup.POST("", controller.CreateEmployee)
		employeeGroup.POST("/batch", controller.BatchCreateEmployee)
		employeeGroup.DELETE("/:id", controller.DeleteEmployee)
	}

	processGroup := r.Group("/api/process")
	processGroup.Use(middleware.JWTAuth())
	{
		processGroup.GET("", controller.ListProcess)
		processGroup.GET("/:id", controller.GetProcessByID)
		processGroup.POST("", controller.CreateProcess)
		processGroup.PUT("/:id", controller.UpdateProcess)
		processGroup.DELETE("/:id", controller.DeleteProcess)
	}

	stockGroup := r.Group("/api/stock")
	stockGroup.Use(middleware.JWTAuth())
	{
		stockGroup.GET("/out/reference", controller.GetStockOutReference)
		stockGroup.POST("/out", controller.CreateStockOut)
	}

	workOrderGroup := r.Group("/api/work_order")
	workOrderGroup.Use(middleware.JWTAuth())
	{
		workOrderGroup.GET("/options", controller.ListWorkOrderOptions)
	}

	dispatchGroup := r.Group("/api/dispatch")
	dispatchGroup.Use(middleware.JWTAuth())
	{
		dispatchGroup.GET("/reference", controller.GetDispatchReference)
		dispatchGroup.POST("", controller.CreateDispatch)
	}

	purchaseRequestGroup := r.Group("/api/purchase_request")
	purchaseRequestGroup.Use(middleware.JWTAuth())
	{
		purchaseRequestGroup.GET("", controller.ListPurchaseRequests)
		purchaseRequestGroup.GET("/:id", controller.GetPurchaseRequestByID)
		purchaseRequestGroup.POST("", controller.CreatePurchaseRequest)
		purchaseRequestGroup.PUT("/:id", controller.UpdatePurchaseRequest)
		purchaseRequestGroup.DELETE("/:id", controller.DeletePurchaseRequest)
		purchaseRequestGroup.GET("/pending", controller.GetPendingRequests)
		purchaseRequestGroup.POST("/:id/approve", controller.ApprovePurchaseRequest)
		purchaseRequestGroup.POST("/:id/reject", controller.RejectPurchaseRequest)
	}

	productionOrderGroup := r.Group("/api/production_order")
	productionOrderGroup.Use(middleware.JWTAuth())
	{
		productionOrderGroup.GET("", controller.ListProductionOrders)
		productionOrderGroup.GET("/:id", controller.GetProductionOrderByID)
		productionOrderGroup.POST("", controller.CreateProductionOrder)
		productionOrderGroup.PUT("/:id", controller.UpdateProductionOrder)
		productionOrderGroup.DELETE("/:id", controller.DeleteProductionOrder)
		productionOrderGroup.GET("/uncompleted", controller.GetUncompletedOrders)
		productionOrderGroup.GET("/query", controller.QueryProductionOrders)
		productionOrderGroup.POST("/:id/complete", controller.CompleteProductionOrder)
		productionOrderGroup.PUT("/:id/completed_quantity", controller.UpdateCompletedQuantity)
	}

	productStockInGroup := r.Group("/api/product_stock_in")
	productStockInGroup.Use(middleware.JWTAuth())
	{
		productStockInGroup.GET("", controller.ListProductStockIns)
		productStockInGroup.GET("/:id", controller.GetProductStockInByID)
		productStockInGroup.POST("", controller.CreateProductStockIn)
		productStockInGroup.PUT("/:id", controller.UpdateProductStockIn)
		productStockInGroup.DELETE("/:id", controller.DeleteProductStockIn)
		productStockInGroup.GET("/query", controller.QueryProductStockIns)
		productStockInGroup.GET("/summary", controller.GetProductStockInSummary)
		productStockInGroup.GET("/production/:production_no", controller.GetStockInByProductionNo)
	}

	productStockOutGroup := r.Group("/api/product_stock_out")
	productStockOutGroup.Use(middleware.JWTAuth())
	{
		productStockOutGroup.GET("", controller.ListProductStockOuts)
		productStockOutGroup.GET("/:id", controller.GetProductStockOutByID)
		productStockOutGroup.POST("", controller.CreateProductStockOut)
		productStockOutGroup.POST("/:id/approve", controller.ApproveStockOut)
		productStockOutGroup.POST("/:id/complete", controller.CompleteStockOut)
		productStockOutGroup.POST("/return", controller.CreateProductStockReturn)
		productStockOutGroup.GET("/query", controller.QueryProductStockOuts)
		productStockOutGroup.GET("/available_stock", controller.GetAvailableStock)
		productStockOutGroup.GET("/stock_out_id/:stock_out_id/returns", controller.GetStockOutReturns)
	}
}
