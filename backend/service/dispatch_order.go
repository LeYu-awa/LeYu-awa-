package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"
)

type DispatchOrderService struct {
	repo      *repository.DispatchOrderRepository
	orderRepo *repository.ProductionOrderRepository
}

func NewDispatchOrderService(repo *repository.DispatchOrderRepository, orderRepo *repository.ProductionOrderRepository) *DispatchOrderService {
	return &DispatchOrderService{
		repo:      repo,
		orderRepo: orderRepo,
	}
}

type DispatchOrderDTO struct {
	DispatchID        int    `json:"dispatch_id"`
	TaskID            int    `json:"task_id"`
	DispatchNo        string `json:"dispatch_no"`
	ProductName       string `json:"product_name"`
	ProcessName       string `json:"process_name"`
	OperatorName      string `json:"operator_name"`
	PlanQty           int    `json:"plan_qty"`
	ReportedQty       int    `json:"reported_qty"`
	QualifiedQty      int    `json:"qualified_qty"`
	RemainingQty      int    `json:"remaining_qty"`
	PlanStartAt       string `json:"plan_start_at"`
	PrintStatus       string `json:"print_status"`
	InboundStatus     string `json:"inbound_status"`
	ReportStatus      string `json:"report_status"`
	DispatchStatus    string `json:"dispatch_status"`
	ProductionOrderNo string `json:"production_order_no"`
	ProductSpec       string `json:"product_spec"`
	Thickness         string `json:"thickness"`
	Tolerance         string `json:"tolerance"`
	PrintedAt         string `json:"printed_at"`
	InboundQty        int    `json:"inbound_qty"`
}

func (s *DispatchOrderService) buildDTO(records []models.DispatchRecord) ([]DispatchOrderDTO, error) {
	if len(records) == 0 {
		return []DispatchOrderDTO{}, nil
	}

	var dtos []DispatchOrderDTO
	for _, r := range records {
		t := r.ProcessTask
		if t == nil {
			t = &models.ProcessTask{}
		}
		reportedQty := r.GoodQuantity + r.DefectQuantity
		remainingQty := r.DispatchQuantity - reportedQty
		if remainingQty < 0 {
			remainingQty = 0
		}
		dto := DispatchOrderDTO{
			DispatchID:        r.RecordID,
			TaskID:            r.TaskID,
			DispatchNo:        r.DispatchNo,
			ProcessName:       t.StepName,
			OperatorName:      r.OperatorName,
			PlanQty:           r.DispatchQuantity,
			ReportedQty:       reportedQty,
			QualifiedQty:      r.GoodQuantity,
			RemainingQty:      remainingQty,
			PrintStatus:       t.PrintStatus,
			InboundStatus:     t.InboundStatus,
			ReportStatus:      r.Status,
			DispatchStatus:    t.DispatchStatus,
			ProductionOrderNo: t.ProductionOrderNo,
			InboundQty:        t.InboundQty,
		}

		if t.TaskDate.IsZero() {
			dto.PlanStartAt = ""
		} else {
			dto.PlanStartAt = t.TaskDate.Format("2006-01-02")
		}

		if t.PrintedAt != nil {
			dto.PrintedAt = t.PrintedAt.Format("2006-01-02 15:04:05")
		}

		if s.orderRepo != nil {
			order, _ := s.orderRepo.FindByProductionNo(t.ProductionOrderNo)
			if order != nil {
				dto.ProductName = order.ProductName
				dto.ProductSpec = order.Specification
				// simplified thickness and tolerance
				dto.Thickness = "-"
				dto.Tolerance = "-"
			}
		}

		dtos = append(dtos, dto)
	}

	return dtos, nil
}

func (s *DispatchOrderService) ListDispatchOrders(page, pageSize int, dispatchNo, printStatus string) (map[string]interface{}, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	tasks, total, err := s.repo.ListDispatchOrders(repository.DispatchOrderQuery{
		DispatchNo:  dispatchNo,
		PrintStatus: printStatus,
		Offset:      (page - 1) * pageSize,
		Limit:       pageSize,
	})
	if err != nil {
		return nil, err
	}

	dtos, err := s.buildDTO(tasks)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"data":  dtos,
		"total": total,
	}, nil
}

func (s *DispatchOrderService) MarkPrinted(id int) error {
	return s.repo.MarkPrinted(id)
}

func (s *DispatchOrderService) ListDispatchInbounds(page, pageSize int, dispatchNo, status string) (map[string]interface{}, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	tasks, total, err := s.repo.ListDispatchInbounds(repository.DispatchOrderQuery{
		DispatchNo: dispatchNo,
		Status:     status,
		Offset:     (page - 1) * pageSize,
		Limit:      pageSize,
	})
	if err != nil {
		return nil, err
	}

	dtos, err := s.buildDTO(tasks)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"data":  dtos,
		"total": total,
	}, nil
}

func (s *DispatchOrderService) ConfirmInbound(id int, inboundQty int) error {
	if inboundQty < 0 {
		return errors.New("inbound quantity cannot be negative")
	}
	task, err := s.repo.GetTaskByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.ConfirmInbound(id, inboundQty); err != nil {
		return err
	}

	if s.orderRepo == nil || strings.TrimSpace(task.ProductionOrderNo) == "" {
		return nil
	}

	order, err := s.orderRepo.FindByProductionNo(task.ProductionOrderNo)
	if err != nil || order == nil {
		return err
	}

	totalInboundQty, err := s.repo.SumInboundQtyByProductionOrderNo(task.ProductionOrderNo)
	if err != nil {
		return err
	}

	completedQty := totalInboundQty
	if completedQty > order.Quantity {
		completedQty = order.Quantity
	}

	if err := s.orderRepo.UpdateCompletedQuantity(uint(order.OrderID), completedQty); err != nil {
		return err
	}

	if completedQty >= order.Quantity {
		return s.orderRepo.UpdateStatus(uint(order.OrderID), "completed")
	}

	if completedQty > 0 {
		return s.orderRepo.UpdateStatus(uint(order.OrderID), "in_progress")
	}

	return nil
}

func (s *DispatchOrderService) GetWorkReportByDispatch(dispatchNo string) (map[string]interface{}, error) {
	record, err := s.repo.GetTaskByDispatchNo(dispatchNo)
	if err != nil || record.ProcessTask == nil {
		return nil, errors.New("dispatch order not found")
	}

	dtos, err := s.buildDTO([]models.DispatchRecord{*record})
	if err != nil || len(dtos) == 0 {
		return nil, errors.New("failed to build dispatch info")
	}

	dto := dtos[0]
	return map[string]interface{}{
		"dispatch_order": dto,
	}, nil
}

func (s *DispatchOrderService) SubmitWorkReport(input models.WorkReport) error {
	if input.ReportQty <= 0 {
		return errors.New("report quantity must be greater than 0")
	}
	if input.QualifiedQty < 0 || input.QualifiedQty > input.ReportQty {
		return errors.New("invalid qualified quantity")
	}
	// We need to route this to the new reporting logic
	// The repo.SaveWorkReport needs to be updated or we need to call a new function.
	// We will implement this shortly.
	return s.repo.SaveWorkReport(&input)
}
