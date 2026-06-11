package repository

import (
	"erp-new/backend/models"
	"errors"
	"fmt"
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

type DispatchTaskTotals struct {
	ReportQty    int
	QualifiedQty int
	DefectiveQty int
	StockInQty   int
}

type DispatchRemainingActionInput struct {
	ActionType   string
	Quantity     int
	Remark       string
	OperatorName string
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

func (r *DispatchOrderRepository) GetRecordByID(id int) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("record_id = ?", id).First(&record).Error
	return &record, err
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

func (r *DispatchOrderRepository) ListRemainingActionsByDispatchNo(dispatchNo string) ([]models.DispatchRemainingAction, error) {
	var actions []models.DispatchRemainingAction
	err := r.DB.Where("dispatch_no = ?", dispatchNo).Order("action_at desc, action_id desc").Find(&actions).Error
	return actions, err
}

func calculateDispatchRecordRemainingQty(record models.DispatchRecord) int {
	remainingQty := record.DispatchQuantity - record.ReportedQuantity - record.ScrappedQty - record.ReturnedQty - record.LineSideQty - record.WipQty
	if remainingQty < 0 {
		return 0
	}
	return remainingQty
}

func calculateDispatchRecordUnclosedQty(record models.DispatchRecord) int {
	remainingQty := record.DispatchQuantity - record.ReportedQuantity - record.ReturnedQty
	if remainingQty < 0 {
		return 0
	}
	return remainingQty
}

func dispatchTaskHasPreviousProcess(tx *gorm.DB, task models.ProcessTask) (bool, error) {
	var count int64
	if err := tx.Model(&models.ProcessTask{}).
		Where("production_order_no = ? AND process_code = ? AND sequence < ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func dispatchTaskHasNextProcess(tx *gorm.DB, task models.ProcessTask) (bool, error) {
	var count int64
	if err := tx.Model(&models.ProcessTask{}).
		Where("production_order_no = ? AND process_code = ? AND sequence > ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *DispatchOrderRepository) recalculateTaskTotals(tx *gorm.DB, taskID int) (DispatchTaskTotals, error) {
	var taskTotals DispatchTaskTotals
	if err := tx.Model(&models.WorkReport{}).
		Joins("JOIN dispatch_records dr ON dr.dispatch_no = work_reports.dispatch_no").
		Where("dr.task_id = ?", taskID).
		Select("COALESCE(SUM(work_reports.report_qty), 0) AS report_qty, COALESCE(SUM(work_reports.qualified_qty), 0) AS qualified_qty, COALESCE(SUM(work_reports.defective_qty), 0) AS defective_qty, COALESCE(SUM(work_reports.stock_in_qty), 0) AS stock_in_qty").
		Scan(&taskTotals).Error; err != nil {
		return DispatchTaskTotals{}, err
	}
	return taskTotals, nil
}

func (r *DispatchOrderRepository) recalculateDispatchRecordStatus(record *models.DispatchRecord) string {
	switch {
	case calculateDispatchRecordUnclosedQty(*record) <= 0:
		return "reported"
	case record.ReportedQuantity > 0 || record.LineSideQty > 0 || record.WipQty > 0 || record.ScrappedQty > 0 || record.ReturnedQty > 0:
		return "partial_reported"
	default:
		return "pending"
	}
}

func (r *DispatchOrderRepository) SaveRemainingAction(recordID int, input DispatchRemainingActionInput) (*models.DispatchRecord, []models.DispatchRemainingAction, error) {
	var updatedRecord models.DispatchRecord
	var actions []models.DispatchRemainingAction
	if err := r.DB.Transaction(func(tx *gorm.DB) error {
		var record models.DispatchRecord
		if err := tx.Where("record_id = ?", recordID).First(&record).Error; err != nil {
			return err
		}
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
			return err
		}

		if input.Quantity <= 0 {
			return errors.New("quantity must be greater than 0")
		}

		actionAt := time.Now()
		action := models.DispatchRemainingAction{
			RecordID:     record.RecordID,
			TaskID:       record.TaskID,
			DispatchNo:   record.DispatchNo,
			ActionType:   input.ActionType,
			Quantity:     input.Quantity,
			Remark:       input.Remark,
			OperatorName: input.OperatorName,
			ActionAt:     actionAt,
		}

		remainingQty := calculateDispatchRecordRemainingQty(record)
		if remainingQty <= 0 {
			return errors.New("dispatch order already closed")
		}
		hasPreviousProcess, err := dispatchTaskHasPreviousProcess(tx, task)
		if err != nil {
			return err
		}
		updates := map[string]interface{}{}
		switch input.ActionType {
		case "continue_use":
			if input.Quantity > remainingQty {
				return fmt.Errorf("continue use quantity exceeds remaining quantity %d", remainingQty)
			}
			updates["line_side_qty"] = record.LineSideQty + input.Quantity
		case "semi_finished_hold":
			if !hasPreviousProcess {
				return errors.New("first process remaining quantity is raw material and cannot be held as previous-process WIP")
			}
			if input.Quantity > remainingQty {
				return fmt.Errorf("semi-finished hold quantity exceeds remaining quantity %d", remainingQty)
			}
			updates["wip_qty"] = record.WipQty + input.Quantity
		case "scrap":
			if input.Quantity > remainingQty {
				return fmt.Errorf("报废数量超出剩余可处理数量，当前剩余数量为%d", remainingQty)
			}
			updates["scrapped_qty"] = record.ScrappedQty + input.Quantity
		case "return_stock":
			if hasPreviousProcess {
				return errors.New("non-first process remaining quantity is semi-finished and cannot return to raw material stock")
			}
			if input.Quantity > remainingQty {
				return fmt.Errorf("回仓数量超出剩余可处理数量，当前剩余数量为%d", remainingQty)
			}
			updates["returned_qty"] = record.ReturnedQty + input.Quantity
		default:
			return errors.New("invalid action type")
		}

		nextRecord := record
		if value, ok := updates["line_side_qty"]; ok {
			nextRecord.LineSideQty = value.(int)
		}
		if value, ok := updates["wip_qty"]; ok {
			nextRecord.WipQty = value.(int)
		}
		if value, ok := updates["scrapped_qty"]; ok {
			nextRecord.ScrappedQty = value.(int)
		}
		if value, ok := updates["returned_qty"]; ok {
			nextRecord.ReturnedQty = value.(int)
		}
		updates["status"] = r.recalculateDispatchRecordStatus(&nextRecord)

		if err := tx.Model(&models.DispatchRecord{}).Where("record_id = ?", record.RecordID).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.Create(&action).Error; err != nil {
			return err
		}

		// Only raw material return changes material stock. Scrap is recorded in work reports and does not touch stock here.
		if input.ActionType == "return_stock" {
			materialRepo := NewMaterialInventoryRepository(tx)
			var taskReq models.TaskMaterialRequirement
			if err := tx.Where("task_id = ?", record.TaskID).First(&taskReq).Error; err == nil && taskReq.MaterialID > 0 {
				material, err := materialRepo.FindMaterialByID(taskReq.MaterialID)
				if err == nil {
					now := time.Now()
					switch input.ActionType {
					case "return_stock":
						inboundNo, genErr := materialRepo.GenerateInboundNo(now)
						if genErr != nil {
							inboundNo = fmt.Sprintf("MI%s-RT", now.Format("20060102150405"))
						}
						inbound := &models.MaterialInbound{
							InboundNo:        inboundNo,
							InboundType:      "production_return",
							InboundDate:      &now,
							InboundBy:        input.OperatorName,
							MaterialID:       material.ID,
							MaterialCode:     material.MaterialCode,
							MaterialName:     material.MaterialName,
							MaterialCategory: material.MaterialCategory,
							ProductType:      material.ProductType,
							Specification:    material.Specification,
							Unit:             material.Unit,
							InboundQty:       float64(input.Quantity),
							Remark:           fmt.Sprintf("生产退料-任务%d-派工单%s", record.TaskID, record.DispatchNo),
						}
						if err := tx.Create(inbound).Error; err != nil {
							return err
						}
						material.CurrentStock += float64(input.Quantity)
					}
					if err := tx.Save(material).Error; err != nil {
						return err
					}
				}
			}
		}

		taskTotals, err := r.recalculateTaskTotals(tx, record.TaskID)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.ProcessTask{}).Where("task_id = ?", record.TaskID).Updates(map[string]interface{}{
			"reported_quantity": taskTotals.ReportQty,
			"good_quantity":     taskTotals.QualifiedQty,
			"defect_quantity":   taskTotals.DefectiveQty,
		}).Error; err != nil {
			return err
		}
		if err := NewProcessTaskRepository(tx).RecalculateTaskClosure(record.TaskID); err != nil {
			return err
		}

		if err := tx.Preload("ProcessTask").Where("record_id = ?", record.RecordID).First(&updatedRecord).Error; err != nil {
			return err
		}
		if err := tx.Where("dispatch_no = ?", record.DispatchNo).Order("action_at desc, action_id desc").Find(&actions).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, nil, err
	}
	return &updatedRecord, actions, nil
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

		var task models.ProcessTask
		if err := tx.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
			return err
		}

		var reportTotals struct {
			ReportQty    int
			QualifiedQty int
			DefectiveQty int
			StockInQty   int
		}
		if err := tx.Model(&models.WorkReport{}).
			Where("dispatch_no = ?", report.DispatchNo).
			Select("COALESCE(SUM(report_qty), 0) AS report_qty, COALESCE(SUM(qualified_qty), 0) AS qualified_qty, COALESCE(SUM(defective_qty), 0) AS defective_qty, COALESCE(SUM(stock_in_qty), 0) AS stock_in_qty").
			Scan(&reportTotals).Error; err != nil {
			return err
		}

		nextRecord := record
		nextRecord.ReportedQuantity = reportTotals.ReportQty
		recordStatus := r.recalculateDispatchRecordStatus(&nextRecord)

		if err := tx.Model(&models.DispatchRecord{}).
			Where("record_id = ?", record.RecordID).
			Updates(map[string]interface{}{
				"reported_quantity": reportTotals.ReportQty,
				"good_quantity":     reportTotals.QualifiedQty,
				"defect_quantity":   reportTotals.DefectiveQty,
				"defect_reason":     report.DefectiveReasons,
				"status":            recordStatus,
			}).Error; err != nil {
			return err
		}

		taskTotals, err := r.recalculateTaskTotals(tx, task.TaskID)
		if err != nil {
			return err
		}

		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", task.TaskID).
			Updates(map[string]interface{}{
				"reported_quantity": taskTotals.ReportQty,
				"good_quantity":     taskTotals.QualifiedQty,
				"defect_quantity":   taskTotals.DefectiveQty,
			}).Error; err != nil {
			return err
		}
		if err := NewProcessTaskRepository(tx).RecalculateTaskClosure(task.TaskID); err != nil {
			return err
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
