package service

import (
	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ProductionOrderService struct {
	repo            *repository.ProductionOrderRepository
	inspectionRepo  *repository.InspectionEntryRepository
	taskRepo        *repository.ProcessTaskRepository
	stockOutRepo    *repository.ProductStockOutRepository
	customerService *CustomerService
	productService  *ProductService
}

func NewProductionOrderService(
	repo *repository.ProductionOrderRepository,
	inspectionRepo *repository.InspectionEntryRepository,
	taskRepo *repository.ProcessTaskRepository,
	stockOutRepo *repository.ProductStockOutRepository,
	customerService *CustomerService,
	productService *ProductService,
) *ProductionOrderService {
	return &ProductionOrderService{
		repo:            repo,
		inspectionRepo:  inspectionRepo,
		taskRepo:        taskRepo,
		stockOutRepo:    stockOutRepo,
		customerService: customerService,
		productService:  productService,
	}
}

type CreateProductionOrderInput struct {
	OrderNo            string                       `json:"order_no" binding:"required"`
	ProductionNo       string                       `json:"production_no" binding:"required"`
	CustomerID         int                          `json:"customer_id"`
	CustomerName       string                       `json:"customer_name"`
	CustomerOrderNo    string                       `json:"customer_order_no"`
	CustomerMaterialNo string                       `json:"customer_material_no"`
	ProductID          int                          `json:"product_id"`
	ProductName        string                       `json:"product_name" binding:"required"`
	Specification      string                       `json:"specification"`
	QualityRequirement string                       `json:"quality_requirement"`
	Quantity           int                          `json:"quantity" binding:"required,min=1"`
	PlanQuantity       int                          `json:"plan_quantity"`
	Price              float64                      `json:"price"`
	YieldRate          float64                      `json:"yield_rate"`
	StartDate          time.Time                    `json:"start_date"`
	DeliveryDate       time.Time                    `json:"delivery_date" binding:"required"`
	ProductionPlanDate time.Time                    `json:"production_plan_date"`
	BatchDates         []CreateProductionBatchInput `json:"batch_dates"`
	ProductType        string                       `json:"product_type" binding:"required"`
	ProcessID          int                          `json:"process_id"`
	Remark             string                       `json:"remark"`
}

type CreateProductionBatchInput struct {
	BatchNo   int       `json:"batch_no" binding:"required"`
	BatchDate time.Time `json:"batch_date"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

type UpdateProductionOrderInput struct {
	OrderNo            string                       `json:"order_no"`
	ProductionNo       string                       `json:"production_no"`
	CustomerID         int                          `json:"customer_id"`
	CustomerName       string                       `json:"customer_name"`
	CustomerOrderNo    string                       `json:"customer_order_no"`
	CustomerMaterialNo string                       `json:"customer_material_no"`
	ProductID          int                          `json:"product_id"`
	ProductName        string                       `json:"product_name"`
	Specification      string                       `json:"specification"`
	QualityRequirement string                       `json:"quality_requirement"`
	Quantity           int                          `json:"quantity"`
	PlanQuantity       int                          `json:"plan_quantity"`
	Price              float64                      `json:"price"`
	YieldRate          float64                      `json:"yield_rate"`
	StartDate          time.Time                    `json:"start_date"`
	DeliveryDate       time.Time                    `json:"delivery_date"`
	ProductionPlanDate time.Time                    `json:"production_plan_date"`
	BatchDates         []CreateProductionBatchInput `json:"batch_dates"`
	ProductType        string                       `json:"product_type"`
	ProcessID          int                          `json:"process_id"`
	ProcessCode        string                       `json:"process_code"`
	OrderStatus        string                       `json:"order_status"`
	Remark             string                       `json:"remark"`
}

type OrderListQuery struct {
	Page             int      `form:"page"`
	PageSize         int      `form:"page_size"`
	OrderNo          string   `form:"order_no"`
	ProductionNo     string   `form:"production_no"`
	CustomerName     string   `form:"customer_name"`
	ProductName      string   `form:"product_name"`
	Status           string   `form:"status"`
	Statuses         []string `form:"statuses"`
	ExcludeScheduled bool     `form:"exclude_scheduled"`
	StartDate        string   `form:"start_date"`
	EndDate          string   `form:"end_date"`
}

type OrderQuery struct {
	StartDate    string `form:"start_date"`
	EndDate      string `form:"end_date"`
	CustomerName string `form:"customer_name"`
	ProductionNo string `form:"production_no"`
}

type PendingShipmentItem struct {
	DeliveryDate         string  `json:"deliveryDate"`
	CustomerName         string  `json:"customerName"`
	ProductionOrderNo    string  `json:"productionOrderNo"`
	ContractNo           string  `json:"contractNo"`
	CustomerContractNo   string  `json:"customerContractNo"`
	CustomerMaterialCode string  `json:"customerMaterialCode"`
	ProductName          string  `json:"productName"`
	ProductSpec          string  `json:"productSpec"`
	Unit                 string  `json:"unit"`
	Quantity             int     `json:"quantity"`
	UnitPrice            float64 `json:"unitPrice"`
	Amount               float64 `json:"amount"`
}

type PendingShipmentResult struct {
	OverdueList      []PendingShipmentItem `json:"overdueList"`
	TodayList        []PendingShipmentItem `json:"todayList"`
	TodayShippedList []PendingShipmentItem `json:"todayShippedList"`
}

type ProductionDashboardQuery struct {
	SalesStartDate  string `form:"salesStartDate"`
	SalesEndDate    string `form:"salesEndDate"`
	PurchaseOrderNo string `form:"purchaseOrderNo"`
	ProductSpec     string `form:"productSpec"`
	PendingQty      string `form:"pendingQty"`
	ProdStartDate   string `form:"prodStartDate"`
	ProdEndDate     string `form:"prodEndDate"`
	Process         string `form:"process"`
	ProcessTypes    string `form:"processTypes"`
}

type SalesOrderQueryItem struct {
	CustomerName       string  `json:"customerName"`
	ProductionOrderNo  string  `json:"productionOrderNo"`
	PurchaseOrderNo    string  `json:"purchaseOrderNo"`
	CustomerMaterialNo string  `json:"customerMaterialNo"`
	ProductName        string  `json:"productName"`
	ProductSpec        string  `json:"productSpec"`
	OrderQuantity      int     `json:"orderQuantity"`
	Price              float64 `json:"price"`
	DeliveredQty       int     `json:"deliveredQty"`
	PendingQty         int     `json:"pendingQty"`
}

type ProductionQueryItem struct {
	Date              string `json:"date"`
	ProductionOrderNo string `json:"productionOrderNo"`
	PurchaseOrderNo   string `json:"purchaseOrderNo"`
	ProductInfo       string `json:"productInfo"`
	Process           string `json:"process"`
	InputQty          int    `json:"inputQty"`
	QualifiedQty      int    `json:"qualifiedQty"`
	PassRate          string `json:"passRate"`
	Defects           string `json:"defects"`
	Inspector         string `json:"inspector"`
}

type ProductionDashboardResult struct {
	SalesData []SalesOrderQueryItem `json:"salesData"`
	ProdData  []ProductionQueryItem `json:"prodData"`
}

type ProgressBoardItem struct {
	OrderNo        string   `json:"order_no"`
	ProcessName    string   `json:"process_name"`
	PlanQty        int      `json:"plan_qty"`
	DispatchedQty  int      `json:"dispatched_qty"`
	InboundQty     int      `json:"inbound_qty"`
	ReportQty      int      `json:"report_qty"`
	QualifiedQty   int      `json:"qualified_qty"`
	QualifiedRate  float64  `json:"qualified_rate"`
	CompletionRate float64  `json:"completion_rate"`
	ExceptionTags  []string `json:"exception_tags"`
}

type DispatchPlanTaskInfo struct {
	TaskID         int    `json:"task_id"`
	Quantity       int    `json:"quantity"`
	DispatchStatus string `json:"dispatch_status"`
	Shift          string `json:"shift"`
	MachineName    string `json:"machine_name"`
}

type DispatchPlanResult struct {
	ProductionNo string                            `json:"production_no"`
	ProductName  string                            `json:"product_name"`
	ProcessName  string                            `json:"process_name"`
	Delayed      int                               `json:"delayed"`
	Dates        map[string]int                    `json:"dates"`
	DateTasks    map[string][]DispatchPlanTaskInfo `json:"date_tasks"`
}

type ProductionOrderTraceResult struct {
	Order            *models.ProductionOrder          `json:"order"`
	Tasks            []models.ProcessTask             `json:"tasks"`
	DispatchRecords  []models.DispatchRecord          `json:"dispatch_records"`
	WorkReports      []models.WorkReport              `json:"work_reports"`
	WipInventories   []models.WipInventory            `json:"wip_inventories"`
	WipOutbounds     []models.WipOutbound             `json:"wip_outbounds"`
	WipInbounds      []models.WipInbound              `json:"wip_inbounds"`
	WipTraces        []models.WipTrace                `json:"wip_traces"`
	RemainingActions []models.DispatchRemainingAction `json:"remaining_actions"`
}

func (s *ProductionOrderService) GetAllOrders() ([]models.ProductionOrder, error) {
	return s.repo.FindAll()
}

func (s *ProductionOrderService) ListOrders(query OrderListQuery) ([]models.ProductionOrder, int64, error) {
	var startDate *time.Time
	var endDate *time.Time
	if strings.TrimSpace(query.StartDate) != "" {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(query.StartDate)); err == nil {
			start := startOfDay(t)
			startDate = &start
		}
	}
	if strings.TrimSpace(query.EndDate) != "" {
		if t, err := time.Parse("2006-01-02", strings.TrimSpace(query.EndDate)); err == nil {
			end := endOfDay(t)
			endDate = &end
		}
	}

	return s.repo.List(repository.ProductionOrderListOptions{
		Page:             query.Page,
		PageSize:         query.PageSize,
		OrderNo:          query.OrderNo,
		ProductionNo:     query.ProductionNo,
		CustomerName:     query.CustomerName,
		ProductName:      query.ProductName,
		Status:           query.Status,
		Statuses:         query.Statuses,
		ExcludeScheduled: query.ExcludeScheduled,
		StartDate:        startDate,
		EndDate:          endDate,
	})
}

func (s *ProductionOrderService) GetOrderByID(id uint) (*models.ProductionOrder, error) {
	return s.repo.FindByID(id)
}

func (s *ProductionOrderService) GetOrderByOrderNo(orderNo string) (*models.ProductionOrder, error) {
	return s.repo.FindByOrderNo(orderNo)
}

func (s *ProductionOrderService) GetOrderByProductionNo(productionNo string) (*models.ProductionOrder, error) {
	return s.repo.FindByProductionNo(productionNo)
}

func (s *ProductionOrderService) CreateOrder(input CreateProductionOrderInput) (*models.ProductionOrder, error) {
	customer, err := s.resolveCustomer(input.CustomerID, input.CustomerName)
	if err != nil {
		return nil, err
	}
	product, err := s.resolveProduct(input.ProductID, input.ProductName, input.Specification, input.ProductType)
	if err != nil {
		return nil, err
	}

	productName := pickFirstNonEmpty(input.ProductName, product.ProductName)
	specification := pickFirstNonEmpty(input.Specification, product.Specification)
	productType := pickFirstNonEmpty(input.ProductType, product.ProductType)
	processID := s.resolveProcessCatalogID(input.ProcessID, product)
	productionPlanDate := input.ProductionPlanDate
	if productionPlanDate.IsZero() {
		productionPlanDate = input.DeliveryDate
	}
	planQuantity := input.PlanQuantity
	if planQuantity <= 0 {
		planQuantity = input.Quantity
	}

	order := &models.ProductionOrder{
		OrderNo:            input.OrderNo,
		ProductionNo:       input.ProductionNo,
		EntryTime:          time.Now(),
		StartDate:          optionalTime(input.StartDate),
		CustomerID:         customer.CustomerID,
		CustomerName:       customer.CustomerName,
		CustomerOrderNo:    strings.TrimSpace(input.CustomerOrderNo),
		CustomerMaterialNo: strings.TrimSpace(input.CustomerMaterialNo),
		Customer:           customer,
		ProductID:          product.ProductID,
		Product:            product,
		ProductName:        productName,
		Specification:      specification,
		QualityRequirement: strings.TrimSpace(input.QualityRequirement),
		Quantity:           input.Quantity,
		PlanQuantity:       planQuantity,
		Price:              input.Price,
		YieldRate:          input.YieldRate,
		DeliveryDate:       input.DeliveryDate,
		ProductionPlanDate: optionalTime(productionPlanDate),
		ProductType:        productType,
		ProcessID:          processID,
		OrderStatus:        "pending",
		CompletedQuantity:  0,
		Remark:             input.Remark,
		BatchDates:         make([]models.ProductionBatch, 0, len(input.BatchDates)),
	}

	for _, batch := range input.BatchDates {
		order.BatchDates = append(order.BatchDates, models.ProductionBatch{
			BatchNo:   batch.BatchNo,
			BatchDate: batch.BatchDate,
			Quantity:  batch.Quantity,
		})
	}

	err = s.repo.CreateWithBatches(order)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *ProductionOrderService) UpdateOrder(id uint, input UpdateProductionOrderInput) (*models.ProductionOrder, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.OrderNo != "" {
		order.OrderNo = input.OrderNo
	}
	if input.ProductionNo != "" {
		order.ProductionNo = input.ProductionNo
	}
	if input.CustomerID > 0 {
		customer, resolveErr := s.resolveCustomer(input.CustomerID, input.CustomerName)
		if resolveErr != nil {
			return nil, resolveErr
		}
		order.CustomerID = customer.CustomerID
		order.CustomerName = customer.CustomerName
		order.Customer = customer
	} else if strings.TrimSpace(input.CustomerName) != "" {
		customer, resolveErr := s.resolveCustomer(0, input.CustomerName)
		if resolveErr != nil {
			return nil, resolveErr
		}
		order.CustomerID = customer.CustomerID
		order.CustomerName = customer.CustomerName
		order.Customer = customer
	}
	if strings.TrimSpace(input.CustomerOrderNo) != "" {
		order.CustomerOrderNo = strings.TrimSpace(input.CustomerOrderNo)
	}
	if strings.TrimSpace(input.CustomerMaterialNo) != "" {
		order.CustomerMaterialNo = strings.TrimSpace(input.CustomerMaterialNo)
	}
	if input.ProductID > 0 || strings.TrimSpace(input.ProductName) != "" {
		product, resolveErr := s.resolveProduct(
			input.ProductID,
			pickFirstNonEmpty(input.ProductName, order.ProductName),
			pickFirstNonEmpty(input.Specification, order.Specification),
			pickFirstNonEmpty(input.ProductType, order.ProductType),
		)
		if resolveErr != nil {
			return nil, resolveErr
		}
		order.ProductID = product.ProductID
		order.Product = product
		order.ProductName = pickFirstNonEmpty(input.ProductName, product.ProductName)
		order.Specification = pickFirstNonEmpty(input.Specification, product.Specification)
		if input.ProcessID <= 0 {
			order.ProcessID = s.resolveProcessCatalogID(order.ProcessID, product)
		}
	}
	if input.ProductName != "" && strings.TrimSpace(order.ProductName) == "" {
		order.ProductName = input.ProductName
	}
	if input.Specification != "" && strings.TrimSpace(order.Specification) == "" {
		order.Specification = input.Specification
	}
	if strings.TrimSpace(input.QualityRequirement) != "" {
		order.QualityRequirement = strings.TrimSpace(input.QualityRequirement)
	}
	if input.Quantity > 0 {
		order.Quantity = input.Quantity
	}
	if input.PlanQuantity > 0 {
		order.PlanQuantity = input.PlanQuantity
	}
	if input.Price >= 0 {
		order.Price = input.Price
	}
	if input.YieldRate > 0 {
		order.YieldRate = input.YieldRate
	}
	if !input.StartDate.IsZero() {
		order.StartDate = optionalTime(input.StartDate)
	}
	if !input.DeliveryDate.IsZero() {
		order.DeliveryDate = input.DeliveryDate
	}
	if !input.ProductionPlanDate.IsZero() {
		order.ProductionPlanDate = optionalTime(input.ProductionPlanDate)
	}
	if input.ProductType != "" {
		order.ProductType = input.ProductType
	}
	if input.ProcessID > 0 {
		order.ProcessID = input.ProcessID
	} else if strings.TrimSpace(input.ProcessCode) != "" {
		// 如果提供了工艺编码，尝试解析为工艺 ID
		var catalog models.ProcessCatalog
		if err := global.DB.Select("catalog_id").Where("process_code = ?", strings.TrimSpace(input.ProcessCode)).First(&catalog).Error; err == nil {
			order.ProcessID = catalog.CatalogID
			// 清除预加载的关联，强制 GORM 在保存后或下次查询时重新加载
			order.ProcessCatalog = nil
		}
	}
	if input.Remark != "" {
		order.Remark = input.Remark
	}
	if input.OrderStatus != "" {
		order.OrderStatus = input.OrderStatus
	}

	if len(input.BatchDates) > 0 {
		order.BatchDates = make([]models.ProductionBatch, len(input.BatchDates))
		for i, batch := range input.BatchDates {
			order.BatchDates[i] = models.ProductionBatch{
				BatchNo:   batch.BatchNo,
				BatchDate: batch.BatchDate,
				Quantity:  batch.Quantity,
			}
		}
		// 如果有批次更新，先通过 repo 更新以处理关联
		if err := s.repo.Update(order); err != nil {
			return nil, err
		}
	}

	// 使用 Updates 进行部分更新，确保 process_id 被保存
	updateData := map[string]interface{}{
		"customer_id":          order.CustomerID,
		"customer_name":        order.CustomerName,
		"customer_order_no":    order.CustomerOrderNo,
		"customer_material_no": order.CustomerMaterialNo,
		"product_id":           order.ProductID,
		"product_name":         order.ProductName,
		"specification":        order.Specification,
		"quality_requirement":  order.QualityRequirement,
		"quantity":             order.Quantity,
		"plan_quantity":        order.PlanQuantity,
		"price":                order.Price,
		"yield_rate":           order.YieldRate,
		"start_date":           order.StartDate,
		"delivery_date":        order.DeliveryDate,
		"production_plan_date": order.ProductionPlanDate,
		"product_type":         order.ProductType,
		"process_id":           order.ProcessID,
		"order_status":         order.OrderStatus,
		"remark":               order.Remark,
	}

	if err := global.DB.Model(order).Updates(updateData).Error; err != nil {
		return nil, err
	}

	// 重新加载完整信息返回
	return s.repo.FindByID(uint(order.OrderID))
}

func (s *ProductionOrderService) resolveProduct(productID int, productName, specification, productType string) (*models.Product, error) {
	if s.productService == nil {
		return &models.Product{
			ProductID:     productID,
			ProductName:   strings.TrimSpace(productName),
			Specification: strings.TrimSpace(specification),
			ProductType:   strings.TrimSpace(productType),
		}, nil
	}
	return s.productService.ResolveProductReference(productID, productName, specification, productType)
}

func (s *ProductionOrderService) resolveProcessCatalogID(current int, product *models.Product) int {
	if current > 0 {
		return current
	}
	if product == nil || global.DB == nil {
		return current
	}
	processCode := strings.TrimSpace(product.DefaultProcessCode)
	if processCode == "" {
		return current
	}

	var catalog models.ProcessCatalog
	if err := global.DB.Select("catalog_id").Where("process_code = ?", processCode).First(&catalog).Error; err != nil {
		return current
	}
	return catalog.CatalogID
}

func (s *ProductionOrderService) UpdateProductionPlanDate(id uint, planDate time.Time) (*models.ProductionOrder, error) {
	if planDate.IsZero() {
		return nil, fmt.Errorf("production plan date is required")
	}
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	order.ProductionPlanDate = optionalTime(planDate)
	if err := global.DB.Model(order).Update("production_plan_date", order.ProductionPlanDate).Error; err != nil {
		return nil, err
	}
	return s.repo.FindByID(id)
}

func (s *ProductionOrderService) DeleteOrder(id uint) error {
	return s.repo.Delete(id)
}

func (s *ProductionOrderService) GetUncompletedOrders() ([]models.ProductionOrder, error) {
	return s.repo.ListUncompleted()
}

func (s *ProductionOrderService) QueryOrders(query OrderQuery) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	var err error

	if query.StartDate != "" && query.EndDate != "" {
		startDate, _ := time.Parse("2006-01-02", query.StartDate)
		endDate, _ := time.Parse("2006-01-02", query.EndDate)
		endDate = endDate.Add(24 * time.Hour)
		orders, err = s.repo.ListByDateRange(startDate, endDate)
	} else if query.ProductionNo != "" {
		orders, err = s.repo.ListByProductionNo(query.ProductionNo)
	} else {
		orders, err = s.repo.FindAll()
	}

	if err != nil {
		return nil, err
	}

	if query.CustomerName != "" {
		filtered := make([]models.ProductionOrder, 0)
		for _, order := range orders {
			if safeProductionOrderCustomerName(&order) == query.CustomerName {
				filtered = append(filtered, order)
			}
		}
		orders = filtered
	}

	return orders, nil
}

func (s *ProductionOrderService) CompleteOrder(id uint) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if order.OrderStatus == "completed" {
		return fmt.Errorf("order already completed")
	}

	return s.repo.UpdateStatus(id, "completed")
}

func (s *ProductionOrderService) ForceCompleteOrder(id uint) (*models.ProductionOrder, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	err = global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProductionOrder{}).
			Where("order_id = ?", id).
			Updates(map[string]interface{}{
				"completed_quantity": order.Quantity,
				"order_status":       "completed",
			}).Error; err != nil {
			return err
		}

		return tx.Model(&models.ProcessTask{}).
			Where("production_order_no = ?", order.ProductionNo).
			Where("dispatch_status IN ?", []string{"unplanned", "pending", "material_missing", "in_progress", "partial"}).
			Updates(map[string]interface{}{
				"dispatch_status": "done",
				"report_status":   "done",
			}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.repo.FindByID(id)
}

func (s *ProductionOrderService) GetOrderTrace(id uint) (*ProductionOrderTraceResult, error) {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	var tasks []models.ProcessTask
	if err := global.DB.Where("production_order_no = ?", order.ProductionNo).Order("sequence ASC, task_id ASC").Find(&tasks).Error; err != nil {
		return nil, err
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var dispatchRecords []models.DispatchRecord
	if len(taskIDs) > 0 {
		if err := global.DB.Where("task_id IN ?", taskIDs).Order("dispatch_time ASC, record_id ASC").Find(&dispatchRecords).Error; err != nil {
			return nil, err
		}
	}

	dispatchNos := make([]string, 0, len(dispatchRecords))
	for _, record := range dispatchRecords {
		if strings.TrimSpace(record.DispatchNo) != "" {
			dispatchNos = append(dispatchNos, record.DispatchNo)
		}
	}

	var workReports []models.WorkReport
	if len(dispatchNos) > 0 {
		if err := global.DB.Where("dispatch_no IN ?", dispatchNos).Order("created_at ASC, report_id ASC").Find(&workReports).Error; err != nil {
			return nil, err
		}
	}

	var wipInventories []models.WipInventory
	if err := global.DB.Where("production_order_no = ?", order.ProductionNo).Order("last_operate_at DESC, id DESC").Find(&wipInventories).Error; err != nil {
		return nil, err
	}

	var wipOutbounds []models.WipOutbound
	if err := global.DB.Where("production_order_no = ?", order.ProductionNo).Order("outbound_date DESC, id DESC").Find(&wipOutbounds).Error; err != nil {
		return nil, err
	}

	var wipInbounds []models.WipInbound
	if err := global.DB.Where("production_order_no = ?", order.ProductionNo).Order("inbound_date DESC, id DESC").Find(&wipInbounds).Error; err != nil {
		return nil, err
	}

	var wipTraces []models.WipTrace
	if err := global.DB.Where("production_order_no = ?", order.ProductionNo).Order("operate_at DESC, id DESC").Find(&wipTraces).Error; err != nil {
		return nil, err
	}

	var remainingActions []models.DispatchRemainingAction
	if len(taskIDs) > 0 {
		if err := global.DB.Where("task_id IN ?", taskIDs).Order("action_at DESC, action_id DESC").Find(&remainingActions).Error; err != nil {
			return nil, err
		}
	}

	return &ProductionOrderTraceResult{
		Order:            order,
		Tasks:            tasks,
		DispatchRecords:  dispatchRecords,
		WorkReports:      workReports,
		WipInventories:   wipInventories,
		WipOutbounds:     wipOutbounds,
		WipInbounds:      wipInbounds,
		WipTraces:        wipTraces,
		RemainingActions: remainingActions,
	}, nil
}

func (s *ProductionOrderService) UpdateCompletedQuantity(id uint, quantity int) error {
	order, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if quantity > order.Quantity {
		return fmt.Errorf("completed quantity cannot exceed order quantity")
	}

	err = s.repo.UpdateCompletedQuantity(id, quantity)
	if err != nil {
		return err
	}

	if quantity == order.Quantity {
		return s.repo.UpdateStatus(id, "completed")
	}

	return nil
}

func (s *ProductionOrderService) GetPendingShipment(dateText string) (*PendingShipmentResult, error) {
	orders, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	baseDate := time.Now()
	if strings.TrimSpace(dateText) != "" {
		if parsed, parseErr := time.Parse("2006-01-02", strings.TrimSpace(dateText)); parseErr == nil {
			baseDate = parsed
		}
	}

	result := &PendingShipmentResult{
		OverdueList:      make([]PendingShipmentItem, 0),
		TodayList:        make([]PendingShipmentItem, 0),
		TodayShippedList: make([]PendingShipmentItem, 0),
	}

	for _, order := range orders {
		customerContractNo := ""
		if order.Customer != nil {
			customerContractNo = order.CustomerOrderNo
		}
		if customerContractNo == "" {
			customerContractNo = order.OrderNo
		}
		customerMaterialCode := ""
		unit := ""
		if order.Product != nil {
			customerMaterialCode = order.Product.ProductCode
			unit = order.Product.Unit
		}
		item := PendingShipmentItem{
			DeliveryDate:         order.DeliveryDate.Format("2006-01-02"),
			CustomerName:         safeProductionOrderCustomerName(&order),
			ProductionOrderNo:    order.ProductionNo,
			ContractNo:           order.OrderNo,
			CustomerContractNo:   customerContractNo,
			CustomerMaterialCode: customerMaterialCode,
			ProductName:          order.ProductName,
			ProductSpec:          order.Specification,
			Unit:                 unit,
			Quantity:             order.Quantity,
			UnitPrice:            order.Price,
			Amount:               order.Price * float64(order.Quantity),
		}

		if isSameDay(order.DeliveryDate, baseDate) {
			if order.OrderStatus == "shipped" {
				result.TodayShippedList = append(result.TodayShippedList, item)
			} else {
				result.TodayList = append(result.TodayList, item)
			}
		}

		if order.OrderStatus != "shipped" {
			result.OverdueList = append(result.OverdueList, item)
		}
	}

	return result, nil
}

func (s *ProductionOrderService) resolveCustomer(customerID int, customerName string) (*models.Customer, error) {
	name := strings.TrimSpace(customerName)
	if customerID > 0 && s.customerService != nil {
		customer, err := s.customerService.GetCustomerByID(uint(customerID))
		if err == nil {
			return customer, nil
		}
		if name == "" {
			return nil, fmt.Errorf("customer not found")
		}
	}

	if name == "" {
		return nil, fmt.Errorf("customer is required")
	}

	if s.customerService == nil {
		return nil, fmt.Errorf("customer service unavailable")
	}

	customer, err := s.customerService.GetCustomerByName(name)
	if err == nil {
		return customer, nil
	}

	customer, err = s.customerService.CreateCustomer(CreateCustomerInput{
		CustomerName: name,
		Source:       "production_order",
	})
	if err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *ProductionOrderService) MarkShipped(productionNo string) error {
	productionNo = strings.TrimSpace(productionNo)
	if productionNo == "" {
		return fmt.Errorf("productionOrderNo is required")
	}

	order, err := s.repo.FindByProductionNo(productionNo)
	if err != nil {
		return err
	}

	if s.stockOutRepo == nil {
		return fmt.Errorf("product stock out repository is not configured")
	}
	completedOutQty, err := s.stockOutRepo.SumCompletedOutQuantityByProductionNo(productionNo)
	if err != nil {
		return err
	}
	if completedOutQty < order.Quantity {
		return fmt.Errorf("已完成出库数量不足，订单数量%d，已完成出库数量%d", order.Quantity, completedOutQty)
	}

	updates := map[string]interface{}{
		"order_status":       "shipped",
		"completed_quantity": order.Quantity,
	}
	return s.repo.UpdateByProductionNo(productionNo, updates)
}

func (s *ProductionOrderService) GetDashboard(query ProductionDashboardQuery) (*ProductionDashboardResult, error) {
	orders, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	minPending, _ := strconv.Atoi(strings.TrimSpace(query.PendingQty))
	salesStart := parseDateOrZero(query.SalesStartDate)
	salesEnd := parseDateOrZero(query.SalesEndDate)
	prodStart := parseDateOrZero(query.ProdStartDate)
	prodEnd := parseDateOrZero(query.ProdEndDate)

	result := &ProductionDashboardResult{
		SalesData: make([]SalesOrderQueryItem, 0),
		ProdData:  make([]ProductionQueryItem, 0),
	}
	prodRowKeys := make(map[string]struct{})

	orderByNo := make(map[string]models.ProductionOrder)
	for _, order := range orders {
		orderByNo[order.OrderNo] = order
		orderByNo[order.ProductionNo] = order

		if !withinDateRange(order.DeliveryDate, salesStart, salesEnd) {
			continue
		}
		if strings.TrimSpace(query.PurchaseOrderNo) != "" && !strings.Contains(order.OrderNo, strings.TrimSpace(query.PurchaseOrderNo)) {
			continue
		}
		if strings.TrimSpace(query.ProductSpec) != "" && !strings.Contains(order.Specification, strings.TrimSpace(query.ProductSpec)) {
			continue
		}

		deliveredQty := order.CompletedQuantity
		if order.OrderStatus == "shipped" && deliveredQty < order.Quantity {
			deliveredQty = order.Quantity
		}
		pendingQty := order.Quantity - deliveredQty
		if pendingQty < 0 {
			pendingQty = 0
		}
		if minPending > 0 && pendingQty < minPending {
			continue
		}

		result.SalesData = append(result.SalesData, SalesOrderQueryItem{
			CustomerName:       safeProductionOrderCustomerName(&order),
			ProductionOrderNo:  order.ProductionNo,
			PurchaseOrderNo:    order.OrderNo,
			CustomerMaterialNo: "",
			ProductName:        order.ProductName,
			ProductSpec:        order.Specification,
			OrderQuantity:      order.Quantity,
			Price:              0,
			DeliveredQty:       deliveredQty,
			PendingQty:         pendingQty,
		})
	}

	if s.inspectionRepo != nil {
		inspections, insErr := s.inspectionRepo.FindAll("", "")
		if insErr != nil {
			return nil, insErr
		}
		acceptedProcess := buildProcessFilter(query.Process, query.ProcessTypes)

		for _, inspection := range inspections {
			if !withinDateRange(inspection.InspectionDate, prodStart, prodEnd) {
				continue
			}

			processName := strings.TrimSpace(inspection.TeamName)
			if processName == "" {
				processName = "检验"
			}

			if len(acceptedProcess) > 0 {
				if _, ok := acceptedProcess[processName]; !ok {
					continue
				}
			}

			order := orderByNo[inspection.OrderNo]
			if strings.TrimSpace(query.PurchaseOrderNo) != "" && !strings.Contains(order.OrderNo, strings.TrimSpace(query.PurchaseOrderNo)) {
				continue
			}
			if strings.TrimSpace(query.ProductSpec) != "" && !strings.Contains(inspection.Specification, strings.TrimSpace(query.ProductSpec)) {
				continue
			}

			passRate := "0.0%"
			if inspection.DispatchQuantity > 0 {
				rate := float64(inspection.QualifiedQty) / float64(inspection.DispatchQuantity) * 100
				passRate = fmt.Sprintf("%.1f%%", rate)
			}

			defects := ""
			if inspection.UnqualifiedQty > 0 {
				defects = inspection.Remark
			}

			result.ProdData = append(result.ProdData, ProductionQueryItem{
				Date:              inspection.InspectionDate.Format("2006-01-02"),
				ProductionOrderNo: order.ProductionNo,
				PurchaseOrderNo:   order.OrderNo,
				ProductInfo:       strings.TrimSpace(inspection.ProductName + " " + inspection.Specification),
				Process:           processName,
				InputQty:          inspection.DispatchQuantity,
				QualifiedQty:      inspection.QualifiedQty,
				PassRate:          passRate,
				Defects:           defects,
				Inspector:         inspection.OperatorName,
			})
			prodRowKeys[buildProductionRowKey(inspection.InspectionDate.Format("2006-01-02"), order.ProductionNo, processName)] = struct{}{}
		}
	}

	if s.taskRepo != nil {
		taskQuery := repository.ProcessTaskListQuery{}
		if !prodStart.IsZero() {
			start := startOfDay(prodStart)
			taskQuery.StartDate = &start
		}
		if !prodEnd.IsZero() {
			end := endOfDay(prodEnd)
			taskQuery.EndDate = &end
		}

		tasks, taskErr := s.taskRepo.List(taskQuery)
		if taskErr != nil {
			return nil, taskErr
		}

		acceptedProcess := buildProcessFilter(query.Process, query.ProcessTypes)
		for _, task := range tasks {
			if task.DispatchStatus == "unplanned" || task.TaskDate.IsZero() {
				continue
			}
			if !withinDateRange(task.TaskDate, prodStart, prodEnd) {
				continue
			}

			order, ok := orderByNo[task.ProductionOrderNo]
			if !ok {
				continue
			}
			if strings.TrimSpace(query.PurchaseOrderNo) != "" && !strings.Contains(order.OrderNo, strings.TrimSpace(query.PurchaseOrderNo)) {
				continue
			}
			if strings.TrimSpace(query.ProductSpec) != "" && !strings.Contains(order.Specification, strings.TrimSpace(query.ProductSpec)) {
				continue
			}

			processName := resolveTaskProcessName(task)
			if len(acceptedProcess) > 0 {
				if _, ok := acceptedProcess[processName]; !ok {
					continue
				}
			}

			dateText := task.TaskDate.Format("2006-01-02")
			rowKey := buildProductionRowKey(dateText, order.ProductionNo, processName)
			if _, exists := prodRowKeys[rowKey]; exists {
				continue
			}

			inputQty := task.TargetQuantity
			qualifiedQty := 0
			passRate := "0.0%"
			inspector := ""
			if task.DispatchStatus == "done" {
				qualifiedQty = inputQty
				if inputQty > 0 {
					passRate = "100.0%"
				}
				// inspector can be aggregated from DispatchRecords if needed
			}

			result.ProdData = append(result.ProdData, ProductionQueryItem{
				Date:              dateText,
				ProductionOrderNo: order.ProductionNo,
				PurchaseOrderNo:   order.OrderNo,
				ProductInfo:       strings.TrimSpace(order.ProductName + " " + order.Specification),
				Process:           processName,
				InputQty:          inputQty,
				QualifiedQty:      qualifiedQty,
				PassRate:          passRate,
				Defects:           "",
				Inspector:         inspector,
			})
			prodRowKeys[rowKey] = struct{}{}
		}
	}

	sort.SliceStable(result.ProdData, func(i, j int) bool {
		if result.ProdData[i].Date != result.ProdData[j].Date {
			return result.ProdData[i].Date < result.ProdData[j].Date
		}
		if result.ProdData[i].ProductionOrderNo != result.ProdData[j].ProductionOrderNo {
			return result.ProdData[i].ProductionOrderNo < result.ProdData[j].ProductionOrderNo
		}
		return result.ProdData[i].Process < result.ProdData[j].Process
	})

	return result, nil
}

func safeCustomerName(c *models.Customer) string {
	if c == nil {
		return ""
	}
	return c.CustomerName
}

func safeProductionOrderCustomerName(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}
	if strings.TrimSpace(order.CustomerName) != "" {
		return strings.TrimSpace(order.CustomerName)
	}
	return safeCustomerName(order.Customer)
}

func parseDateOrZero(value string) time.Time {
	v := strings.TrimSpace(value)
	if v == "" {
		return time.Time{}
	}
	if t, err := time.ParseInLocation("2006-01-02", v, time.Local); err == nil {
		return t
	}
	return time.Time{}
}

func withinDateRange(date, start, end time.Time) bool {
	if !start.IsZero() && date.Before(startOfDay(start)) {
		return false
	}
	if !end.IsZero() && date.After(endOfDay(end)) {
		return false
	}
	return true
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func endOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
}

func isSameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func buildProcessFilter(process, processTypes string) map[string]struct{} {
	filter := make(map[string]struct{})
	p := strings.TrimSpace(process)
	if p != "" && p != "全部" {
		filter[p] = struct{}{}
	}
	if strings.TrimSpace(processTypes) != "" {
		for _, item := range strings.Split(processTypes, ",") {
			v := strings.TrimSpace(item)
			if v != "" {
				filter[v] = struct{}{}
			}
		}
	}
	if len(filter) == 0 {
		return nil
	}
	return filter
}

func resolveTaskProcessName(task models.ProcessTask) string {
	if strings.TrimSpace(task.StepGroup) != "" {
		return strings.TrimSpace(task.StepGroup)
	}
	return strings.TrimSpace(task.StepName)
}

func buildProductionRowKey(date, productionOrderNo, process string) string {
	return fmt.Sprintf("%s|%s|%s", date, productionOrderNo, process)
}

func optionalTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	v := value
	return &v
}

func (s *ProductionOrderService) GetProgressBoard(page, pageSize int, orderNo, processName string) ([]ProgressBoardItem, int64, map[string]interface{}, error) {
	var items []ProgressBoardItem
	var total int64
	summary := map[string]interface{}{
		"totalPlanQty":    0,
		"totalInboundQty": 0,
		"totalReportQty":  0,
		"totalQualQty":    0,
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	taskFilter := global.DB.Table("process_tasks").Where("process_tasks.deleted_at IS NULL")
	if strings.TrimSpace(orderNo) != "" {
		taskFilter = taskFilter.Where("production_order_no LIKE ?", "%"+strings.TrimSpace(orderNo)+"%")
	}
	if strings.TrimSpace(processName) != "" {
		taskFilter = taskFilter.Where("step_name LIKE ?", "%"+strings.TrimSpace(processName)+"%")
	}

	type progressGroup struct {
		ProductionOrderNo string
		StepName          string
		OrderEntryTime    time.Time
		OrderCreatedAt    time.Time
		OrderID           int
		PlanQuantity      int
		DispatchedQty     int
		InboundQty        int
		ReportedQty       int
		QualifiedQty      int
	}

	baseSQL := taskFilter.Select(`
		process_tasks.production_order_no,
		process_tasks.step_name,
		MAX(COALESCE(order_summary.entry_time, process_tasks.created_at)) AS order_entry_time,
		MAX(COALESCE(order_summary.created_at, process_tasks.created_at)) AS order_created_at,
		MAX(COALESCE(order_summary.order_id, 0)) AS order_id,
		MAX(CASE WHEN process_tasks.target_quantity > 0 THEN process_tasks.target_quantity ELSE COALESCE(order_summary.plan_quantity, 0) END) AS plan_quantity,
		COALESCE(SUM(COALESCE(dispatch_summary.dispatched_qty, 0)), 0) AS dispatched_qty,
		MAX(COALESCE(inbound_summary.inbound_qty, process_tasks.inbound_qty, 0)) AS inbound_qty,
		COALESCE(SUM(COALESCE(report_summary.reported_qty, process_tasks.reported_quantity, dispatch_summary.reported_qty, 0)), 0) AS reported_qty,
		COALESCE(SUM(COALESCE(report_summary.qualified_qty, process_tasks.good_quantity, dispatch_summary.good_qty, 0)), 0) AS qualified_qty
	`).Joins(`
		LEFT JOIN (
			SELECT production_no,
				MAX(order_id) AS order_id,
				MAX(entry_time) AS entry_time,
				MAX(created_at) AS created_at,
				MAX(CASE WHEN plan_quantity > 0 THEN plan_quantity ELSE quantity END) AS plan_quantity
			FROM production_orders
			WHERE deleted_at IS NULL
			GROUP BY production_no
		) order_summary ON order_summary.production_no = process_tasks.production_order_no
	`).Joins(`
		LEFT JOIN (
			SELECT task_id,
				SUM(dispatch_quantity) AS dispatched_qty,
				SUM(reported_quantity) AS reported_qty,
				SUM(good_quantity) AS good_qty
			FROM dispatch_records
			WHERE deleted_at IS NULL
			GROUP BY task_id
		) dispatch_summary ON dispatch_summary.task_id = process_tasks.task_id
	`).Joins(`
		LEFT JOIN (
			SELECT production_no, SUM(stock_in_quantity) AS inbound_qty
			FROM product_stock_ins
			WHERE deleted_at IS NULL
			GROUP BY production_no
		) inbound_summary ON inbound_summary.production_no = process_tasks.production_order_no
	`).Joins(`
		LEFT JOIN (
			SELECT dr.task_id, SUM(wr.report_qty) AS reported_qty, SUM(wr.qualified_qty) AS qualified_qty
			FROM work_reports wr
			JOIN dispatch_records dr ON dr.dispatch_no = wr.dispatch_no AND dr.deleted_at IS NULL
			WHERE wr.deleted_at IS NULL
			GROUP BY dr.task_id
		) report_summary ON report_summary.task_id = process_tasks.task_id
	`).Group("process_tasks.production_order_no, process_tasks.step_name")

	countDB := global.DB.Table("(?) AS progress_rows", baseSQL)
	if err := countDB.Count(&total).Error; err != nil {
		return nil, 0, nil, err
	}

	var summaryData struct {
		PlanQuantity int
		InboundQty   int
		ReportedQty  int
		QualifiedQty int
	}
	if err := global.DB.Table("(?) AS progress_rows", baseSQL).
		Select(`
			COALESCE(SUM(plan_quantity), 0) AS plan_quantity,
			COALESCE(SUM(inbound_qty), 0) AS inbound_qty,
			COALESCE(SUM(reported_qty), 0) AS reported_qty,
			COALESCE(SUM(qualified_qty), 0) AS qualified_qty
		`).Scan(&summaryData).Error; err != nil {
		return nil, 0, nil, err
	}

	summary["totalPlanQty"] = summaryData.PlanQuantity
	summary["totalInboundQty"] = summaryData.InboundQty
	summary["totalReportQty"] = summaryData.ReportedQty
	summary["totalQualQty"] = summaryData.QualifiedQty

	var results []progressGroup
	offset := (page - 1) * pageSize
	if err := global.DB.Table("(?) AS progress_rows", baseSQL).
		Order("order_entry_time DESC").
		Order("order_created_at DESC").
		Order("order_id DESC").
		Order("production_order_no DESC").
		Order("step_name").
		Offset(offset).Limit(pageSize).
		Scan(&results).Error; err != nil {
		return nil, 0, nil, err
	}

	for _, r := range results {
		qualifiedRate := 0.0
		if r.ReportedQty > 0 {
			qualifiedRate = float64(r.QualifiedQty) / float64(r.ReportedQty) * 100
		}

		completionRate := 0.0
		if r.PlanQuantity > 0 {
			completionRate = float64(r.InboundQty) / float64(r.PlanQuantity) * 100
			if completionRate > 100 {
				completionRate = 100
			}
		}

		remainingQty := r.DispatchedQty - r.ReportedQty
		if remainingQty < 0 {
			remainingQty = 0
		}

		tags := []string{}
		isCompleted := r.PlanQuantity > 0 && (r.InboundQty >= r.PlanQuantity || r.QualifiedQty >= r.PlanQuantity || r.ReportedQty >= r.PlanQuantity)
		if isCompleted {
			tags = append(tags, "已完成")
		} else if r.DispatchedQty < r.PlanQuantity {
			tags = append(tags, "未派完")
		} else if remainingQty > 0 {
			tags = append(tags, "未完成")
		}

		if !isCompleted && qualifiedRate > 0 && qualifiedRate < 95 {
			tags = append(tags, "合格率偏低")
		}

		items = append(items, ProgressBoardItem{
			OrderNo:        r.ProductionOrderNo,
			ProcessName:    r.StepName,
			PlanQty:        r.PlanQuantity,
			DispatchedQty:  r.DispatchedQty,
			InboundQty:     r.InboundQty,
			ReportQty:      r.ReportedQty,
			QualifiedQty:   r.QualifiedQty,
			QualifiedRate:  float64(int(qualifiedRate*10)) / 10,
			CompletionRate: float64(int(completionRate*10)) / 10,
			ExceptionTags:  tags,
		})
	}

	return items, total, summary, nil
}

func (s *ProductionOrderService) GetDispatchPlan(startDate, endDate, productionNo, processName string, page, pageSize int) ([]DispatchPlanResult, int64, error) {
	var tasks []models.ProcessTask
	dispatchPlanStatuses := []string{"pending", "material_missing", "in_progress"}
	query := global.DB.Model(&models.ProcessTask{}).
		Joins("JOIN production_orders ON production_orders.production_no = process_tasks.production_order_no").
		Where("process_tasks.dispatch_status IN ?", dispatchPlanStatuses).
		Where("production_orders.order_status IN ?", []string{"pending", "in_production"}).
		Where("process_tasks.task_date IS NOT NULL")
	productionNo = strings.TrimSpace(productionNo)
	processName = strings.TrimSpace(processName)
	if productionNo != "" {
		query = query.Where("process_tasks.production_order_no LIKE ?", "%"+productionNo+"%")
	}
	if processName != "" {
		query = query.Where("process_tasks.step_name = ?", processName)
	}

	// We first need to get the unique production order numbers with pagination
	var orderNos []string
	orderQuery := global.DB.Model(&models.ProcessTask{}).
		Joins("JOIN production_orders ON production_orders.production_no = process_tasks.production_order_no").
		Where("process_tasks.dispatch_status IN ?", dispatchPlanStatuses).
		Where("production_orders.order_status IN ?", []string{"pending", "in_production"}).
		Where("process_tasks.task_date IS NOT NULL")
	if productionNo != "" {
		orderQuery = orderQuery.Where("process_tasks.production_order_no LIKE ?", "%"+productionNo+"%")
	}
	if processName != "" {
		orderQuery = orderQuery.Where("process_tasks.step_name = ?", processName)
	}

	var total int64
	if err := orderQuery.Session(&gorm.Session{}).Distinct("process_tasks.production_order_no").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := orderQuery.Select("DISTINCT process_tasks.production_order_no").
		Order("process_tasks.production_order_no DESC").
		Offset(offset).Limit(pageSize).
		Pluck("production_order_no", &orderNos).Error; err != nil {
		return nil, 0, err
	}

	if len(orderNos) == 0 {
		return []DispatchPlanResult{}, 0, nil
	}

	// Fetch tasks only for these paginated orders
	query = query.Where("process_tasks.production_order_no IN ?", orderNos)

	if err := query.Select("process_tasks.*").Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	compareStart := time.Now().Format("2006-01-02")
	if strings.TrimSpace(startDate) != "" {
		compareStart = strings.TrimSpace(startDate)
	}
	groups := make(map[string]*DispatchPlanResult)

	for _, t := range tasks {
		orderNo := t.ProductionOrderNo
		processName := t.StepName
		if orderNo == "" || processName == "" {
			continue
		}

		key := orderNo + "|" + processName

		if _, ok := groups[key]; !ok {
			var order models.ProductionOrder
			global.DB.Select("product_name").Where("production_no = ?", orderNo).First(&order)

			groups[key] = &DispatchPlanResult{
				ProductionNo: orderNo,
				ProductName:  order.ProductName,
				ProcessName:  processName,
				Delayed:      0,
				Dates:        make(map[string]int),
				DateTasks:    make(map[string][]DispatchPlanTaskInfo),
			}
		}

		taskDate := t.TaskDate.Format("2006-01-02")

		// filter by dates range if provided
		inRange := true
		if startDate != "" && taskDate < startDate {
			inRange = false
		}
		if endDate != "" && taskDate > endDate {
			inRange = false
		}

		availability, err := s.taskRepo.CalculateDispatchAvailability(nil, t)
		if err != nil {
			return nil, 0, err
		}
		quantity := availability.AvailableDispatchQuantity
		if quantity <= 0 {
			continue
		}

		taskInfo := DispatchPlanTaskInfo{
			TaskID:         t.TaskID,
			Quantity:       quantity,
			DispatchStatus: t.DispatchStatus,
			Shift:          t.Shift,
			MachineName:    t.MachineName,
		}

		if taskDate < compareStart {
			groups[key].Delayed += quantity
			groups[key].DateTasks["delayed"] = append(groups[key].DateTasks["delayed"], taskInfo)
		} else if inRange {
			groups[key].Dates[taskDate] += quantity
			groups[key].DateTasks[taskDate] = append(groups[key].DateTasks[taskDate], taskInfo)
		}
	}

	var results []DispatchPlanResult
	for _, v := range groups {
		if v.Delayed > 0 || len(v.Dates) > 0 {
			results = append(results, *v)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].ProductionNo != results[j].ProductionNo {
			return results[i].ProductionNo < results[j].ProductionNo
		}
		return results[i].ProcessName < results[j].ProcessName
	})

	return results, total, nil
}
