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
	DispatchNo        string
	PrintStatus       string
	Status            string
	ProductionOrderNo string
	ReportStatus      string
	Limit             int
	Offset            int
}

func (r *DispatchOrderRepository) ListDispatchOrders(q DispatchOrderQuery) ([]models.DispatchRecord, int64, error) {
	var records []models.DispatchRecord
	var total int64

	tx := r.DB.Model(&models.DispatchRecord{}).Preload("ProcessTask")

	if q.DispatchNo != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+q.DispatchNo+"%")
	}
	if q.ProductionOrderNo != "" {
		tx = tx.Joins("JOIN process_tasks pto ON pto.task_id = dispatch_records.task_id").
			Where("pto.production_order_no LIKE ?", "%"+q.ProductionOrderNo+"%")
	}
	if q.ReportStatus != "" {
		tx = tx.Where("dispatch_records.status = ?", q.ReportStatus)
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
			tx = tx.Where("pt.inbound_status IN (?, ?, ?)", "none", "pending", "partial")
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
		if task.InboundStatus == "pending" {
			newStatus = "pending"
		} else {
			newStatus = "none"
		}
	}

	dispatchStatus := task.DispatchStatus
	if newStatus == "completed" {
		dispatchStatus = "done"
	}

	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", id).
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

		// report.DispatchNo 对应小派工单的单号
		var record models.DispatchRecord
		if err := tx.Where("dispatch_no = ?", report.DispatchNo).First(&record).Error; err != nil {
			return err
		}

		// 更新小派工单
		newRecordReportedQty := record.ReportedQuantity + report.ReportQty
		newRecordGoodQty := record.GoodQuantity + report.QualifiedQty
		newRecordDefectQty := record.DefectQuantity + report.DefectiveQty

		recordStatus := "pending"
		if newRecordReportedQty >= record.DispatchQuantity {
			recordStatus = "reported"
		} else if newRecordReportedQty > 0 {
			recordStatus = "partial_reported"
		}

		if err := tx.Model(&models.DispatchRecord{}).
			Where("dispatch_no = ?", report.DispatchNo).
			Updates(map[string]interface{}{
				"reported_quantity": newRecordReportedQty,
				"good_quantity":     newRecordGoodQty,
				"defect_quantity":   newRecordDefectQty,
				"defect_reason":     report.DefectiveReasons,
				"status":            recordStatus,
			}).Error; err != nil {
			return err
		}

		// 查大派工单
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
			return err
		}

		newReportedQty := task.ReportedQuantity + report.ReportQty
		newGoodQty := task.GoodQuantity + report.QualifiedQty
		newDefectQty := task.DefectQuantity + report.DefectiveQty

		// 如果累计报工数量已经达到或超过原来的派工目标数量，说明本工序已经全数完工
		// 此时，需要将实际的合格数量作为新的 TargetQuantity（为了让后续工序和入库上限正确）
		finalTargetQty := task.TargetQuantity
		if newReportedQty >= task.TargetQuantity {
			finalTargetQty = newGoodQty
		}

		dispatchStatus := "partial"
		if newGoodQty >= finalTargetQty {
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
				"target_quantity":   finalTargetQty,
			}).Error; err != nil {
			return err
		}

		// 级联更新下一道工序的目标数量 (如果是完成)
		var nextTask models.ProcessTask
		errNext := tx.Where("production_order_no = ? AND sequence > ?", task.ProductionOrderNo, task.Sequence).
			Order("sequence asc").
			First(&nextTask).Error

		if errNext == nil { // 找到了下一道工序
			if dispatchStatus == "done" {
				tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", nextTask.TaskID).
					Updates(map[string]interface{}{
						"target_quantity": newGoodQty,
					})
			}
		} else { // 找不到下一道工序，说明是最后一道工序
			// 如果是最后一道工序，自动生成待入库记录 (inbound_status 更新为 pending)
			if task.InboundStatus == "none" {
				tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", task.TaskID).
					Updates(map[string]interface{}{
						"inbound_status": "pending",
					})
			}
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
