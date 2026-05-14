package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type DispatchOrderRepository struct {
	DB *gorm.DB
}

func NewDispatchOrderRepository(db *gorm.DB) *DispatchOrderRepository {
	return &DispatchOrderRepository{DB: db}
}

type DispatchOrderQuery struct {
	DispatchNo  string
	PrintStatus string
	Status      string
	Limit       int
	Offset      int
}

func (r *DispatchOrderRepository) ListDispatchOrders(q DispatchOrderQuery) ([]models.ProcessTask, int64, error) {
	var tasks []models.ProcessTask
	var total int64

	tx := r.DB.Model(&models.ProcessTask{}).Where("dispatch_status = ?", "done")

	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.PrintStatus != "" {
		tx = tx.Where("print_status = ?", q.PrintStatus)
	}

	err := tx.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = tx.Order("dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&tasks).Error
	return tasks, total, err
}

func (r *DispatchOrderRepository) GetTaskByDispatchNo(dispatchNo string) (*models.ProcessTask, error) {
	var task models.ProcessTask
	err := r.DB.Where("dispatch_no = ?", dispatchNo).First(&task).Error
	return &task, err
}

func (r *DispatchOrderRepository) ListDispatchInbounds(q DispatchOrderQuery) ([]models.ProcessTask, int64, error) {
	var tasks []models.ProcessTask
	var total int64

	tx := r.DB.Model(&models.ProcessTask{}).Where("dispatch_status = ?", "done")

	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.Status != "" {
		if q.Status == "pending" {
			tx = tx.Where("inbound_status IN (?, ?)", "none", "partial")
		} else if q.Status == "completed" {
			tx = tx.Where("inbound_status = ?", "completed")
		} else {
			tx = tx.Where("inbound_status = ?", q.Status)
		}
	}

	err := tx.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = tx.Order("dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&tasks).Error
	return tasks, total, err
}

func (r *DispatchOrderRepository) MarkPrinted(id int) error {
	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", id).
		Updates(map[string]interface{}{
			"print_status": "printed",
			"printed_at":   time.Now(),
		}).Error
}

func (r *DispatchOrderRepository) ConfirmInbound(id int, inboundQty int) error {
	var task models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&task).Error; err != nil {
		return err
	}

	newQty := task.InboundQty + inboundQty
	newStatus := "partial"
	if newQty >= task.PlanQuantity {
		newStatus = "completed"
	} else if newQty == 0 {
		newStatus = "none"
	}

	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", id).
		Updates(map[string]interface{}{
			"inbound_qty":    newQty,
			"inbound_status": newStatus,
		}).Error
}

func (r *DispatchOrderRepository) SaveWorkReport(report *models.WorkReport) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(report).Error; err != nil {
			return err
		}

		var task models.ProcessTask
		if err := tx.Where("task_id = ?", report.DispatchID).First(&task).Error; err != nil {
			return err
		}

		newReportedQty := task.ReportedQty + report.ReportQty
		newStatus := "reported"

		return tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", report.DispatchID).
			Updates(map[string]interface{}{
				"reported_qty":  newReportedQty,
				"report_status": newStatus,
			}).Error
	})
}
