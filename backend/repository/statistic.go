package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type StatisticRepository struct {
	DB *gorm.DB
}

func NewStatisticRepository(db *gorm.DB) *StatisticRepository {
	return &StatisticRepository{DB: db}
}

func (r *StatisticRepository) SumSalesAmount(start time.Time, endExclusive time.Time) (float64, error) {
	type row struct {
		Total float64 `gorm:"column:total"`
	}
	var out row
	err := r.DB.
		Table("orders o").
		Select("COALESCE(SUM(oi.quantity * oi.unit_price), 0) AS total").
		Joins("JOIN order_items oi ON oi.order_id = o.order_id").
		Where("o.order_date >= ? AND o.order_date < ?", start, endExclusive).
		Scan(&out).Error
	return out.Total, err
}

func (r *StatisticRepository) CountOrders(start time.Time, endExclusive time.Time) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Order{}).
		Where("order_date >= ? AND order_date < ?", start, endExclusive).
		Count(&count).Error
	return count, err
}

func (r *StatisticRepository) CountStockOutTasks() (int64, error) {
	var count int64
	err := r.DB.Model(&models.OrderItem{}).
		Where("delivered_quantity < quantity").
		Count(&count).Error
	return count, err
}

func (r *StatisticRepository) CountStockInTasksByWorkOrderStatus(statuses []string) (int64, error) {
	type row struct {
		Count int64 `gorm:"column:cnt"`
	}
	var out row
	err := r.DB.
		Raw(`
SELECT COUNT(*) AS cnt
FROM work_orders w
LEFT JOIN (
  SELECT work_order_id, COALESCE(SUM(quantity), 0) AS in_qty
  FROM stock_ins
  GROUP BY work_order_id
) si ON si.work_order_id = w.work_order_id
WHERE w.work_status IN ?
  AND w.planned_quantity > COALESCE(si.in_qty, 0)
`, statuses).
		Scan(&out).Error
	return out.Count, err
}

func (r *StatisticRepository) CountInventoryWarning(threshold int) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Inventory{}).
		Where("available_quantity <= ?", threshold).
		Count(&count).Error
	return count, err
}

type SalesTrendRow struct {
	Date             string  `json:"date" gorm:"column:date"`
	WarehouseName    string  `json:"warehouse_name" gorm:"column:warehouse_name"`
	TotalSalesAmount float64 `json:"total_sales_amount" gorm:"column:total_sales_amount"`
}

func (r *StatisticRepository) SalesTrend(start time.Time, endExclusive time.Time) ([]SalesTrendRow, error) {
	var rows []SalesTrendRow
	err := r.DB.
		Raw(`
SELECT DATE(o.order_date) AS date,
       '总仓' AS warehouse_name,
       COALESCE(SUM(oi.quantity * oi.unit_price), 0) AS total_sales_amount
FROM orders o
JOIN order_items oi ON oi.order_id = o.order_id
WHERE o.order_date >= ? AND o.order_date < ?
GROUP BY DATE(o.order_date)
ORDER BY DATE(o.order_date) ASC
`, start, endExclusive).
		Scan(&rows).Error
	return rows, err
}

type SalesTopTenRow struct {
	GoodsName          string `json:"goods_name" gorm:"column:goods_name"`
	TotalSalesQuantity int64  `json:"total_sales_quantity" gorm:"column:total_sales_quantity"`
}

func (r *StatisticRepository) SalesTopTen(start time.Time, endExclusive time.Time, limit int) ([]SalesTopTenRow, error) {
	if limit <= 0 {
		limit = 10
	}
	var rows []SalesTopTenRow
	err := r.DB.
		Raw(`
SELECT p.product_name AS goods_name,
       COALESCE(SUM(oi.quantity), 0) AS total_sales_quantity
FROM orders o
JOIN order_items oi ON oi.order_id = o.order_id
JOIN products p ON p.product_id = oi.product_id
WHERE o.order_date >= ? AND o.order_date < ?
GROUP BY p.product_name
ORDER BY total_sales_quantity DESC
LIMIT ?
`, start, endExclusive, limit).
		Scan(&rows).Error
	return rows, err
}
