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
<<<<<<< HEAD
=======

>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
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
			tx = tx.Where("pt.inbound_status IN (?, ?, ?)", "none", "pending", "partial")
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
<<<<<<< HEAD
>>>>>>> df9ace52b99e2eb99b54732e21d7256ffc0ae00e
=======
		newRecordReportedQty := record.ReportedQuantity + report.ReportQty
		newRecordGoodQty := record.GoodQuantity + report.QualifiedQty
		newRecordDefectQty := record.DefectQuantity + report.DefectiveQty

		recordStatus := "pending"
		if newRecordReportedQty >= record.DispatchQuantity {
			recordStatus = "reported"
		} else if newRecordReportedQty > 0 {
			recordStatus = "partial_reported"
		}

>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
		if err := tx.Model(&models.DispatchRecord{}).
			Where("record_id = ?", record.RecordID).
			Updates(map[string]interface{}{
<<<<<<< HEAD
				"good_quantity":   gorm.Expr("good_quantity + ?", report.QualifiedQty),
				"defect_quantity": gorm.Expr("defect_quantity + ?", report.DefectiveQty),
				"defect_reason":   report.DefectiveReasons,
				"status":          "reported",
=======
				"reported_quantity": newRecordReportedQty,
				"good_quantity":     newRecordGoodQty,
				"defect_quantity":   newRecordDefectQty,
				"defect_reason":     report.DefectiveReasons,
				"status":            recordStatus,
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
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

<<<<<<< HEAD
=======
		// 如果累计报工数量已经达到或超过原来的派工目标数量，说明本工序已经全数完工
		// 此时，需要将实际的合格数量作为新的 TargetQuantity（为了让后续工序和入库上限正确）
		finalTargetQty := task.TargetQuantity
		if newReportedQty >= task.TargetQuantity {
			finalTargetQty = newGoodQty
		}

>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
		dispatchStatus := "partial"
		if newGoodQty >= finalTargetQty {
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
				"target_quantity":   finalTargetQty,
			}).Error; err != nil {
			return err
		}

<<<<<<< HEAD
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
=======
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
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
