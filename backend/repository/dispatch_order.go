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

func (r *DispatchOrderRepository) ListDispatchOrders(q DispatchOrderQuery) ([]models.DispatchRecord, int64, error) {
	var records []models.DispatchRecord
	var total int64

	tx := r.DB.Model(&models.DispatchRecord{}).Preload("ProcessTask")
<<<<<<< HEAD
=======

>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.PrintStatus != "" {
		tx = tx.Joins("JOIN process_tasks pt ON pt.task_id = dispatch_records.task_id").
			Where("pt.print_status = ?", q.PrintStatus)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := tx.Order("dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&records).Error
	return records, total, err
}

func (r *DispatchOrderRepository) GetTaskByDispatchNo(dispatchNo string) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("dispatch_no = ?", dispatchNo).First(&record).Error
	return &record, err
}

func (r *DispatchOrderRepository) GetTaskByID(id int) (*models.ProcessTask, error) {
	var task models.ProcessTask
	err := r.DB.Where("task_id = ?", id).First(&task).Error
	return &task, err
}

func (r *DispatchOrderRepository) ListDispatchInbounds(q DispatchOrderQuery) ([]models.DispatchRecord, int64, error) {
	var records []models.DispatchRecord
	var total int64

	tx := r.DB.Model(&models.DispatchRecord{}).Preload("ProcessTask").
		Joins("JOIN process_tasks pt ON pt.task_id = dispatch_records.task_id")

	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_records.dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.Status != "" {
		if q.Status == "pending" {
			tx = tx.Where("pt.inbound_status IN (?, ?)", "none", "partial")
		} else if q.Status == "completed" {
			tx = tx.Where("pt.inbound_status = ?", "completed")
		} else {
			tx = tx.Where("pt.inbound_status = ?", q.Status)
		}
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := tx.Order("dispatch_records.dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&records).Error
	return records, total, err
}

func (r *DispatchOrderRepository) MarkPrinted(id int) error {
	var record models.DispatchRecord
	if err := r.DB.Where("record_id = ?", id).First(&record).Error; err != nil {
		return err
	}

	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", record.TaskID).
		Updates(map[string]interface{}{
			"print_status": "printed",
			"printed_at":   time.Now(),
		}).Error
}

func (r *DispatchOrderRepository) ConfirmInbound(id int, inboundQty int) error {
	var record models.DispatchRecord
	if err := r.DB.Where("record_id = ?", id).First(&record).Error; err != nil {
		return err
	}

	var task models.ProcessTask
	if err := r.DB.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
		return err
	}

	newQty := task.InboundQty + inboundQty
	newStatus := "partial"
	if newQty >= task.TargetQuantity {
		newStatus = "completed"
	} else if newQty == 0 {
		newStatus = "none"
	}

	dispatchStatus := task.DispatchStatus
	if newStatus == "completed" {
		dispatchStatus = "done"
	}

	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", task.TaskID).
		Updates(map[string]interface{}{
			"inbound_qty":     newQty,
			"inbound_status":  newStatus,
			"dispatch_status": dispatchStatus,
		}).Error
}

func (r *DispatchOrderRepository) SaveWorkReport(report *models.WorkReport) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(report).Error; err != nil {
			return err
		}

		var record models.DispatchRecord
		if err := tx.Where("dispatch_no = ?", report.DispatchNo).First(&record).Error; err != nil {
			return err
		}

<<<<<<< HEAD
=======
		// 更新小派工单
>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
		if err := tx.Model(&models.DispatchRecord{}).
			Where("record_id = ?", record.RecordID).
			Updates(map[string]interface{}{
				"good_quantity":   gorm.Expr("good_quantity + ?", report.QualifiedQty),
				"defect_quantity": gorm.Expr("defect_quantity + ?", report.DefectiveQty),
				"defect_reason":   report.DefectiveReasons,
				"status":          "reported",
			}).Error; err != nil {
			return err
		}

<<<<<<< HEAD
=======
		// 查大派工单
>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
			return err
		}

		newReportedQty := task.ReportedQuantity + report.ReportQty
		newGoodQty := task.GoodQuantity + report.QualifiedQty
		newDefectQty := task.DefectQuantity + report.DefectiveQty

		dispatchStatus := "partial"
		if newGoodQty >= task.TargetQuantity {
			dispatchStatus = "done"
		} else if newReportedQty == 0 {
			dispatchStatus = "in_progress"
		}

		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", task.TaskID).
			Updates(map[string]interface{}{
				"reported_quantity": newReportedQty,
				"good_quantity":     newGoodQty,
				"defect_quantity":   newDefectQty,
				"dispatch_status":   dispatchStatus,
				"report_status":     "reported",
			}).Error; err != nil {
			return err
		}

		if newGoodQty > 0 && newGoodQty < task.TargetQuantity {
			remainingQty := task.TargetQuantity - newGoodQty
			nextDay := task.TaskDate
			if nextDay.IsZero() {
				nextDay = time.Now()
			}
<<<<<<< HEAD
			nextDay = nextDay.Add(24 * time.Hour)

			var nextTask models.ProcessTask
			err := tx.
				Where("production_order_no = ? AND sequence = ? AND task_date = ? AND shift = ? AND machine_name = ? AND dispatch_status = ?",
					task.ProductionOrderNo, task.Sequence, nextDay, task.Shift, task.MachineName, "pending").
				First(&nextTask).Error
			if err == nil {
				return tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", nextTask.TaskID).
					Update("target_quantity", gorm.Expr("target_quantity + ?", remainingQty)).Error
			}
			if err != nil && err != gorm.ErrRecordNotFound {
				return err
			}

			followUpTask := models.ProcessTask{
				ProductionOrderNo: task.ProductionOrderNo,
				ProcessCode:       task.ProcessCode,
				Sequence:          task.Sequence,
				StepName:          task.StepName,
				StepGroup:         task.StepGroup,
				TargetQuantity:    remainingQty,
				ProcessParams:     task.ProcessParams,
				TaskDate:          nextDay,
				Shift:             task.Shift,
				MachineName:       task.MachineName,
				DispatchStatus:    "pending",
				PrintStatus:       "unprinted",
				InboundStatus:     "none",
				ReportStatus:      "none",
				InboundQty:        0,
			}
			return tx.Create(&followUpTask).Error
=======
>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
		}

		return nil
	})
}

func (r *DispatchOrderRepository) SumInboundQtyByProductionOrderNo(productionOrderNo string) (int, error) {
	var total int
	err := r.DB.Model(&models.ProcessTask{}).
		Where("production_order_no = ?", productionOrderNo).
		Select("COALESCE(SUM(inbound_qty), 0)").
		Scan(&total).Error
	return total, err
}
