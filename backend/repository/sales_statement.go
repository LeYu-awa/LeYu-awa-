package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type SalesStatementRepository struct {
	DB *gorm.DB
}

type SalesStatementSummaryResult struct {
	CreatedCount   int     `json:"createdCount"`
	TotalQuantity  int     `json:"totalQuantity"`
	TotalAmount    float64 `json:"totalAmount"`
	SourceRowCount int     `json:"sourceRowCount"`
}

func NewSalesStatementRepository(db *gorm.DB) *SalesStatementRepository {
	return &SalesStatementRepository{DB: db}
}

func (r *SalesStatementRepository) FindByFilter(customerName string, startDate, endDate *time.Time) ([]models.SalesStatementItem, error) {
	var list []models.SalesStatementItem
	tx := r.DB.Model(&models.SalesStatementItem{}).Order("delivery_date asc, statement_id asc")
	if customerName != "" {
		tx = tx.Where("TRIM(customer_name) = TRIM(?)", customerName)
	}
	if startDate != nil {
		tx = tx.Where("delivery_date >= ?", startOfDay(*startDate))
	}
	if endDate != nil {
		tx = tx.Where("delivery_date < ?", nextDay(*endDate))
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *SalesStatementRepository) GenerateSummary(customerName string, startDate, endDate time.Time) (SalesStatementSummaryResult, error) {
	result := SalesStatementSummaryResult{}
	start := startOfDay(startDate)
	endExclusive := nextDay(endDate)

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		delTx := tx.Where("TRIM(customer_name) = TRIM(?) AND delivery_date >= ? AND delivery_date < ?", customerName, start, endExclusive).Delete(&models.SalesStatementItem{})
		if delTx.Error != nil {
			return delTx.Error
		}

		type stockOutRow struct {
			StockOutNo      string
			OutDate         time.Time
			PurchaseOrderNo string
			MaterialName    string
			Specification   string
			Unit            string
			OutQuantity     int
			Price           float64
		}

		var rows []stockOutRow
		if err := tx.Table("product_stock_outs pso").
			Select(`
				pso.stock_out_no,
				pso.out_date,
				pso.purchase_order_no,
				pso.material_name,
				pso.specification,
				pso.unit,
				pso.out_quantity,
				COALESCE(
					(
						SELECT cp.unit_price
						FROM customer_prices cp
						WHERE cp.deleted_at IS NULL
							AND TRIM(cp.customer_name) = TRIM(pso.customer)
							AND TRIM(cp.product_name) = TRIM(pso.material_name)
							AND COALESCE(TRIM(cp.specification), '') = COALESCE(TRIM(pso.specification), '')
						ORDER BY cp.sheet_id DESC, cp.price_id DESC
						LIMIT 1
					),
					pso.price,
					0
				) AS price
			`).
			Where("TRIM(pso.customer) = TRIM(?) AND pso.out_date >= ? AND pso.out_date < ? AND pso.deleted_at IS NULL", customerName, start, endExclusive).
			Order("pso.out_date asc, pso.stock_out_id asc").
			Scan(&rows).Error; err != nil {
			return err
		}

		result.SourceRowCount = len(rows)
		items := make([]models.SalesStatementItem, 0, len(rows))
		for _, row := range rows {
			amount := float64(row.OutQuantity) * row.Price
			result.TotalQuantity += row.OutQuantity
			result.TotalAmount += amount
			items = append(items, models.SalesStatementItem{
				CustomerName:    customerName,
				DeliveryNo:      row.StockOutNo,
				DeliveryDate:    row.OutDate,
				PurchaseOrderNo: row.PurchaseOrderNo,
				ProductName:     row.MaterialName,
				Specification:   row.Specification,
				Unit:            row.Unit,
				Quantity:        row.OutQuantity,
				Price:           row.Price,
				Amount:          amount,
			})
		}

		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		result.CreatedCount = len(items)
		return nil
	})

	return result, err
}

func startOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}

func nextDay(value time.Time) time.Time {
	return startOfDay(value).AddDate(0, 0, 1)
}
