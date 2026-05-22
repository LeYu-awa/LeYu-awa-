package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type roleRef struct {
	ID   uint
	Name string
}

type teamRef struct {
	ID   int
	Name string
}

type employeeRef struct {
	ID   int
	Name string
	Team teamRef
}

type customerRef struct {
	ID   int
	Code string
	Name string
}

type productRef struct {
	ID          int
	Code        string
	Name        string
	Spec        string
	ProductType string
}

type processCatalogRef struct {
	ID          int
	ProcessCode string
	Remark      string
}

type materialRef struct {
	ID   uint
	Code string
	Name string
	Spec string
}

type equipmentRef struct {
	ID   uint
	Code string
	Name string
}

type appContext struct {
	db *gorm.DB

	roles      map[string]roleRef
	teams      map[string]teamRef
	employees  map[string]employeeRef
	customers  map[string]customerRef
	products   map[string]productRef
	catalogs   map[string]processCatalogRef
	materials  map[string]materialRef
	equipments map[string]equipmentRef
	users      map[string]uint
}

type productionSeed struct {
	ProductionNo      string
	OrderNo           string
	CustomerKey       string
	ProductKey        string
	ProcessKey        string
	Quantity          int
	CompletedQuantity int
	OrderStatus       string
	StartDate         time.Time
	DeliveryDate      time.Time
	BatchPlans        []batchSeed
	Tasks             []taskSeed
}

type batchSeed struct {
	Date     time.Time
	Quantity int
}

type taskSeed struct {
	Sequence       int
	StepName       string
	StepGroup      string
	TaskDate       time.Time
	Shift          string
	MachineCode    string
	OperatorKey    string
	PlanQty        int
	DispatchStatus string
	DispatchNo     string
	PrintStatus    string
	InboundStatus  string
	InboundQty     int
	ReportStatus   string
	ReportedQty    int
	DispatchTime   *time.Time
	PrintedAt      *time.Time
	ProcessParams  string
}

func main() {
	fmt.Println("Resetting ERP demo business data...")

	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	global.Cfg = &cfg

	global.Log = core.InitZap(&cfg.Log)
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)
	ctx := &appContext{
		db:         db,
		roles:      map[string]roleRef{},
		teams:      map[string]teamRef{},
		employees:  map[string]employeeRef{},
		customers:  map[string]customerRef{},
		products:   map[string]productRef{},
		catalogs:   map[string]processCatalogRef{},
		materials:  map[string]materialRef{},
		equipments: map[string]equipmentRef{},
		users:      map[string]uint{},
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		ctx.db = tx
		if err := clearBusinessData(tx); err != nil {
			return err
		}
		if err := ensureRoles(ctx); err != nil {
			return err
		}
		if err := seedTeams(ctx); err != nil {
			return err
		}
		if err := seedEmployees(ctx); err != nil {
			return err
		}
		if err := seedUsers(ctx); err != nil {
			return err
		}
		if err := seedCustomers(ctx); err != nil {
			return err
		}
		if err := seedProcessCatalogs(ctx); err != nil {
			return err
		}
		if err := seedProducts(ctx); err != nil {
			return err
		}
		if err := seedCustomerPrices(ctx); err != nil {
			return err
		}
		if err := seedEquipments(ctx); err != nil {
			return err
		}
		if err := seedMaterials(ctx); err != nil {
			return err
		}
		if err := seedPurchaseRequests(ctx); err != nil {
			return err
		}
		if err := seedContractReviews(ctx); err != nil {
			return err
		}
		if err := seedProductionFlow(ctx); err != nil {
			return err
		}
		if err := seedSalesStatements(ctx); err != nil {
			return err
		}
		return nil
	}); err != nil {
		panic(err)
	}

	fmt.Println("Demo data reset complete.")
}

func clearBusinessData(tx *gorm.DB) error {
	tx.Exec("SET FOREIGN_KEY_CHECKS = 0")
	defer tx.Exec("SET FOREIGN_KEY_CHECKS = 1")

	tables := []string{
		"sales_statement_items",
		"inspection_entries",
		"quality_results",
		"quality_inspections",
		"quality_standards",
		"unqualified_handles",
		"work_reports",
		"inventories",
		"stock_ins",
		"stock_outs",
		"product_stock_returns",
		"product_stock_outs",
		"product_stock_ins",
		"process_parameters",
		"processes",
		"process_schedule_machines",
		"process_tasks",
		"process_param_values",
		"process_param_templates",
		"process_routes",
		"process_catalogs",
		"production_batches",
		"production_dispatches",
		"production_orders",
		"purchase_request_items",
		"purchase_requests",
		"customer_prices",
		"customer_price_sheets",
		"material_outbounds",
		"material_inbounds",
		"materials",
		"suppliers",
		"equipments",
		"contract_reviews",
		"orders",
		"order_items",
		"dispatches",
		"work_order_execs",
		"work_orders",
		"users",
		"employees",
		"teams",
		"products",
		"customers",
	}

	for _, table := range tables {
		if tx.Migrator().HasTable(table) {
			if err := tx.Exec("TRUNCATE TABLE " + table).Error; err != nil {
				return fmt.Errorf("truncate %s failed: %w", table, err)
			}
		}
	}
	return nil
}

func ensureRoles(ctx *appContext) error {
	roleNames := []string{"admin", "planner", "workshop", "quality", "warehouse"}
	for _, roleName := range roleNames {
		var role models.Role
		if err := ctx.db.Where("role_name = ?", roleName).First(&role).Error; err != nil {
			return err
		}
		ctx.roles[roleName] = roleRef{ID: uint(role.RoleID), Name: role.RoleName}
	}
	return nil
}

func seedTeams(ctx *appContext) error {
	teamNames := []string{
		"生产计划部",
		"车间班组",
		"质检部",
		"仓库",
		"销售客服部",
	}

	for _, name := range teamNames {
		team := models.Team{TeamName: name}
		if err := ctx.db.Create(&team).Error; err != nil {
			return err
		}
		ctx.teams[name] = teamRef{ID: team.TeamID, Name: team.TeamName}
	}
	return nil
}

func seedEmployees(ctx *appContext) error {
	records := []struct {
		Key      string
		Name     string
		No       string
		TeamName string
		Position string
	}{
		{"planner_chen", "陈计划", "EMP001", "生产计划部", "计划员"},
		{"planner_lin", "林排程", "EMP002", "生产计划部", "排程员"},
		{"workshop_wu", "吴班长", "EMP003", "车间班组", "班组长"},
		{"workshop_liu", "刘操作", "EMP004", "车间班组", "操作员"},
		{"quality_he", "何检验", "EMP005", "质检部", "质检员"},
		{"quality_zhao", "赵巡检", "EMP006", "质检部", "巡检员"},
		{"warehouse_sun", "孙仓管", "EMP007", "仓库", "仓管员"},
		{"warehouse_qian", "钱备料", "EMP008", "仓库", "备料员"},
	}

	for _, record := range records {
		team := ctx.teams[record.TeamName]
		item := models.Employee{
			EmployeeNo:   record.No,
			EmployeeName: record.Name,
			TeamID:       &team.ID,
			Position:     record.Position,
		}
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		ctx.employees[record.Key] = employeeRef{
			ID:   item.EmployeeID,
			Name: item.EmployeeName,
			Team: team,
		}
	}
	return nil
}

func seedUsers(ctx *appContext) error {
	records := []struct {
		Username string
		Password string
		RoleName string
		TeamName string
		Email    string
		Phone    string
	}{
		{"admin", "123456", "admin", "", "admin@example.com", "13800000000"},
		{"planner", "123456", "planner", "生产计划部", "planner@example.com", "13800000001"},
		{"workshop", "123456", "workshop", "车间班组", "workshop@example.com", "13800000002"},
		{"quality", "123456", "quality", "质检部", "quality@example.com", "13800000003"},
		{"warehouse", "123456", "warehouse", "仓库", "warehouse@example.com", "13800000004"},
	}

	for _, record := range records {
		hash, err := bcrypt.GenerateFromPassword([]byte(record.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user := models.User{
			Username: record.Username,
			Password: string(hash),
			Email:    record.Email,
			Phone:    record.Phone,
			RoleID:   ctx.roles[record.RoleName].ID,
			Status:   1,
		}
		if record.TeamName != "" {
			team := ctx.teams[record.TeamName]
			user.TeamID = &team.ID
		}
		if err := ctx.db.Create(&user).Error; err != nil {
			return err
		}
		ctx.users[record.Username] = user.ID
	}
	return nil
}

func seedCustomers(ctx *appContext) error {
	records := []struct {
		Key     string
		Code    string
		Name    string
		Contact string
		Phone   string
	}{
		{"aurora", "SZAUR001", "极光精密电子", "徐经理", "13900000001"},
		{"nova", "SZNOV002", "新曜半导体", "周主管", "13900000002"},
		{"easton", "SZEAS003", "东晟光电", "郑采购", "13900000003"},
	}

	for _, record := range records {
		item := models.Customer{
			CustomerCode:  record.Code,
			CustomerName:  record.Name,
			ContactPerson: record.Contact,
			ContactPhone:  record.Phone,
		}
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		ctx.customers[record.Key] = customerRef{
			ID:   item.CustomerID,
			Code: item.CustomerCode,
			Name: item.CustomerName,
		}
	}
	return nil
}

func seedProcessCatalogs(ctx *appContext) error {
	records := []struct {
		Key        string
		Process    string
		Remark     string
		RouteSteps []models.ProcessRoute
		Params     []models.ProcessParamTemplate
	}{
		{
			Key:     "double",
			Process: "PROC-DOUBLE-001",
			Remark:  "双抛片标准流程",
			RouteSteps: []models.ProcessRoute{
				{ProcessCode: "PROC-DOUBLE-001", Sequence: 1, StepName: "切割", StepGroup: "前加工"},
				{ProcessCode: "PROC-DOUBLE-001", Sequence: 2, StepName: "双面研磨", StepGroup: "研磨"},
				{ProcessCode: "PROC-DOUBLE-001", Sequence: 3, StepName: "抛光", StepGroup: "抛光"},
				{ProcessCode: "PROC-DOUBLE-001", Sequence: 4, StepName: "清洗", StepGroup: "后处理"},
			},
			Params: []models.ProcessParamTemplate{
				{ProcessCode: "PROC-DOUBLE-001", StepName: "切割", ParamName: "主轴转速", ParamField: "spindle_rpm", ParamType: "number", ParamUnit: "rpm", IsRequired: true, SortOrder: 1, DefaultValue: "2400"},
				{ProcessCode: "PROC-DOUBLE-001", StepName: "双面研磨", ParamName: "研磨压力", ParamField: "grinding_pressure", ParamType: "number", ParamUnit: "kg", IsRequired: true, SortOrder: 1, DefaultValue: "38"},
				{ProcessCode: "PROC-DOUBLE-001", StepName: "抛光", ParamName: "抛光液", ParamField: "slurry", ParamType: "text", ParamUnit: "", IsRequired: true, SortOrder: 1, DefaultValue: "A液"},
			},
		},
		{
			Key:     "single",
			Process: "PROC-SINGLE-001",
			Remark:  "单抛片轻流程",
			RouteSteps: []models.ProcessRoute{
				{ProcessCode: "PROC-SINGLE-001", Sequence: 1, StepName: "切割", StepGroup: "前加工"},
				{ProcessCode: "PROC-SINGLE-001", Sequence: 2, StepName: "单面研磨", StepGroup: "研磨"},
				{ProcessCode: "PROC-SINGLE-001", Sequence: 3, StepName: "清洗", StepGroup: "后处理"},
			},
			Params: []models.ProcessParamTemplate{
				{ProcessCode: "PROC-SINGLE-001", StepName: "单面研磨", ParamName: "研磨盘", ParamField: "plate", ParamType: "text", ParamUnit: "", IsRequired: true, SortOrder: 1, DefaultValue: "B盘"},
			},
		},
	}

	for _, record := range records {
		catalog := models.ProcessCatalog{
			ProcessCode: record.Process,
			Remark:      record.Remark,
		}
		if err := ctx.db.Create(&catalog).Error; err != nil {
			return err
		}
		ctx.catalogs[record.Key] = processCatalogRef{
			ID:          catalog.CatalogID,
			ProcessCode: catalog.ProcessCode,
			Remark:      catalog.Remark,
		}

		for _, route := range record.RouteSteps {
			if err := ctx.db.Create(&route).Error; err != nil {
				return err
			}
		}
		for _, param := range record.Params {
			if err := ctx.db.Create(&param).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedProducts(ctx *appContext) error {
	trueValue := true
	records := []struct {
		Key         string
		Code        string
		Name        string
		Spec        string
		ProductType string
		ProcessKey  string
		Remark      string
		DefaultUnit string
	}{
		{"wafer_a", "PRD-A1001", "6寸双抛硅片", "150mm*725um", "double_polished", "double", "演示主推产品", "PCS"},
		{"wafer_b", "PRD-B2001", "8寸单抛硅片", "200mm*775um", "single_polished", "single", "适合单抛流程", "PCS"},
		{"wafer_c", "PRD-C3001", "蓝宝石基片", "100mm*430um", "double_polished", "double", "高附加值产品", "PCS"},
	}

	for _, record := range records {
		catalog := ctx.catalogs[record.ProcessKey]
		catalogID := catalog.ID
		item := models.Product{
			ProductCode:        record.Code,
			ProductName:        record.Name,
			Specification:      record.Spec,
			ProductType:        record.ProductType,
			Unit:               record.DefaultUnit,
			DefaultProcessID:   &catalogID,
			DefaultProcessCode: catalog.ProcessCode,
			Remark:             record.Remark,
			IsEnabled:          trueValue,
		}
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		ctx.products[record.Key] = productRef{
			ID:          item.ProductID,
			Code:        item.ProductCode,
			Name:        item.ProductName,
			Spec:        item.Specification,
			ProductType: item.ProductType,
		}
	}
	return nil
}

func seedCustomerPrices(ctx *appContext) error {
	type priceSeed struct {
		CustomerKey string
		ProductKey  string
		Price       float64
	}

	prices := []priceSeed{
		{"aurora", "wafer_a", 18.6},
		{"aurora", "wafer_b", 21.4},
		{"aurora", "wafer_c", 28.5},
		{"nova", "wafer_a", 17.9},
		{"nova", "wafer_b", 20.8},
		{"nova", "wafer_c", 27.2},
		{"easton", "wafer_a", 19.1},
		{"easton", "wafer_b", 22.0},
		{"easton", "wafer_c", 29.8},
	}

	for customerKey, customer := range ctx.customers {
		sheet := models.CustomerPriceSheet{
			CustomerID: customer.ID,
			SheetName:  customer.Name + "默认报价",
			SheetCode:  customer.Code + "-DEFAULT",
			Remark:     "演示数据默认价格表",
			IsDefault:  true,
		}
		if err := ctx.db.Create(&sheet).Error; err != nil {
			return err
		}

		count := 0
		for _, seed := range prices {
			if seed.CustomerKey != customerKey {
				continue
			}
			product := ctx.products[seed.ProductKey]
			price := models.CustomerPrice{
				SheetID:       sheet.SheetID,
				CustomerID:    customer.ID,
				CustomerName:  customer.Name,
				CustomerCode:  customer.Code,
				ProductID:     product.ID,
				ProductCode:   product.Code,
				ProductName:   product.Name,
				Specification: product.Spec,
				UnitPrice:     seed.Price,
				Remark:        "演示报价",
			}
			if err := ctx.db.Create(&price).Error; err != nil {
				return err
			}
			count++
		}
		if err := ctx.db.Model(&sheet).Update("price_count", count).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedEquipments(ctx *appContext) error {
	records := []models.Equipment{
		{EquipmentCode: "EQ-CUT-01", EquipmentName: "切割机一号", Category: "cutting", Status: "running", Location: "一车间A区", Remark: "主切割设备"},
		{EquipmentCode: "EQ-GRD-01", EquipmentName: "双面研磨机一号", Category: "grinding", Status: "idle", Location: "一车间B区", Remark: "双抛主机"},
		{EquipmentCode: "EQ-GRD-02", EquipmentName: "单面研磨机一号", Category: "grinding", Status: "idle", Location: "二车间A区", Remark: "单抛主机"},
		{EquipmentCode: "EQ-PLS-01", EquipmentName: "抛光机一号", Category: "polishing", Status: "running", Location: "一车间C区", Remark: "抛光工段"},
		{EquipmentCode: "EQ-CLN-01", EquipmentName: "超声清洗机", Category: "cleaning", Status: "maintenance", Location: "后处理区", Remark: "例行保养"},
	}

	for _, item := range records {
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		ctx.equipments[item.EquipmentCode] = equipmentRef{
			ID:   item.ID,
			Code: item.EquipmentCode,
			Name: item.EquipmentName,
		}
	}
	return nil
}

func seedMaterials(ctx *appContext) error {
	supplierSeeds := []models.Supplier{
		{SupplierCode: "SUP-SLRY", SupplierName: "晶研耗材", IsEnabled: true},
		{SupplierCode: "SUP-PKG", SupplierName: "安稳包装", IsEnabled: true},
	}
	suppliers := make(map[string]models.Supplier, len(supplierSeeds))
	for _, seed := range supplierSeeds {
		item := seed
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		suppliers[item.SupplierCode] = item
	}

	materialSeeds := []struct {
		Key          string
		Code         string
		Name         string
		Category     string
		ProductType  string
		Spec         string
		Unit         string
		MinStock     float64
		CurrentStock float64
		UnitPrice    float64
		SupplierCode string
		Location     string
	}{
		{"slurry_a", "MAT-SLRY-A", "研磨液A", "raw_material", "双抛片", "25kg/桶", "桶", 6, 18, 320, "SUP-SLRY", "A-01"},
		{"slurry_b", "MAT-SLRY-B", "抛光液B", "raw_material", "双抛片", "20kg/桶", "桶", 4, 9, 280, "SUP-SLRY", "A-02"},
		{"pkg_box", "MAT-PKG-BOX", "防静电包装盒", "main_aux_material", "通用", "50套/箱", "箱", 3, 12, 95, "SUP-PKG", "B-01"},
	}

	for _, seed := range materialSeeds {
		supplier := suppliers[seed.SupplierCode]
		warningStatus := "normal"
		if seed.CurrentStock <= 0 {
			warningStatus = "out_of_stock"
		} else if seed.CurrentStock <= seed.MinStock {
			warningStatus = "low_stock"
		}
		item := models.Material{
			MaterialCode:     seed.Code,
			SupplierID:       &supplier.ID,
			SupplierCode:     supplier.SupplierCode,
			SupplierName:     supplier.SupplierName,
			MaterialCategory: seed.Category,
			ProductType:      seed.ProductType,
			MaterialName:     seed.Name,
			Specification:    seed.Spec,
			Unit:             seed.Unit,
			CurrentStock:     seed.CurrentStock,
			MinStock:         seed.MinStock,
			UnitPrice:        seed.UnitPrice,
			WarningStatus:    warningStatus,
			Remark:           "演示材料",
			IsEnabled:        true,
		}
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
		ctx.materials[seed.Key] = materialRef{
			ID:   item.ID,
			Code: item.MaterialCode,
			Name: item.MaterialName,
			Spec: item.Specification,
		}

		inboundDate := mustDay("2026-05-10")
		inbound := models.MaterialInbound{
			InboundNo:         fmt.Sprintf("RK%s%02d", inboundDate.Format("20060102"), len(ctx.materials)+1),
			LineNo:            1,
			InboundType:       "purchase",
			InboundDate:       &inboundDate,
			InboundBy:         "孙仓管",
			SupplierID:        &supplier.ID,
			SupplierCode:      supplier.SupplierCode,
			SupplierName:      supplier.SupplierName,
			MaterialID:        item.ID,
			MaterialCode:      item.MaterialCode,
			MaterialCategory:  item.MaterialCategory,
			ProductType:       item.ProductType,
			MaterialName:      item.MaterialName,
			Specification:     item.Specification,
			Unit:              item.Unit,
			ReceivedQty:       seed.CurrentStock,
			InboundQty:        seed.CurrentStock,
			UnitPrice:         item.UnitPrice,
			Amount:            seed.CurrentStock * item.UnitPrice,
			WarehouseLocation: seed.Location,
			Remark:            "演示入库记录",
		}
		if err := ctx.db.Create(&inbound).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedPurchaseRequests(ctx *appContext) error {
	requestDate := mustDay("2026-05-14")
	deliveryDate := mustDay("2026-05-18")
	adminID := int(ctx.users["admin"])
	item := models.PurchaseRequest{
		RequestNo:     "PR-20260514-001",
		Department:    "仓库",
		RequestDate:   requestDate,
		TotalItems:    2,
		RequestStatus: "pending",
		ApplicantID:   adminID,
		Remark:        "演示采购申请",
		Items: []models.PurchaseRequestItem{
			{MaterialName: "研磨液A", Specification: "25kg/桶", Quantity: 6, Unit: "桶", DeliveryDate: &deliveryDate, Usage: "双抛片产线补料"},
			{MaterialName: "防静电包装盒", Specification: "50套/箱", Quantity: 4, Unit: "箱", DeliveryDate: &deliveryDate, Usage: "成品包装"},
		},
	}
	return ctx.db.Create(&item).Error
}

func seedContractReviews(ctx *appContext) error {
	reviewDate := mustDay("2026-05-12")
	deliveryA := mustDay("2026-05-20")
	deliveryB := mustDay("2026-05-22")
	records := []models.ContractReview{
		{
			ReviewNo:              "CR-20260512-001",
			ReviewStatus:          "approved",
			ReviewDate:            &reviewDate,
			CreatedBy:             "陈计划",
			CreatedDept:           "生产计划部",
			PurchaseOrderNo:       "PO-AUR-20260512",
			CustomerName:          ctx.customers["aurora"].Name,
			ProcessCode:           ctx.catalogs["double"].ProcessCode,
			Quantity:              480,
			Unit:                  "PCS",
			CustomerMaterialNo:    "AUR-DP-150",
			ProductID:             ctx.products["wafer_a"].ID,
			ProductCode:           ctx.products["wafer_a"].Code,
			ProductName:           ctx.products["wafer_a"].Name,
			ProductSpec:           ctx.products["wafer_a"].Spec,
			ProductionConclusion:  "approved",
			ProductionConfirmUser: "陈计划",
			QualityConclusion:     "approved",
			QualityConfirmUser:    "何检验",
			ApprovalStatus:        "approved",
			IsApproved:            true,
			IssueStatus:           "issued",
			IsIssued:              true,
			IssuedBy:              "admin",
			ProductionOrderNo:     "MO-20260514-001",
			QualityRequirement:    "无划伤、无边崩",
			OrderQuantity:         480,
			Price:                 18.6,
			DeliveryDate:          &deliveryA,
		},
		{
			ReviewNo:              "CR-20260512-002",
			ReviewStatus:          "draft",
			ReviewDate:            &reviewDate,
			CreatedBy:             "林排程",
			CreatedDept:           "生产计划部",
			PurchaseOrderNo:       "PO-NOV-20260512",
			CustomerName:          ctx.customers["nova"].Name,
			ProcessCode:           ctx.catalogs["single"].ProcessCode,
			Quantity:              320,
			Unit:                  "PCS",
			CustomerMaterialNo:    "NOV-SP-200",
			ProductID:             ctx.products["wafer_b"].ID,
			ProductCode:           ctx.products["wafer_b"].Code,
			ProductName:           ctx.products["wafer_b"].Name,
			ProductSpec:           ctx.products["wafer_b"].Spec,
			ProductionConclusion:  "pending",
			ProductionConfirmUser: "",
			QualityConclusion:     "pending",
			QualityConfirmUser:    "",
			ApprovalStatus:        "pending",
			IsApproved:            false,
			IssueStatus:           "not_issued",
			IsIssued:              false,
			ProductionOrderNo:     "",
			QualityRequirement:    "表面颗粒 <= 2",
			OrderQuantity:         320,
			Price:                 20.8,
			DeliveryDate:          &deliveryB,
		},
	}
	for _, item := range records {
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedProductionFlow(ctx *appContext) error {
	now := time.Now()
	printedAt := now.Add(-6 * time.Hour)
	dispatchAt := now.Add(-8 * time.Hour)

	orders := []productionSeed{
		{
			ProductionNo:      "MO-20260514-001",
			OrderNo:           "SO-AUR-20260514-001",
			CustomerKey:       "aurora",
			ProductKey:        "wafer_a",
			ProcessKey:        "double",
			Quantity:          480,
			CompletedQuantity: 180,
			OrderStatus:       "in_progress",
			StartDate:         mustDay("2026-05-14"),
			DeliveryDate:      mustDay("2026-05-20"),
			BatchPlans: []batchSeed{
				{Date: mustDay("2026-05-18"), Quantity: 240},
				{Date: mustDay("2026-05-20"), Quantity: 240},
			},
			Tasks: []taskSeed{
				{Sequence: 1, StepName: "切割", StepGroup: "前加工", TaskDate: mustDay("2026-05-14"), Shift: "白班", MachineCode: "EQ-CUT-01", OperatorKey: "workshop_wu", PlanQty: 480, DispatchStatus: "done", DispatchNo: "PG20260514001", PrintStatus: "printed", InboundStatus: "partial", InboundQty: 120, ReportStatus: "reported", ReportedQty: 120, DispatchTime: &dispatchAt, PrintedAt: &printedAt, ProcessParams: `{"spindle_rpm":"2400"}`},
				{Sequence: 2, StepName: "双面研磨", StepGroup: "研磨", TaskDate: mustDay("2026-05-15"), Shift: "白班", MachineCode: "EQ-GRD-01", OperatorKey: "workshop_liu", PlanQty: 480, DispatchStatus: "in_progress", DispatchNo: "", PrintStatus: "unprinted", InboundStatus: "none", InboundQty: 0, ReportStatus: "none", ReportedQty: 0, ProcessParams: `{"grinding_pressure":"38"}`},
				{Sequence: 3, StepName: "抛光", StepGroup: "抛光", TaskDate: mustDay("2026-05-16"), Shift: "夜班", MachineCode: "EQ-PLS-01", OperatorKey: "workshop_liu", PlanQty: 480, DispatchStatus: "pending", DispatchNo: "", PrintStatus: "unprinted", InboundStatus: "none", InboundQty: 0, ReportStatus: "none", ReportedQty: 0, ProcessParams: `{"slurry":"A液"}`},
				{Sequence: 4, StepName: "清洗", StepGroup: "后处理", TaskDate: mustDay("2026-05-16"), Shift: "夜班", MachineCode: "EQ-CLN-01", OperatorKey: "workshop_wu", PlanQty: 480, DispatchStatus: "material_missing", DispatchNo: "", PrintStatus: "unprinted", InboundStatus: "none", InboundQty: 0, ReportStatus: "none", ReportedQty: 0, ProcessParams: `{"clean_cycle":"15"}`},
			},
		},
		{
			ProductionNo:      "MO-20260514-002",
			OrderNo:           "SO-NOV-20260514-001",
			CustomerKey:       "nova",
			ProductKey:        "wafer_b",
			ProcessKey:        "single",
			Quantity:          320,
			CompletedQuantity: 0,
			OrderStatus:       "pending_material",
			StartDate:         mustDay("2026-05-14"),
			DeliveryDate:      mustDay("2026-05-21"),
			BatchPlans: []batchSeed{
				{Date: mustDay("2026-05-21"), Quantity: 320},
			},
			Tasks: []taskSeed{
				{Sequence: 1, StepName: "切割", StepGroup: "前加工", TaskDate: mustDay("2026-05-15"), Shift: "白班", MachineCode: "EQ-CUT-01", OperatorKey: "workshop_wu", PlanQty: 320, DispatchStatus: "pending", PrintStatus: "unprinted", InboundStatus: "none", ReportStatus: "none", ProcessParams: `{"spindle_rpm":"2200"}`},
				{Sequence: 2, StepName: "单面研磨", StepGroup: "研磨", TaskDate: mustDay("2026-05-16"), Shift: "白班", MachineCode: "EQ-GRD-02", OperatorKey: "workshop_liu", PlanQty: 320, DispatchStatus: "unplanned", PrintStatus: "unprinted", InboundStatus: "none", ReportStatus: "none", ProcessParams: `{"plate":"B盘"}`},
				{Sequence: 3, StepName: "清洗", StepGroup: "后处理", TaskDate: mustDay("2026-05-17"), Shift: "夜班", MachineCode: "EQ-CLN-01", OperatorKey: "workshop_wu", PlanQty: 320, DispatchStatus: "unplanned", PrintStatus: "unprinted", InboundStatus: "none", ReportStatus: "none", ProcessParams: `{"clean_cycle":"10"}`},
			},
		},
		{
			ProductionNo:      "MO-20260514-003",
			OrderNo:           "SO-EAS-20260514-001",
			CustomerKey:       "easton",
			ProductKey:        "wafer_c",
			ProcessKey:        "double",
			Quantity:          260,
			CompletedQuantity: 260,
			OrderStatus:       "completed",
			StartDate:         mustDay("2026-05-10"),
			DeliveryDate:      mustDay("2026-05-19"),
			BatchPlans: []batchSeed{
				{Date: mustDay("2026-05-19"), Quantity: 260},
			},
			Tasks: []taskSeed{
				{Sequence: 1, StepName: "切割", StepGroup: "前加工", TaskDate: mustDay("2026-05-10"), Shift: "白班", MachineCode: "EQ-CUT-01", OperatorKey: "workshop_wu", PlanQty: 260, DispatchStatus: "done", DispatchNo: "PG20260510001", PrintStatus: "printed", InboundStatus: "completed", InboundQty: 260, ReportStatus: "reported", ReportedQty: 260, DispatchTime: &dispatchAt, PrintedAt: &printedAt, ProcessParams: `{"spindle_rpm":"2400"}`},
				{Sequence: 2, StepName: "双面研磨", StepGroup: "研磨", TaskDate: mustDay("2026-05-11"), Shift: "白班", MachineCode: "EQ-GRD-01", OperatorKey: "workshop_liu", PlanQty: 260, DispatchStatus: "done", DispatchNo: "PG20260510002", PrintStatus: "printed", InboundStatus: "completed", InboundQty: 260, ReportStatus: "reported", ReportedQty: 260, DispatchTime: &dispatchAt, PrintedAt: &printedAt, ProcessParams: `{"grinding_pressure":"36"}`},
				{Sequence: 3, StepName: "抛光", StepGroup: "抛光", TaskDate: mustDay("2026-05-12"), Shift: "夜班", MachineCode: "EQ-PLS-01", OperatorKey: "workshop_liu", PlanQty: 260, DispatchStatus: "done", DispatchNo: "PG20260510003", PrintStatus: "printed", InboundStatus: "completed", InboundQty: 260, ReportStatus: "reported", ReportedQty: 260, DispatchTime: &dispatchAt, PrintedAt: &printedAt, ProcessParams: `{"slurry":"A液"}`},
				{Sequence: 4, StepName: "清洗", StepGroup: "后处理", TaskDate: mustDay("2026-05-13"), Shift: "夜班", MachineCode: "EQ-CLN-01", OperatorKey: "workshop_wu", PlanQty: 260, DispatchStatus: "done", DispatchNo: "PG20260510004", PrintStatus: "printed", InboundStatus: "completed", InboundQty: 260, ReportStatus: "reported", ReportedQty: 260, DispatchTime: &dispatchAt, PrintedAt: &printedAt, ProcessParams: `{"clean_cycle":"12"}`},
			},
		},
	}

	for _, orderSeed := range orders {
		if err := createProductionOrder(ctx, orderSeed); err != nil {
			return err
		}
	}

	return seedStockTransactions(ctx)
}

func createProductionOrder(ctx *appContext, seed productionSeed) error {
	customer := ctx.customers[seed.CustomerKey]
	product := ctx.products[seed.ProductKey]
	catalog := ctx.catalogs[seed.ProcessKey]

	order := models.ProductionOrder{
		OrderNo:            seed.OrderNo,
		ProductionNo:       seed.ProductionNo,
		EntryTime:          seed.StartDate,
		StartDate:          timePtr(seed.StartDate),
		CustomerID:         customer.ID,
		CustomerName:       customer.Name,
		CustomerOrderNo:    seed.OrderNo,
		CustomerMaterialNo: strings.ReplaceAll(seed.OrderNo, "SO-", "MAT-"),
		ProductID:          product.ID,
		ProductName:        product.Name,
		Specification:      product.Spec,
		QualityRequirement: "来料外观良好、无明显划伤",
		Quantity:           seed.Quantity,
		Price:              selectUnitPrice(seed.CustomerKey, seed.ProductKey),
		YieldRate:          92.5,
		DeliveryDate:       seed.DeliveryDate,
		ProductType:        product.ProductType,
		ProcessID:          catalog.ID,
		OrderStatus:        seed.OrderStatus,
		CompletedQuantity:  seed.CompletedQuantity,
		Remark:             "演示生产订单",
	}
	if err := ctx.db.Create(&order).Error; err != nil {
		return err
	}

	for index, batch := range seed.BatchPlans {
		item := models.ProductionBatch{
			OrderID:   order.OrderID,
			BatchNo:   index + 1,
			BatchDate: batch.Date,
			Quantity:  batch.Quantity,
		}
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
	}

	for _, taskSeed := range seed.Tasks {
		employee := ctx.employees[taskSeed.OperatorKey]
		task := models.ProcessTask{
			ProductionOrderNo: seed.ProductionNo,
			ProcessCode:       catalog.ProcessCode,
			Sequence:          taskSeed.Sequence,
			StepName:          taskSeed.StepName,
			StepGroup:         taskSeed.StepGroup,
			TargetQuantity:    taskSeed.PlanQty,
			ProcessParams:     taskSeed.ProcessParams,
			TaskDate:          taskSeed.TaskDate,
			Shift:             taskSeed.Shift,
<<<<<<< HEAD
			MachineName:       taskSeed.MachineCode,
			DispatchStatus:    taskSeed.DispatchStatus,
=======
			DispatchStatus:    taskSeed.DispatchStatus,
			MachineName:       taskSeed.MachineCode,
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
			PrintStatus:       defaultString(taskSeed.PrintStatus, "unprinted"),
			InboundStatus:     defaultString(taskSeed.InboundStatus, "none"),
			ReportStatus:      defaultString(taskSeed.ReportStatus, "none"),
			InboundQty:        taskSeed.InboundQty,
			ReportedQuantity:  taskSeed.ReportedQty,
<<<<<<< HEAD
			GoodQuantity:      maxInt(taskSeed.ReportedQty-3, 0),
			DefectQuantity:    func() int { if taskSeed.ReportedQty > 0 { return minInt(3, taskSeed.ReportedQty) }; return 0 }(),
=======
			GoodQuantity:      taskSeed.ReportedQty,
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
			PrintedAt:         taskSeed.PrintedAt,
		}
		if err := ctx.db.Create(&task).Error; err != nil {
			return err
		}

		if taskSeed.DispatchNo != "" {
<<<<<<< HEAD
			record := models.DispatchRecord{
				TaskID:           task.TaskID,
				DispatchNo:       taskSeed.DispatchNo,
				DispatchQuantity: taskSeed.PlanQty,
				GoodQuantity:     maxInt(taskSeed.ReportedQty-3, 0),
				DefectQuantity:   func() int { if taskSeed.ReportedQty > 0 { return minInt(3, taskSeed.ReportedQty) }; return 0 }(),
				DefectReason:     "边崩",
=======
			dispatch := models.DispatchRecord{
				TaskID:           task.TaskID,
				DispatchNo:       taskSeed.DispatchNo,
				DispatchQuantity: taskSeed.PlanQty,
				ReportedQuantity: taskSeed.ReportedQty,
				GoodQuantity:     taskSeed.ReportedQty,
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
				MachineName:      taskSeed.MachineCode,
				OperatorName:     employee.Name,
				Shift:            taskSeed.Shift,
				DispatchTime:     taskSeed.DispatchTime,
<<<<<<< HEAD
				Status:           func() string { if taskSeed.ReportedQty > 0 { return "reported" }; return "pending" }(),
			}
			if err := ctx.db.Create(&record).Error; err != nil {
=======
				Status:           defaultString(taskSeed.ReportStatus, "pending"),
			}
			if taskSeed.ReportedQty > 0 {
				dispatch.Status = "reported"
			}
			if err := ctx.db.Create(&dispatch).Error; err != nil {
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
				return err
			}
		}

<<<<<<< HEAD
		if taskSeed.DispatchNo != "" && task.ReportedQuantity > 0 {
			qualifiedQty := task.ReportedQuantity
			unqualifiedQty := 0
			if task.DispatchStatus == "done" && task.ReportedQuantity > 80 {
				unqualifiedQty = 3
				qualifiedQty = task.ReportedQuantity - unqualifiedQty
			}
			report := models.WorkReport{
				DispatchID:       task.TaskID,
				DispatchNo:       taskSeed.DispatchNo,
				ReportQty:        task.ReportedQuantity,
				QualifiedQty:     qualifiedQty,
				DefectiveQty:     unqualifiedQty,
=======
		if taskSeed.DispatchNo != "" && taskSeed.ReportedQty > 0 {
			qualifiedQty := taskSeed.ReportedQty
			unqualifiedQty := 0
			if task.DispatchStatus == "done" && taskSeed.ReportedQty > 80 {
				unqualifiedQty = 3
				qualifiedQty = taskSeed.ReportedQty - unqualifiedQty
			}
			report := models.WorkReport{
				DispatchID:   task.TaskID,
				DispatchNo:   taskSeed.DispatchNo,
				ReportQty:    taskSeed.ReportedQty,
				QualifiedQty: qualifiedQty,
				DefectiveQty: unqualifiedQty,
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
				DefectiveReasons: defaultString(func() string {
					if unqualifiedQty > 0 {
						return "边崩"
					}
					return ""
				}(), ""),
				QualifiedRate: func() float64 {
<<<<<<< HEAD
					if task.ReportedQuantity == 0 {
						return 100
					}
					return float64(qualifiedQty) * 100 / float64(task.ReportedQuantity)
=======
					if taskSeed.ReportedQty == 0 {
						return 100
					}
					return float64(qualifiedQty) * 100 / float64(taskSeed.ReportedQty)
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
				}(),
				Remark: "演示报工记录",
			}
			if err := ctx.db.Create(&report).Error; err != nil {
				return err
			}
		}

		if taskSeed.DispatchNo != "" && (task.DispatchStatus == "done" || task.DispatchStatus == "in_progress") {
			inspectionResult := "qualified"
			qualifiedQty := task.InboundQty
			unqualifiedQty := 0
			if task.InboundQty > 0 && task.InboundQty < task.TargetQuantity {
				inspectionResult = "partially_qualified"
				unqualifiedQty = 2
				qualifiedQty = maxInt(task.InboundQty-unqualifiedQty, 0)
			}
			entry := models.InspectionEntry{
				DispatchNo:       taskSeed.DispatchNo,
				OrderNo:          seed.ProductionNo,
				ProductName:      product.Name,
				Specification:    product.Spec,
				DispatchQuantity: task.TargetQuantity,
				TeamName:         employee.Team.Name,
				OperatorName:     employee.Name,
				Result:           inspectionResult,
				QualifiedQty:     qualifiedQty,
				UnqualifiedQty:   unqualifiedQty,
				ProcessParams:    task.ProcessParams,
				Remark:           "演示检验记录",
				InspectionDate:   task.TaskDate.Add(10 * time.Hour),
			}
			if err := ctx.db.Create(&entry).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func seedStockTransactions(ctx *appContext) error {
	orderCompleted := "MO-20260514-003"
	orderPartial := "MO-20260514-001"
	productCompleted := ctx.products["wafer_c"]
	productPartial := ctx.products["wafer_a"]

	stockInRows := []models.ProductStockIn{
		{
			StockInDate:       mustDay("2026-05-13"),
			StockInNo:         "RKCP20260513001",
			ProductionNo:      orderCompleted,
			PurchaseOrderNo:   "PO-EAS-20260514",
			CustomerCode:      ctx.customers["easton"].Code,
			ProductID:         productCompleted.ID,
			ProductCode:       productCompleted.Code,
			MaterialName:      productCompleted.Name,
			ProductType:       productCompleted.ProductType,
			Specification:     productCompleted.Spec,
			Unit:              "PCS",
			StockInQuantity:   260,
			TotalQuantity:     260,
			WarehouseLocation: "成品库-A1",
			Remark:            "完工整单入库",
			OperatorName:      ctx.employees["warehouse_sun"].Name,
			MinStock:          30,
			Price:             29.8,
		},
		{
			StockInDate:       mustDay("2026-05-14"),
			StockInNo:         "RKCP20260514001",
			ProductionNo:      orderPartial,
			PurchaseOrderNo:   "PO-AUR-20260514",
			CustomerCode:      ctx.customers["aurora"].Code,
			ProductID:         productPartial.ID,
			ProductCode:       productPartial.Code,
			MaterialName:      productPartial.Name,
			ProductType:       productPartial.ProductType,
			Specification:     productPartial.Spec,
			Unit:              "PCS",
			StockInQuantity:   120,
			TotalQuantity:     120,
			WarehouseLocation: "成品库-B2",
			Remark:            "首批入库",
			OperatorName:      ctx.employees["warehouse_qian"].Name,
			MinStock:          20,
			Price:             18.6,
		},
	}

	for _, row := range stockInRows {
		item := row
		if err := ctx.db.Create(&item).Error; err != nil {
			return err
		}
	}

	var partialInbound models.ProductStockIn
	if err := ctx.db.Where("stock_in_no = ?", "RKCP20260514001").First(&partialInbound).Error; err != nil {
		return err
	}

	outDate := mustDay("2026-05-14")
	out := models.ProductStockOut{
		StockOutNo:      "CKCP20260514001",
		StockInID:       partialInbound.StockInID,
		ProductionNo:    orderPartial,
		StockInNo:       partialInbound.StockInNo,
		PurchaseOrderNo: partialInbound.PurchaseOrderNo,
		CustomerCode:    partialInbound.CustomerCode,
		ProductID:       partialInbound.ProductID,
		ProductCode:     partialInbound.ProductCode,
		MaterialCode:    partialInbound.ProductCode,
		MaterialName:    partialInbound.MaterialName,
		ProductType:     partialInbound.ProductType,
		Specification:   partialInbound.Specification,
		Unit:            "PCS",
		StockQuantity:   120,
		OutQuantity:     40,
		Customer:        ctx.customers["aurora"].Name,
		Price:           18.6,
		OutDate:         outDate,
		OutStatus:       "completed",
		Remark:          "演示出库",
	}
	if err := ctx.db.Create(&out).Error; err != nil {
		return err
	}

	return nil
}

func seedSalesStatements(ctx *appContext) error {
	rows := []models.SalesStatementItem{
		{
			CustomerName:    ctx.customers["easton"].Name,
			DeliveryNo:      "SH-20260514-001",
			DeliveryDate:    mustDay("2026-05-14"),
			PurchaseOrderNo: "PO-EAS-20260514",
			ProductName:     ctx.products["wafer_c"].Name,
			Specification:   ctx.products["wafer_c"].Spec,
			Unit:            "PCS",
			Quantity:        200,
			Price:           29.8,
			Amount:          5960,
		},
		{
			CustomerName:    ctx.customers["aurora"].Name,
			DeliveryNo:      "SH-20260514-002",
			DeliveryDate:    mustDay("2026-05-14"),
			PurchaseOrderNo: "PO-AUR-20260514",
			ProductName:     ctx.products["wafer_a"].Name,
			Specification:   ctx.products["wafer_a"].Spec,
			Unit:            "PCS",
			Quantity:        40,
			Price:           18.6,
			Amount:          744,
		},
	}
	for _, row := range rows {
		if err := ctx.db.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func selectUnitPrice(customerKey, productKey string) float64 {
	priceMap := map[string]float64{
		"aurora:wafer_a": 18.6,
		"aurora:wafer_b": 21.4,
		"aurora:wafer_c": 28.5,
		"nova:wafer_a":   17.9,
		"nova:wafer_b":   20.8,
		"nova:wafer_c":   27.2,
		"easton:wafer_a": 19.1,
		"easton:wafer_b": 22.0,
		"easton:wafer_c": 29.8,
	}
	return priceMap[customerKey+":"+productKey]
}

func mustDay(text string) time.Time {
	value, err := time.ParseInLocation("2006-01-02", text, time.Local)
	if err != nil {
		panic(err)
	}
	return value
}

func timePtr(value time.Time) *time.Time {
	return &value
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func sortKeys[K ~string, V any](items map[K]V) []K {
	keys := make([]K, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

func ensureNotFound(err error) bool {
	return err != nil && errors.Is(err, gorm.ErrRecordNotFound)
}
