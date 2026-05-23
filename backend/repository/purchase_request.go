package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type PurchaseRequestRepository struct {
	DB *gorm.DB
}

func NewPurchaseRequestRepository(db *gorm.DB) *PurchaseRequestRepository {
	return &PurchaseRequestRepository{DB: db}
}

func (r *PurchaseRequestRepository) FindAll(requestNo, department string) ([]models.PurchaseRequest, error) {
	var requests []models.PurchaseRequest
	db := r.DB.Preload("Applicant").Preload("Items")
	if requestNo != "" {
		db = db.Where("request_no LIKE ?", "%"+requestNo+"%")
	}
	if department != "" {
		db = db.Where("department LIKE ?", "%"+department+"%")
	}
	err := db.Find(&requests).Error
	return requests, err
}

func (r *PurchaseRequestRepository) FindByID(id uint) (*models.PurchaseRequest, error) {
	var request models.PurchaseRequest
	err := r.DB.Preload("Applicant").Preload("Items").First(&request, id).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *PurchaseRequestRepository) FindByRequestNo(requestNo string) (*models.PurchaseRequest, error) {
	var request models.PurchaseRequest
	err := r.DB.Preload("Applicant").Preload("Items").Where("request_no = ?", requestNo).First(&request).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *PurchaseRequestRepository) Create(request *models.PurchaseRequest) error {
	return r.DB.Create(request).Error
}

func (r *PurchaseRequestRepository) CreateWithItems(request *models.PurchaseRequest) error {
	return r.DB.Create(request).Error
}

func (r *PurchaseRequestRepository) Update(request *models.PurchaseRequest) error {
	return r.DB.Save(request).Error
}

func (r *PurchaseRequestRepository) UpdateWithItems(request *models.PurchaseRequest) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 更新主表
		if err := tx.Save(request).Error; err != nil {
			return err
		}
		// 2. 删除旧的明细
		if err := tx.Where("request_id = ?", request.RequestID).Delete(&models.PurchaseRequestItem{}).Error; err != nil {
			return err
		}
		// 3. 重新创建明细 (确保 Items 中的 RequestID 正确)
		for i := range request.Items {
			request.Items[i].RequestID = request.RequestID
			request.Items[i].ItemID = 0 // 重置 ID 确保是新增
		}
		if len(request.Items) > 0 {
			return tx.Create(&request.Items).Error
		}
		return nil
	})
}

func (r *PurchaseRequestRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("request_id = ?", id).Delete(&models.PurchaseRequestItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.PurchaseRequest{}, id).Error
	})
}

func (r *PurchaseRequestRepository) UpdateStatus(id uint, status string) error {
	return r.DB.Model(&models.PurchaseRequest{}).Where("request_id = ?", id).Update("request_status", status).Error
}

func (r *PurchaseRequestRepository) UpdateStatusAndRemark(id uint, status, remark string) error {
	return r.DB.Model(&models.PurchaseRequest{}).Where("request_id = ?", id).Updates(map[string]any{
		"request_status": status,
		"remark":         remark,
	}).Error
}

func (r *PurchaseRequestRepository) ListByStatus(status string) ([]models.PurchaseRequest, error) {
	var requests []models.PurchaseRequest
	err := r.DB.Preload("Applicant").Preload("Items").Where("request_status = ?", status).Find(&requests).Error
	return requests, err
}

func (r *PurchaseRequestRepository) ListByDepartment(department string) ([]models.PurchaseRequest, error) {
	var requests []models.PurchaseRequest
	err := r.DB.Preload("Applicant").Preload("Items").Where("department = ?", department).Find(&requests).Error
	return requests, err
}
