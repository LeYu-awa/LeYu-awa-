package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"time"
)

type ProductStockOutService struct {
	repo          *repository.ProductStockOutRepository
	stockInRepo   *repository.ProductStockInRepository
}

func NewProductStockOutService(repo *repository.ProductStockOutRepository, stockInRepo *repository.ProductStockInRepository) *ProductStockOutService {
	return &ProductStockOutService{
		repo:        repo,
		stockInRepo: stockInRepo,
	}
}

type CreateProductStockOutInput struct {
	StockInID       int     `json:"stock_in_id" binding:"required"`
	ProductionNo    string  `json:"production_no"`
	StockInNo       string  `json:"stock_in_no"`
	PurchaseOrderNo string  `json:"purchase_order_no"`
	CustomerCode    string  `json:"customer_code"`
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
	ApproverID int  `json:"approver_id" binding:"required"`
	Approved   bool `json:"approved" binding:"required"`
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
	stockOutNo := s.generateStockOutNo()
	
	outDate, err := time.Parse("2006-01-02", input.OutDate)
	if err != nil {
		outDate = time.Now()
	}
	
	stockOut := &models.ProductStockOut{
		StockOutNo:    stockOutNo,
		StockInID:     input.StockInID,
		ProductionNo:  input.ProductionNo,
		StockInNo:     input.StockInNo,
		PurchaseOrderNo: input.PurchaseOrderNo,
		CustomerCode:  input.CustomerCode,
		MaterialCode:  input.MaterialCode,
		MaterialName:  input.MaterialName,
		ProductType:   input.ProductType,
		Specification: input.Specification,
		Unit:          input.Unit,
		StockQuantity: input.StockQuantity,
		OutQuantity:   input.OutQuantity,
		Customer:      input.Customer,
		Price:         input.Price,
		RecipientID:   input.RecipientID,
		OutPersonID:   input.OutPersonID,
		OutDate:       outDate,
		OutStatus:     "pending",
		Remark:        input.Remark,
	}
	
	err = s.repo.Create(stockOut)
	if err != nil {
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
		stockOut.ApproveTime = time.Now()
	} else {
		stockOut.OutStatus = "rejected"
		stockOut.ApproverID = input.ApproverID
		stockOut.ApproveTime = time.Now()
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
	
	return stockOut, nil
}

func (s *ProductStockOutService) CreateStockReturn(input CreateProductStockReturnInput) (*models.ProductStockReturn, error) {
	returnDate, err := time.Parse("2006-01-02", input.ReturnDate)
	if err != nil {
		returnDate = time.Now()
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
	
	stockOut, err := s.repo.FindByID(uint(input.StockOutID))
	if err != nil {
		return nil, err
	}
	
	stockIn := &models.ProductStockIn{
		StockInDate:       returnDate,
		StockInNo:         fmt.Sprintf("RKZ%s%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000),
		ProductionNo:      stockOut.ProductionNo,
		PurchaseOrderNo:   stockOut.PurchaseOrderNo,
		CustomerCode:      stockOut.CustomerCode,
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

func (s *ProductStockOutService) GetAvailableStock(specification, materialName, productType string) ([]models.ProductStockIn, error) {
	return s.repo.GetAvailableStock(specification, materialName, productType)
}

func (s *ProductStockOutService) GetStockOutReturns(stockOutID uint) ([]models.ProductStockReturn, error) {
	return s.repo.ListReturnsByStockOutID(stockOutID)
}

func (s *ProductStockOutService) generateStockOutNo() string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("XS%s%04d", timestamp, time.Now().UnixNano()%10000)
}
