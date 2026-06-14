package service

import (
	"fmt"
	"strings"
	"time"

	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

func (s *DispatchOrderService) syncRemainingActionToWip(record models.DispatchRecord, input DispatchRemainingActionInput) error {
	if input.ActionType != "wip_hold" {
		return nil
	}
	var task models.ProcessTask
	if err := global.DB.Where("task_id = ?", record.TaskID).First(&task).Error; err != nil {
		return err
	}
	order, err := s.orderRepo.FindByProductionNo(task.ProductionOrderNo)
	if err != nil {
		return err
	}
	wipSvc := NewWipInventoryService(repository.NewWipInventoryRepository(global.DB))
	currentProcess := normalizeProcessName(task.StepName)
	workshopLocation := strings.TrimSpace(input.WorkshopLocation)
	if workshopLocation == "" {
		workshopLocation = currentProcess + "暂存区"
	}
	_, err = wipSvc.CreateInbound(WipInboundInput{
		ProductionOrderNo: task.ProductionOrderNo,
		DispatchNo:        record.DispatchNo,
		InboundType:       "派工结余",
		SourceType:        "dispatch_remaining",
		SourceNo:          record.DispatchNo,
		ProductID:         intPtr(order.ProductID),
		ProductCode:       safeProductCode(order),
		ProductName:       order.ProductName,
		Specification:     firstNonEmptyString(input.Specification, order.Specification),
		WidthSpec:         input.WidthSpec,
		ThicknessSpec:     input.ThicknessSpec,
		Unit:              "PCS",
		CurrentProcess:    currentProcess,
		NextProcess:       nextProcessByTask(task),
		Status:            "pending",
		InboundDate:       time.Now().Format("2006-01-02"),
		Quantity:          float64(input.Quantity),
		WorkshopLocation:  workshopLocation,
		LocationDetail:    input.LocationDetail,
		StorageState:      "结余待处理",
		OperatorName:      input.OperatorName,
		Remark:            fmt.Sprintf("派工结余:%s", strings.TrimSpace(input.Remark)),
	})
	return err
}

func (s *DispatchOrderService) syncWorkReportToWip(input models.WorkReport, record *models.DispatchRecord) error {
	if record == nil || record.ProcessTask == nil {
		return nil
	}
	task := *record.ProcessTask
	order, err := s.orderRepo.FindByProductionNo(task.ProductionOrderNo)
	if err != nil {
		return err
	}
	wipSvc := NewWipInventoryService(repository.NewWipInventoryRepository(global.DB))
	currentProcess := normalizeProcessName(task.StepName)
	nextProcess := nextProcessByTask(task)
	quantity := float64(input.QualifiedQty)
	if quantity > 0 {
		if nextProcess != "" {
			if _, err := wipSvc.CreateInbound(WipInboundInput{
				ProductionOrderNo: task.ProductionOrderNo,
				DispatchNo:        input.DispatchNo,
				InboundType:       "报工转下道",
				SourceType:        "work_report_transfer",
				SourceNo:          fmt.Sprintf("WR-%d", input.ReportID),
				ProductID:         intPtr(order.ProductID),
				ProductCode:       safeProductCode(order),
				ProductName:       order.ProductName,
				Specification:     order.Specification,
				Unit:              "PCS",
				CurrentProcess:    nextProcess,
				NextProcess:       inferNextProcessByCurrent(nextProcess),
				Status:            "pending",
				InboundDate:       time.Now().Format("2006-01-02"),
				Quantity:          quantity,
				WorkshopLocation:  defaultWipLocationForProcess(nextProcess, "待加工"),
				StorageState:      "待加工",
				OperatorName:      input.OperatorName,
				Remark:            fmt.Sprintf("报工后自动转入下道工序-派工单%s", input.DispatchNo),
			}); err != nil {
				return err
			}
		} else {
			if _, err := wipSvc.CreateInbound(WipInboundInput{
				ProductionOrderNo: task.ProductionOrderNo,
				DispatchNo:        input.DispatchNo,
				InboundType:       "报工产出",
				SourceType:        "work_report",
				SourceNo:          fmt.Sprintf("WR-%d", input.ReportID),
				ProductID:         intPtr(order.ProductID),
				ProductCode:       safeProductCode(order),
				ProductName:       order.ProductName,
				Specification:     order.Specification,
				Unit:              "PCS",
				CurrentProcess:    "成品待入库",
				NextProcess:       "",
				Status:            "completed",
				InboundDate:       time.Now().Format("2006-01-02"),
				Quantity:          quantity,
				WorkshopLocation:  "成品待入库区",
				StorageState:      "待成品入库",
				OperatorName:      input.OperatorName,
				Remark:            fmt.Sprintf("报工产出-派工单%s", input.DispatchNo),
			}); err != nil {
				return err
			}
		}
		if shouldCloseCurrentProcessWip(record, input) {
			batchNo := wipSvc.BuildBatchNo(task.ProductionOrderNo, currentProcess, order.Specification, "")
			if _, err := wipSvc.CreateOutbound(WipOutboundInput{
				BatchNo:           batchNo,
				ProductionOrderNo: task.ProductionOrderNo,
				DispatchNo:        input.DispatchNo,
				OutboundType:      "transfer_next",
				TargetProcess:     firstNonEmptyString(nextProcess, "成品待入库"),
				TargetType:        "work_report",
				TargetNo:          fmt.Sprintf("WR-%d", input.ReportID),
				TargetLocation:    defaultWipLocationForProcess(firstNonEmptyString(nextProcess, "成品待入库"), "待加工"),
				Status:            "completed",
				OutboundDate:      time.Now().Format("2006-01-02"),
				Quantity:          quantity,
				OperatorName:      input.OperatorName,
				Remark:            fmt.Sprintf("报工后从当前工序转出-派工单%s", input.DispatchNo),
			}); err != nil && !strings.Contains(err.Error(), "批次不存在") {
				return err
			}
		}
	}
	if input.DefectiveQty > 0 {
		if _, err := wipSvc.CreateInbound(WipInboundInput{
			ProductionOrderNo: task.ProductionOrderNo,
			DispatchNo:        input.DispatchNo,
			InboundType:       "报工不良",
			SourceType:        "work_report",
			SourceNo:          fmt.Sprintf("WR-%d", input.ReportID),
			ProductID:         intPtr(order.ProductID),
			ProductCode:       safeProductCode(order),
			ProductName:       order.ProductName,
			Specification:     order.Specification,
			Unit:              "PCS",
			CurrentProcess:    currentProcess,
			Status:            "pending",
			InboundDate:       time.Now().Format("2006-01-02"),
			Quantity:          float64(input.DefectiveQty),
			WorkshopLocation:  "不良品区",
			StorageState:      "不良品",
			OperatorName:      input.OperatorName,
			Remark:            fmt.Sprintf("报工不良-派工单%s", input.DispatchNo),
		}); err != nil {
			return err
		}
	}
	return nil
}

func nextProcessByTask(task models.ProcessTask) string {
	return inferNextProcessByCurrent(normalizeProcessName(task.StepName))
}

func normalizeProcessName(name string) string {
	value := strings.TrimSpace(name)
	switch {
	case strings.Contains(value, "切"):
		return "切割片"
	case strings.Contains(value, "研磨"):
		return "研磨片"
	case strings.Contains(value, "抛光"):
		return "抛光片"
	default:
		return value
	}
}

func defaultWipLocationForProcess(process, storageState string) string {
	if storageState == "待成品入库" || process == "成品待入库" {
		return "成品待入库区"
	}
	if storageState == "不良品" {
		return "不良品区"
	}
	return process + "前暂存区"
}

func safeProductCode(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}
	if order.Product != nil {
		return order.Product.ProductCode
	}
	return ""
}

func intPtr(v int) *int {
	if v <= 0 {
		return nil
	}
	value := v
	return &value
}

func firstNonEmptyString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func shouldCloseCurrentProcessWip(record *models.DispatchRecord, input models.WorkReport) bool {
	if record == nil {
		return false
	}
	return record.WipQty > 0 || record.LineSideQty > 0
}
