//go:build ignore

package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println("开始插入全链路业务演示基础数据...")
	v := core.InitViper()
	global.Cfg = &config.Config{}
	if err := v.Unmarshal(global.Cfg); err != nil {
		log.Fatalf("failed to unmarshal config: %v", err)
	}
	core.InitDB(&global.Cfg.Database)

	db := global.DB

	// 1. 客户
	customer := models.Customer{
		CustomerCode:  "HW-001",
		CustomerName:  "华为技术有限公司",
		ContactPerson: "任总",
		ContactPhone:  "13800000000",
	}
	db.Where("customer_code = ?", customer.CustomerCode).FirstOrCreate(&customer)

	// 2. 产品
	product := models.Product{
		ProductCode:   "P-HW-12DP",
		ProductName:   "12寸硅片 (华为定制)",
		Specification: "300mm",
		ProductType:   "double_polished",
		Unit:          "片",
		IsEnabled:     true,
	}
	db.Where("product_code = ?", product.ProductCode).FirstOrCreate(&product)

	// 3. 工艺
	process := models.ProcessCatalog{
		ProcessCode: "GY-HW-001",
		Remark:      "华为12寸标准工艺",
	}
	db.Where("process_code = ?", process.ProcessCode).FirstOrCreate(&process)

	// 4. 工艺路线
	routes := []models.ProcessRoute{
		{ProcessCode: process.ProcessCode, Sequence: 1, StepName: "开料", StepGroup: "开料组"},
		{ProcessCode: process.ProcessCode, Sequence: 2, StepName: "研磨", StepGroup: "研磨组"},
		{ProcessCode: process.ProcessCode, Sequence: 3, StepName: "抛光", StepGroup: "抛光组"},
		{ProcessCode: process.ProcessCode, Sequence: 4, StepName: "清洗", StepGroup: "清洗组"},
		{ProcessCode: process.ProcessCode, Sequence: 5, StepName: "终检", StepGroup: "质检组"},
	}
	for _, r := range routes {
		db.Where("process_code = ? AND sequence = ?", r.ProcessCode, r.Sequence).FirstOrCreate(&r)
	}

	// 5. 班组与员工
	team := models.Team{
		TeamName: "一车间A班",
	}
	db.Where("team_name = ?", team.TeamName).FirstOrCreate(&team)

	emp1 := models.Employee{
		EmployeeNo:   "EMP001",
		EmployeeName: "张三 (机长)",
		TeamID:       &team.TeamID,
		Position:     "操作工",
	}
	db.Where("employee_no = ?", emp1.EmployeeNo).FirstOrCreate(&emp1)

	emp2 := models.Employee{
		EmployeeNo:   "EMP002",
		EmployeeName: "李四 (QC)",
		TeamID:       &team.TeamID,
		Position:     "质检员",
	}
	db.Where("employee_no = ?", emp2.EmployeeNo).FirstOrCreate(&emp2)

	// 6. 设备机台
	equipments := []models.Equipment{
		{EquipmentCode: "EQ-KL-01", EquipmentName: "自动开料机A", Category: "开料设备", Status: "running"},
		{EquipmentCode: "EQ-YM-01", EquipmentName: "高精度研磨机B", Category: "研磨设备", Status: "running"},
		{EquipmentCode: "EQ-PG-01", EquipmentName: "双面抛光机C", Category: "抛光设备", Status: "running"},
	}
	for _, e := range equipments {
		db.Where("equipment_code = ?", e.EquipmentCode).FirstOrCreate(&e)
	}

	// 7. 物料及库存
	material := models.Material{
		MaterialCode: "M-300-ROUGH",
		MaterialName: "12寸硅片毛坯",
		Unit:         "片",
	}
	db.Where("material_code = ?", material.MaterialCode).FirstOrCreate(&material)

	inventory := models.Inventory{
		ProductID:         product.ProductID,
		CurrentQuantity:   5000,
		AvailableQuantity: 5000,
	}
	db.Where("product_id = ?", product.ProductID).FirstOrCreate(&inventory)
	// 如果已存在，更新库存保证充足
	db.Model(&models.Inventory{}).Where("product_id = ?", product.ProductID).Update("current_quantity", 5000).Update("available_quantity", 5000)

	// 8. 创建一个待排产的初始订单
	order := models.ProductionOrder{
		ProductionNo:       fmt.Sprintf("PO-HW-%s", time.Now().Format("060102")),
		CustomerID:         customer.CustomerID,
		CustomerName:       customer.CustomerName,
		CustomerOrderNo:    "HW-PO-202605",
		CustomerMaterialNo: "HW-MAT-001",
		ProductID:          product.ProductID,
		ProductName:        product.ProductName,
		Specification:      product.Specification,
		ProductType:        product.ProductType,
		Quantity:           1000,
		YieldRate:          98.5,
		ProcessID:          process.CatalogID,
		StartDate:          &[]time.Time{time.Now()}[0],
		DeliveryDate:       time.Now().AddDate(0, 0, 7),
		ProductionPlanDate: &[]time.Time{time.Now().AddDate(0, 0, 1)}[0],
		EntryTime:          time.Now(),
		OrderStatus:        "pending", // 待排产
	}
	db.Where("production_no = ?", order.ProductionNo).FirstOrCreate(&order)

	log.Println("基础业务数据生成完毕！您可以开始推演全链路流程了。")
}
