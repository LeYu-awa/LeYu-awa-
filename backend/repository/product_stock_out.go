package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type ProductStockOutRepository struct {
	DB *gorm.DB
}

func NewProductStockOutRepository(db *gorm.DB) *ProductStockOutRepository {
	return &ProductStockOutRepository{DB: db}
}

func (r *ProductStockOutRepository) FindAll() ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").Order("out_date DESC").Find(&stockOuts).Error
	return stockOuts, err
}

func (r *ProductStockOutRepository) FindByID(id uint) (*models.ProductStockOut, error) {
	var stockOut models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").First(&stockOut, id).Error
	if err != nil {
		return nil, err
	}
	return &stockOut, nil
}

func (r *ProductStockOutRepository) Create(stockOut *models.ProductStockOut) error {
	return r.DB.Create(stockOut).Error
}

func (r *ProductStockOutRepository) CountByOutDate(outDate time.Time) (int64, error) {
	var count int64
	start := time.Date(outDate.Year(), outDate.Month(), outDate.Day(), 0, 0, 0, 0, outDate.Location())
	end := start.Add(24 * time.Hour)
	err := r.DB.Model(&models.ProductStockOut{}).
		Where("out_date >= ? AND out_date < ?", start, end).
		Count(&count).Error
	return count, err
}

func (r *ProductStockOutRepository) Update(stockOut *models.ProductStockOut) error {
	return r.DB.Save(stockOut).Error
}

func (r *ProductStockOutRepository) Delete(id uint) error {
	return r.DB.Delete(&models.ProductStockOut{}, id).Error
}

func (r *ProductStockOutRepository) ListByProductionNo(productionNo string) ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").
		Where("production_no = ?", productionNo).Find(&stockOuts).Error
	return stockOuts, err
}

func (r *ProductStockOutRepository) SumCompletedOutQuantityByProductionNo(productionNo string) (int, error) {
	var outTotal int
	err := r.DB.Model(&models.ProductStockOut{}).
		Where("production_no = ?", productionNo).
		Where("out_status = ?", "completed").
		Select("COALESCE(SUM(out_quantity), 0)").
		Scan(&outTotal).Error
	if err != nil {
		return 0, err
	}

	var returnTotal int
	err = r.DB.Model(&models.ProductStockReturn{}).
		Joins("JOIN product_stock_outs ON product_stock_outs.stock_out_id = product_stock_returns.stock_out_id").
		Where("product_stock_outs.production_no = ?", productionNo).
		Where("product_stock_outs.out_status = ?", "completed").
		Select("COALESCE(SUM(product_stock_returns.return_quantity), 0)").
		Scan(&returnTotal).Error
	if err != nil {
		return 0, err
	}

	total := outTotal - returnTotal
	if total < 0 {
		total = 0
	}
	return total, nil
}

func (r *ProductStockOutRepository) ListByStockInNo(stockInNo string) ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").
		Where("stock_in_no = ?", stockInNo).Find(&stockOuts).Error
	return stockOuts, err
}

func (r *ProductStockOutRepository) ListByCustomer(customer string) ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").
		Where("customer = ?", customer).Find(&stockOuts).Error
	return stockOuts, err
}

func (r *ProductStockOutRepository) ListByDateRange(startDate, endDate time.Time) ([]models.ProductStockOut, error) {
	var stockOuts []models.ProductStockOut
	err := r.DB.Preload("StockIn").Preload("StockIn.Product").Preload("Product").Preload("Recipient").Preload("OutPerson").
		Where("out_date BETWEEN ? AND ?", startDate, endDate).
		Order("out_date DESC").
		Find(&stockOuts).Error
	return stockOuts, err
}

func (r *ProductStockOutRepository) GetAvailableStock(specification, materialName, productType, customerCode, productionNo, startDate, endDate string) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	query := r.DB.Model(&models.ProductStockIn{}).Preload("Product")

	if specification != "" {
		query = query.Where("specification LIKE ?", "%"+specification+"%")
	}
	if materialName != "" {
		query = query.Where("material_name LIKE ?", "%"+materialName+"%")
	}
	if productType != "" {
		query = query.Where("product_type LIKE ?", "%"+productType+"%")
	}
	if customerCode != "" {
		query = query.Where("customer_code LIKE ?", "%"+customerCode+"%")
	}
	if productionNo != "" {
		query = query.Where("production_no LIKE ?", "%"+productionNo+"%")
	}
	if startDate != "" {
		query = query.Where("DATE(stock_in_date) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(stock_in_date) <= ?", endDate)
	}

	err := query.Order("stock_in_date DESC").Order("stock_in_id DESC").Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockOutRepository) SumOutQuantityByStockInIDs(stockInIDs []int) (map[int]int, error) {
	result := make(map[int]int)
	if len(stockInIDs) == 0 {
		return result, nil
	}

	type stockOutAggregate struct {
		StockInID   int `gorm:"column:stock_in_id"`
		OutQuantity int `gorm:"column:out_quantity"`
	}

	var rows []stockOutAggregate
	err := r.DB.Model(&models.ProductStockOut{}).
		Select("stock_in_id, COALESCE(SUM(out_quantity), 0) AS out_quantity").
		Where("stock_in_id IN ?", stockInIDs).
		Where("out_status IN ?", []string{"pending", "approved", "completed"}).
		Group("stock_in_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		result[row.StockInID] = row.OutQuantity
	}

	return result, nil
}

func (r *ProductStockOutRepository) CreateReturn(stockReturn *models.ProductStockReturn) error {
	return r.DB.Create(stockReturn).Error
}

func (r *ProductStockOutRepository) SumReturnQuantityByStockOutID(stockOutID uint) (int, error) {
	var total int
	err := r.DB.Model(&models.ProductStockReturn{}).
		Where("stock_out_id = ?", stockOutID).
		Select("COALESCE(SUM(return_quantity), 0)").
		Scan(&total).Error
	return total, err
}

func (r *ProductStockOutRepository) ListReturnsByStockOutID(stockOutID uint) ([]models.ProductStockReturn, error) {
	var returns []models.ProductStockReturn
	err := r.DB.Where("stock_out_id = ?", stockOutID).
		Preload("ReturnPerson").
		Find(&returns).Error
	return returns, err
}
