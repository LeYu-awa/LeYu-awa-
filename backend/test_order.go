package main

import (
	"fmt"
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	v.Unmarshal(&cfg)
	global.Cfg = &cfg
	db := core.InitDB(&cfg.Database)

	var order models.ProductionOrder
	err := db.Where("production_no = ?", " CG2026-05199").First(&order).Error
	if err != nil {
		fmt.Printf("Error finding with space: %v\n", err)
	} else {
		fmt.Printf("Found with space: %s, Product: %s\n", order.ProductionNo, order.ProductName)
	}

	err = db.Where("production_no = ?", "CG2026-05199").First(&order).Error
	if err != nil {
		fmt.Printf("Error finding without space: %v\n", err)
	} else {
		fmt.Printf("Found without space: %s, Product: %s\n", order.ProductionNo, order.ProductName)
	}
}
