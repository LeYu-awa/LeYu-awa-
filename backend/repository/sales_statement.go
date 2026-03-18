package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type SalesStatementRepository struct {
	DB *gorm.DB
}

func NewSalesStatementRepository(db *gorm.DB) *SalesStatementRepository {
	return &SalesStatementRepository{DB: db}
}

func (r *SalesStatementRepository) FindByFilter(customerName string, startDate, endDate *time.Time) ([]models.SalesStatementItem, error) {
	var list []models.SalesStatementItem
	tx := r.DB.Model(&models.SalesStatementItem{}).Order("delivery_date asc, statement_id asc")
	if customerName != "" {
		tx = tx.Where("customer_name = ?", customerName)
	}
	if startDate != nil {
		tx = tx.Where("delivery_date >= ?", *startDate)
	}
	if endDate != nil {
		tx = tx.Where("delivery_date <= ?", *endDate)
	}
	err := tx.Find(&list).Error
	return list, err
}
