package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type SupplierRepository struct {
	DB *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) *SupplierRepository {
	return &SupplierRepository{DB: db}
}

func (r *SupplierRepository) List(name, code string) ([]models.Supplier, error) {
	var list []models.Supplier
	tx := r.DB.Model(&models.Supplier{}).Order("id desc")
	if name != "" {
		tx = tx.Where("supplier_name LIKE ?", "%"+name+"%")
	}
	if code != "" {
		tx = tx.Where("supplier_code LIKE ?", "%"+code+"%")
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *SupplierRepository) FindByID(id uint) (*models.Supplier, error) {
	var item models.Supplier
	err := r.DB.First(&item, id).Error
	return &item, err
}

func (r *SupplierRepository) Create(item *models.Supplier) error {
	return r.DB.Create(item).Error
}

func (r *SupplierRepository) Update(item *models.Supplier) error {
	return r.DB.Save(item).Error
}

func (r *SupplierRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Supplier{}, id).Error
}
