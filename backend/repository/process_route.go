package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type ProcessRouteRepository struct {
	DB *gorm.DB
}

func NewProcessRouteRepository(db *gorm.DB) *ProcessRouteRepository {
	return &ProcessRouteRepository{DB: db}
}

func (r *ProcessRouteRepository) ListByProcessCode(processCode string) ([]models.ProcessRoute, error) {
	var routes []models.ProcessRoute
	err := r.DB.Where("process_code = ?", processCode).Order("sequence asc").Find(&routes).Error
	return routes, err
}

func (r *ProcessRouteRepository) Exists(processCode string) (bool, error) {
	var count int64
	err := r.DB.Model(&models.ProcessRoute{}).Where("process_code = ?", processCode).Count(&count).Error
	return count > 0, err
}

func (r *ProcessRouteRepository) Replace(processCode string, routes []models.ProcessRoute) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_code = ?", processCode).Delete(&models.ProcessRoute{}).Error; err != nil {
			return err
		}
		if len(routes) > 0 {
			if err := tx.Create(&routes).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessRouteRepository) DeleteByProcessCode(processCode string) error {
	return r.DB.Where("process_code = ?", processCode).Delete(&models.ProcessRoute{}).Error
}
