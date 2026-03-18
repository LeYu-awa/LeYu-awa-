package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type MaterialRecordRepository struct {
	DB *gorm.DB
}

func NewMaterialRecordRepository(db *gorm.DB) *MaterialRecordRepository {
	return &MaterialRecordRepository{DB: db}
}

func (r *MaterialRecordRepository) FindAll(filters map[string]string) ([]models.MaterialRecord, error) {
	var list []models.MaterialRecord
	tx := r.DB.Model(&models.MaterialRecord{}).Order("record_id desc")

	if v := filters["materialCode"]; v != "" {
		tx = tx.Where("material_code LIKE ?", "%"+v+"%")
	}
	if v := filters["manufacturer"]; v != "" {
		tx = tx.Where("manufacturer LIKE ?", "%"+v+"%")
	}
	if v := filters["materialName"]; v != "" {
		tx = tx.Where("material_name LIKE ?", "%"+v+"%")
	}
	if v := filters["materialType"]; v != "" {
		tx = tx.Where("material_type LIKE ? OR material_type1 LIKE ?", "%"+v+"%", "%"+v+"%")
	}
	if v := filters["spec"]; v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}

	err := tx.Find(&list).Error
	return list, err
}

func (r *MaterialRecordRepository) FindByID(id uint) (*models.MaterialRecord, error) {
	var item models.MaterialRecord
	err := r.DB.First(&item, "record_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *MaterialRecordRepository) Create(item *models.MaterialRecord) error {
	return r.DB.Create(item).Error
}

func (r *MaterialRecordRepository) Update(item *models.MaterialRecord) error {
	return r.DB.Save(item).Error
}

func (r *MaterialRecordRepository) Delete(id uint) error {
	return r.DB.Delete(&models.MaterialRecord{}, "record_id = ?", id).Error
}
