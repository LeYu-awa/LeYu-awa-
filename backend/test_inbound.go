package main

import (
	"fmt"
	"time"

	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(err)
	}
	global.Cfg = &cfg
	global.Log = core.InitZap(&cfg.Log)
	db := core.InitDB(&cfg.Database)

	orderRepo := repository.NewProductionOrderRepository(db)
	stockInRepo := repository.NewProductStockInRepository(db)
	productRepo := repository.NewProductRepository(db)
	productSvc := service.NewProductService(productRepo)
	stockInSvc := service.NewProductStockInService(stockInRepo, productSvc)

	// Fetch a process task
	var task models.ProcessTask
	db.Where("inbound_status != 'completed' AND production_order_no != ''").First(&task)

	fmt.Printf("Task ID: %d, ProductionOrderNo: %s\n", task.TaskID, task.ProductionOrderNo)

	order, _ := orderRepo.FindByProductionNo(task.ProductionOrderNo)
	fmt.Printf("Order Product ID: %d\n", order.ProductID)

	unit := "PCS"
	if order.Product != nil && order.Product.Unit != "" {
		unit = order.Product.Unit
	}

	stockIn, err := stockInSvc.CreateStockIn(service.CreateProductStockInInput{
		StockInDate:  time.Now().Format("2006-01-02"),
		ProductionNo: order.ProductionNo,
		CustomerCode: order.CustomerName,
		ProductID:    order.ProductID,
		ProductCode: func() string {
			if order.Product != nil {
				return order.Product.ProductCode
			}
			return ""
		}(),
		MaterialName:    order.ProductName,
		ProductType:     order.ProductType,
		Specification:   order.Specification,
		Unit:            unit,
		StockInQuantity: 10,
		TotalQuantity:   order.Quantity,
		Remark:          "派工单自动入库",
		OperatorName:    "admin",
	})
	if err != nil {
		fmt.Printf("CreateStockIn error: %v\n", err)
	} else {
		fmt.Printf("Success: %d\n", stockIn.StockInID)
	}
}
