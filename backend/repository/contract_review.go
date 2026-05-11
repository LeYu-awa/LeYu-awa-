package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type ContractReviewRepository struct {
	DB *gorm.DB
}

func NewContractReviewRepository(db *gorm.DB) *ContractReviewRepository {
	return &ContractReviewRepository{DB: db}
}

func (r *ContractReviewRepository) FindAll(purchaseOrderNo, customerName string, isIssued, isApproved *bool, reviewStatus, approvalStatus, issueStatus string) ([]models.ContractReview, error) {
	var list []models.ContractReview
	tx := r.DB.Model(&models.ContractReview{}).Preload("Product").Order("review_id desc")

	if purchaseOrderNo != "" {
		tx = tx.Where("purchase_order_no LIKE ?", "%"+purchaseOrderNo+"%")
	}
	if customerName != "" {
		tx = tx.Where("customer_name LIKE ?", "%"+customerName+"%")
	}
	if isIssued != nil {
		tx = tx.Where("is_issued = ?", *isIssued)
	}
	if isApproved != nil {
		tx = tx.Where("is_approved = ?", *isApproved)
	}
	if reviewStatus != "" {
		tx = tx.Where("review_status = ?", reviewStatus)
	}
	if approvalStatus != "" {
		tx = tx.Where("approval_status = ?", approvalStatus)
	}
	if issueStatus != "" {
		tx = tx.Where("issue_status = ?", issueStatus)
	}

	err := tx.Find(&list).Error
	return list, err
}

func (r *ContractReviewRepository) FindByID(id uint) (*models.ContractReview, error) {
	var item models.ContractReview
	err := r.DB.Preload("Product").First(&item, "review_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ContractReviewRepository) Create(item *models.ContractReview) error {
	return r.DB.Create(item).Error
}

func (r *ContractReviewRepository) Update(item *models.ContractReview) error {
	return r.DB.Save(item).Error
}

func (r *ContractReviewRepository) Delete(id uint) error {
	return r.DB.Delete(&models.ContractReview{}, "review_id = ?", id).Error
}
