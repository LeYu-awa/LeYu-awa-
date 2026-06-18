package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ProductStockInService struct {
	repo         *repository.ProductStockInRepository
	productSvc   *ProductService
	processTasks *repository.ProcessTaskRepository
	materialRepo *repository.MaterialInventoryRepository
}

func NewProductStockInService(repo *repository.ProductStockInRepository, productSvc *ProductService, processTasks *repository.ProcessTaskRepository, materialRepo *repository.MaterialInventoryRepository) *ProductStockInService {
	return &ProductStockInService{
		repo:         repo,
		productSvc:   productSvc,
		processTasks: processTasks,
		materialRepo: materialRepo,
	}
}

func (s *ProductStockInService) withTx(tx *gorm.DB) *ProductStockInService {
	clone := *s
	clone.repo = repository.NewProductStockInRepository(tx)
	if s.processTasks != nil {
		clone.processTasks = repository.NewProcessTaskRepository(tx)
	}
	if s.materialRepo != nil {
		clone.materialRepo = repository.NewMaterialInventoryRepository(tx)
	}
	return &clone
}

func (s *ProductStockInService) withTransaction(fn func(tx *gorm.DB) error) error {
	if s.repo == nil || s.repo.DB == nil {
		return fn(nil)
	}
	return s.repo.DB.Transaction(fn)
}

type CreateProductStockInInput struct {
	StockInDate       string  `json:"stock_in_date"`
	ProductionNo      string  `json:"production_no"`
	DispatchNo        string  `json:"dispatch_no"`
	PurchaseOrderNo   string  `json:"purchase_order_no"`
	CustomerCode      string  `json:"customer_code"`
	ProductID         int     `json:"product_id"`
	ProductCode       string  `json:"product_code"`
	MaterialName      string  `json:"material_name" binding:"required"`
	ProductType       string  `json:"product_type"`
	Specification     string  `json:"specification"`
	Unit              string  `json:"unit" binding:"required"`
	StockInQuantity   int     `json:"stock_in_quantity" binding:"required,min=1"`
	TotalQuantity     int     `json:"total_quantity"`
	WarehouseLocation string  `json:"warehouse_location"`
	Remark            string  `json:"remark"`
	OperatorID        int     `json:"operator_id"`
	OperatorName      string  `json:"operator_name"`
	MinStock          int     `json:"min_stock"`
	Price             float64 `json:"price"`
}

type UpdateProductStockInInput struct {
	ProductionNo      string `json:"production_no"`
	PurchaseOrderNo   string `json:"purchase_order_no"`
	CustomerCode      string `json:"customer_code"`
	ProductID         int    `json:"product_id"`
	ProductCode       string `json:"product_code"`
	MaterialName      string `json:"material_name"`
	ProductType       string `json:"product_type"`
	Specification     string `json:"specification"`
	Unit              string `json:"unit"`
	StockInQuantity   int    `json:"stock_in_quantity"`
	TotalQuantity     int    `json:"total_quantity"`
	WarehouseLocation string `json:"warehouse_location"`
	Remark            string `json:"remark"`
	OperatorName      string `json:"operator_name"`
}

type StockInQuery struct {
	ProductionNo  string `form:"production_no"`
	PurchaseNo    string `form:"purchase_no"`
	CustomerCode  string `form:"customer_code"`
	MaterialName  string `form:"material_name"`
	ProductType   string `form:"product_type"`
	Specification string `form:"specification"`
	StartDate     string `form:"start_date"`
	EndDate       string `form:"end_date"`
}

func (s *ProductStockInService) GetAllStockIns() ([]models.ProductStockIn, error) {
	return s.repo.FindAll()
}

func (s *ProductStockInService) GetStockInByID(id uint) (*models.ProductStockIn, error) {
	return s.repo.FindByID(id)
}

func (s *ProductStockInService) CreateStockIn(input CreateProductStockInInput) (*models.ProductStockIn, error) {
	dispatchRecord, task, maxSeq, err := s.resolveDispatchTaskScope(input.ProductionNo, input.DispatchNo)
	if err != nil {
		return nil, err
	}

	if err := s.validateStockInQuantity(input.ProductionNo, input.DispatchNo, input.StockInQuantity); err != nil {
		return nil, err
	}

	// 中间工序产出自动路由到材料入库，不生成产品入库记录。
	if dispatchRecord != nil && task != nil && s.materialRepo != nil && maxSeq > 0 && task.Sequence < maxSeq {
		if err := s.createMaterialInboundForProcess(input, *task, *dispatchRecord); err != nil {
			return nil, err
		}
		if err := s.syncTaskInboundStatusByDelta(*task, input.StockInQuantity); err != nil {
			return nil, err
		}
		return nil, nil
	}

	stockInNo := s.generateStockInNo()

	stockInDate, err := time.Parse("2006-01-02", input.StockInDate)
	if err != nil {
		stockInDate = time.Now()
	}

	// 自动确保产品存在
	productID := input.ProductID
	if s.productSvc != nil {
		p, err := s.productSvc.ResolveProductReference(input.ProductID, input.MaterialName, input.Specification, input.ProductType)
		if err == nil && p != nil {
			productID = p.ProductID
		}
	}

	stockIn := &models.ProductStockIn{
		StockInNo:         stockInNo,
		StockInDate:       stockInDate,
		ProductionNo:      input.ProductionNo,
		DispatchNo:        input.DispatchNo,
		PurchaseOrderNo:   input.PurchaseOrderNo,
		CustomerCode:      input.CustomerCode,
		ProductID:         productID,
		ProductCode:       input.ProductCode,
		MaterialName:      input.MaterialName,
		ProductType:       input.ProductType,
		Specification:     input.Specification,
		Unit:              input.Unit,
		StockInQuantity:   input.StockInQuantity,
		TotalQuantity:     input.TotalQuantity,
		WarehouseLocation: input.WarehouseLocation,
		Remark:            input.Remark,
		OperatorID:        input.OperatorID,
		OperatorName:      input.OperatorName,
		MinStock:          input.MinStock,
		Price:             input.Price,
	}

	if err := s.withTransaction(func(tx *gorm.DB) error {
		if err := tx.Create(stockIn).Error; err != nil {
			return err
		}
		return s.withTx(tx).syncStockInClosure(input, stockIn, task)
	}); err != nil {
		return nil, err
	}

	return stockIn, nil
}

// createMaterialInboundForProcess 为中间工序创建材料入库记录
func (s *ProductStockInService) createMaterialInboundForProcess(input CreateProductStockInInput, task models.ProcessTask, dispatch models.DispatchRecord) error {
	// 查询任务物料需求，确定产出材料
	var taskReq models.TaskMaterialRequirement
	if err := s.materialRepo.DB.Where("task_id = ?", task.TaskID).First(&taskReq).Error; err != nil || taskReq.MaterialID == 0 {
		return fmt.Errorf("中间工序缺少物料需求配置，无法自动生成材料入库")
	}

	material, err := s.materialRepo.FindMaterialByIDForUpdate(taskReq.MaterialID)
	if err != nil {
		return fmt.Errorf("查找关联材料失败: %w", err)
	}

	now := time.Now()
	if parsed, err := time.Parse("2006-01-02", input.StockInDate); err == nil {
		now = parsed
	}

	inboundNo, genErr := s.materialRepo.GenerateInboundNo(now)
	if genErr != nil {
		inboundNo = fmt.Sprintf("MI%s-PR", now.Format("20060102150405"))
	}

	inbound := &models.MaterialInbound{
		InboundNo:        inboundNo,
		InboundType:      "self_made",
		InboundDate:      &now,
		InboundBy:        input.OperatorName,
		MaterialID:       material.ID,
		MaterialCode:     material.MaterialCode,
		MaterialName:     material.MaterialName,
		MaterialCategory: material.MaterialCategory,
		ProductType:      material.ProductType,
		Specification:    material.Specification,
		Unit:             material.Unit,
		InboundQty:       float64(input.StockInQuantity),
		Remark:           fmt.Sprintf("中间工序产出-工序%s-派工单%s %s", task.StepName, dispatch.DispatchNo, input.Remark),
	}

	if err := s.materialRepo.CreateInbound(inbound); err != nil {
		return fmt.Errorf("创建材料入库记录失败: %w", err)
	}

	material.CurrentStock += float64(input.StockInQuantity)
	if err := s.materialRepo.SaveMaterial(material); err != nil {
		return fmt.Errorf("更新材料库存失败: %w", err)
	}

	return nil
}

func (s *ProductStockInService) syncStockInClosure(input CreateProductStockInInput, stockIn *models.ProductStockIn, task *models.ProcessTask) error {
	if err := s.syncProcessTaskInboundStatus(stockIn.ProductionNo, stockIn.DispatchNo); err != nil {
		return err
	}
	return s.syncStockInToWip(input, task)
}

func (s *ProductStockInService) BatchCreateStockIn(inputs []CreateProductStockInInput) ([]models.ProductStockIn, error) {
	stockIns := make([]models.ProductStockIn, 0, len(inputs))
	for index, input := range inputs {
		stockIn, err := s.CreateStockIn(input)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行导入失败：%w", index+1, err)
		}
		stockIns = append(stockIns, *stockIn)
	}
	return stockIns, nil
}

func (s *ProductStockInService) UpdateStockIn(id uint, input UpdateProductStockInInput) (*models.ProductStockIn, error) {
	stockIn, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.ProductionNo != "" {
		stockIn.ProductionNo = input.ProductionNo
	}
	if input.PurchaseOrderNo != "" {
		stockIn.PurchaseOrderNo = input.PurchaseOrderNo
	}
	if input.CustomerCode != "" {
		stockIn.CustomerCode = input.CustomerCode
	}
	if input.ProductID > 0 {
		stockIn.ProductID = input.ProductID
	}
	if input.ProductCode != "" {
		stockIn.ProductCode = input.ProductCode
	}
	if input.MaterialName != "" {
		stockIn.MaterialName = input.MaterialName
	}
	if input.ProductType != "" {
		stockIn.ProductType = input.ProductType
	}
	if input.Specification != "" {
		stockIn.Specification = input.Specification
	}
	if input.Unit != "" {
		stockIn.Unit = input.Unit
	}
	if input.StockInQuantity > 0 {
		stockIn.StockInQuantity = input.StockInQuantity
	}
	if input.TotalQuantity > 0 {
		stockIn.TotalQuantity = input.TotalQuantity
	}
	if input.WarehouseLocation != "" {
		stockIn.WarehouseLocation = input.WarehouseLocation
	}
	if input.Remark != "" {
		stockIn.Remark = input.Remark
	}
	if input.OperatorName != "" {
		stockIn.OperatorName = input.OperatorName
	}

	err = s.repo.Update(stockIn)
	if err != nil {
		return nil, err
	}
	if err := s.syncProcessTaskInboundStatus(stockIn.ProductionNo, stockIn.DispatchNo); err != nil {
		return nil, err
	}

	return stockIn, nil
}

func (s *ProductStockInService) DeleteStockIn(id uint) error {
	stockIn, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	return s.syncProcessTaskInboundStatus(stockIn.ProductionNo, stockIn.DispatchNo)
}

func (s *ProductStockInService) QueryStockIns(query StockInQuery) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	var err error

	if query.StartDate != "" && query.EndDate != "" {
		startDate, _ := time.Parse("2006-01-02", query.StartDate)
		endDate, _ := time.Parse("2006-01-02", query.EndDate)
		endDate = endDate.Add(24 * time.Hour)
		stockIns, err = s.repo.ListByDateRange(startDate, endDate)
	} else if query.MaterialName != "" {
		stockIns, err = s.repo.ListByMaterialName(query.MaterialName)
	} else {
		stockIns, err = s.repo.FindAll()
	}

	if err != nil {
		return nil, err
	}

	// 过滤查询结果
	filtered := make([]models.ProductStockIn, 0)
	for _, stockIn := range stockIns {
		if query.ProductionNo != "" && stockIn.ProductionNo != query.ProductionNo {
			continue
		}
		if query.PurchaseNo != "" && stockIn.PurchaseOrderNo != query.PurchaseNo {
			continue
		}
		if query.CustomerCode != "" && stockIn.CustomerCode != query.CustomerCode {
			continue
		}
		if query.ProductType != "" && stockIn.ProductType != query.ProductType {
			continue
		}
		if query.Specification != "" && stockIn.Specification != query.Specification {
			continue
		}
		filtered = append(filtered, stockIn)
	}

	return filtered, nil
}

func (s *ProductStockInService) GetStockInByProductionNo(productionNo string) ([]models.ProductStockIn, error) {
	return s.repo.ListByProductionNo(productionNo)
}

func (s *ProductStockInService) GetStockInSummary() ([]map[string]interface{}, error) {
	return s.repo.GetStockInSummary()
}

func (s *ProductStockInService) resolveDispatchTaskScope(productionNo string, dispatchNo string) (*models.DispatchRecord, *models.ProcessTask, int, error) {
	productionNo = strings.TrimSpace(productionNo)
	dispatchNo = strings.TrimSpace(dispatchNo)
	if s.processTasks == nil || dispatchNo == "" {
		return nil, nil, 0, nil
	}

	var dispatchRecord models.DispatchRecord
	if err := s.processTasks.DB.Where("dispatch_no = ?", dispatchNo).First(&dispatchRecord).Error; err != nil {
		return nil, nil, 0, fmt.Errorf("未找到派工单 %s", dispatchNo)
	}

	var task models.ProcessTask
	if err := s.processTasks.DB.Where("task_id = ?", dispatchRecord.TaskID).First(&task).Error; err != nil {
		return &dispatchRecord, nil, 0, fmt.Errorf("未找到派工单 %s 对应工序任务", dispatchNo)
	}

	if productionNo != "" && task.ProductionOrderNo != "" && productionNo != task.ProductionOrderNo {
		return nil, nil, 0, fmt.Errorf("派工单 %s 与生产单 %s 不匹配", dispatchNo, productionNo)
	}

	var maxSeq int
	if err := s.processTasks.DB.Model(&models.ProcessTask{}).
		Where("production_order_no = ?", task.ProductionOrderNo).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).Error; err != nil {
		return &dispatchRecord, &task, 0, err
	}

	return &dispatchRecord, &task, maxSeq, nil
}

func validateTaskScopedStockInQuantity(task models.ProcessTask, stockInQty int) error {
	remainingInbound := task.GoodQuantity - task.InboundQty
	if remainingInbound < 0 {
		remainingInbound = 0
	}
	if stockInQty > remainingInbound {
		return fmt.Errorf("入库数量超出剩余可入库量，当前最多可入库 %d", remainingInbound)
	}
	return nil
}

func (s *ProductStockInService) validateStockInQuantity(productionNo string, dispatchNo string, stockInQty int) error {
	productionNo = strings.TrimSpace(productionNo)
	dispatchNo = strings.TrimSpace(dispatchNo)
	if s.processTasks == nil || stockInQty <= 0 {
		return nil
	}

	if _, task, _, err := s.resolveDispatchTaskScope(productionNo, dispatchNo); err != nil {
		return err
	} else if task != nil {
		return validateTaskScopedStockInQuantity(*task, stockInQty)
	}

	if productionNo == "" {
		return nil
	}

	var finalTask models.ProcessTask
	if err := s.processTasks.DB.Where("production_order_no = ?", productionNo).Order("sequence desc, task_id desc").First(&finalTask).Error; err != nil {
		return nil
	}

	return validateTaskScopedStockInQuantity(finalTask, stockInQty)
}

func (s *ProductStockInService) syncTaskInboundStatusByDelta(task models.ProcessTask, delta int) error {
	if s.processTasks == nil {
		return nil
	}

	nextInbound := task.InboundQty + delta
	if nextInbound < 0 {
		nextInbound = 0
	}
	if task.GoodQuantity > 0 && nextInbound > task.GoodQuantity {
		nextInbound = task.GoodQuantity
	}

	if err := s.processTasks.DB.Model(&models.ProcessTask{}).Where("task_id = ?", task.TaskID).Update("inbound_qty", nextInbound).Error; err != nil {
		return err
	}
	return s.processTasks.RecalculateTaskClosure(task.TaskID)
}

func (s *ProductStockInService) syncDispatchTaskInboundStatus(dispatchNo string) error {
	if s.processTasks == nil || strings.TrimSpace(dispatchNo) == "" {
		return nil
	}

	_, task, _, err := s.resolveDispatchTaskScope("", dispatchNo)
	if err != nil || task == nil {
		return err
	}

	var dispatchNos []string
	if err := s.processTasks.DB.Model(&models.DispatchRecord{}).
		Where("task_id = ?", task.TaskID).
		Pluck("dispatch_no", &dispatchNos).Error; err != nil {
		return err
	}

	var totalInbound int64
	if len(dispatchNos) > 0 {
		if err := s.repo.DB.Model(&models.ProductStockIn{}).
			Where("dispatch_no IN ?", dispatchNos).
			Select("COALESCE(SUM(stock_in_quantity), 0)").
			Scan(&totalInbound).Error; err != nil {
			return err
		}
	}

	nextInbound := int(totalInbound)
	if task.GoodQuantity > 0 && nextInbound > task.GoodQuantity {
		nextInbound = task.GoodQuantity
	}

	if err := s.processTasks.DB.Model(&models.ProcessTask{}).Where("task_id = ?", task.TaskID).Update("inbound_qty", nextInbound).Error; err != nil {
		return err
	}
	return s.processTasks.RecalculateTaskClosure(task.TaskID)
}

func (s *ProductStockInService) syncProcessTaskInboundStatus(productionNo string, dispatchNo string) error {
	dispatchNo = strings.TrimSpace(dispatchNo)
	if dispatchNo != "" {
		return s.syncDispatchTaskInboundStatus(dispatchNo)
	}

	if s.processTasks == nil || productionNo == "" {
		return nil
	}

	var tasks []models.ProcessTask
	if err := s.processTasks.DB.Where("production_order_no = ?", productionNo).Order("sequence desc, task_id desc").Find(&tasks).Error; err != nil {
		return err
	}
	if len(tasks) == 0 {
		return nil
	}

	var totalInbound int64
	if err := s.repo.DB.Model(&models.ProductStockIn{}).Where("production_no = ?", productionNo).Select("COALESCE(SUM(stock_in_quantity), 0)").Scan(&totalInbound).Error; err != nil {
		return err
	}

	finalTask := tasks[0]
	finalInbound := int(totalInbound)
	if finalTask.GoodQuantity > 0 && finalInbound > finalTask.GoodQuantity {
		finalInbound = finalTask.GoodQuantity
	}
	if err := s.processTasks.DB.Model(&models.ProcessTask{}).Where("task_id = ?", finalTask.TaskID).Update("inbound_qty", finalInbound).Error; err != nil {
		return err
	}
	for _, task := range tasks {
		if err := s.processTasks.RecalculateTaskClosure(task.TaskID); err != nil {
			return err
		}
	}
	return nil
}

func (s *ProductStockInService) generateStockInNo() string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("RKZ%s%04d", timestamp, time.Now().UnixNano()%10000)
}
