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

<<<<<<< HEAD
	tx := r.DB.Model(&models.ProcessTask{}).Where("dispatch_no <> ''")
=======
	tx := r.DB.Model(&models.DispatchRecord{}).Preload("ProcessTask")
>>>>>>> f4857591e6b07ed7fa3b9366a0ccb011f96bd3e5

	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.PrintStatus != "" {
		tx = tx.Joins("JOIN process_tasks pt ON pt.task_id = dispatch_records.task_id").
			Where("pt.print_status = ?", q.PrintStatus)
	}

	err := tx.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = tx.Order("dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&records).Error
	return records, total, err
}

func (r *DispatchOrderRepository) GetTaskByDispatchNo(dispatchNo string) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("dispatch_no = ?", dispatchNo).First(&record).Error
	return &record, err
}

<<<<<<< HEAD
func (r *DispatchOrderRepository) GetTaskByID(id int) (*models.ProcessTask, error) {
	var task models.ProcessTask
	err := r.DB.Where("task_id = ?", id).First(&task).Error
	return &task, err
}

func (r *DispatchOrderRepository) ListDispatchInbounds(q DispatchOrderQuery) ([]models.ProcessTask, int64, error) {
	var tasks []models.ProcessTask
	var total int64

	tx := r.DB.Model(&models.ProcessTask{}).Where("dispatch_no <> ''")
=======
func (r *DispatchOrderRepository) ListDispatchInbounds(q DispatchOrderQuery) ([]models.DispatchRecord, int64, error) {
	var records []models.DispatchRecord
	var total int64

	tx := r.DB.Model(&models.DispatchRecord{}).Preload("ProcessTask").
		Joins("JOIN process_tasks pt ON pt.task_id = dispatch_records.task_id")
>>>>>>> f4857591e6b07ed7fa3b9366a0ccb011f96bd3e5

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

	err := tx.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = tx.Order("dispatch_records.dispatch_time desc").Offset(q.Offset).Limit(q.Limit).Find(&records).Error
	return records, total, err
}

func (r *DispatchOrderRepository) ListTasksByViewStatus(status string) ([]models.ProcessTask, error) {
	var tasks []models.ProcessTask
	tx := r.DB.Model(&models.ProcessTask{})

	switch status {
	case "pending":
		tx = tx.Where("dispatch_status = ?", "pending")
	case "material_missing":
		tx = tx.Where("dispatch_status = ?", "material_missing")
	case "in_progress":
		tx = tx.Where("dispatch_no <> '' AND inbound_status <> ?", "completed")
	case "partial":
		tx = tx.Where("dispatch_no <> ''").Where("(reported_qty > 0 AND reported_qty < plan_quantity) OR (inbound_qty > 0 AND inbound_qty < plan_quantity) OR dispatch_status = ?", "partial")
	case "done":
		tx = tx.Where("inbound_status = ? OR dispatch_status = ?", "completed", "done")
	default:
		tx = tx.Where("dispatch_status = ?", status)
	}

	err := tx.Order("task_date asc").Order("sequence asc").Order("machine_name asc").Find(&tasks).Error
	return tasks, err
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
		Where("task_id = ?", id).
		Updates(map[string]interface{}{
			"inbound_qty":    newQty,
			"inbound_status": newStatus,
			"dispatch_status": dispatchStatus,
		}).Error
}

func (r *DispatchOrderRepository) SaveWorkReport(report *models.WorkReport) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(report).Error; err != nil {
			return err
		}

		// report.DispatchNo 对应小派工单的单号
		var record models.DispatchRecord
		if err := tx.Where("dispatch_no = ?", report.DispatchNo).First(&record).Error; err != nil {
			return err
		}

<<<<<<< HEAD
		newReportedQty := task.ReportedQty + report.ReportQty
		reportStatus := "reported"
		dispatchStatus := "in_progress"
		if newReportedQty >= task.PlanQuantity {
			dispatchStatus = "done"
		} else if newReportedQty > 0 {
			dispatchStatus = "partial"
		}

		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", report.DispatchID).
			Updates(map[string]interface{}{
				"reported_qty":    newReportedQty,
				"report_status":   reportStatus,
				"dispatch_status": dispatchStatus,
=======
		// 更新小派工单
		if err := tx.Model(&models.DispatchRecord{}).
			Where("dispatch_no = ?", report.DispatchNo).
			Updates(map[string]interface{}{
				"good_quantity":   report.QualifiedQty,
				"defect_quantity": report.DefectiveQty,
				"defect_reason":   report.DefectiveReasons,
				"status":          "reported",
>>>>>>> f4857591e6b07ed7fa3b9366a0ccb011f96bd3e5
			}).Error; err != nil {
			return err
		}

<<<<<<< HEAD
		if newReportedQty > 0 && newReportedQty < task.PlanQuantity {
			remainingQty := task.PlanQuantity - newReportedQty
			nextDay := task.TaskDate
			if nextDay.IsZero() {
				nextDay = time.Now()
			}
			nextDay = nextDay.Add(24 * time.Hour)

			var nextTask models.ProcessTask
			err := tx.
				Where("production_order_no = ? AND sequence = ? AND task_date = ? AND shift = ? AND machine_name = ? AND dispatch_status = ? AND dispatch_no = ''",
					task.ProductionOrderNo, task.Sequence, nextDay, task.Shift, task.MachineName, "pending").
				First(&nextTask).Error
			if err == nil {
				return tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", nextTask.TaskID).
					Update("plan_quantity", gorm.Expr("plan_quantity + ?", remainingQty)).Error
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
				PlanQuantity:      remainingQty,
				ProcessParams:     task.ProcessParams,
				TaskDate:          nextDay,
				Shift:             task.Shift,
				DispatchStatus:    "pending",
				DispatchNo:        "",
				DispatchShift:     task.DispatchShift,
				MachineName:       task.MachineName,
				OperatorName:      "",
				DispatchTime:      nil,
				PrintStatus:       "unprinted",
				InboundStatus:     "none",
				ReportStatus:      "none",
				InboundQty:        0,
				ReportedQty:       0,
				PrintedAt:         nil,
			}
			return tx.Create(&followUpTask).Error
=======
		// 查大派工单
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
		
		// 级联更新下一道工序的目标数量 (如果是完成)
		if dispatchStatus == "done" {
			var nextTask models.ProcessTask
			err := tx.Where("production_order_no = ? AND sequence > ?", task.ProductionOrderNo, task.Sequence).
				Order("sequence asc").
				First(&nextTask).Error
			if err == nil { // 找到了下一道工序
				tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", nextTask.TaskID).
					Updates(map[string]interface{}{
						"target_quantity": newGoodQty,
					})
			}
>>>>>>> f4857591e6b07ed7fa3b9366a0ccb011f96bd3e5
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
