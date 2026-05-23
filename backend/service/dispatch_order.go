package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"strings"
	"time"
)

type DispatchOrderService struct {
	repo           *repository.DispatchOrderRepository
	orderRepo      *repository.ProductionOrderRepository
	stockInService *ProductStockInService
}

func NewDispatchOrderService(repo *repository.DispatchOrderRepository, orderRepo *repository.ProductionOrderRepository, stockInService *ProductStockInService) *DispatchOrderService {
	return &DispatchOrderService{
		repo:           repo,
		orderRepo:      orderRepo,
		stockInService: stockInService,
	}
}

type DispatchOrderDTO struct {
	DispatchID           int    `json:"dispatch_id"`
	TaskID               int    `json:"task_id"`
	DispatchNo           string `json:"dispatch_no"`
	ProductName          string `json:"product_name"`
	ProcessName          string `json:"process_name"`
	OperatorName         string `json:"operator_name"`
	PlanQty              int    `json:"plan_qty"`
	ReportedQty          int    `json:"reported_qty"`
	QualifiedQty         int    `json:"qualified_qty"`
	RemainingQty         int    `json:"remaining_qty"`
	PlanStartAt          string `json:"plan_start_at"`
	PrintStatus          string `json:"print_status"`
	InboundStatus        string `json:"inbound_status"`
	ReportStatus         string `json:"report_status"`
	DispatchStatus       string `json:"dispatch_status"`
	ProductionOrderNo    string `json:"production_order_no"`
	ProductSpec          string `json:"product_spec"`
	Thickness            string `json:"thickness"`
	Tolerance            string `json:"tolerance"`
	PrintedAt            string `json:"printed_at"`
	InboundQty           int    `json:"inbound_qty"`
	GoodQty              int    `json:"good_qty"`
	TargetQty            int    `json:"target_qty"`
	CustomerName         string `json:"customer_name"`
	DeliveryDate         string `json:"delivery_date"`
	CustomerContractNo   string `json:"customer_contract_no"`
	CustomerMaterialCode string `json:"customer_material_code"`
	Unit                 string `json:"unit"`
	Remark               string `json:"remark"`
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
		reportedQty := r.ReportedQuantity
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
			GoodQty:           r.GoodQuantity,
			TargetQty:         t.TargetQuantity,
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
				dto.CustomerName = order.CustomerName
				dto.CustomerContractNo = order.CustomerOrderNo
				dto.CustomerMaterialCode = order.CustomerMaterialNo
				dto.DeliveryDate = order.DeliveryDate.Format("2006-01-02")
				dto.Remark = order.Remark
				if order.Product != nil {
					dto.Unit = order.Product.Unit
				}
				dto.Thickness = "-"
				dto.Tolerance = "-"
			}
		}

		dtos = append(dtos, dto)
	}

	return dtos, nil
}

func (s *DispatchOrderService) ListDispatchOrders(page, pageSize int, dispatchNo, printStatus string, productionOrderNo string, reportStatus string) (map[string]interface{}, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	tasks, total, err := s.repo.ListDispatchOrders(repository.DispatchOrderQuery{
		DispatchNo:        dispatchNo,
		PrintStatus:       printStatus,
		ProductionOrderNo: productionOrderNo,
		ReportStatus:      reportStatus,
		Offset:            (page - 1) * pageSize,
		Limit:             pageSize,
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

func (s *DispatchOrderService) ConfirmInbound(id int, inboundQty int, operator string) error {
	if inboundQty < 0 {
		return errors.New("inbound quantity cannot be negative")
	}
	record, err := s.repo.GetRecordByID(id)
	if err != nil {
		return err
	}
	if record.ProcessTask == nil {
		return errors.New("dispatch task not found")
	}
	task := record.ProcessTask

	if err := s.repo.ConfirmInbound(id, inboundQty); err != nil {
		return err
	}

	logContent := fmt.Sprintf("确认入库: %d", inboundQty)
	_ = s.repo.DB.Create(&models.TaskLog{
		TaskID:    task.TaskID,
		Timestamp: time.Now(),
		Content:   logContent,
		Type:      "success",
		Color:     "",
		Operator:  operator,
	})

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
		s.orderRepo.UpdateStatus(uint(order.OrderID), "completed")
	} else if completedQty > 0 {
		s.orderRepo.UpdateStatus(uint(order.OrderID), "in_progress")
	}

	if s.stockInService != nil && inboundQty > 0 {
		unit := "PCS"
		if order.Product != nil && order.Product.Unit != "" {
			unit = order.Product.Unit
		}

		_, err := s.stockInService.CreateStockIn(CreateProductStockInInput{
			StockInDate:  time.Now().Format("2006-01-02"),
			ProductionNo: order.ProductionNo,
			CustomerCode: order.CustomerName,
			ProductID:    order.ProductID,
			ProductCode: func() string {
				if order.Product != nil {
					return order.Product.ProductCode
				}
				return ""
			}(),
			MaterialName:    order.ProductName,
			ProductType:     order.ProductType,
			Specification:   order.Specification,
			Unit:            unit,
			StockInQuantity: inboundQty,
			TotalQuantity:   order.Quantity,
			Remark:          "派工单自动入库",
			OperatorName:    operator,
		})
		if err != nil {
			fmt.Printf("CreateStockIn error: %v\n", err)
			return err
		}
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
	record, err := s.repo.GetTaskByDispatchNo(input.DispatchNo)
	if err != nil {
		return err
	}
	remainingQty := record.DispatchQuantity - record.ReportedQuantity
	if remainingQty < 0 {
		remainingQty = 0
	}
	if input.ReportQty > remainingQty {
		return fmt.Errorf("报工数量超出剩余可报数量，当前剩余可报数量为%d", remainingQty)
	}
	if input.QualifiedQty < 0 || input.QualifiedQty > input.ReportQty {
		return errors.New("invalid qualified quantity")
	}

	input.DefectiveQty = input.CrackQty + input.ScratchQty + input.MissingCornerQty + input.DirtyQty + input.OtherDefectQty
	if input.ShortageQty == 0 {
		input.ShortageQty = input.ReportQty - input.QualifiedQty - input.DefectiveQty
	}
	if input.ShortageQty < 0 {
		return errors.New("invalid shortage quantity")
	}
	if input.StockInQty < 0 || input.StockInQty > input.QualifiedQty {
		return errors.New("invalid stock in quantity")
	}
	if input.StockInQty == 0 {
		input.StockInQty = input.QualifiedQty
	}
	return s.repo.SaveWorkReport(&input)
}
