package core

import (
	"erp-new/backend/config"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
)

func InitDB(cfg *config.Database) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Info),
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
		&models.ProcessRoute{},
		&models.ProcessTask{},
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
		&models.ContractReview{},
		&models.InspectionEntry{},
		&models.Supplier{},
		&models.Material{},
		&models.MaterialInbound{},
		&models.MaterialOutbound{},
		&models.SalesStatementItem{},
		&models.UserRole{},
		&models.ProcessCatalog{},
		&models.ProcessParamTemplate{},
		&models.ProcessParamValue{},
	)

	global.DB.Exec("SET FOREIGN_KEY_CHECKS = 1")

	if err != nil {
		panic(fmt.Sprintf("failed to migrate tables: %v", err))
	}

	InitDefaultData()
}

func InitDefaultData() {
	adminRoleID, err := ensureDefaultRolesAndPermissions()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize roles/permissions: %v", err))
	}
	if err := ensureDefaultAdmin(adminRoleID); err != nil {
		panic(fmt.Sprintf("failed to initialize default admin: %v", err))
	}
}

func ensureDefaultRolesAndPermissions() (int, error) {
	var adminRole models.Role
	err := global.DB.Where("role_name = ?", "admin").First(&adminRole).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			adminRole = models.Role{RoleName: "admin", Description: "Administrator"}
			if createErr := global.DB.Create(&adminRole).Error; createErr != nil {
				return 0, createErr
			}
		} else {
			return 0, err
		}
	}

	var userRole models.Role
	err = global.DB.Where("role_name = ?", "user").First(&userRole).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			userRole = models.Role{RoleName: "user", Description: "Regular User"}
			if createErr := global.DB.Create(&userRole).Error; createErr != nil {
				return 0, createErr
			}
		} else {
			return 0, err
		}
	}

	defaultPerms := []models.Permission{
		{PermissionName: "user:list", PermissionCode: "user:list"},
		{PermissionName: "user:create", PermissionCode: "user:create"},
		{PermissionName: "user:update", PermissionCode: "user:update"},
		{PermissionName: "user:delete", PermissionCode: "user:delete"},
	}
	for i := range defaultPerms {
		var existed models.Permission
		findErr := global.DB.Where("permission_code = ?", defaultPerms[i].PermissionCode).First(&existed).Error
		if findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				if createErr := global.DB.Create(&defaultPerms[i]).Error; createErr != nil {
					return 0, createErr
				}
			} else {
				return 0, findErr
			}
		}
	}

	var permRows []models.Permission
	if err = global.DB.Where("permission_code IN ?", []string{"user:list", "user:create", "user:update", "user:delete"}).Find(&permRows).Error; err != nil {
		return 0, err
	}
	if err = global.DB.Model(&adminRole).Association("Permissions").Replace(&permRows); err != nil {
		return 0, err
	}

	return adminRole.RoleID, nil
}

func ensureDefaultAdmin(adminRoleID int) error {
	defaultUsername := os.Getenv("DEFAULT_ADMIN_USERNAME")
	if defaultUsername == "" {
		defaultUsername = "admin"
	}
	defaultPassword := os.Getenv("DEFAULT_ADMIN_PASSWORD")
	if defaultPassword == "" {
		defaultPassword = "123456"
	}

	var admin models.User
	err := global.DB.Where("username = ?", defaultUsername).First(&admin).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin = models.User{
		Username: defaultUsername,
		Password: string(hash),
		RoleID:   uint(adminRoleID),
		Status:   1,
	}

	return global.DB.Create(&admin).Error
}
