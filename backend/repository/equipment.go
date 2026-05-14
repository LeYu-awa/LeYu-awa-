package repository

import (
	"erp-new/backend/models"
	"strings"

	"gorm.io/gorm"
)

type EquipmentRepository struct {
	DB *gorm.DB
}

func NewEquipmentRepository(db *gorm.DB) *EquipmentRepository {
	return &EquipmentRepository{DB: db}
}

func (r *EquipmentRepository) List(name, category string, statuses []string) ([]models.Equipment, error) {
	var list []models.Equipment
	tx := r.DB.Model(&models.Equipment{}).Order("id desc")
	name = strings.TrimSpace(name)
	category = strings.TrimSpace(category)
	if name != "" {
		tx = tx.Where("equipment_name LIKE ? OR equipment_code LIKE ?", "%"+name+"%", "%"+name+"%")
	}
	if category != "" {
		tx = tx.Where("category = ?", category)
	}
	if len(statuses) > 0 {
		tx = tx.Where("status IN ?", statuses)
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *EquipmentRepository) FindByID(id uint) (*models.Equipment, error) {
	var item models.Equipment
	err := r.DB.First(&item, id).Error
	return &item, err
}

func (r *EquipmentRepository) FindByName(name string) (*models.Equipment, error) {
	var item models.Equipment
	err := r.DB.Where("equipment_name = ?", name).First(&item).Error
	return &item, err
}

func (r *EquipmentRepository) FindByCode(code string) (*models.Equipment, error) {
	var item models.Equipment
	err := r.DB.Where("equipment_code = ?", code).First(&item).Error
	return &item, err
}

func (r *EquipmentRepository) FindByNameExceptID(name string, id uint) (*models.Equipment, error) {
	var item models.Equipment
	err := r.DB.Where("equipment_name = ? AND id <> ?", name, id).First(&item).Error
	return &item, err
}

func (r *EquipmentRepository) FindByCodeExceptID(code string, id uint) (*models.Equipment, error) {
	var item models.Equipment
	err := r.DB.Where("equipment_code = ? AND id <> ?", code, id).First(&item).Error
	return &item, err
}

func (r *EquipmentRepository) Create(item *models.Equipment) error {
	return r.DB.Create(item).Error
}

func (r *EquipmentRepository) Update(item *models.Equipment) error {
	return r.DB.Model(item).Updates(map[string]interface{}{
		"equipment_code": item.EquipmentCode,
		"equipment_name": item.EquipmentName,
		"category":       item.Category,
		"status":         item.Status,
		"location":       item.Location,
		"remark":         item.Remark,
	}).Error
}

func (r *EquipmentRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Equipment{}, id).Error
}
