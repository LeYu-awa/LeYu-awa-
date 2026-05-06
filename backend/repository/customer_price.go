package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type CustomerPriceRepository struct {
	DB *gorm.DB
}

func NewCustomerPriceRepository(db *gorm.DB) *CustomerPriceRepository {
	return &CustomerPriceRepository{DB: db}
}

func (r *CustomerPriceRepository) Create(price *models.CustomerPrice) error {
	return r.DB.Create(price).Error
}

func (r *CustomerPriceRepository) List(customerName, productName string) ([]models.CustomerPrice, error) {
	var prices []models.CustomerPrice
	tx := r.DB.Preload("Customer").Preload("Product")
	if customerName != "" {
		tx = tx.Where("customer_name LIKE ?", "%"+customerName+"%")
	}
	if productName != "" {
		tx = tx.Where("product_name LIKE ? OR product_code LIKE ?", "%"+productName+"%", "%"+productName+"%")
	}
	err := tx.Find(&prices).Error
	return prices, err
}

func (r *CustomerPriceRepository) Update(id int, updates map[string]interface{}) error {
	return r.DB.Model(&models.CustomerPrice{}).Where("price_id = ?", id).Updates(updates).Error
}

func (r *CustomerPriceRepository) Delete(id int) error {
	return r.DB.Where("price_id = ?", id).Delete(&models.CustomerPrice{}).Error
}
