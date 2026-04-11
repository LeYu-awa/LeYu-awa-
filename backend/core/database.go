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
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"os"
	"strings"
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
	setupJoinTables()
	AutoMigrate()
	return db
}

func setupJoinTables() {
	if err := global.DB.SetupJoinTable(&models.Role{}, "Permissions", &models.RolePermission{}); err != nil {
		panic(fmt.Sprintf("failed to setup role_permissions join table for role.permissions: %v", err))
	}
	if err := global.DB.SetupJoinTable(&models.Permission{}, "Roles", &models.RolePermission{}); err != nil {
		panic(fmt.Sprintf("failed to setup role_permissions join table for permission.roles: %v", err))
	}
}

func AutoMigrate() {
	if global.DB == nil {
		panic("database not initialized")
	}

	// 简单的创建表逻辑，依赖 DisableForeignKeyConstraintWhenMigrating: true 解决依赖问题
	// 为了彻底避免 Error 1215，我们临时关闭外键检查
	global.DB.Exec("SET FOREIGN_KEY_CHECKS = 0")
	if err := repairLegacyForeignKeys(); err != nil {
		panic(fmt.Sprintf("failed to repair legacy foreign keys: %v", err))
	}
	if err := repairRolePermissionTable(); err != nil {
		panic(fmt.Sprintf("failed to repair role_permissions table: %v", err))
	}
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
		&models.ProcessScheduleMachine{},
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
		&models.CustomerPrice{},
		&models.UserRole{},
		&models.ProcessCatalog{},
		&models.ProcessParamTemplate{},
		&models.ProcessParamValue{},
	)

	global.DB.Exec("SET FOREIGN_KEY_CHECKS = 1")

	if err != nil {
		panic(fmt.Sprintf("failed to migrate tables: %v", err))
	}
	if err := backfillProductionOrderCustomerNames(); err != nil {
		panic(fmt.Sprintf("failed to backfill production order customer names: %v", err))
	}

	InitDefaultData()
}

func repairLegacyForeignKeys() error {
	type foreignKeyRow struct {
		TableName      string `gorm:"column:TABLE_NAME"`
		ConstraintName string `gorm:"column:CONSTRAINT_NAME"`
	}

	var rows []foreignKeyRow
	if err := global.DB.Raw(`
SELECT DISTINCT TABLE_NAME, CONSTRAINT_NAME
FROM information_schema.KEY_COLUMN_USAGE
WHERE TABLE_SCHEMA = DATABASE()
  AND REFERENCED_TABLE_NAME IS NOT NULL
ORDER BY TABLE_NAME, CONSTRAINT_NAME
`).Scan(&rows).Error; err != nil {
		return err
	}

	for _, row := range rows {
		stmt := fmt.Sprintf(
			"ALTER TABLE %s DROP FOREIGN KEY %s",
			quoteIdentifier(row.TableName),
			quoteIdentifier(row.ConstraintName),
		)
		if err := global.DB.Exec(stmt).Error; err != nil {
			return fmt.Errorf("drop foreign key %s on %s: %w", row.ConstraintName, row.TableName, err)
		}
	}

	return nil
}

func repairRolePermissionTable() error {
	if !global.DB.Migrator().HasTable(&models.RolePermission{}) {
		return nil
	}

	hasLegacyPermissionFK := global.DB.Migrator().HasColumn(&models.RolePermission{}, "permission_permission_id")
	hasLegacyRoleFK := global.DB.Migrator().HasColumn(&models.RolePermission{}, "role_role_id")
	if !hasLegacyPermissionFK && !hasLegacyRoleFK {
		return nil
	}

	type legacyRolePermission struct {
		RoleID       int `gorm:"column:role_id"`
		PermissionID int `gorm:"column:permission_id"`
	}

	var rows []legacyRolePermission
	if global.DB.Migrator().HasColumn(&models.RolePermission{}, "role_id") &&
		global.DB.Migrator().HasColumn(&models.RolePermission{}, "permission_id") {
		if err := global.DB.Table("role_permissions").
			Select("role_id", "permission_id").
			Where("role_id IS NOT NULL AND permission_id IS NOT NULL").
			Scan(&rows).Error; err != nil {
			return err
		}
	}

	if err := global.DB.Migrator().DropTable(&models.RolePermission{}); err != nil {
		return err
	}

	if err := global.DB.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(&models.RolePermission{}); err != nil {
		return err
	}

	if len(rows) == 0 {
		return nil
	}

	rolePermissions := make([]models.RolePermission, 0, len(rows))
	for _, row := range rows {
		rolePermissions = append(rolePermissions, models.RolePermission{
			RoleID:       row.RoleID,
			PermissionID: row.PermissionID,
		})
	}

	return global.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "role_id"}, {Name: "permission_id"}},
		DoNothing: true,
	}).Create(&rolePermissions).Error
}

func backfillProductionOrderCustomerNames() error {
	if !global.DB.Migrator().HasTable(&models.ProductionOrder{}) {
		return nil
	}

	return global.DB.Exec(`
UPDATE production_orders po
JOIN customers c ON c.customer_id = po.customer_id
SET po.customer_name = c.customer_name
WHERE (po.customer_name IS NULL OR po.customer_name = '')
  AND po.customer_id > 0
`).Error
}

func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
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
	rolePermissions := make([]models.RolePermission, 0, len(permRows))
	for _, perm := range permRows {
		rolePermissions = append(rolePermissions, models.RolePermission{
			RoleID:       adminRole.RoleID,
			PermissionID: perm.PermissionID,
		})
	}
	if len(rolePermissions) > 0 {
		err = global.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "role_id"}, {Name: "permission_id"}},
			DoNothing: true,
		}).Create(&rolePermissions).Error
	}
	if err != nil {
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
