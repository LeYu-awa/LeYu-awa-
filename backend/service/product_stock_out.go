package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"strings"
	"time"
)

type ProductStockOutService struct {
	repo        *repository.ProductStockOutRepository
	stockInRepo *repository.ProductStockInRepository
	orderRepo   *repository.ProductionOrderRepository
}

func NewProductStockOutService(repo *repository.ProductStockOutRepository, stockInRepo *repository.ProductStockInRepository, orderRepo *repository.ProductionOrderRepository) *ProductStockOutService {
	return &ProductStockOutService{
		repo:        repo,
		stockInRepo: stockInRepo,
		orderRepo:   orderRepo,
	}
}

type CreateProductStockOutInput struct {
	StockInID       int     `json:"stock_in_id" binding:"required"`
	ProductionNo    string  `json:"production_no"`
	StockInNo       string  `json:"stock_in_no"`
	PurchaseOrderNo string  `json:"purchase_order_no"`
	CustomerCode    string  `json:"customer_code"`
	ProductID       int     `json:"product_id"`
	ProductCode     string  `json:"product_code"`
	MaterialCode    string  `json:"material_code"`
	MaterialName    string  `json:"material_name" binding:"required"`
	ProductType     string  `json:"product_type"`
	Specification   string  `json:"specification"`
	Unit            string  `json:"unit"`
	StockQuantity   int     `json:"stock_quantity"`
	OutQuantity     int     `json:"out_quantity" binding:"required,min=1"`
	Customer        string  `json:"customer"`
	Price           float64 `json:"price"`
	RecipientID     int     `json:"recipient_id"`
	OutPersonID     int     `json:"out_person_id"`
	OutDate         string  `json:"out_date"`
	Remark          string  `json:"remark"`
}

type ApproveStockOutInput struct {
	ApproverID int    `json:"approver_id" binding:"required"`
	Approved   bool   `json:"approved" binding:"required"`
	Remark     string `json:"remark"`
}

type CreateProductStockReturnInput struct {
	StockOutID     int    `json:"stock_out_id" binding:"required"`
	ReturnQuantity int    `json:"return_quantity" binding:"required,min=1"`
	ReturnPersonID int    `json:"return_person_id"`
	ReturnDate     string `json:"return_date"`
	Remark         string `json:"remark"`
}

type StockOutQuery struct {
	Specification string `form:"specification"`
	MaterialName  string `form:"material_name"`
	ProductType   string `form:"product_type"`
	ProductionNo  string `form:"production_no"`
}

func (s *ProductStockOutService) GetAllStockOuts() ([]models.ProductStockOut, error) {
	return s.repo.FindAll()
}

func (s *ProductStockOutService) GetStockOutByID(id uint) (*models.ProductStockOut, error) {
	return s.repo.FindByID(id)
}

func (s *ProductStockOutService) CreateStockOut(input CreateProductStockOutInput) (*models.ProductStockOut, error) {
	outDate, err := time.Parse("2006-01-02", input.OutDate)
	if err != nil {
		outDate = time.Now()
	}

	stockIn, err := s.stockInRepo.FindByID(uint(input.StockInID))
	if err != nil {
		return nil, err
	}

	outQuantityMap, err := s.repo.SumOutQuantityByStockInIDs([]int{stockIn.StockInID})
	if err != nil {
		return nil, err
	}

	usedQuantity := outQuantityMap[stockIn.StockInID]
	availableQuantity := stockIn.StockInQuantity - usedQuantity
	if availableQuantity < 0 {
		availableQuantity = 0
	}
	if input.OutQuantity > availableQuantity {
		return nil, fmt.Errorf("可用库存不足，当前可用库存为%d", availableQuantity)
	}

	stockOut := &models.ProductStockOut{
		StockInID:       input.StockInID,
		ProductionNo:    pickStockOutString(input.ProductionNo, stockIn.ProductionNo),
		StockInNo:       pickStockOutString(input.StockInNo, stockIn.StockInNo),
		PurchaseOrderNo: pickStockOutString(input.PurchaseOrderNo, stockIn.PurchaseOrderNo),
		CustomerCode:    pickStockOutString(input.CustomerCode, stockIn.CustomerCode),
		ProductID:       pickStockOutInt(input.ProductID, stockIn.ProductID),
		ProductCode:     pickStockOutString(input.ProductCode, stockIn.ProductCode),
		MaterialCode:    input.MaterialCode,
		MaterialName:    pickStockOutString(input.MaterialName, stockIn.MaterialName),
		ProductType:     pickStockOutString(input.ProductType, stockIn.ProductType),
		Specification:   pickStockOutString(input.Specification, stockIn.Specification),
		Unit:            pickStockOutString(input.Unit, stockIn.Unit),
		StockQuantity:   availableQuantity,
		OutQuantity:     input.OutQuantity,
		Customer:        input.Customer,
		Price:           pickStockOutFloat(input.Price, stockIn.Price),
		RecipientID:     input.RecipientID,
		OutPersonID:     input.OutPersonID,
		OutDate:         outDate,
		OutStatus:       "completed",
		Remark:          input.Remark,
	}

	for attempt := 0; attempt < 5; attempt++ {
		stockOutNo, err := s.generateStockOutNo(outDate)
		if err != nil {
			return nil, err
		}
		stockOut.StockOutNo = stockOutNo

		err = s.repo.Create(stockOut)
		if err == nil {
			break
		}
		if !isDuplicateStockOutNoError(err) {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}
	if err := s.syncProductionOrderShipment(stockOut.ProductionNo); err != nil {
		return nil, err
	}

	return stockOut, nil
}

func (s *ProductStockOutService) ApproveStockOut(id uint, input ApproveStockOutInput) (*models.ProductStockOut, error) {
	stockOut, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if stockOut.OutStatus != "pending" {
		return nil, fmt.Errorf("当前出库单状态为%s，无法审批", stockOut.OutStatus)
	}

	if input.Approved {
		stockOut.OutStatus = "approved"
		stockOut.ApproverID = input.ApproverID
		now := time.Now()
		stockOut.ApproveTime = &now
	} else {
		stockOut.OutStatus = "rejected"
		stockOut.ApproverID = input.ApproverID
		now := time.Now()
		stockOut.ApproveTime = &now
		stockOut.Remark = input.Remark
	}

	err = s.repo.Update(stockOut)
	if err != nil {
		return nil, err
	}

	return stockOut, nil
}

func (s *ProductStockOutService) CompleteStockOut(id uint) (*models.ProductStockOut, error) {
	stockOut, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if stockOut.OutStatus != "approved" {
		return nil, fmt.Errorf("只有已审批的出库单才能完成出库")
	}

	stockOut.OutStatus = "completed"
	err = s.repo.Update(stockOut)
	if err != nil {
		return nil, err
	}
	if err := s.syncProductionOrderShipment(stockOut.ProductionNo); err != nil {
		return nil, err
	}

	return stockOut, nil
}

func (s *ProductStockOutService) syncProductionOrderShipment(productionNo string) error {
	if s.orderRepo == nil || productionNo == "" {
		return nil
	}
	order, err := s.orderRepo.FindByProductionNo(productionNo)
	if err != nil {
		return err
	}
	completedOutQty, err := s.repo.SumCompletedOutQuantityByProductionNo(productionNo)
	if err != nil {
		return err
	}
	completedQty := completedOutQty
	if completedQty > order.Quantity {
		completedQty = order.Quantity
	}
	updates := map[string]interface{}{
		"completed_quantity": completedQty,
	}
	if completedQty >= order.Quantity {
		updates["order_status"] = "shipped"
	} else if order.OrderStatus == "shipped" || completedQty > 0 {
		updates["order_status"] = "in_production"
	}
	return s.orderRepo.UpdateByProductionNo(productionNo, updates)
}

func (s *ProductStockOutService) CreateStockReturn(input CreateProductStockReturnInput) (*models.ProductStockReturn, error) {
	returnDate, err := time.Parse("2006-01-02", input.ReturnDate)
	if err != nil {
		returnDate = time.Now()
	}

	stockOut, err := s.repo.FindByID(uint(input.StockOutID))
	if err != nil {
		return nil, err
	}
	if stockOut.OutStatus != "completed" {
		return nil, fmt.Errorf("只有已完成出库的单据才能退库")
	}
	returnedQty, err := s.repo.SumReturnQuantityByStockOutID(uint(input.StockOutID))
	if err != nil {
		return nil, err
	}
	remainingQty := stockOut.OutQuantity - returnedQty
	if remainingQty < 0 {
		remainingQty = 0
	}
	if input.ReturnQuantity > remainingQty {
		return nil, fmt.Errorf("退库数量超出剩余可退数量，当前剩余可退数量为%d", remainingQty)
	}

	stockReturn := &models.ProductStockReturn{
		StockOutID:     input.StockOutID,
		ReturnQuantity: input.ReturnQuantity,
		ReturnPersonID: input.ReturnPersonID,
		ReturnDate:     returnDate,
		Remark:         input.Remark,
	}

	err = s.repo.CreateReturn(stockReturn)
	if err != nil {
		return nil, err
	}

	stockIn := &models.ProductStockIn{
		StockInDate:       returnDate,
		StockInNo:         fmt.Sprintf("RKZ%s%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000),
		ProductionNo:      stockOut.ProductionNo,
		PurchaseOrderNo:   stockOut.PurchaseOrderNo,
		CustomerCode:      stockOut.CustomerCode,
		ProductID:         stockOut.ProductID,
		ProductCode:       stockOut.ProductCode,
		MaterialName:      stockOut.MaterialName,
		ProductType:       stockOut.ProductType,
		Specification:     stockOut.Specification,
		Unit:              stockOut.Unit,
		StockInQuantity:   input.ReturnQuantity,
		TotalQuantity:     input.ReturnQuantity,
		WarehouseLocation: "A-001",
		Remark:            fmt.Sprintf("退库，原出库单号：%s", stockOut.StockOutNo),
		OperatorID:        input.ReturnPersonID,
	}

	err = s.stockInRepo.Create(stockIn)
	if err != nil {
		return nil, err
	}
	if err := s.syncProductionOrderShipment(stockOut.ProductionNo); err != nil {
		return nil, err
	}

	return stockReturn, nil
}

func (s *ProductStockOutService) QueryStockOuts(query StockOutQuery) ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	var err error

	if query.ProductionNo != "" {
		stockOuts, err = s.repo.ListByProductionNo(query.ProductionNo)
	} else {
		stockOuts, err = s.repo.FindAll()
	}

	if err != nil {
		return nil, err
	}

	filtered := make([]models.ProductStockOut, 0)
	for _, stockOut := range stockOuts {
		if query.Specification != "" && stockOut.Specification != query.Specification {
			continue
		}
		if query.MaterialName != "" && stockOut.MaterialName != query.MaterialName {
			continue
		}
		if query.ProductType != "" && stockOut.ProductType != query.ProductType {
			continue
		}
		filtered = append(filtered, stockOut)
	}

	return filtered, nil
}

func (s *ProductStockOutService) GetAvailableStock(specification, materialName, productType, customerCode, productionNo, startDate, endDate string) ([]map[string]interface{}, error) {
	stockIns, err := s.repo.GetAvailableStock(specification, materialName, productType, customerCode, productionNo, startDate, endDate)
	if err != nil {
		return nil, err
	}

	stockInIDs := make([]int, 0, len(stockIns))
	productionNos := make([]string, 0, len(stockIns))
	seenProductionNos := make(map[string]struct{}, len(stockIns))
	for _, si := range stockIns {
		stockInIDs = append(stockInIDs, si.StockInID)
		if si.ProductionNo == "" {
			continue
		}
		if _, ok := seenProductionNos[si.ProductionNo]; ok {
			continue
		}
		seenProductionNos[si.ProductionNo] = struct{}{}
		productionNos = append(productionNos, si.ProductionNo)
	}

	outQuantityMap, err := s.repo.SumOutQuantityByStockInIDs(stockInIDs)
	if err != nil {
		return nil, err
	}

	orderMap := make(map[string]models.ProductionOrder, len(productionNos))
	if s.orderRepo != nil && len(productionNos) > 0 {
		orders, err := s.orderRepo.FindByProductionNos(productionNos)
		if err != nil {
			return nil, err
		}
		for _, order := range orders {
			orderMap[order.ProductionNo] = order
		}
	}

	// 按产品维度汇总真实可用库存
	result := make([]map[string]interface{}, 0, len(stockIns))
	for _, si := range stockIns {
		order := orderMap[si.ProductionNo]
		outQuantity := outQuantityMap[si.StockInID]
		availableQuantity := si.StockInQuantity - outQuantity
		if availableQuantity < 0 {
			availableQuantity = 0
		}
		customerCode := si.CustomerCode
		if order.Customer != nil {
			customerCode = pickStockOutString(order.Customer.CustomerCode, customerCode)
		}
		productCode := strings.TrimSpace(si.ProductCode)
		linkedProductCode := ""
		if si.Product != nil {
			linkedProductCode = strings.TrimSpace(si.Product.ProductCode)
		}
		if productCode == "" || productCode == strings.TrimSpace(si.PurchaseOrderNo) {
			productCode = pickStockOutString(linkedProductCode, productCode)
		}

		result = append(result, map[string]interface{}{
			"id":                   si.StockInID,
			"stock_in_id":          si.StockInID,
			"stock_in_no":          si.StockInNo,
			"customer_code":        customerCode,
			"customer_name":        pickStockOutString(order.CustomerName, si.CustomerCode),
			"customer_order_no":    pickStockOutString(order.CustomerOrderNo, si.PurchaseOrderNo),
			"customer_material_no": order.CustomerMaterialNo,
			"production_no":        si.ProductionNo,
			"purchase_order_no":    si.PurchaseOrderNo,
			"product_id":           si.ProductID,
			"product_code":         productCode,
			"material_code":        productCode,
			"material_name":        si.MaterialName,
			"product_type":         si.ProductType,
			"specification":        si.Specification,
			"unit":                 si.Unit,
			"stock_in_quantity":    si.StockInQuantity,
			"out_quantity":         outQuantity,
			"stock_quantity":       availableQuantity,
			"min_stock":            si.MinStock,
			"price":                si.Price,
			"remark":               si.Remark,
			"stock_in_date":        si.StockInDate,
		})
	}

	return result, nil
}

func (s *ProductStockOutService) GetStockOutReturns(stockOutID uint) ([]models.ProductStockReturn, error) {
	return s.repo.ListReturnsByStockOutID(stockOutID)
}

func (s *ProductStockOutService) generateStockOutNo(outDate time.Time) (string, error) {
	timestamp := outDate.Format("20060102")
	count, err := s.repo.CountByOutDate(outDate)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("XS%s%03d", timestamp, count+1), nil
}

func isDuplicateStockOutNoError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return strings.Contains(message, "Duplicate entry") || strings.Contains(message, "UNIQUE constraint failed")
}

func pickStockOutString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func pickStockOutInt(values ...int) int {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}

func pickStockOutFloat(values ...float64) float64 {
	for _, value := range values {
		if value > 0 {
			return value
		}
	}
	return 0
}
