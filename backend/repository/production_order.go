package repository

import (
	"erp-new/backend/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ProductionOrderRepository struct {
	DB *gorm.DB
}

type ProductionOrderListOptions struct {
	Page             int
	PageSize         int
	OrderNo          string
	ProductionNo     string
	CustomerName     string
	ProductName      string
	Status           string
	Statuses         []string
	ExcludeScheduled bool
	StartDate        *time.Time
	EndDate          *time.Time
}

func NewProductionOrderRepository(db *gorm.DB) *ProductionOrderRepository {
	return &ProductionOrderRepository{DB: db}
}

func (r *ProductionOrderRepository) FindAll() ([]models.ProductionOrder, error) {
	orders, _, err := r.List(ProductionOrderListOptions{})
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
	err := r.applyDefaultOrdering(
		r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").Where("order_status = ?", status),
	).Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListUncompleted() ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.applyDefaultOrdering(
		r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").
			Where("order_status != ?", "completed"),
	).Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByDateRange(startDate, endDate time.Time) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.applyDefaultOrdering(
		r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").
			Where("COALESCE(production_plan_date, delivery_date) BETWEEN ? AND ?", startDate, endDate),
	).Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByCustomerID(customerID uint) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	err := r.applyDefaultOrdering(
		r.DB.Preload("Customer").Preload("Product").Preload("ProcessCatalog").Preload("BatchDates").
			Where("customer_id = ?", customerID),
	).Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) ListByProductionNo(productionNo string) ([]models.ProductionOrder, error) {
	orders, _, err := r.List(ProductionOrderListOptions{
		ProductionNo: productionNo,
	})
	return orders, err
}

func (r *ProductionOrderRepository) FindByProductionNos(productionNos []string) ([]models.ProductionOrder, error) {
	var orders []models.ProductionOrder
	if len(productionNos) == 0 {
		return orders, nil
	}
	err := r.DB.
		Preload("Customer").
		Preload("Product").
		Where("production_no IN ?", productionNos).
		Find(&orders).Error
	return orders, err
}

func (r *ProductionOrderRepository) List(options ProductionOrderListOptions) ([]models.ProductionOrder, int64, error) {
	var (
		orders []models.ProductionOrder
		total  int64
	)

	countQuery := r.applyListFilters(r.DB.Model(&models.ProductionOrder{}), options)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query := r.applyListFilters(
		r.DB.Model(&models.ProductionOrder{}).
			Preload("Customer").
			Preload("Product").
			Preload("ProcessCatalog").
			Preload("BatchDates"),
		options,
	)
	query = r.applyDefaultOrdering(query)
	if options.Page > 0 && options.PageSize > 0 {
		offset := (options.Page - 1) * options.PageSize
		query = query.Offset(offset).Limit(options.PageSize)
	}

	if err := query.Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	if err := r.fillDispatchedQuantities(orders); err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *ProductionOrderRepository) fillDispatchedQuantities(orders []models.ProductionOrder) error {
	if len(orders) == 0 {
		return nil
	}

	productionNos := make([]string, 0, len(orders))
	for _, order := range orders {
		productionNos = append(productionNos, order.ProductionNo)
	}

	type dispatchedSummary struct {
		ProductionOrderNo string
		DispatchedQty     int
	}
	var summaries []dispatchedSummary
	if err := r.DB.Model(&models.DispatchRecord{}).
		Select("process_tasks.production_order_no, COALESCE(SUM(dispatch_records.dispatch_quantity), 0) AS dispatched_qty").
		Joins("JOIN process_tasks ON process_tasks.task_id = dispatch_records.task_id AND process_tasks.deleted_at IS NULL").
		Where("process_tasks.production_order_no IN ?", productionNos).
		Group("process_tasks.production_order_no").
		Scan(&summaries).Error; err != nil {
		return err
	}

	dispatchedByOrder := make(map[string]int, len(summaries))
	for _, summary := range summaries {
		dispatchedByOrder[summary.ProductionOrderNo] = summary.DispatchedQty
	}
	for index := range orders {
		orders[index].DispatchedQuantity = dispatchedByOrder[orders[index].ProductionNo]
	}
	return nil
}

func (r *ProductionOrderRepository) applyListFilters(query *gorm.DB, options ProductionOrderListOptions) *gorm.DB {
	if keyword := strings.TrimSpace(options.OrderNo); keyword != "" {
		query = query.Where("order_no LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(options.ProductionNo); keyword != "" {
		query = query.Where("production_no LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(options.CustomerName); keyword != "" {
		query = query.Where("customer_name LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(options.ProductName); keyword != "" {
		query = query.Where("product_name LIKE ?", "%"+keyword+"%")
	}
	if keyword := strings.TrimSpace(options.Status); keyword != "" {
		query = query.Where("order_status = ?", keyword)
	} else if len(options.Statuses) > 0 {
		query = query.Where("order_status IN ?", options.Statuses)
	}
	if options.ExcludeScheduled {
		query = query.Where(`
NOT EXISTS (
	SELECT 1
	FROM process_schedule_machines
	WHERE process_schedule_machines.production_order_no = production_orders.production_no
	  AND process_schedule_machines.deleted_at IS NULL
)`)
	}
	if options.StartDate != nil {
		query = query.Where("entry_time >= ?", *options.StartDate)
	}
	if options.EndDate != nil {
		query = query.Where("entry_time <= ?", *options.EndDate)
	}
	return query
}

func (r *ProductionOrderRepository) applyDefaultOrdering(query *gorm.DB) *gorm.DB {
	return query.Order("entry_time DESC").Order("created_at DESC").Order("order_id DESC")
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
