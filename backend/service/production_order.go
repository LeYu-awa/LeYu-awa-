package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"time"
)

type ProductionOrderService struct {
	repo *repository.ProductionOrderRepository
}

func NewProductionOrderService(repo *repository.ProductionOrderRepository) *ProductionOrderService {
	return &ProductionOrderService{repo: repo}
}

type CreateProductionOrderInput struct {
	OrderNo       string                     `json:"order_no" binding:"required"`
	ProductionNo  string                     `json:"production_no" binding:"required"`
	CustomerID    int                        `json:"customer_id" binding:"required"`
	ProductID     int                        `json:"product_id" binding:"required"`
	ProductName   string                     `json:"product_name" binding:"required"`
	Specification string                     `json:"specification"`
	Quantity      int                        `json:"quantity" binding:"required,min=1"`
	DeliveryDate  time.Time                  `json:"delivery_date" binding:"required"`
	BatchDates    []CreateProductionBatchInput `json:"batch_dates"`
	ProductType   string                     `json:"product_type" binding:"required"`
	ProcessID     int                        `json:"process_id"`
	Remark        string                     `json:"remark"`
}

type CreateProductionBatchInput struct {
	BatchNo   int       `json:"batch_no" binding:"required"`
	BatchDate time.Time `json:"batch_date"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

type UpdateProductionOrderInput struct {
	OrderNo       string                     `json:"order_no"`
	ProductionNo  string                     `json:"production_no"`
	CustomerID    int                        `json:"customer_id"`
	ProductID     int                        `json:"product_id"`
	ProductName   string                     `json:"product_name"`
	Specification string                     `json:"specification"`
	Quantity      int                        `json:"quantity"`
	DeliveryDate  time.Time                  `json:"delivery_date"`
	BatchDates    []CreateProductionBatchInput `json:"batch_dates"`
	ProductType   string                     `json:"product_type"`
	ProcessID     int                        `json:"process_id"`
	Remark        string                     `json:"remark"`
}

type OrderQuery struct {
	StartDate    string `form:"start_date"`
	EndDate      string `form:"end_date"`
	CustomerName string `form:"customer_name"`
	ProductionNo string `form:"production_no"`
}

func (s *ProductionOrderService) GetAllOrders() ([]models.ProductionOrder, error) {
	return s.repo.FindAll()
}

func (s *ProductionOrderService) GetOrderByID(id uint) (*models.ProductionOrder, error) {
	return s.repo.FindByID(id)
}

func (s *ProductionOrderService) GetOrderByOrderNo(orderNo string) (*models.ProductionOrder, error) {
	return s.repo.FindByOrderNo(orderNo)
}

func (s *ProductionOrderService) CreateOrder(input CreateProductionOrderInput) (*models.ProductionOrder, error) {
	order := &models.ProductionOrder{
		OrderNo:         input.OrderNo,
		ProductionNo:    input.ProductionNo,
		CustomerID:      input.CustomerID,
		ProductID:       input.ProductID,
		ProductName:     input.ProductName,
		Specification:   input.Specification,
		Quantity:        input.Quantity,
		DeliveryDate:    input.DeliveryDate,
		ProductType:     input.ProductType,
		ProcessID:       input.ProcessID,
		OrderStatus:     "pending",
		CompletedQuantity: 0,
		Remark:          input.Remark,
		BatchDates:      make([]models.ProductionBatch, len(input.BatchDates)),
	}
	
	for i, batch := range input.BatchDates {
		order.BatchDates[i] = models.ProductionBatch{
			BatchNo:   batch.BatchNo,
			BatchDate: batch.BatchDate,
			Quantity:  batch.Quantity,
		}
	}
	
	err := s.repo.CreateWithBatches(order)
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
		order.CustomerID = input.CustomerID
	}
	if input.ProductID > 0 {
		order.ProductID = input.ProductID
	}
	if input.ProductName != "" {
		order.ProductName = input.ProductName
	}
	if input.Specification != "" {
		order.Specification = input.Specification
	}
	if input.Quantity > 0 {
		order.Quantity = input.Quantity
	}
	if !input.DeliveryDate.IsZero() {
		order.DeliveryDate = input.DeliveryDate
	}
	if input.ProductType != "" {
		order.ProductType = input.ProductType
	}
	if input.ProcessID > 0 {
		order.ProcessID = input.ProcessID
	}
	if input.Remark != "" {
		order.Remark = input.Remark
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
	}
	
	err = s.repo.Update(order)
	if err != nil {
		return nil, err
	}
	
	return order, nil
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
			if order.Customer != nil && order.Customer.CustomerName == query.CustomerName {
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
