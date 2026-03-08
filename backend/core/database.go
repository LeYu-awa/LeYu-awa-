package core

import (
	"erp-new/backend/config"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg *config.Database) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	global.DB = db
	return db
}

func AutoMigrate() {
	global.DB.AutoMigrate(
		&models.Customer{},
		&models.Product{},
		&models.Team{},
		&models.Employee{},
		&models.Process{},
		&models.ProcessParameter{},
		&models.WorkOrder{},
		&models.WorkOrderExec{},
		&models.Dispatch{},
		&models.QualityStandard{},
		&models.QualityInspection{},
		&models.QualityResult{},
		&models.UnqualifiedHandle{},
		&models.Order{},
		&models.OrderItem{},
		&models.Inventory{},
		&models.StockIn{},
		&models.StockOut{},
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.UserRole{},
		&models.User{},
		&models.PurchaseRequest{},
		&models.PurchaseRequestItem{},
		&models.ProductionOrder{},
		&models.ProductionBatch{},
		&models.ProductionDispatch{},
		&models.ProductStockIn{},
		&models.ProductStockOut{},
		&models.ProductStockReturn{},
	)
	InitDefaultData()
}

func InitDefaultData() {
	var count int64
	global.DB.Model(&models.Role{}).Count(&count)
	if count == 0 {
		roles := []models.Role{
			{RoleName: "admin", Description: "Administrator"},
			{RoleName: "user", Description: "Regular User"},
		}
		global.DB.Create(&roles)

		perms := []models.Permission{
			{PermissionName: "user:list", PermissionCode: "user:list"},
			{PermissionName: "user:create", PermissionCode: "user:create"},
			{PermissionName: "user:update", PermissionCode: "user:update"},
			{PermissionName: "user:delete", PermissionCode: "user:delete"},
		}
		global.DB.Create(&perms)

		global.DB.Model(&roles[0]).Association("Permissions").Append(&perms)
	}
}
