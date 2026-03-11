package core

import (
	"erp-new/backend/config"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"golang.org/x/crypto/bcrypt"
)

func InitDB(cfg *config.Database) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		DisableForeignKeyConstraintWhenMigrating: true, 
	})
	if err != nil {
		panic(fmt.Sprintf("failed to connect database: %v", err))
	}

	global.DB = db
	AutoMigrate()
	return db
}

func AutoMigrate() {
	if global.DB == nil {
		panic("database not initialized")
	}

	// 简单的创建表逻辑，依赖 DisableForeignKeyConstraintWhenMigrating: true 解决依赖问题
	// 为了彻底避免 Error 1215，我们临时关闭外键检查
	global.DB.Exec("SET FOREIGN_KEY_CHECKS = 0")
	err := global.DB.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.Employee{},
		&models.User{},
		&models.Customer{},
		&models.Product{},
		&models.Team{},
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
		&models.PurchaseRequest{},
		&models.PurchaseRequestItem{},
		&models.ProductionOrder{},
		&models.ProductionBatch{},
		&models.ProductionDispatch{},
		&models.ProductStockIn{},
		&models.ProductStockOut{},
		&models.ProductStockReturn{},
		&models.UserRole{},
	)
	
	global.DB.Exec("SET FOREIGN_KEY_CHECKS = 1")

	if err != nil {
		panic(fmt.Sprintf("failed to migrate tables: %v", err))
	}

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

		// Create default admin user
		hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
		adminUser := models.User{
			Username: "admin",
			Password: string(hash),
			RoleID:   uint(roles[0].RoleID),
			Status:   1,
		}
		global.DB.Create(&adminUser)
	}
}
