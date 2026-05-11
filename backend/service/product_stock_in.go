package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"time"
)

type ProductStockInService struct {
	repo       *repository.ProductStockInRepository
	productSvc *ProductService
}

func NewProductStockInService(repo *repository.ProductStockInRepository, productSvc *ProductService) *ProductStockInService {
	return &ProductStockInService{
		repo:       repo,
		productSvc: productSvc,
	}
}

type CreateProductStockInInput struct {
	StockInDate       string  `json:"stock_in_date"`
	ProductionNo      string  `json:"production_no"`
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

	return stockIn, nil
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

func (s *ProductStockInService) generateStockInNo() string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("RKZ%s%04d", timestamp, time.Now().UnixNano()%10000)
}
