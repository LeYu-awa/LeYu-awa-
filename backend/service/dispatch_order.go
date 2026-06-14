package service

import (
	"encoding/json"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"strings"
	"time"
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
	DispatchID           int    `json:"dispatch_id"`
	TaskID               int    `json:"task_id"`
	DispatchNo           string `json:"dispatch_no"`
	ProductName          string `json:"product_name"`
	ProcessName          string `json:"process_name"`
	OperatorName         string `json:"operator_name"`
	PlanQty              int    `json:"plan_qty"`
	ReportedQty          int    `json:"reported_qty"`
	QualifiedQty         int    `json:"qualified_qty"`
	DefectiveQty         int    `json:"defective_qty"`
	LineSideQty          int    `json:"line_side_qty"`
	WipQty               int    `json:"wip_qty"`
	ScrappedQty          int    `json:"scrapped_qty"`
	ReturnedQty          int    `json:"returned_qty"`
	RemainingQty         int    `json:"remaining_qty"`
	RemainingUnclosedQty int    `json:"remaining_unclosed_qty"`
	AvailableReportQty   int    `json:"available_report_qty"`
	IsClosed             bool   `json:"is_closed"`
	PlanStartAt          string `json:"plan_start_at"`
	PrintStatus          string `json:"print_status"`
	InboundStatus        string `json:"inbound_status"`
	ReportStatus         string `json:"report_status"`
	DispatchStatus       string `json:"dispatch_status"`
	ProductionOrderNo    string `json:"production_order_no"`
	ProductSpec          string `json:"product_spec"`
	ProcessCode          string `json:"process_code"`
	HasPreviousProcess   bool   `json:"has_previous_process"`
	HasNextProcess       bool   `json:"has_next_process"`
	Shift                string `json:"shift"`
	ProductionPlanDate   string `json:"production_plan_date"`
	ProcessParams        string `json:"process_params"`
	MaterialSpec         string `json:"material_spec"`
	CenterThickness      string `json:"center_thickness"`
	MachiningTolerance   string `json:"machining_tolerance"`
	Roughness            string `json:"roughness"`
	Thickness            string `json:"thickness"`
	Tolerance            string `json:"tolerance"`
	PrintedAt            string `json:"printed_at"`
	DispatchTime         string `json:"dispatch_time"`
	InputQty             int    `json:"input_qty"`
	InboundQty           int    `json:"inbound_qty"`
	GoodQty              int    `json:"good_qty"`
	TargetQty            int    `json:"target_qty"`
	CustomerCode         string `json:"customer_code"`
	CustomerName         string `json:"customer_name"`
	DeliveryDate         string `json:"delivery_date"`
	CustomerContractNo   string `json:"customer_contract_no"`
	CustomerMaterialCode string `json:"customer_material_code"`
	Unit                 string `json:"unit"`
	Remark               string `json:"remark"`
}

type DispatchRemainingActionInput struct {
	ActionType       string `json:"action_type"`
	Quantity         int    `json:"quantity"`
	Remark           string `json:"remark"`
	OperatorName     string `json:"operator_name"`
	WorkshopLocation string `json:"workshop_location"`
	LocationDetail   string `json:"location_detail"`
	Specification    string `json:"specification"`
	WidthSpec        string `json:"width_spec"`
	ThicknessSpec    string `json:"thickness_spec"`
}

func mergeDispatchProcessParams(base string, extras map[string]string) string {
	result := map[string]string{}
	if strings.TrimSpace(base) != "" {
		_ = json.Unmarshal([]byte(base), &result)
	}
	for key, value := range extras {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			continue
		}
		result[key] = value
	}
	if len(result) == 0 {
		return ""
	}
	bytes, err := json.Marshal(result)
	if err != nil {
		return base
	}
	return string(bytes)
}

func shouldReplaceDispatchParamValue(oldValue string, newValue string) bool {
	oldValue = strings.TrimSpace(oldValue)
	newValue = strings.TrimSpace(newValue)
	if newValue == "" {
		return false
	}
	if oldValue == "" {
		return true
	}
	if strings.Contains(newValue, ".") && !strings.Contains(oldValue, ".") {
		return true
	}
	if strings.Contains(newValue, ".") && strings.Contains(oldValue, ".") {
		return len(newValue) > len(oldValue)
	}
	return true
}

func setDispatchParamValue(result map[string]string, key string, value string) {
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if key == "" || value == "" {
		return
	}
	if shouldReplaceDispatchParamValue(result[key], value) {
		result[key] = value
	}
}

func (s *DispatchOrderService) loadProcessParamMap(processCode string) map[string]string {
	result := map[string]string{}
	if strings.TrimSpace(processCode) == "" || s.repo == nil || s.repo.DB == nil {
		return result
	}

	var templates []models.ProcessParamTemplate
	if err := s.repo.DB.Where("process_code = ?", processCode).Order("step_name asc, sort_order asc").Find(&templates).Error; err == nil {
		for _, item := range templates {
			setDispatchParamValue(result, item.ParamField, item.DefaultValue)
			if strings.TrimSpace(item.StepName) != "" {
				setDispatchParamValue(result, item.StepName+"_"+item.ParamField, item.DefaultValue)
			}
		}
	}

	var process models.Process
	if err := s.repo.DB.Preload("Parameters").Where("process_code = ?", processCode).First(&process).Error; err == nil {
		for _, item := range process.Parameters {
			setDispatchParamValue(result, item.ParamName, item.ParamValue)
		}
	}

	var values []models.ProcessParamValue
	if err := s.repo.DB.Where("process_code = ?", processCode).Find(&values).Error; err == nil {
		for _, item := range values {
			setDispatchParamValue(result, item.ParamField, item.ParamValue)
			if strings.TrimSpace(item.StepName) != "" {
				setDispatchParamValue(result, item.StepName+"_"+item.ParamField, item.ParamValue)
			}
		}
	}

	return result
}

func pickDispatchParam(params map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(params[key]); value != "" {
			return value
		}
	}
	return ""
}

func getDispatchProcessParamKeys(stepName string) (specKeys []string, thicknessKeys []string, toleranceKeys []string, roughnessKeys []string) {
	step := strings.ToLower(strings.TrimSpace(stepName))
	if strings.Contains(step, "粗抛") || strings.Contains(step, "粗拋") || strings.Contains(step, "rough") {
		return []string{"rough_polish_spec", "粗抛规格", "粗糙规格", "roughness_spec"},
			[]string{"polishing_center_thickness", "粗抛中心厚度", "抛光中心厚度"},
			[]string{"rough_polish_tolerance", "粗抛公差", "粗糙公差"},
			[]string{"roughness", "surface_roughness", "粗糙度"}
	}
	if strings.Contains(step, "精抛") || strings.Contains(step, "精拋") || strings.Contains(step, "fine") {
		return []string{"fine_polish_spec", "精抛规格"},
			[]string{"fine_polish_center_thickness", "精抛中心厚度"},
			[]string{"fine_polish_tolerance", "精抛公差"},
			[]string{"roughness", "surface_roughness", "粗糙度"}
	}
	if strings.Contains(step, "研磨") || strings.Contains(step, "grind") {
		return []string{"grinding_spec", "研磨规格"},
			[]string{"grinding_center_thickness", "研磨中心厚度"},
			[]string{"grinding_tolerance", "研磨公差"},
			[]string{"roughness", "surface_roughness", "粗糙度"}
	}
	return []string{"incoming_size", "grinding_spec", "rough_polish_spec", "fine_polish_spec", "wire_cut_spec"},
		[]string{"grinding_center_thickness", "polishing_center_thickness", "fine_polish_center_thickness"},
		[]string{"grinding_tolerance", "rough_polish_tolerance", "fine_polish_tolerance", "cutting_tolerance", "shaping_tolerance", "rounding_tolerance", "engraving_tolerance"},
		[]string{"roughness", "surface_roughness", "粗糙度"}
}

func withStepParamKeys(stepName string, keys []string) []string {
	result := make([]string, 0, len(keys)*2)
	for _, key := range keys {
		result = append(result, stepName+"_"+key)
	}
	result = append(result, keys...)
	return result
}

func (s *DispatchOrderService) resolveDispatchCustomerCode(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}
	if order.Customer != nil && strings.TrimSpace(order.Customer.CustomerCode) != "" {
		return strings.TrimSpace(order.Customer.CustomerCode)
	}
	if global.DB == nil {
		return ""
	}
	if order.CustomerID > 0 {
		var customer models.Customer
		if err := global.DB.Select("customer_code").Where("customer_id = ?", order.CustomerID).First(&customer).Error; err == nil {
			return strings.TrimSpace(customer.CustomerCode)
		}
	}
	if strings.TrimSpace(order.CustomerName) != "" {
		var customer models.Customer
		if err := global.DB.Select("customer_code").Where("customer_name = ?", strings.TrimSpace(order.CustomerName)).First(&customer).Error; err == nil {
			return strings.TrimSpace(customer.CustomerCode)
		}
	}
	return ""
}

func calculateDispatchRemainingQty(record models.DispatchRecord) int {
	remainingQty := record.DispatchQuantity - record.ReportedQuantity - record.ScrappedQty - record.ReturnedQty - record.LineSideQty - record.WipQty
	if remainingQty < 0 {
		return 0
	}
	return remainingQty
}

func calculateDispatchUnclosedQty(record models.DispatchRecord) int {
	remainingQty := record.DispatchQuantity - record.ReportedQuantity - record.ReturnedQty
	if remainingQty < 0 {
		return 0
	}
	return remainingQty
}

type WorkReportByDispatchResponse struct {
	DispatchOrder    DispatchOrderDTO                 `json:"dispatch_order"`
	RemainingActions []models.DispatchRemainingAction `json:"remaining_actions"`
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
		remainingQty := calculateDispatchRemainingQty(r)
		unclosedQty := calculateDispatchUnclosedQty(r)
		processParams := s.loadProcessParamMap(t.ProcessCode)
		hasPreviousProcess := false
		hasNextProcess := false
		if t.TaskID > 0 && s.repo != nil && s.repo.DB != nil {
			var count int64
			if err := s.repo.DB.Model(&models.ProcessTask{}).
				Where("production_order_no = ? AND process_code = ? AND sequence < ?", t.ProductionOrderNo, t.ProcessCode, t.Sequence).
				Count(&count).Error; err == nil {
				hasPreviousProcess = count > 0
			}
			count = 0
			if err := s.repo.DB.Model(&models.ProcessTask{}).
				Where("production_order_no = ? AND process_code = ? AND sequence > ?", t.ProductionOrderNo, t.ProcessCode, t.Sequence).
				Count(&count).Error; err == nil {
				hasNextProcess = count > 0
			}
		}
		dto := DispatchOrderDTO{
			DispatchID:           r.RecordID,
			TaskID:               r.TaskID,
			DispatchNo:           r.DispatchNo,
			ProcessName:          t.StepName,
			OperatorName:         r.OperatorName,
			PlanQty:              r.DispatchQuantity,
			ReportedQty:          reportedQty,
			QualifiedQty:         r.GoodQuantity,
			DefectiveQty:         r.DefectQuantity,
			LineSideQty:          r.LineSideQty,
			WipQty:               r.WipQty,
			ScrappedQty:          r.ScrappedQty,
			ReturnedQty:          r.ReturnedQty,
			RemainingQty:         remainingQty,
			RemainingUnclosedQty: unclosedQty,
			AvailableReportQty:   remainingQty,
			IsClosed:             unclosedQty <= 0,
			PrintStatus:          t.PrintStatus,
			InboundStatus:        t.InboundStatus,
			ReportStatus:         r.Status,
			DispatchStatus:       t.DispatchStatus,
			ProductionOrderNo:    t.ProductionOrderNo,
			ProcessCode:          t.ProcessCode,
			HasPreviousProcess:   hasPreviousProcess,
			HasNextProcess:       hasNextProcess,
			Shift:                r.Shift,
			ProcessParams:        t.ProcessParams,
			InputQty:             r.DispatchQuantity,
			InboundQty:           t.InboundQty,
			GoodQty:              r.GoodQuantity,
			TargetQty:            t.TargetQuantity,
		}

		if t.TaskDate.IsZero() {
			dto.PlanStartAt = ""
		} else {
			dto.PlanStartAt = t.TaskDate.Format("2006-01-02 15:04:05")
		}

		specKeys, thicknessKeys, toleranceKeys, roughnessKeys := getDispatchProcessParamKeys(t.StepName)
		dto.MaterialSpec = pickDispatchParam(processParams, withStepParamKeys(t.StepName, specKeys)...)
		dto.CenterThickness = pickDispatchParam(processParams, withStepParamKeys(t.StepName, thicknessKeys)...)
		dto.MachiningTolerance = pickDispatchParam(processParams, withStepParamKeys(t.StepName, toleranceKeys)...)
		dto.Roughness = pickDispatchParam(processParams, withStepParamKeys(t.StepName, roughnessKeys)...)
		// 兜底: process_params是当前工序的内层JSON(如{"roughness":"粗糙"}), 直接解析
		if t.ProcessParams != "" {
			var inner map[string]string
			if json.Unmarshal([]byte(t.ProcessParams), &inner) == nil {
				if dto.MaterialSpec == "" {
					dto.MaterialSpec = pickDispatchParam(inner, specKeys...)
				}
				if dto.CenterThickness == "" {
					dto.CenterThickness = pickDispatchParam(inner, thicknessKeys...)
				}
				if dto.MachiningTolerance == "" {
					dto.MachiningTolerance = pickDispatchParam(inner, toleranceKeys...)
				}
				if dto.Roughness == "" {
					dto.Roughness = pickDispatchParam(inner, roughnessKeys...)
				}
			}
		}
		dto.Thickness = dto.CenterThickness
		dto.Tolerance = dto.MachiningTolerance
		dto.ProcessParams = t.ProcessParams

		if r.DispatchTime != nil {
			dto.DispatchTime = r.DispatchTime.Format("2006-01-02 15:04:05")
		}

		if t.PrintedAt != nil {
			dto.PrintedAt = t.PrintedAt.Format("2006-01-02 15:04:05")
		} else {
			dto.PrintedAt = dto.DispatchTime
		}

		if s.orderRepo != nil {
			order, _ := s.orderRepo.FindByProductionNo(t.ProductionOrderNo)
			if order != nil {
				dto.ProductName = order.ProductName
				dto.ProductSpec = order.Specification
				dto.CustomerCode = s.resolveDispatchCustomerCode(order)
				dto.CustomerName = order.CustomerName
				dto.CustomerContractNo = order.CustomerOrderNo
				dto.CustomerMaterialCode = order.CustomerMaterialNo
				dto.DeliveryDate = order.DeliveryDate.Format("2006-01-02")
				dto.Remark = order.Remark
				if order.Product != nil {
					dto.Unit = order.Product.Unit
				}
				if order.ProductionPlanDate != nil {
					dto.ProductionPlanDate = order.ProductionPlanDate.Format("2006-01-02")
				}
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

	actions, err := s.repo.ListRemainingActionsByDispatchNo(dispatchNo)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"dispatch_order":    dtos[0],
		"remaining_actions": actions,
	}, nil
}

func (s *DispatchOrderService) SaveRemainingAction(id int, input DispatchRemainingActionInput, fallbackOperator string) (map[string]interface{}, error) {
	input.ActionType = strings.TrimSpace(input.ActionType)
	if input.OperatorName == "" {
		input.OperatorName = fallbackOperator
	}
	if input.OperatorName == "" {
		input.OperatorName = "system"
	}

	record, actions, err := s.repo.SaveRemainingAction(id, repository.DispatchRemainingActionInput{
		ActionType:       input.ActionType,
		Quantity:         input.Quantity,
		Remark:           input.Remark,
		OperatorName:     input.OperatorName,
		WorkshopLocation: input.WorkshopLocation,
		LocationDetail:   input.LocationDetail,
		Specification:    input.Specification,
		WidthSpec:        input.WidthSpec,
		ThicknessSpec:    input.ThicknessSpec,
	})
	if err != nil {
		return nil, err
	}
	if err := s.syncRemainingActionToWip(*record, input); err != nil {
		return nil, err
	}

	dtos, err := s.buildDTO([]models.DispatchRecord{*record})
	if err != nil || len(dtos) == 0 {
		return nil, errors.New("failed to build dispatch info")
	}

	return map[string]interface{}{
		"dispatch_order":    dtos[0],
		"remaining_actions": actions,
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
	remainingQty := calculateDispatchRemainingQty(*record)
	availableReportQty := remainingQty
	if availableReportQty < 0 {
		availableReportQty = 0
	}
	if input.ReportQty > availableReportQty {
		return fmt.Errorf("报工数量超出当前可报数量，当前可报数量为%d", availableReportQty)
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
	if err := s.repo.SaveWorkReport(&input); err != nil {
		return err
	}
	return s.syncWorkReportToWip(input, record)
}
