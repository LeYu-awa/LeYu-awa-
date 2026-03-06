package repository

import (
	"erp-new/backend/models"
	"errors"

	"gorm.io/gorm"
)

type StockRepository struct {
	DB *gorm.DB
}

func NewStockRepository(db *gorm.DB) *StockRepository {
	return &StockRepository{DB: db}
}

func (r *StockRepository) GetWorkOrderByNo(workOrderNo string) (*models.WorkOrder, error) {
	var wo models.WorkOrder
	err := r.DB.
		Preload("OrderItem").
		Preload("OrderItem.Product").
		Preload("OrderItem.Order").
		Preload("OrderItem.Order.Customer").
		Where("work_order_no = ?", workOrderNo).
		First(&wo).Error
	if err != nil {
		return nil, err
	}
	return &wo, nil
}

func (r *StockRepository) SumStockInQtyByWorkOrder(workOrderID int) (int, error) {
	var total int64
	err := r.DB.Model(&models.StockIn{}).
		Where("work_order_id = ?", workOrderID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return int(total), err
}

func (r *StockRepository) SumStockOutQtyByWorkOrder(workOrderID int) (int, error) {
	var total int64
	err := r.DB.Model(&models.StockOut{}).
		Where("work_order_id = ?", workOrderID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return int(total), err
}

func (r *StockRepository) LatestStockInNoByWorkOrder(workOrderID int) (string, error) {
	var si models.StockIn
	err := r.DB.
		Select("stock_in_no").
		Where("work_order_id = ?", workOrderID).
		Order("stock_in_id desc").
		First(&si).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return si.StockInNo, nil
}

func (r *StockRepository) CreateStockOut(stockOut *models.StockOut) error {
	return r.DB.Create(stockOut).Error
}

func (r *StockRepository) SumStockInQtyByProduct(productID int) (int, error) {
	var total int64
	err := r.DB.Model(&models.StockIn{}).
		Where("product_id = ?", productID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return int(total), err
}

func (r *StockRepository) SumStockOutQtyByProduct(productID int) (int, error) {
	var total int64
	err := r.DB.Model(&models.StockOut{}).
		Where("product_id = ?", productID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return int(total), err
}

func (r *StockRepository) UpsertInventoryByTotals(productID int, currentQty int) error {
	var inv models.Inventory
	err := r.DB.Where("product_id = ?", productID).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		inv = models.Inventory{
			ProductID:         productID,
			CurrentQuantity:   currentQty,
			LockedQuantity:    0,
			AvailableQuantity: currentQty,
		}
		return r.DB.Create(&inv).Error
	}
	if err != nil {
		return err
	}

	inv.CurrentQuantity = currentQty
	inv.LockedQuantity = 0
	inv.AvailableQuantity = currentQty
	return r.DB.Save(&inv).Error
}
