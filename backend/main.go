package main

import (
	"erp-new/backend/config"
	"erp-new/backend/controller"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/repository"
	"erp-new/backend/routes"
	"erp-new/backend/service"
	"fmt"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "erp-new/backend/docs"
)

func main() {
	fmt.Println("Starting ERP Backend...")
	v := core.InitViper()
	fmt.Println("Viper initialized")
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	fmt.Println("Config unmarshaled")
	global.Cfg = &cfg

	global.Log = core.InitZap(&cfg.Log)
	fmt.Println("Logger initialized")
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)
	_ = db
	fmt.Println("Database initialized")
	// AutoMigrate is called inside InitDB now

	userRepo := repository.NewUserRepository(global.DB)
	userService := service.NewUserService(userRepo)
	controller.InitUserService(userService)

	roleRepo := repository.NewRoleRepository(global.DB)
	permissionRepo := repository.NewPermissionRepository(global.DB)
	controller.InitRoleService(roleRepo, permissionRepo)

	customerRepo := repository.NewCustomerRepository(global.DB)
	customerService := service.NewCustomerService(customerRepo)
	controller.InitCustomerService(customerRepo)
	_ = customerService

	productRepo := repository.NewProductRepository(global.DB)
	productService := service.NewProductService(productRepo)
	controller.InitProductService(productRepo)

	teamRepo := repository.NewTeamRepository(global.DB)
	controller.InitTeamService(teamRepo)

	employeeRepo := repository.NewEmployeeRepository(global.DB)
	controller.InitEmployeeService(employeeRepo, teamRepo)

	processRepo := repository.NewProcessRepository(global.DB)
	processRouteRepo := repository.NewProcessRouteRepository(global.DB)
	processParamRepo := repository.NewProcessParamRepository(global.DB)
	processCatalogRepo := repository.NewProcessCatalogRepository(global.DB)
	processService := service.NewProcessService(processRepo, processRouteRepo)
	processService.SetParamRepo(processParamRepo)
	processService.SetCatalogRepo(processCatalogRepo)
	controller.InitProcessService(processRepo, processRouteRepo, processParamRepo, processCatalogRepo)
	if err := processService.SyncCatalogs(); err != nil {
		panic(fmt.Errorf("failed to sync process catalogs: %w", err))
	}

	stockRepo := repository.NewStockRepository(global.DB)
	controller.InitStockService(stockRepo)

	dispatchRepo := repository.NewDispatchRepository(global.DB)
	controller.InitDispatchService(dispatchRepo)

	processTaskRepo := repository.NewProcessTaskRepository(global.DB)
	processMaterialRuleRepo := repository.NewProcessMaterialRuleRepository(global.DB)
	controller.InitProcessRouteService(processRouteRepo, processParamRepo)
	controller.InitProcessMaterialRuleService(processMaterialRuleRepo)
	processScheduleMachineRepo := repository.NewProcessScheduleMachineRepository(global.DB)
	controller.InitProcessTaskService(processTaskRepo, processRouteRepo, processParamRepo)
	controller.InitProcessScheduleService(processTaskRepo, processScheduleMachineRepo)

	controller.InitProcessCatalogService(processCatalogRepo)

	controller.InitProcessParamService(processParamRepo)

	statisticRepo := repository.NewStatisticRepository(global.DB)
	controller.InitStatisticService(statisticRepo)

	purchaseRequestRepo := repository.NewPurchaseRequestRepository(global.DB)
	purchaseRequestService := service.NewPurchaseRequestService(purchaseRequestRepo)
	controller.InitPurchaseRequestService(purchaseRequestService)

	productionOrderRepo := repository.NewProductionOrderRepository(global.DB)

	dispatchOrderRepo := repository.NewDispatchOrderRepository(global.DB)

	inspectionEntryRepo := repository.NewInspectionEntryRepository(global.DB)
	productStockOutRepo := repository.NewProductStockOutRepository(global.DB)
	productionOrderService := service.NewProductionOrderService(productionOrderRepo, inspectionEntryRepo, processTaskRepo, productStockOutRepo, customerService, productService)
	controller.InitProductionOrderService(productionOrderService)

	materialInventoryRepo := repository.NewMaterialInventoryRepository(global.DB)

	productStockInRepo := repository.NewProductStockInRepository(global.DB)
	productStockInService := service.NewProductStockInService(productStockInRepo, productService, processTaskRepo, materialInventoryRepo)
	controller.InitProductStockInService(productStockInService)

	controller.InitDispatchOrderService(dispatchOrderRepo, productionOrderRepo)

	productStockOutService := service.NewProductStockOutService(productStockOutRepo, productStockInRepo, productionOrderRepo)
	controller.InitProductStockOutService(productStockOutService)

	contractReviewRepo := repository.NewContractReviewRepository(global.DB)
	controller.InitContractReviewService(contractReviewRepo)

	controller.InitInspectionEntryService(inspectionEntryRepo, processTaskRepo, productionOrderRepo, productStockInRepo, dispatchRepo, employeeRepo)

	materialInventoryService := service.NewMaterialInventoryService(materialInventoryRepo)
	controller.InitMaterialInventoryService(materialInventoryService)

	wipInventoryRepo := repository.NewWipInventoryRepository(global.DB)
	wipInventoryService := service.NewWipInventoryService(wipInventoryRepo)
	controller.InitWipInventoryService(wipInventoryService)

	salesStatementRepo := repository.NewSalesStatementRepository(global.DB)
	controller.InitSalesStatementService(salesStatementRepo)

	customerPriceRepo := repository.NewCustomerPriceRepository(global.DB)
	if err := customerPriceRepo.BackfillSheetIDs(); err != nil {
		panic(fmt.Errorf("failed to backfill customer price sheets: %w", err))
	}
	controller.InitCustomerPriceService(customerPriceRepo)

	supplierRepo := repository.NewSupplierRepository(global.DB)
	controller.InitSupplierService(supplierRepo)

	equipmentRepo := repository.NewEquipmentRepository(global.DB)
	controller.InitEquipmentService(equipmentRepo)

	productionCostRateRepo := repository.NewProductionCostRateRepository(global.DB)
	productionCostRateService := service.NewProductionCostRateService(productionCostRateRepo)
	controller.InitProductionCostRateService(productionCostRateService)

	r := gin.Default()
	routes.InitRoutes(r)

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	global.Log.Info("Server starting...")
	fmt.Printf("Server running on %s:%d\n", cfg.Server.Host, cfg.Server.Port)
	r.Run(fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
}
