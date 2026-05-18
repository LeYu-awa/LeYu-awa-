package main

import (
	"fmt"
	"time"

	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/repository"
	"erp-new/backend/service"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	v.Unmarshal(&cfg)
	global.Cfg = &cfg
	db := core.InitDB(&cfg.Database)

	orderRepo := repository.NewProductionOrderRepository(db)
	stockInRepo := repository.NewProductStockInRepository(db)
	productRepo := repository.NewProductRepository(db)
	productSvc := service.NewProductService(productRepo)
	stockInSvc := service.NewProductStockInService(stockInRepo, productSvc)

	order, _ := orderRepo.FindByProductionNo(" CG2026-05199")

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
		StockInQuantity: 180,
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
