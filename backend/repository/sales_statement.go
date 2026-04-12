package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type SalesStatementRepository struct {
	DB *gorm.DB
}

func NewSalesStatementRepository(db *gorm.DB) *SalesStatementRepository {
	return &SalesStatementRepository{DB: db}
}

func (r *SalesStatementRepository) FindByFilter(customerName string, startDate, endDate *time.Time) ([]models.SalesStatementItem, error) {
	var list []models.SalesStatementItem
	tx := r.DB.Model(&models.SalesStatementItem{}).Order("delivery_date asc, statement_id asc")
	if customerName != "" {
		tx = tx.Where("customer_name = ?", customerName)
	}
	if startDate != nil {
		tx = tx.Where("delivery_date >= ?", *startDate)
	}
	if endDate != nil {
		tx = tx.Where("delivery_date <= ?", *endDate)
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *SalesStatementRepository) GenerateSummary(customerName string, startDate, endDate time.Time) error {
	// Ensure we delete existing statement items for the same customer and date range
	// to avoid duplication if "汇总" is clicked multiple times.
	delTx := r.DB.Where("customer_name = ? AND delivery_date >= ? AND delivery_date <= ?", customerName, startDate, endDate).Delete(&models.SalesStatementItem{})
	if delTx.Error != nil {
		return delTx.Error
	}

	// Query product stock outs to generate statement items
	// We need to join with customer prices to get the price
	// Note: We use the OutDate as the DeliveryDate
	type Result struct {
		StockOutNo      string
		OutDate         time.Time
		PurchaseOrderNo string
		MaterialName    string
		Specification   string
		Unit            string
		OutQuantity     int
		Price           float64
	}

	var results []Result
	err := r.DB.Table("product_stock_outs pso").
		Select(`
			pso.stock_out_no, 
			pso.out_date, 
			pso.purchase_order_no, 
			pso.material_name, 
			pso.specification, 
			pso.unit, 
			pso.out_quantity, 
			COALESCE(cp.unit_price, pso.price, 0) as price
		`).
		Joins(`LEFT JOIN customer_prices cp ON cp.customer_name = pso.customer AND cp.product_name = pso.material_name AND (cp.specification = pso.specification OR (cp.specification IS NULL AND pso.specification IS NULL) OR (cp.specification = '' AND pso.specification = ''))`).
		Where("pso.customer = ? AND pso.out_date >= ? AND pso.out_date <= ? AND pso.deleted_at IS NULL", customerName, startDate, endDate).
		Scan(&results).Error

	if err != nil {
		return err
	}

	// Insert new statement items
	var items []models.SalesStatementItem
	for _, res := range results {
		amount := float64(res.OutQuantity) * res.Price
		items = append(items, models.SalesStatementItem{
			CustomerName:    customerName,
			DeliveryNo:      res.StockOutNo,
			DeliveryDate:    res.OutDate,
			PurchaseOrderNo: res.PurchaseOrderNo,
			ProductName:     res.MaterialName,
			Specification:   res.Specification,
			Unit:            res.Unit,
			Quantity:        res.OutQuantity,
			Price:           res.Price,
			Amount:          amount,
		})
	}

	if len(items) > 0 {
		return r.DB.Create(&items).Error
	}

	return nil
}
