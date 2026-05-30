package repository

import (
	"erp-new/backend/models"
	"strings"

	"gorm.io/gorm"
)

type ProductionCostRateRepository struct {
	DB *gorm.DB
}

func NewProductionCostRateRepository(db *gorm.DB) *ProductionCostRateRepository {
	return &ProductionCostRateRepository{DB: db}
}

func (r *ProductionCostRateRepository) List(productType string) ([]models.ProductionCostRate, error) {
	var list []models.ProductionCostRate
	tx := r.DB.Model(&models.ProductionCostRate{}).Order("id desc")
	productType = strings.TrimSpace(productType)
	if productType != "" {
		tx = tx.Where("product_type LIKE ?", "%"+productType+"%")
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *ProductionCostRateRepository) FindByID(id uint) (*models.ProductionCostRate, error) {
	var item models.ProductionCostRate
	err := r.DB.First(&item, id).Error
	return &item, err
}

func (r *ProductionCostRateRepository) FindByProductType(productType string) (*models.ProductionCostRate, error) {
	var item models.ProductionCostRate
	err := r.DB.Where("product_type = ?", productType).First(&item).Error
	return &item, err
}

func (r *ProductionCostRateRepository) FindByProductTypeExceptID(productType string, id uint) (*models.ProductionCostRate, error) {
	var item models.ProductionCostRate
	err := r.DB.Where("product_type = ? AND id <> ?", productType, id).First(&item).Error
	return &item, err
}

func (r *ProductionCostRateRepository) Create(item *models.ProductionCostRate) error {
	return r.DB.Create(item).Error
}

func (r *ProductionCostRateRepository) Update(item *models.ProductionCostRate) error {
	return r.DB.Model(item).Updates(map[string]interface{}{
		"product_type":            item.ProductType,
		"labor_cost_per_unit":     item.LaborCostPerUnit,
		"equipment_cost_per_unit": item.EquipmentCostPerUnit,
		"overhead_cost_per_unit":  item.OverheadCostPerUnit,
		"remark":                  item.Remark,
	}).Error
}

func (r *ProductionCostRateRepository) Delete(id uint) error {
	return r.DB.Delete(&models.ProductionCostRate{}, id).Error
}
