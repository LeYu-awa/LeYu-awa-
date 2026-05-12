package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type ProcessCatalogRepository struct {
	DB *gorm.DB
}

func NewProcessCatalogRepository(db *gorm.DB) *ProcessCatalogRepository {
	return &ProcessCatalogRepository{DB: db}
}

func (r *ProcessCatalogRepository) List() ([]models.ProcessCatalog, error) {
	var list []models.ProcessCatalog
	err := r.DB.Order("process_code asc").Find(&list).Error
	return list, err
}

func (r *ProcessCatalogRepository) Create(item *models.ProcessCatalog) error {
	return r.DB.Create(item).Error
}

func (r *ProcessCatalogRepository) FindByProcessCode(processCode string) (*models.ProcessCatalog, error) {
	var item models.ProcessCatalog
	if err := r.DB.Where("process_code = ?", processCode).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProcessCatalogRepository) DeleteByProcessCode(processCode string) error {
	return r.DB.Unscoped().Where("process_code = ?", processCode).Delete(&models.ProcessCatalog{}).Error
}

func (r *ProcessCatalogRepository) Update(id uint, item *models.ProcessCatalog) error {
	item.CatalogID = int(id)
	return r.DB.Model(&models.ProcessCatalog{}).Where("catalog_id = ?", id).Updates(map[string]interface{}{
		"process_code": item.ProcessCode,
		"remark":       item.Remark,
	}).Error
}

func (r *ProcessCatalogRepository) Delete(id uint) error {
	// 使用硬删除，避免软删除造成唯一键冲突
	return r.DB.Unscoped().Delete(&models.ProcessCatalog{}, "catalog_id = ?", id).Error
}
