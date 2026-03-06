package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"gorm.io/gorm"
)

type StockService struct {
	repo *repository.StockRepository
}

func NewStockService(repo *repository.StockRepository) *StockService {
	return &StockService{repo: repo}
}

type StockOutReference struct {
	WorkOrderID           int    `json:"work_order_id"`
	WorkOrderNo           string `json:"work_order_no"`
	CustomerName          string `json:"customer_name"`
	ProductID             int    `json:"product_id"`
	ProductName           string `json:"product_name"`
	Specification         string `json:"specification"`
	Unit                  string `json:"unit"`
	StockQuantity         int    `json:"stock_quantity"`
	OutQuantity           int    `json:"out_quantity"`
	CustomerPurchaseOrder string `json:"customer_purchase_order"`
	CustomerMaterialCode  string `json:"customer_material_code"`
	StockOutNo            string `json:"stock_out_no"`
	StockInNo             string `json:"stock_in_no"`
}

func (s *StockService) GetStockOutReference(workOrderNo string) (*StockOutReference, error) {
	wo, err := s.repo.GetWorkOrderByNo(workOrderNo)
	if err != nil {
		return nil, err
	}
	if wo.OrderItem == nil || wo.OrderItem.Product == nil || wo.OrderItem.Order == nil || wo.OrderItem.Order.Customer == nil {
		return nil, errors.New("work order data incomplete")
	}

	inQty, err := s.repo.SumStockInQtyByWorkOrder(wo.WorkOrderID)
	if err != nil {
		return nil, err
	}
	outQty, err := s.repo.SumStockOutQtyByWorkOrder(wo.WorkOrderID)
	if err != nil {
		return nil, err
	}
	stockQty := inQty - outQty
	if stockQty < 0 {
		stockQty = 0
	}

	stockInNo, err := s.repo.LatestStockInNoByWorkOrder(wo.WorkOrderID)
	if err != nil {
		return nil, err
	}

	return &StockOutReference{
		WorkOrderID:           wo.WorkOrderID,
		WorkOrderNo:           wo.WorkOrderNo,
		CustomerName:          wo.OrderItem.Order.Customer.CustomerName,
		ProductID:             wo.OrderItem.ProductID,
		ProductName:           wo.OrderItem.Product.ProductName,
		Specification:         wo.OrderItem.Product.Specification,
		Unit:                  "PCS",
		StockQuantity:         stockQty,
		OutQuantity:           outQty,
		CustomerPurchaseOrder: "",
		CustomerMaterialCode:  "",
		StockOutNo:            generateStockOutNo(),
		StockInNo:             stockInNo,
	}, nil
}

type CreateStockOutInput struct {
	WorkOrderNo           string `json:"work_order_no" binding:"required"`
	StockOutDate          string `json:"stock_out_date" binding:"required"`
	Quantity              int    `json:"quantity" binding:"required"`
	CustomerPurchaseOrder string `json:"customer_purchase_order"`
	CustomerMaterialCode  string `json:"customer_material_code"`
	Remark                string `json:"remark"`
}

func (s *StockService) CreateStockOut(input CreateStockOutInput) (*models.StockOut, error) {
	if input.Quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}

	stockOutDate, err := time.Parse("2006-01-02", input.StockOutDate)
	if err != nil {
		return nil, errors.New("invalid stock_out_date")
	}

	var created *models.StockOut
	err = s.repo.DB.Transaction(func(tx *gorm.DB) error {
		tr := repository.NewStockRepository(tx)

		wo, err := tr.GetWorkOrderByNo(input.WorkOrderNo)
		if err != nil {
			return err
		}
		if wo.OrderItem == nil || wo.OrderItem.Product == nil {
			return errors.New("work order data incomplete")
		}

		inQty, err := tr.SumStockInQtyByWorkOrder(wo.WorkOrderID)
		if err != nil {
			return err
		}
		outQty, err := tr.SumStockOutQtyByWorkOrder(wo.WorkOrderID)
		if err != nil {
			return err
		}
		available := inQty - outQty
		if available < input.Quantity {
			return errors.New("insufficient stock")
		}

		stockOut := &models.StockOut{
			StockOutNo:            generateStockOutNo(),
			WorkOrderID:           &wo.WorkOrderID,
			WorkOrderNo:           wo.WorkOrderNo,
			OrderItemID:           wo.OrderItemID,
			ProductID:             wo.OrderItem.ProductID,
			CustomerPurchaseOrder: input.CustomerPurchaseOrder,
			CustomerMaterialCode:  input.CustomerMaterialCode,
			Unit:                  "PCS",
			Quantity:              input.Quantity,
			Remark:                input.Remark,
			StockOutDate:          stockOutDate,
		}

		if err := tr.CreateStockOut(stockOut); err != nil {
			return err
		}

		if err := tx.Model(&models.OrderItem{}).
			Where("item_id = ?", wo.OrderItemID).
			UpdateColumn("delivered_quantity", gorm.Expr("delivered_quantity + ?", input.Quantity)).Error; err != nil {
			return err
		}

		productInTotal, err := tr.SumStockInQtyByProduct(wo.OrderItem.ProductID)
		if err != nil {
			return err
		}
		productOutTotal, err := tr.SumStockOutQtyByProduct(wo.OrderItem.ProductID)
		if err != nil {
			return err
		}
		currentQty := productInTotal - productOutTotal
		if currentQty < 0 {
			currentQty = 0
		}
		if err := tr.UpsertInventoryByTotals(wo.OrderItem.ProductID, currentQty); err != nil {
			return err
		}

		created = stockOut
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func generateStockOutNo() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	date := time.Now().Format("20060102")
	random := r.Intn(1000)
	return "OUT" + date + fmt.Sprintf("%03d", random)
}
