package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"strings"
	"time"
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
	if err := s.validateStockInQuantity(input.ProductionNo, input.StockInQuantity); err != nil {
		return nil, err
	}

	// 中间工序产出自动路由到材料入库
	if s.materialRepo != nil && input.ProductionNo != "" && input.DispatchNo != "" {
		var dispatchRecord models.DispatchRecord
		if err := s.materialRepo.DB.Where("dispatch_no = ?", input.DispatchNo).First(&dispatchRecord).Error; err == nil {
			var task models.ProcessTask
			if err := s.materialRepo.DB.Where("task_id = ?", dispatchRecord.TaskID).First(&task).Error; err == nil {
				// 检查是否为该生产单的最后一个工序
				var maxSeq int
				s.materialRepo.DB.Model(&models.ProcessTask{}).
					Where("production_order_no = ?", input.ProductionNo).
					Select("COALESCE(MAX(sequence), 0)").
					Scan(&maxSeq)
				if maxSeq > 0 && task.Sequence < maxSeq {
					// 中间工序 → 创建材料入库记录
					return nil, s.createMaterialInboundForProcess(input, task, dispatchRecord)
				}
			}
		}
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

	err = s.repo.Create(stockIn)
	if err != nil {
		return nil, err
	}
	if err := s.syncProcessTaskInboundStatus(stockIn.ProductionNo); err != nil {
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
	if err := s.syncProcessTaskInboundStatus(stockIn.ProductionNo); err != nil {
		return nil, err
	}

	return stockIn, nil
}

func (s *ProductStockInService) DeleteStockIn(id uint) error {
	return s.repo.Delete(id)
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

func (s *ProductStockInService) validateStockInQuantity(productionNo string, stockInQty int) error {
	productionNo = strings.TrimSpace(productionNo)
	if s.processTasks == nil || productionNo == "" || stockInQty <= 0 {
		return nil
	}

	var finalTask models.ProcessTask
	if err := s.processTasks.DB.Where("production_order_no = ?", productionNo).Order("sequence desc, task_id desc").First(&finalTask).Error; err != nil {
		return nil
	}

	remainingInbound := finalTask.GoodQuantity - finalTask.InboundQty
	if remainingInbound < 0 {
		remainingInbound = 0
	}
	if stockInQty > remainingInbound {
		return fmt.Errorf("入库数量超出剩余可入库量，当前最多可入库 %d", remainingInbound)
	}
	return nil
}

func (s *ProductStockInService) syncProcessTaskInboundStatus(productionNo string) error {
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
