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

func (r *InspectionEntryRepository) SumByDispatchNo(dispatchNo string) (int, int, error) {
	var result struct {
		QualifiedQty   int
		UnqualifiedQty int
	}
	err := r.DB.Model(&models.InspectionEntry{}).
		Where("dispatch_no = ?", dispatchNo).
		Select("COALESCE(SUM(qualified_qty), 0) AS qualified_qty, COALESCE(SUM(unqualified_qty), 0) AS unqualified_qty").
		Scan(&result).Error
	return result.QualifiedQty, result.UnqualifiedQty, err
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

func (r *InspectionEntryRepository) DispatchTimes(dispatchNos []string) (map[string]string, error) {
	result := make(map[string]string)
	if len(dispatchNos) == 0 {
		return result, nil
	}
	type row struct {
		DispatchNo   string
		DispatchTime string
	}
	var rows []row
	err := r.DB.Model(&models.DispatchRecord{}).
		Where("dispatch_no IN ?", dispatchNos).
		Select("dispatch_no, DATE_FORMAT(dispatch_time, '%Y-%m-%d %H:%i:%s') AS dispatch_time").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.DispatchNo] = item.DispatchTime
	}
	return result, nil
}

type InspectionDispatchListRow struct {
	DispatchNo       string `json:"dispatch_no"`
	OrderNo          string `json:"order_no"`
	ProductName      string `json:"product_name"`
	DispatchQuantity int    `json:"dispatch_quantity"`
	OperatorName     string `json:"operator_name"`
	StepName         string `json:"step_name"`
	DispatchDate     string `json:"dispatch_date"`
}

func (r *InspectionEntryRepository) ListDispatches(keyword string, page, pageSize int) ([]InspectionDispatchListRow, int64, error) {
	var list []InspectionDispatchListRow
	var total int64
	tx := r.DB.Table("dispatch_records AS dr").
		Joins("LEFT JOIN process_tasks AS pt ON pt.task_id = dr.task_id").
		Joins("LEFT JOIN production_orders AS po ON po.production_no = pt.production_order_no")
	if keyword != "" {
		like := "%" + keyword + "%"
		tx = tx.Where("dr.dispatch_no LIKE ? OR pt.production_order_no LIKE ?", like, like)
	}
	tx = tx.Where("dr.status IN ?", []string{"pending", "partial_reported", "reported"})
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := tx.Select("dr.dispatch_no, pt.production_order_no AS order_no, po.product_name, dr.dispatch_quantity, dr.operator_name, pt.step_name, DATE_FORMAT(dr.dispatch_time, '%Y-%m-%d') AS dispatch_date").
		Order("COALESCE(dr.dispatch_time, dr.created_at) DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&list).Error
	return list, total, err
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
