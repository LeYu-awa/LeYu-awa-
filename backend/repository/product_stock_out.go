package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
	"time"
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

	err := query.Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockOutRepository) CreateReturn(stockReturn *models.ProductStockReturn) error {
	return r.DB.Create(stockReturn).Error
}

func (r *ProductStockOutRepository) ListReturnsByStockOutID(stockOutID uint) ([]models.ProductStockReturn, error) {
	var returns []models.ProductStockReturn
	err := r.DB.Where("stock_out_id = ?", stockOutID).
		Preload("ReturnPerson").
		Find(&returns).Error
	return returns, err
}
