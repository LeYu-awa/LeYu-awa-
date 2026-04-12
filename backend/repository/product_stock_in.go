package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
	"time"
)

type ProductStockInRepository struct {
	DB *gorm.DB
}

func NewProductStockInRepository(db *gorm.DB) *ProductStockInRepository {
	return &ProductStockInRepository{DB: db}
}

func (r *ProductStockInRepository) FindAll() ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Order("stock_in_date DESC").Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) FindByID(id uint) (*models.ProductStockIn, error) {
	var stockIn models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").First(&stockIn, id).Error
	if err != nil {
		return nil, err
	}
	return &stockIn, nil
}

func (r *ProductStockInRepository) FindByStockInNo(stockInNo string) (*models.ProductStockIn, error) {
	var stockIn models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Where("stock_in_no = ?", stockInNo).First(&stockIn).Error
	if err != nil {
		return nil, err
	}
	return &stockIn, nil
}

func (r *ProductStockInRepository) FindByInspectionID(inspectionID uint) (*models.ProductStockIn, error) {
	var stockIn models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Where("inspection_id = ?", inspectionID).First(&stockIn).Error
	if err != nil {
		return nil, err
	}
	return &stockIn, nil
}

func (r *ProductStockInRepository) Create(stockIn *models.ProductStockIn) error {
	return r.DB.Create(stockIn).Error
}

func (r *ProductStockInRepository) Update(stockIn *models.ProductStockIn) error {
	return r.DB.Save(stockIn).Error
}

func (r *ProductStockInRepository) Delete(id uint) error {
	return r.DB.Delete(&models.ProductStockIn{}, id).Error
}

func (r *ProductStockInRepository) DeleteByInspectionID(inspectionID uint) error {
	return r.DB.Delete(&models.ProductStockIn{}, "inspection_id = ?", inspectionID).Error
}

func (r *ProductStockInRepository) ListByProductionNo(productionNo string) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Where("production_no = ?", productionNo).Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) ListByPurchaseOrderNo(purchaseOrderNo string) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Where("purchase_order_no = ?", purchaseOrderNo).Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) ListByCustomerCode(customerCode string) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").Preload("Product").Where("customer_code = ?", customerCode).Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) ListByDateRange(startDate, endDate time.Time) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").
		Preload("Product").
		Where("stock_in_date BETWEEN ? AND ?", startDate, endDate).
		Order("stock_in_date DESC").
		Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) ListByMaterialName(materialName string) ([]models.ProductStockIn, error) {
	var stockIns []models.ProductStockIn
	err := r.DB.Preload("Operator").
		Preload("Product").
		Where("material_name LIKE ?", "%"+materialName+"%").
		Find(&stockIns).Error
	return stockIns, err
}

func (r *ProductStockInRepository) GetTotalStockInQuantity(productionNo string, materialName string) (int, error) {
	var total int
	err := r.DB.Model(&models.ProductStockIn{}).
		Where("production_no = ? AND material_name = ?", productionNo, materialName).
		Select("COALESCE(SUM(stock_in_quantity), 0)").
		Scan(&total).Error
	return total, err
}

func (r *ProductStockInRepository) GetStockInSummary() ([]map[string]interface{}, error) {
	var summary []map[string]interface{}
	err := r.DB.Model(&models.ProductStockIn{}).
		Select("product_id, product_code, material_name, product_type, specification, SUM(stock_in_quantity) as total_quantity").
		Group("product_id, product_code, material_name, product_type, specification").
		Scan(&summary).Error
	return summary, err
}
