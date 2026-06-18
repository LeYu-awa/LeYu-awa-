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
	"fmt"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func InitRoutes(r *gin.Engine) {
	fmt.Println("Initializing Routes...")
	// 全局应用CORS中间件
	r.Use(middleware.Cors())

	// 测试路由
	r.GET("/api/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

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
	r.POST("/api/register", controller.RegisterUser)
	r.GET("/api/public/team", controller.ListTeam) // 允许未登录获取组别

	dictGroup := r.Group("/api/system_dict")
	dictGroup.Use(middleware.JWTAuth())
	{
		dictGroup.GET("/:type", controller.GetDictByType)
	}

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
		userGroup.POST("/set_password", controller.SetPassword) // 增加修改密码接口
	}

	roleGroup := r.Group("/api/role")
	roleGroup.Use(middleware.JWTAuth())
	{
		roleGroup.GET("", controller.ListRole)
		roleGroup.POST("", controller.CreateRole)
		roleGroup.PUT("/:id", controller.UpdateRole)
		roleGroup.DELETE("/:id", controller.DeleteRole)
		roleGroup.POST("/:id/permissions", controller.SetRolePermissions)
	}

	permissionGroup := r.Group("/api/permission")
	permissionGroup.Use(middleware.JWTAuth())
	{
		permissionGroup.GET("", controller.ListPermission)
	}

	statisticGroup := r.Group("/api/statistic")
	statisticGroup.Use(middleware.JWTAuth())
	{
		statisticGroup.GET("/home/overview", controller.HomeOverview)
		statisticGroup.GET("/sales_trend", controller.SalesTrend)
		statisticGroup.GET("/sales_top_ten", controller.SalesTopTen)
		statisticGroup.GET("/inventory_business_report", controller.InventoryBusinessReport)
		statisticGroup.GET("/production_order_cost_report", controller.ProductionOrderCostReport)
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

	productGroup := r.Group("/api/product")
	productGroup.Use(middleware.JWTAuth())
	{
		productGroup.GET("", controller.ListProduct)
		productGroup.GET("/options", controller.ListProductOptions)
		productGroup.GET("/:id", controller.GetProductByID)
		productGroup.POST("", controller.CreateProduct)
		productGroup.PUT("/:id", controller.UpdateProduct)
		productGroup.DELETE("/:id", controller.DeleteProduct)
	}

	teamGroup := r.Group("/api/team")
	teamGroup.Use(middleware.JWTAuth())
	{
		teamGroup.GET("", controller.ListTeam)
		teamGroup.POST("", controller.CreateTeam)
		teamGroup.DELETE("/:id", controller.DeleteTeam)
		teamGroup.GET("/:id/members", controller.ListTeamMembers)
	}

	employeeGroup := r.Group("/api/employee")
	employeeGroup.Use(middleware.JWTAuth())
	{
		employeeGroup.GET("", controller.ListEmployees)
		employeeGroup.POST("", controller.CreateEmployee)
		employeeGroup.POST("/batch", controller.BatchCreateEmployee)
		employeeGroup.DELETE("/:id", controller.DeleteEmployee)
	}

	processGroup := r.Group("/api/process")
	processGroup.Use(middleware.JWTAuth())
	{
		processGroup.GET("", controller.ListProcess)
		processGroup.GET("/code/:code", controller.GetProcessByCode)
		processGroup.GET("/steps/:code", controller.ListProcessRouteByCode)
		processGroup.POST("/steps", controller.ReplaceProcessRoute)
		processGroup.POST("/steps/batch", controller.BatchReplaceProcessRoute)
		processGroup.POST("/steps/copy", controller.CopyProcessRoute)
		processGroup.GET("/:id", controller.GetProcessByID)
		processGroup.POST("", controller.CreateProcess)
		processGroup.PUT("/:id", controller.UpdateProcess)
		processGroup.DELETE("/:id", controller.DeleteProcess)
	}

	processRouteGroup := r.Group("/api/process_route")
	processRouteGroup.Use(middleware.JWTAuth())
	{
		processRouteGroup.GET("", controller.ListProcessRoute)
		processRouteGroup.POST("", controller.ReplaceProcessRoute)
		processRouteGroup.POST("/copy", controller.CopyProcessRoute)
	}

	processCatalogGroup := r.Group("/api/process_catalog")
	processCatalogGroup.Use(middleware.JWTAuth())
	{
		processCatalogGroup.GET("", controller.ListProcessCatalog)
		processCatalogGroup.POST("", controller.CreateProcessCatalog)
		processCatalogGroup.PUT("/:id", controller.UpdateProcessCatalog)
		processCatalogGroup.DELETE("/:id", controller.DeleteProcessCatalog)
	}

	processTaskGroup := r.Group("/api/process_task")
	processTaskGroup.Use(middleware.JWTAuth())
	{
		processTaskGroup.POST("/generate", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.GenerateProcessTasks)
		processTaskGroup.GET("", controller.ListProcessTasks)
		processTaskGroup.GET("/:id/logs", controller.GetProcessTaskLogs)
		processTaskGroup.POST("/:id/material-check", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.CheckProcessTaskMaterial)
		processTaskGroup.PUT("/:id/dispatch", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.DispatchProcessTask)
		processTaskGroup.PUT("/:id/status", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.UpdateProcessTaskStatus)
	}

	// 兼容任务与排程路径
	tasksGroup := r.Group("/api/tasks")
	tasksGroup.Use(middleware.JWTAuth())
	{
		tasksGroup.GET("/unscheduled", controller.ListUnscheduledTasks)
		tasksGroup.GET("/awaiting-dispatch", controller.ListAwaitingDispatch)
		tasksGroup.POST("/dispatch", middleware.RoleNameOnly("admin", "planner", "workshop", "production"), controller.DispatchTasks)
	}

	processScheduleGroup := r.Group("/api/process_schedule")
	processScheduleGroup.Use(middleware.JWTAuth())
	{
		processScheduleGroup.POST("/generate", middleware.RoleNameOnly("admin", "planner", "production"), controller.GenerateProcessSchedule)
	}

	processParamGroup := r.Group("/api/process_param")
	processParamGroup.Use(middleware.JWTAuth())
	{
		processParamGroup.GET("/template", controller.ListProcessParamTemplates)
		processParamGroup.POST("/template", controller.ReplaceProcessParamTemplates)
		processParamGroup.GET("/values", controller.ListProcessParamValues)
		processParamGroup.POST("/values", controller.SaveProcessParamValues)
	}

	processMaterialRuleGroup := r.Group("/api/process_material_rule")
	processMaterialRuleGroup.Use(middleware.JWTAuth())
	{
		processMaterialRuleGroup.GET("", controller.ListProcessMaterialRules)
		processMaterialRuleGroup.POST("", middleware.RoleNameOnly("admin", "planner", "production"), controller.ReplaceProcessMaterialRules)
	}

	scheduleGroup := r.Group("/api/schedule")
	scheduleGroup.Use(middleware.JWTAuth())
	{
		scheduleGroup.GET("/machines", controller.ListScheduleMachines)
		scheduleGroup.POST("/machines", middleware.RoleNameOnly("admin", "planner", "production"), controller.SaveScheduleMachines)
		scheduleGroup.POST("/save", middleware.RoleNameOnly("admin", "planner", "production"), controller.SaveSchedule)
		scheduleGroup.POST("/generate-today", middleware.RoleNameOnly("admin", "planner", "production"), controller.GenerateToday)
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
		dispatchGroup.POST("", middleware.RoleNameOnly("admin", "planner", "workshop", "production"), controller.CreateDispatch)
	}

	dispatchOrderGroup := r.Group("/api/dispatch_orders")
	dispatchOrderGroup.Use(middleware.JWTAuth())
	{
		dispatchOrderGroup.GET("", controller.ListDispatchOrders)
		dispatchOrderGroup.POST("/:id/print", controller.PrintDispatchOrder)
		dispatchOrderGroup.POST("/:id/remaining_action", controller.RemainingActionDispatchOrder)
	}

	dispatchInboundGroup := r.Group("/api/dispatch_inbounds")
	dispatchInboundGroup.Use(middleware.JWTAuth())
	{
		dispatchInboundGroup.GET("", controller.ListDispatchInbounds)
		dispatchInboundGroup.POST("/:id/confirm", controller.ConfirmDispatchInbound)
	}

	workReportGroup := r.Group("/api/work_reports")
	workReportGroup.Use(middleware.JWTAuth())
	{
		workReportGroup.GET("", controller.ListWorkReports)
		workReportGroup.GET("/dispatch/:dispatchNo", controller.GetWorkReportByDispatch)
		workReportGroup.POST("", controller.SubmitWorkReport)
	}

	purchaseRequestGroup := r.Group("/api/purchase_request")
	purchaseRequestGroup.Use(middleware.JWTAuth())
	{
		purchaseRequestGroup.GET("", controller.ListPurchaseRequests)
		purchaseRequestGroup.GET("/:id", controller.GetPurchaseRequestByID)
		purchaseRequestGroup.GET("/pending", controller.GetPendingRequests)

		purchaseRequestGroup.POST("", middleware.AdminOnly(), controller.CreatePurchaseRequest)
		purchaseRequestGroup.PUT("/:id", middleware.AdminOnly(), controller.UpdatePurchaseRequest)
		purchaseRequestGroup.DELETE("/:id", middleware.AdminOnly(), controller.DeletePurchaseRequest)
		purchaseRequestGroup.POST("/:id/approve", middleware.AdminOnly(), controller.ApprovePurchaseRequest)
		purchaseRequestGroup.POST("/:id/reject", middleware.AdminOnly(), controller.RejectPurchaseRequest)
	}

	productionOrderGroup := r.Group("/api/production_order")
	productionOrderGroup.Use(middleware.JWTAuth())
	{
		productionOrderGroup.GET("", controller.ListProductionOrders)
		productionOrderGroup.GET("/schedule_detail", controller.GetScheduleDetail)
		productionOrderGroup.GET("/uncompleted", controller.GetUncompletedOrders)
		productionOrderGroup.GET("/query", controller.QueryProductionOrders)
		productionOrderGroup.POST("", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.CreateProductionOrder)
		productionOrderGroup.POST("/:id/force_complete", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.ForceCompleteProductionOrder)
		productionOrderGroup.GET("/:id/trace", controller.TraceProductionOrder)
		productionOrderGroup.POST("/:id/complete", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.CompleteProductionOrder)
		productionOrderGroup.PUT("/:id/completed_quantity", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.UpdateCompletedQuantity)
		productionOrderGroup.PUT("/:id/production_plan_date", middleware.RoleNameOnly("admin", "production"), controller.UpdateProductionPlanDate)
		productionOrderGroup.GET("/:id", controller.GetProductionOrderByID)
		productionOrderGroup.PUT("/:id", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.UpdateProductionOrder)
		productionOrderGroup.DELETE("/:id", middleware.RoleNameOnly("admin", "planner", "workshop", "quality", "warehouse", "production"), controller.DeleteProductionOrder)
	}

	productionGroup := r.Group("/api/production")
	productionGroup.Use(middleware.JWTAuth())
	{
		productionGroup.GET("/pending_shipment", controller.PendingShipment)
		productionGroup.POST("/pending_shipment/ship", middleware.RoleNameOnly("admin", "planner", "workshop", "warehouse", "production"), controller.MarkShipment)
		productionGroup.GET("/query/dashboard", controller.ProductionDashboardQuery)
		productionGroup.GET("/progress-board", controller.ProgressBoard)
		productionGroup.GET("/dispatch-plan", controller.DispatchPlan)
	}

	productStockInGroup := r.Group("/api/product_stock_in")
	productStockInGroup.Use(middleware.JWTAuth())
	{
		productStockInGroup.GET("", controller.ListProductStockIns)
		productStockInGroup.GET("/:id", controller.GetProductStockInByID)
		productStockInGroup.POST("/batch", middleware.RoleNameOnly("admin", "warehouse"), controller.BatchCreateProductStockIn)
		productStockInGroup.POST("", middleware.RoleNameOnly("admin", "warehouse"), controller.CreateProductStockIn)
		productStockInGroup.PUT("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.UpdateProductStockIn)
		productStockInGroup.DELETE("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.DeleteProductStockIn)
		productStockInGroup.GET("/query", controller.QueryProductStockIns)
		productStockInGroup.GET("/summary", controller.GetProductStockInSummary)
		productStockInGroup.GET("/production/:production_no", controller.GetStockInByProductionNo)
	}

	productStockOutGroup := r.Group("/api/product_stock_out")
	productStockOutGroup.Use(middleware.JWTAuth())
	{
		productStockOutGroup.GET("", controller.ListProductStockOuts)
		productStockOutGroup.GET("/:id", controller.GetProductStockOutByID)
		productStockOutGroup.POST("", middleware.RoleNameOnly("admin", "warehouse"), controller.CreateProductStockOut)
		productStockOutGroup.POST("/:id/approve", middleware.RoleNameOnly("admin", "warehouse"), controller.ApproveStockOut)
		productStockOutGroup.POST("/:id/complete", middleware.RoleNameOnly("admin", "warehouse"), controller.CompleteStockOut)
		productStockOutGroup.POST("/return", middleware.RoleNameOnly("admin", "warehouse"), controller.CreateProductStockReturn)
		productStockOutGroup.GET("/query", controller.QueryProductStockOuts)
		productStockOutGroup.GET("/available_stock", controller.GetAvailableStock)
		productStockOutGroup.GET("/stock_out_id/:stock_out_id/returns", controller.GetStockOutReturns)
		productStockOutGroup.GET("/stock_report", controller.GetStockReport)
	}

	contractReviewGroup := r.Group("/api/contract_review")
	contractReviewGroup.Use(middleware.JWTAuth())
	{
		contractReviewGroup.GET("", controller.ListContractReview)
		contractReviewGroup.GET("/:id", controller.GetContractReviewByID)
		contractReviewGroup.POST("", controller.CreateContractReview)
		contractReviewGroup.PUT("/:id", controller.UpdateContractReview)
		contractReviewGroup.DELETE("/:id", controller.DeleteContractReview)
		contractReviewGroup.PATCH("/:id/approve", controller.ApproveContractReview)
		contractReviewGroup.PATCH("/:id/issue", controller.UpdateContractReviewIssue)
	}

	inspectionGroup := r.Group("/api/inspection")
	inspectionGroup.Use(middleware.JWTAuth())
	{
		inspectionGroup.GET("", controller.ListInspectionEntries)
		inspectionGroup.GET("/dispatches", controller.ListInspectionDispatches)
		inspectionGroup.GET("/dispatch/:dispatchNo", controller.GetInspectionDispatch)
		inspectionGroup.GET("/defect_reasons", controller.GetDefectReasons)
		inspectionGroup.POST("", middleware.RoleNameOnly("admin", "quality"), controller.CreateInspectionEntry)
		inspectionGroup.PUT("/:id", middleware.RoleNameOnly("admin", "quality"), controller.UpdateInspectionEntry)
		inspectionGroup.DELETE("/:id", middleware.RoleNameOnly("admin", "quality"), controller.DeleteInspectionEntry)
	}

	materialInGroup := r.Group("/api/material/in")
	materialInGroup.Use(middleware.JWTAuth())
	{
		materialInGroup.GET("", controller.ListMaterialIn)
		materialInGroup.POST("", middleware.RoleNameOnly("admin", "warehouse"), controller.CreateMaterialIn)
		materialInGroup.PUT("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.UpdateMaterialIn)
		materialInGroup.DELETE("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.DeleteMaterialIn)
	}

	materialOutGroup := r.Group("/api/material/out")
	materialOutGroup.Use(middleware.JWTAuth())
	{
		materialOutGroup.GET("", controller.ListMaterialOut)
		materialOutGroup.GET("/:id/returns", controller.GetMaterialOutReturns)
		materialOutGroup.POST("/use", middleware.RoleNameOnly("admin", "warehouse", "production", "workshop"), controller.MaterialUse)
		materialOutGroup.POST("/return", middleware.RoleNameOnly("admin", "warehouse", "production", "workshop"), controller.MaterialReturn)
	}

	materialStockGroup := r.Group("/api/material/stock")
	materialStockGroup.Use(middleware.JWTAuth())
	{
		materialStockGroup.GET("", controller.ListMaterialStock)
		materialStockGroup.PUT("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.UpdateMaterialStock)
		materialStockGroup.DELETE("/:id", middleware.RoleNameOnly("admin", "warehouse"), controller.DeleteMaterialStock)
	}

	materialQueryGroup := r.Group("/api/material/query")
	materialQueryGroup.Use(middleware.JWTAuth())
	{
		materialQueryGroup.GET("", controller.ListMaterialQuery)
	}

	materialAlarmGroup := r.Group("/api/material/alarm")
	materialAlarmGroup.Use(middleware.JWTAuth())
	{
		materialAlarmGroup.GET("", controller.ListMaterialAlarm)
	}

	wipGroup := r.Group("/api/wip")
	wipGroup.Use(middleware.JWTAuth())
	{
		wipGroup.GET("/overview", controller.ListWipOverview)
		wipGroup.GET("/location-stocks", controller.ListWipLocationStocks)
		wipGroup.GET("/dashboard", controller.GetWipDashboard)
		wipGroup.GET("/order-board", controller.GetWipOrderBoard)
		wipGroup.GET("/in", controller.ListWipInbounds)
		wipGroup.POST("/in", middleware.RoleNameOnly("admin", "warehouse", "production", "workshop"), controller.CreateWipInbound)
		wipGroup.GET("/out", controller.ListWipOutbounds)
		wipGroup.POST("/out", middleware.RoleNameOnly("admin", "warehouse", "production", "workshop"), controller.CreateWipOutbound)
		wipGroup.GET("/board", controller.ListWipBoard)
		wipGroup.GET("/stocktake", controller.ListWipStocktakes)
		wipGroup.POST("/stocktake", middleware.RoleNameOnly("admin", "warehouse"), controller.CreateWipStocktake)
		wipGroup.GET("/trace", controller.ListWipTrace)
	}

	salesStatementGroup := r.Group("/api/sales/statement")
	salesStatementGroup.Use(middleware.JWTAuth())
	{
		salesStatementGroup.GET("", controller.ListSalesStatement)
		salesStatementGroup.POST("/summary", controller.SummarySalesStatement)
	}

	customerPriceGroup := r.Group("/api/customer_price")
	customerPriceGroup.Use(middleware.JWTAuth())
	{
		customerPriceGroup.GET("", controller.ListCustomerPrices)
		customerPriceGroup.GET("/sheets", controller.ListCustomerPriceSheets)
		customerPriceGroup.POST("/sheets", controller.CreateCustomerPriceSheet)
		customerPriceGroup.POST("", controller.CreateCustomerPrice)
		customerPriceGroup.POST("/import", controller.ImportCustomerPrices)
		customerPriceGroup.PUT("/batch", controller.BatchUpdateCustomerPrices)
		customerPriceGroup.DELETE("/batch", controller.BatchDeleteCustomerPrices)
		customerPriceGroup.PUT("/:id", controller.UpdateCustomerPrice)
		customerPriceGroup.DELETE("/:id", controller.DeleteCustomerPrice)
	}

	supplierGroup := r.Group("/api/supplier")
	supplierGroup.Use(middleware.JWTAuth())
	{
		supplierGroup.GET("", controller.ListSupplier)
		supplierGroup.GET("/:id", controller.GetSupplierByID)
		supplierGroup.POST("", middleware.AdminOnly(), controller.CreateSupplier)
		supplierGroup.PUT("/:id", middleware.AdminOnly(), controller.UpdateSupplier)
		supplierGroup.DELETE("/:id", middleware.AdminOnly(), controller.DeleteSupplier)
	}

	equipmentGroup := r.Group("/api/equipment")
	equipmentGroup.Use(middleware.JWTAuth())
	{
		equipmentGroup.GET("", controller.ListEquipment)
		equipmentGroup.GET("/:id", controller.GetEquipmentByID)
		equipmentGroup.POST("", middleware.AdminOnly(), controller.CreateEquipment)
		equipmentGroup.PUT("/:id", middleware.AdminOnly(), controller.UpdateEquipment)
		equipmentGroup.DELETE("/:id", middleware.AdminOnly(), controller.DeleteEquipment)
	}

	productionCostRateGroup := r.Group("/api/production_cost_rate")
	productionCostRateGroup.Use(middleware.JWTAuth())
	{
		productionCostRateGroup.GET("", controller.ListProductionCostRates)
		productionCostRateGroup.GET("/:id", controller.GetProductionCostRateByID)
		productionCostRateGroup.POST("", middleware.AdminOnly(), controller.CreateProductionCostRate)
		productionCostRateGroup.PUT("/:id", middleware.AdminOnly(), controller.UpdateProductionCostRate)
		productionCostRateGroup.DELETE("/:id", middleware.AdminOnly(), controller.DeleteProductionCostRate)
	}
}
