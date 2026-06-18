package core

import (
	"erp-new/backend/config"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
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
	SeedData()
	InitDefaultData()
	return db
}

func SeedData() {
	if global.DB == nil {
		return
	}

	// 1. 初始化权限
	permissions := []models.Permission{
		{PermissionName: "系统管理", PermissionCode: "system", Description: "系统管理总权限"},
		{PermissionName: "用户管理", PermissionCode: "system:user", Description: "查看和编辑用户信息"},
		{PermissionName: "角色管理", PermissionCode: "system:role", Description: "查看和编辑角色及权限"},
		{PermissionName: "生产管理", PermissionCode: "production", Description: "生产管理总权限"},
		{PermissionName: "生产排程", PermissionCode: "production:plan", Description: "查看和编辑生产排程"},
		{PermissionName: "生产任务", PermissionCode: "production:task", Description: "查看和执行生产任务"},
		{PermissionName: "基础信息", PermissionCode: "basic", Description: "基础信息管理总权限"},
		{PermissionName: "客户管理", PermissionCode: "basic:customer", Description: "维护客户资料"},
		{PermissionName: "产品管理", PermissionCode: "basic:product", Description: "维护产品及规格"},
		{PermissionName: "班组人员", PermissionCode: "basic:team", Description: "管理班组及人员"},
		{PermissionName: "质量管理", PermissionCode: "quality", Description: "质量检测及处理权限"},
		{PermissionName: "库存管理", PermissionCode: "inventory", Description: "入库出库及库存查询"},
		{PermissionName: "对账单管理", PermissionCode: "sales:statement", Description: "销售对账单管理"},
		{PermissionName: "供应商管理", PermissionCode: "basic:supplier", Description: "维护供应商资料"},
		{PermissionName: "设备管理", PermissionCode: "basic:equipment", Description: "维护生产设备/机台"},
	}

	for _, p := range permissions {
		var count int64
		global.DB.Model(&models.Permission{}).Where("permission_code = ?", p.PermissionCode).Count(&count)
		if count == 0 {
			global.DB.Create(&p)
		}
	}

	// 2. 初始化角色
	roles := []models.Role{
		{RoleID: 1, RoleName: "admin", Description: "超级管理员，拥有所有权限"},
		{RoleID: 2, RoleName: "user", Description: "普通用户，拥有受限权限"},
	}

	for _, r := range roles {
		var count int64
		global.DB.Model(&models.Role{}).Where("role_id = ?", r.RoleID).Count(&count)
		if count == 0 {
			global.DB.Create(&r)
		}
	}

	// 3. 为管理员关联所有权限
	var adminRole models.Role
	global.DB.Where("role_id = ?", 1).First(&adminRole)
	var allPermissions []models.Permission
	global.DB.Find(&allPermissions)
	global.DB.Model(&adminRole).Association("Permissions").Replace(allPermissions)

	// 4. 为普通用户关联受限权限 (例如只能看生产和基础信息)
	var userRole models.Role
	global.DB.Where("role_id = ?", 2).First(&userRole)
	var limitedPermissions []models.Permission
	global.DB.Where("permission_code LIKE ?", "production%").Or("permission_code LIKE ?", "basic%").Find(&limitedPermissions)
	global.DB.Model(&userRole).Association("Permissions").Replace(limitedPermissions)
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
		&models.SystemDict{},
		&models.ProcessMaterialRule{},
		&models.TaskLog{},
		&models.TaskMaterialRequirement{},
		&models.MaterialWaitRecord{},
		&models.TaskMaterialProgress{},
		&models.Employee{},
		&models.User{},
		&models.Customer{},
		&models.Product{},
		&models.Team{},
		&models.Process{},
		&models.ProcessParameter{},
		&models.ProcessRoute{},
		&models.ProcessTask{},
		&models.DispatchRecord{},
		&models.DispatchRemainingAction{},
		&models.WorkReport{},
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
		&models.ProductionOrder{},
		&models.ProductionBatch{},
		&models.ProductionDispatch{},
		&models.ProductStockIn{},
		&models.ProductStockOut{},
		&models.ProductStockReturn{},
		&models.ContractReview{},
		&models.InspectionEntry{},
		&models.Supplier{},
		&models.PurchaseRequest{},
		&models.PurchaseRequestItem{},
		&models.Material{},
		&models.MaterialInbound{},
		&models.MaterialOutbound{},
		&models.MaterialReturnRecord{},
		&models.WipInventory{},
		&models.WipLocationStock{},
		&models.WipInbound{},
		&models.WipOutbound{},
		&models.WipStocktake{},
		&models.WipTrace{},
		&models.SalesStatementItem{},
		&models.CustomerPriceSheet{},
		&models.CustomerPrice{},
		&models.ProductionCostRate{},
		&models.Equipment{},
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
	if err := backfillProductionOrderEntryTimes(); err != nil {
		panic(fmt.Sprintf("failed to backfill production order entry times: %v", err))
	}
	if err := backfillProductionOrderPlanDates(); err != nil {
		panic(fmt.Sprintf("failed to backfill production order plan dates: %v", err))
	}
	if err := fixTaskDateColumnType(); err != nil {
		panic(fmt.Sprintf("failed to fix task_date column type: %v", err))
	}
	if err := backfillMaterialReturnRecords(); err != nil {
		panic(fmt.Sprintf("failed to backfill material return records: %v", err))
	}

	InitDefaultData()
	SeedContractReviews()
}

func SeedContractReviews() {
	if global.DB == nil {
		return
	}

	var count int64
	global.DB.Model(&models.ContractReview{}).Count(&count)
	if count > 0 {
		return
	}

	now := time.Now()
	testData := []models.ContractReview{
		{
			PurchaseOrderNo:       "PO-2026-001",
			CustomerName:          "测试客户A",
			Remark:                "首单测试",
			ProcessCode:           "PROC-001",
			Quantity:              1000,
			OrderQuantity:         1000,
			Price:                 2.5,
			DeliveryDate:          &now,
			ProductName:           "不锈钢螺母",
			ProductSpec:           "M8",
			ProductionConfirmUser: "张三",
			ReceiveDate:           &now,
			IsApproved:            true,
			IsIssued:              false,
		},
		{
			PurchaseOrderNo:       "PO-2026-002",
			CustomerName:          "测试客户B",
			Remark:                "加急订单",
			ProcessCode:           "PROC-002",
			Quantity:              500,
			OrderQuantity:         500,
			Price:                 15.8,
			DeliveryDate:          &now,
			ProductName:           "精密垫片",
			ProductSpec:           "D10",
			ProductionConfirmUser: "李四",
			ReceiveDate:           &now,
			IsApproved:            false,
			IsIssued:              false,
		},
	}

	global.DB.Create(&testData)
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

func backfillProductionOrderEntryTimes() error {
	if !global.DB.Migrator().HasTable(&models.ProductionOrder{}) {
		return nil
	}
	if !global.DB.Migrator().HasColumn(&models.ProductionOrder{}, "entry_time") {
		return nil
	}

	return global.DB.Exec(`
UPDATE production_orders
SET entry_time = COALESCE(created_at, NOW())
WHERE entry_time IS NULL
`).Error
}

func backfillProductionOrderPlanDates() error {
	if !global.DB.Migrator().HasTable(&models.ProductionOrder{}) {
		return nil
	}
	if !global.DB.Migrator().HasColumn(&models.ProductionOrder{}, "production_plan_date") {
		return nil
	}

	return global.DB.Exec(`
UPDATE production_orders
SET production_plan_date = delivery_date
WHERE production_plan_date IS NULL
  AND delivery_date IS NOT NULL
`).Error
}

func fixTaskDateColumnType() error {
	if !global.DB.Migrator().HasTable(&models.ProcessTask{}) {
		return nil
	}
	if !global.DB.Migrator().HasColumn(&models.ProcessTask{}, "task_date") {
		return nil
	}

	if err := global.DB.Exec("ALTER TABLE process_tasks MODIFY COLUMN task_date DATETIME").Error; err != nil {
		return err
	}

	return global.DB.Exec(`
UPDATE process_tasks
SET task_date = CONCAT(DATE_FORMAT(task_date, '%Y-%m-%d'), ' ', TIME(updated_at))
WHERE TIME(task_date) = '00:00:00'
`).Error
}

func backfillMaterialReturnRecords() error {
	if !global.DB.Migrator().HasTable(&models.MaterialOutbound{}) {
		return nil
	}
	if !global.DB.Migrator().HasTable(&models.MaterialReturnRecord{}) {
		return nil
	}

	var outbounds []models.MaterialOutbound
	if err := global.DB.
		Where("return_qty > 0 OR line_side_qty > 0").
		Find(&outbounds).Error; err != nil {
		return err
	}

	for _, outbound := range outbounds {
		var count int64
		if err := global.DB.Model(&models.MaterialReturnRecord{}).
			Where("outbound_id = ?", outbound.ID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		returnDate := outbound.ReturnDate
		if returnDate == nil {
			fallback := outbound.UpdatedAt
			returnDate = &fallback
		}
		record := models.MaterialReturnRecord{
			OutboundID:           outbound.ID,
			TaskID:               outbound.TaskID,
			ReturnQty:            outbound.ReturnQty,
			LineSideQty:          outbound.LineSideQty,
			ReturnedTotalAfter:   outbound.ReturnQty,
			LineSideBalanceAfter: outbound.LineSideQty,
			ReturnableQtyAfter:   maxFloatValue(outbound.OutboundQty-outbound.ReturnQty, 0),
			ReturnBy:             outbound.ReturnBy,
			ReturnDate:           returnDate,
			Remark:               "history backfill",
		}
		record.CreatedAt = outbound.UpdatedAt
		record.UpdatedAt = outbound.UpdatedAt
		if err := global.DB.Create(&record).Error; err != nil {
			return err
		}
	}

	return nil
}

func maxFloatValue(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func InitDefaultData() {
	adminRoleID, err := ensureDefaultRolesAndPermissions()
	if err != nil {
		panic(fmt.Sprintf("failed to initialize roles/permissions: %v", err))
	}
	if err := ensureDefaultRegisterTeams(); err != nil {
		panic(fmt.Sprintf("failed to initialize register teams: %v", err))
	}
	if err := ensureDefaultAdmin(adminRoleID); err != nil {
		panic(fmt.Sprintf("failed to initialize default admin: %v", err))
	}

	initSystemDict()
}

func initSystemDict() {
	dicts := []models.SystemDict{
		{DictType: "defect_reason", DictCode: "chipping", DictValue: "缺角", SortOrder: 1},
		{DictType: "defect_reason", DictCode: "scratch", DictValue: "划伤", SortOrder: 2},
		{DictType: "defect_reason", DictCode: "crack", DictValue: "裂纹", SortOrder: 3},
		{DictType: "defect_reason", DictCode: "broken", DictValue: "破损", SortOrder: 4},
		{DictType: "defect_reason", DictCode: "impurity", DictValue: "杂质", SortOrder: 5},
		{DictType: "defect_reason", DictCode: "out_of_tolerance", DictValue: "尺寸超差", SortOrder: 6},
		{DictType: "defect_reason", DictCode: "other", DictValue: "其它", SortOrder: 7},

		{DictType: "product_type", DictCode: "石英", DictValue: "石英", SortOrder: 1},
		{DictType: "product_type", DictCode: "BF33", DictValue: "BF33", SortOrder: 2},
		{DictType: "product_type", DictCode: "高硼硅", DictValue: "高硼硅", SortOrder: 3},
		{DictType: "product_type", DictCode: "double_polished", DictValue: "双抛片", SortOrder: 4},
		{DictType: "product_type", DictCode: "single_polished", DictValue: "单抛片", SortOrder: 5},
		{DictType: "product_type", DictCode: "raw", DictValue: "毛坯片", SortOrder: 6},
		{DictType: "product_type", DictCode: "double", DictValue: "双抛片", SortOrder: 7},
		{DictType: "product_type", DictCode: "single", DictValue: "单抛片", SortOrder: 8},
	}

	for _, d := range dicts {
		var count int64
		global.DB.Model(&models.SystemDict{}).Where("dict_type = ? AND dict_code = ?", d.DictType, d.DictCode).Count(&count)
		if count == 0 {
			global.DB.Create(&d)
		}
	}
}

func ensureDefaultRolesAndPermissions() (int, error) {
	var adminRole models.Role
	err := global.DB.Where("role_name = ?", models.RoleAdmin).First(&adminRole).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			adminRole = models.Role{RoleName: models.RoleAdmin, Description: "Administrator"}
			if createErr := global.DB.Create(&adminRole).Error; createErr != nil {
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

	roleSeeds := append(models.DefaultRoleSeeds(), models.LegacyRoleSeeds()...)
	for _, roleSeed := range roleSeeds {
		var role models.Role
		findErr := global.DB.Where("role_name = ?", roleSeed.RoleName).First(&role).Error
		if findErr != nil {
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				role = models.Role{
					RoleName:    roleSeed.RoleName,
					Description: roleSeed.Description,
				}
				if createErr := global.DB.Create(&role).Error; createErr != nil {
					return 0, createErr
				}
			} else {
				return 0, findErr
			}
		} else if role.Description != roleSeed.Description {
			if updateErr := global.DB.Model(&role).Update("description", roleSeed.Description).Error; updateErr != nil {
				return 0, updateErr
			}
		}

		if len(roleSeed.PermissionCodes) == 0 {
			continue
		}

		var rolePerms []models.Permission
		if permErr := global.DB.Where("permission_code IN ?", roleSeed.PermissionCodes).Find(&rolePerms).Error; permErr != nil {
			return 0, permErr
		}
		if assocErr := global.DB.Model(&role).Association("Permissions").Replace(rolePerms); assocErr != nil {
			return 0, assocErr
		}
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

func ensureDefaultRegisterTeams() error {
	teamNames := models.DefaultRegisterTeamNames()
	for _, teamName := range teamNames {
		var team models.Team
		err := global.DB.Unscoped().Where("team_name = ?", teamName).First(&team).Error
		if err == nil {
			if team.DeletedAt.Valid {
				if restoreErr := global.DB.Unscoped().
					Model(&models.Team{}).
					Where("team_id = ?", team.TeamID).
					Update("deleted_at", nil).Error; restoreErr != nil {
					return restoreErr
				}
			}
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if createErr := global.DB.Create(&models.Team{TeamName: teamName}).Error; createErr != nil {
			// Another concurrent init may have inserted the same team, or a soft-deleted row may still occupy the unique index.
			if strings.Contains(createErr.Error(), "Duplicate entry") {
				if restoreErr := global.DB.Unscoped().
					Model(&models.Team{}).
					Where("team_name = ?", teamName).
					Update("deleted_at", nil).Error; restoreErr != nil {
					return restoreErr
				}
				continue
			}
			return createErr
		}
	}
	return nil
}
