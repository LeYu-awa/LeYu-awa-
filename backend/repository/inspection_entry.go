package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type InspectionEntryRepository struct {
	DB *gorm.DB
}

func NewInspectionEntryRepository(db *gorm.DB) *InspectionEntryRepository {
	return &InspectionEntryRepository{DB: db}
}

func (r *InspectionEntryRepository) FindByDispatchNo(dispatchNo string) (*models.InspectionEntry, error) {
	var item models.InspectionEntry
	err := r.DB.Where("dispatch_no = ?", dispatchNo).Order("inspection_id desc").First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *InspectionEntryRepository) FindAll(dispatchNo, orderNo string) ([]models.InspectionEntry, error) {
	var list []models.InspectionEntry
	tx := r.DB.Model(&models.InspectionEntry{}).Order("inspection_id desc")
	if dispatchNo != "" {
		tx = tx.Where("dispatch_no = ?", dispatchNo)
	}
	if orderNo != "" {
		tx = tx.Where("order_no = ?", orderNo)
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *InspectionEntryRepository) ListByOrderNo(orderNo string) ([]models.InspectionEntry, error) {
	var list []models.InspectionEntry
	err := r.DB.Where("order_no = ?", orderNo).Order("inspection_id desc").Find(&list).Error
	return list, err
}

func (r *InspectionEntryRepository) SumQualifiedByOrderNo(orderNo string) (int, error) {
	var total int
	err := r.DB.Model(&models.InspectionEntry{}).
		Where("order_no = ?", orderNo).
		Select("COALESCE(SUM(qualified_qty), 0)").
		Scan(&total).Error
	return total, err
}

func (r *InspectionEntryRepository) FindByID(id uint) (*models.InspectionEntry, error) {
	var item models.InspectionEntry
	err := r.DB.First(&item, "inspection_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *InspectionEntryRepository) Create(item *models.InspectionEntry) error {
	return r.DB.Create(item).Error
}

func (r *InspectionEntryRepository) Update(item *models.InspectionEntry) error {
	return r.DB.Save(item).Error
}

func (r *InspectionEntryRepository) Delete(id uint) error {
	return r.DB.Delete(&models.InspectionEntry{}, "inspection_id = ?", id).Error
}
