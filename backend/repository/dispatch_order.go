package repository

import (
	"erp-new/backend/models"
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
			Where("record_id = ?", record.RecordID).
			Updates(map[string]interface{}{
				"reported_quantity": newRecordReportedQty,
				"good_quantity":     newRecordGoodQty,
				"defect_quantity":   newRecordDefectQty,
				"defect_reason":     report.DefectiveReasons,
				"status":            recordStatus,
			}).Error; err != nil {
			return err
		}

		var task models.ProcessTask
		if err := tx.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
			return err
		}

		if report.StockInQty > 0 {
			newTaskInboundQty := task.InboundQty + report.StockInQty
			newInboundStatus := "partial"
			if newTaskInboundQty >= task.TargetQuantity {
				newInboundStatus = "completed"
			}
			if err := tx.Model(&models.ProcessTask{}).
				Where("task_id = ?", record.TaskID).
				Updates(map[string]interface{}{
					"inbound_qty":    newTaskInboundQty,
					"inbound_status": newInboundStatus,
				}).Error; err != nil {
				return err
			}
			task.InboundQty = newTaskInboundQty
			task.InboundStatus = newInboundStatus
			if err := r.createStockInFromWorkReport(tx, report, task); err != nil {
				return err
			}
		}

		newReportedQty := task.ReportedQuantity + report.ReportQty
		newGoodQty := task.GoodQuantity + report.QualifiedQty
		newDefectQty := task.DefectQuantity + report.DefectiveQty

		finalTargetQty := task.TargetQuantity
		if newReportedQty >= task.TargetQuantity {
			finalTargetQty = newGoodQty
		}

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

		var nextTask models.ProcessTask
		errNext := tx.Where("production_order_no = ? AND sequence > ?", task.ProductionOrderNo, task.Sequence).
			Order("sequence ASC").
			Limit(1).
			First(&nextTask).Error

		if errNext == nil {
			if dispatchStatus == "done" {
				if err := tx.Model(&models.ProcessTask{}).
					Where("task_id = ?", nextTask.TaskID).
					Updates(map[string]interface{}{
						"target_quantity": newGoodQty,
					}).Error; err != nil {
					return err
				}
			}
		} else if errNext != gorm.ErrRecordNotFound {
			return errNext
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

func (r *DispatchOrderRepository) createStockInFromWorkReport(tx *gorm.DB, report *models.WorkReport, task models.ProcessTask) error {
	var order models.ProductionOrder
	if err := tx.Preload("Product").Where("production_no = ?", task.ProductionOrderNo).First(&order).Error; err != nil {
		return err
	}

	unit := "PCS"
	productCode := ""
	if order.Product != nil {
		if order.Product.Unit != "" {
			unit = order.Product.Unit
		}
		productCode = order.Product.ProductCode
	}

	stockIn := models.ProductStockIn{
		StockInNo:       fmt.Sprintf("RK%s", time.Now().Format("20060102150405")),
		StockInDate:     time.Now(),
		ProductionNo:    order.ProductionNo,
		CustomerCode:    order.CustomerName,
		ProductID:       order.ProductID,
		ProductCode:     productCode,
		MaterialName:    order.ProductName,
		ProductType:     order.ProductType,
		Specification:   order.Specification,
		Unit:            unit,
		StockInQuantity: report.StockInQty,
		TotalQuantity:   order.Quantity,
		Remark:          fmt.Sprintf("生产退库自动入库，来源=%s", report.DispatchNo),
		OperatorName:    report.OperatorName,
	}

	return tx.Create(&stockIn).Error
}
