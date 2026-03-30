package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
	"time"
)

type ProductionOrderRepository struct {
	DB *gorm.DB
}

func NewProductionOrderRepository(db *gorm.DB) *ProductionOrderRepository {
	return &ProductionOrderRepository{DB: db}
}

func (r *ProductionOrderRepository) FindAll() ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) FindByID(id uint) (*models.ProductionOrder, error) {
	var order models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *ProductionOrderRepository) FindByOrderNo(orderNo string) (*models.ProductionOrder, error) {
	var order models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *ProductionOrderRepository) FindByProductionNo(productionNo string) (*models.ProductionOrder, error) {
	var order models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").Where("production_no = ?", productionNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *ProductionOrderRepository) Create(order *models.ProductionOrder) error {
	return r.DB.Create(order).Error
}

func (r *ProductionOrderRepository) CreateWithBatches(order *models.ProductionOrder) error {
	// GORM 在 Create order 的时候会自动级联保存 order.BatchDates
	// 所以如果切片为空或者长度为0，GORM会自动跳过，如果有数据，GORM会自动把新生成的 order.OrderID 赋给 BatchDates 并插入
	return r.DB.Create(order).Error
}

func (r *ProductionOrderRepository) Update(order *models.ProductionOrder) error {
	return r.DB.Save(order).Error
}

func (r *ProductionOrderRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("order_id = ?", id).Delete(&models.ProductionBatch{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.ProductionOrder{}, id).Error
	})
}

func (r *ProductionOrderRepository) ListByStatus(status string) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("BatchDates").Where("order_status = ?", status).Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListUncompleted() ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("BatchDates").
		Where("order_status != ?", "completed").
		Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByDateRange(startDate, endDate time.Time) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("BatchDates").
		Where("delivery_date BETWEEN ? AND ?", startDate, endDate).
		Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByCustomerID(customerID uint) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.DB.Preload("Customer").Preload("Product").Preload("BatchDates").
		Where("customer_id = ?", customerID).
		Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByProductionNo(productionNo string) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	query := r.DB.Preload("Customer").Preload("Product").Preload("BatchDates")
	if productionNo != "" {
		query = query.Where("production_no LIKE ?", "%"+productionNo+"%")
	}
	err := query.Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) UpdateCompletedQuantity(id uint, quantity int) error {
	return r.DB.Model(&models.ProductionOrder{}).Where("order_id = ?", id).Update("completed_quantity", quantity).Error
}

func (r *ProductionOrderRepository) UpdateStatus(id uint, status string) error {
	return r.DB.Model(&models.ProductionOrder{}).Where("order_id = ?", id).Update("order_status", status).Error
}

func (r *ProductionOrderRepository) UpdateByProductionNo(productionNo string, updates map[string]interface{}) error {
	return r.DB.Model(&models.ProductionOrder{}).Where("production_no = ?", productionNo).Updates(updates).Error
}
