package repository

import (
	"erp-new/backend/models"
	"errors"
	"fmt"
	"strings"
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

type DispatchSettlementInput struct {
	QualifiedQty     int
	ScrapQty         int
	RawReturnQty     int
	WipHoldQty       int
	DefectDetails    map[string]int
	DefectiveReasons string
	OperatorName     string
	Remark           string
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
	closedQty := record.ReportedQuantity + record.ScrappedQty + record.ReturnedQty + record.LineSideQty + record.WipQty
	switch {
	case closedQty >= record.DispatchQuantity:
		return "reported"
	case record.ReportedQuantity > 0 || record.LineSideQty > 0 || record.WipQty > 0 || record.ScrappedQty > 0 || record.ReturnedQty > 0:
		return "partial_reported"
	default:
		return "pending"
	}
}

func calculateDispatchRecordRemainingQty(record models.DispatchRecord) int {
	remainingQty := record.DispatchQuantity - record.ReportedQuantity - record.ScrappedQty - record.ReturnedQty - record.LineSideQty - record.WipQty
	if remainingQty < 0 {
		return 0
	}
	return remainingQty
}

func (r *DispatchOrderRepository) SaveRemainingAction(recordID int, input DispatchRemainingActionInput) (*models.DispatchRecord, []models.DispatchRemainingAction, error) {
	var updatedRecord models.DispatchRecord
	var actions []models.DispatchRemainingAction
	if err := r.DB.Transaction(func(tx *gorm.DB) error {
		var record models.DispatchRecord
		if err := tx.Where("record_id = ?", recordID).First(&record).Error; err != nil {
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

		updates := map[string]interface{}{}
		switch input.ActionType {
		case "continue_use":
			if input.Quantity > remainingQty {
				return fmt.Errorf("continue use quantity exceeds remaining quantity %d", remainingQty)
			}
			updates["line_side_qty"] = record.LineSideQty + input.Quantity
		case "semi_finished_hold":
			if input.Quantity > remainingQty {
				return fmt.Errorf("semi-finished hold quantity exceeds remaining quantity %d", remainingQty)
			}
			updates["wip_qty"] = record.WipQty + input.Quantity
		case "scrap":
			if input.Quantity > remainingQty {
				return fmt.Errorf("scrap quantity exceeds remaining quantity %d", remainingQty)
			}
			updates["scrapped_qty"] = record.ScrappedQty + input.Quantity
		case "return_stock":
			if input.Quantity > remainingQty {
				return fmt.Errorf("return quantity exceeds remaining quantity %d", remainingQty)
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

		// Only raw material return changes material stock. Scrap is already out of stock after production picking.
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
							Remark:           fmt.Sprintf("production return task %d dispatch %s", record.TaskID, record.DispatchNo),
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

func (r *DispatchOrderRepository) SaveDispatchSettlement(recordID int, input DispatchSettlementInput) (*models.DispatchRecord, []models.DispatchRemainingAction, error) {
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

		if input.QualifiedQty < 0 || input.ScrapQty < 0 || input.RawReturnQty < 0 || input.WipHoldQty < 0 {
			return errors.New("settlement quantities must be >= 0")
		}
		if calculateDispatchRecordRemainingQty(record) != record.DispatchQuantity {
			return errors.New("dispatch order already has settlement records")
		}

		total := input.QualifiedQty + input.ScrapQty + input.RawReturnQty + input.WipHoldQty
		if total != record.DispatchQuantity {
			return fmt.Errorf("settlement quantity must equal dispatch quantity %d", record.DispatchQuantity)
		}

		var previousCount int64
		if err := tx.Model(&models.ProcessTask{}).
			Where("production_order_no = ? AND process_code = ? AND sequence < ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
			Count(&previousCount).Error; err != nil {
			return err
		}
		hasPrevious := previousCount > 0
		if hasPrevious && input.RawReturnQty > 0 {
			return errors.New("semi-finished process cannot return raw material")
		}
		if !hasPrevious && input.WipHoldQty > 0 {
			return errors.New("first process cannot hold semi-finished input")
		}

		operator := strings.TrimSpace(input.OperatorName)
		if operator == "" {
			operator = "system"
		}
		now := time.Now()
		defectiveReasons := strings.TrimSpace(input.DefectiveReasons)
		if defectiveReasons == "" && input.ScrapQty > 0 {
			defectiveReasons = fmt.Sprintf("scrap:%d", input.ScrapQty)
		}

		if input.QualifiedQty > 0 || input.ScrapQty > 0 {
			report := models.WorkReport{
				DispatchID:       record.RecordID,
				DispatchNo:       record.DispatchNo,
				ReportQty:        input.QualifiedQty,
				QualifiedQty:     input.QualifiedQty,
				DefectiveQty:     input.ScrapQty,
				OtherDefectQty:   input.ScrapQty,
				DefectiveReasons: defectiveReasons,
				OperatorName:     operator,
				QualifiedRate: func() float64 {
					totalChecked := input.QualifiedQty + input.ScrapQty
					if totalChecked <= 0 {
						return 0
					}
					return float64(input.QualifiedQty) * 100 / float64(totalChecked)
				}(),
				Remark: strings.TrimSpace(input.Remark),
			}
			if len(input.DefectDetails) > 0 {
				report.CrackQty = input.DefectDetails["crack_qty"]
				report.ScratchQty = input.DefectDetails["scratch_qty"]
				report.MissingCornerQty = input.DefectDetails["missing_corner_qty"]
				report.DirtyQty = input.DefectDetails["dirty_qty"]
				report.OtherDefectQty = input.DefectDetails["other_defect_qty"]
			}
			if err := tx.Create(&report).Error; err != nil {
				return err
			}
		}

		wipRepo := NewWorkshopWipRepository(tx)
		if _, err := wipRepo.AddOutputFromSettlement(tx, task, record, input.QualifiedQty, operator, input.Remark); err != nil {
			return err
		}
		if err := wipRepo.ReturnHeldInput(tx, task, record, input.WipHoldQty, operator, input.Remark); err != nil {
			return err
		}
		if err := wipRepo.RecordInputScrap(tx, task, record, input.ScrapQty, operator, input.Remark); err != nil {
			return err
		}
		if input.RawReturnQty > 0 {
			if err := r.createProductionReturnInbound(tx, record, input.RawReturnQty, operator); err != nil {
				return err
			}
		}
		if !hasPrevious {
			if err := r.applyMaterialProgressSettlement(tx, task.TaskID, float64(input.QualifiedQty+input.ScrapQty), float64(input.RawReturnQty), operator); err != nil {
				return err
			}
		}

		if err := r.createSettlementActions(tx, record, input, operator, now); err != nil {
			return err
		}

		if err := tx.Model(&models.DispatchRecord{}).
			Where("record_id = ?", record.RecordID).
			Updates(map[string]interface{}{
				"reported_quantity": input.QualifiedQty,
				"good_quantity":     input.QualifiedQty,
				"defect_quantity":   input.ScrapQty,
				"defect_reason":     defectiveReasons,
				"scrapped_qty":      input.ScrapQty,
				"returned_qty":      input.RawReturnQty,
				"wip_qty":           input.WipHoldQty,
				"status":            "reported",
			}).Error; err != nil {
			return err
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

func (r *DispatchOrderRepository) createSettlementActions(tx *gorm.DB, record models.DispatchRecord, input DispatchSettlementInput, operator string, actionAt time.Time) error {
	actionRows := []models.DispatchRemainingAction{}
	appendAction := func(actionType string, qty int) {
		if qty <= 0 {
			return
		}
		actionRows = append(actionRows, models.DispatchRemainingAction{
			RecordID:     record.RecordID,
			TaskID:       record.TaskID,
			DispatchNo:   record.DispatchNo,
			ActionType:   actionType,
			Quantity:     qty,
			Remark:       input.Remark,
			OperatorName: operator,
			ActionAt:     actionAt,
		})
	}
	appendAction("qualified_output", input.QualifiedQty)
	appendAction("scrap", input.ScrapQty)
	appendAction("return_stock", input.RawReturnQty)
	appendAction("semi_finished_hold", input.WipHoldQty)
	if len(actionRows) == 0 {
		return nil
	}
	return tx.Create(&actionRows).Error
}

func (r *DispatchOrderRepository) createProductionReturnInbound(tx *gorm.DB, record models.DispatchRecord, qty int, operator string) error {
	if qty <= 0 {
		return nil
	}
	materialRepo := NewMaterialInventoryRepository(tx)
	var taskReq models.TaskMaterialRequirement
	if err := tx.Where("task_id = ?", record.TaskID).First(&taskReq).Error; err != nil || taskReq.MaterialID == 0 {
		return nil
	}
	material, err := materialRepo.FindMaterialByIDForUpdate(taskReq.MaterialID)
	if err != nil {
		return nil
	}
	now := time.Now()
	inboundNo, genErr := materialRepo.GenerateInboundNo(now)
	if genErr != nil {
		inboundNo = fmt.Sprintf("MI%s-RT", now.Format("20060102150405"))
	}
	inbound := &models.MaterialInbound{
		InboundNo:        inboundNo,
		InboundType:      "production_return",
		InboundDate:      &now,
		InboundBy:        operator,
		MaterialID:       material.ID,
		MaterialCode:     material.MaterialCode,
		MaterialName:     material.MaterialName,
		MaterialCategory: material.MaterialCategory,
		ProductType:      material.ProductType,
		Specification:    material.Specification,
		Unit:             material.Unit,
		InboundQty:       float64(qty),
		Remark:           fmt.Sprintf("production return task %d dispatch %s", record.TaskID, record.DispatchNo),
	}
	if err := materialRepo.CreateInbound(inbound); err != nil {
		return err
	}
	material.CurrentStock += float64(qty)
	return materialRepo.SaveMaterial(material)
}

func (r *DispatchOrderRepository) applyMaterialProgressSettlement(tx *gorm.DB, taskID int, consumedQty float64, returnedQty float64, operator string) error {
	if consumedQty <= 0 && returnedQty <= 0 {
		return nil
	}
	var rows []models.TaskMaterialProgress
	if err := tx.Where("task_id = ?", taskID).Order("progress_id asc").Find(&rows).Error; err != nil {
		return err
	}
	remainingConsumed := consumedQty
	remainingReturned := returnedQty
	now := time.Now()
	for _, row := range rows {
		if remainingConsumed <= 0 && remainingReturned <= 0 {
			break
		}
		openQty := row.PickedQty - row.ConsumedQty - row.ReturnedQty - row.LineSideQty
		if openQty < 0 {
			openQty = 0
		}
		addConsumed := 0.0
		if remainingConsumed > 0 {
			addConsumed = remainingConsumed
			if addConsumed > openQty {
				addConsumed = openQty
			}
			remainingConsumed -= addConsumed
			openQty -= addConsumed
		}
		addReturned := 0.0
		if remainingReturned > 0 {
			addReturned = remainingReturned
			if addReturned > openQty {
				addReturned = openQty
			}
			remainingReturned -= addReturned
		}
		row.ConsumedQty += addConsumed
		row.ReturnedQty += addReturned
		row.OperatorName = operator
		row.LastHandledAt = now
		closedQty := row.ConsumedQty + row.ReturnedQty + row.LineSideQty
		switch {
		case row.PickedQty > 0 && closedQty >= row.PickedQty:
			row.Status = "done"
		case closedQty > 0:
			row.Status = "partial"
		default:
			row.Status = "pending"
		}
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
	}
	return nil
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
