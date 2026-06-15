package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"erp-new/backend/models"
	"erp-new/backend/repository"

	"gorm.io/gorm"
)

type WipInventoryService struct {
	repo *repository.WipInventoryRepository
}

func NewWipInventoryService(repo *repository.WipInventoryRepository) *WipInventoryService {
	return &WipInventoryService{repo: repo}
}

type WipInboundInput struct {
	InboundNo         string  `json:"inboundNo"`
	BatchNo           string  `json:"batchNo"`
	ProductionOrderNo string  `json:"productionOrderNo"`
	DispatchNo        string  `json:"dispatchNo"`
	InboundType       string  `json:"inboundType"`
	SourceType        string  `json:"sourceType"`
	SourceNo          string  `json:"sourceNo"`
	ProductID         *int    `json:"productId"`
	ProductCode       string  `json:"productCode"`
	ProductName       string  `json:"productName"`
	Specification     string  `json:"specification"`
	WidthSpec         string  `json:"widthSpec"`
	ThicknessSpec     string  `json:"thicknessSpec"`
	Unit              string  `json:"unit"`
	ProcessRoute      string  `json:"processRoute"`
	CurrentProcess    string  `json:"currentProcess"`
	NextProcess       string  `json:"nextProcess"`
	Status            string  `json:"status"`
	InboundDate       string  `json:"inboundDate"`
	Quantity          float64 `json:"quantity"`
	WorkshopLocation  string  `json:"workshopLocation"`
	LocationDetail    string  `json:"locationDetail"`
	StorageState      string  `json:"storageState"`
	OperatorName      string  `json:"operatorName"`
	Remark            string  `json:"remark"`
}

type WipOutboundInput struct {
	OutboundNo        string  `json:"outboundNo"`
	BatchNo           string  `json:"batchNo"`
	ProductionOrderNo string  `json:"productionOrderNo"`
	DispatchNo        string  `json:"dispatchNo"`
	OutboundType      string  `json:"outboundType"`
	TargetProcess     string  `json:"targetProcess"`
	TargetType        string  `json:"targetType"`
	TargetNo          string  `json:"targetNo"`
	TargetLocation    string  `json:"targetLocation"`
	Status            string  `json:"status"`
	OutboundDate      string  `json:"outboundDate"`
	Quantity          float64 `json:"quantity"`
	OperatorName      string  `json:"operatorName"`
	Remark            string  `json:"remark"`
}

type WipStocktakeInput struct {
	BatchNo        string  `json:"batchNo"`
	ActualQuantity float64 `json:"actualQuantity"`
	StocktakeDate  string  `json:"stocktakeDate"`
	OperatorName   string  `json:"operatorName"`
	Remark         string  `json:"remark"`
}

type WipOverviewCard struct {
	ProductName      string  `json:"productName"`
	Specification    string  `json:"specification"`
	WidthSpec        string  `json:"widthSpec"`
	CurrentProcess   string  `json:"currentProcess"`
	WorkshopLocation string  `json:"workshopLocation"`
	StorageState     string  `json:"storageState"`
	TotalQuantity    float64 `json:"totalQuantity"`
	PendingQty       float64 `json:"pendingQty"`
	ProcessingQty    float64 `json:"processingQty"`
	CompletedQty     float64 `json:"completedQty"`
	BatchCount       int     `json:"batchCount"`
}

type WipDashboard struct {
	Summary map[string]float64 `json:"summary"`
	Board   []WipOverviewCard  `json:"board"`
}

func (s *WipInventoryService) ListOverview(filters map[string]string) ([]models.WipInventory, int64, error) {
	return s.repo.ListInventories(filters)
}

func (s *WipInventoryService) ListInbounds(filters map[string]string) ([]models.WipInbound, int64, error) {
	return s.repo.ListInbounds(filters)
}

func (s *WipInventoryService) ListOutbounds(filters map[string]string) ([]models.WipOutbound, int64, error) {
	return s.repo.ListOutbounds(filters)
}

func (s *WipInventoryService) ListStocktakes(filters map[string]string) ([]models.WipStocktake, int64, error) {
	return s.repo.ListStocktakes(filters)
}

func (s *WipInventoryService) ListTrace(batchNo string) ([]models.WipTrace, error) {
	if batchNo == "" {
		return nil, errors.New("批次号不能为空")
	}
	return s.repo.ListTraces(batchNo)
}

func (s *WipInventoryService) ListDashboard(filters map[string]string) (*WipDashboard, error) {
	// dashboard 汇总不需分页，去掉分页参数重新查询
	dashFilters := copyFiltersWithoutPagination(filters)
	list, _, err := s.repo.ListInventories(dashFilters)
	if err != nil {
		return nil, err
	}
	summary := map[string]float64{
		"total":            0,
		"pending":          0,
		"processing":       0,
		"completed":        0,
		"line_side":        0,
		"defective":        0,
		"pending_stock_in": 0,
		"cutting":          0,
		"grinding":         0,
		"polishing":        0,
	}
	for _, item := range list {
		summary["total"] += item.Quantity
		switch item.Status {
		case "completed":
			summary["completed"] += item.Quantity
		case "processing":
			summary["processing"] += item.Quantity
		default:
			summary["pending"] += item.Quantity
		}
		switch item.StorageState {
		case "线上暂存":
			summary["line_side"] += item.Quantity
		case "不良品":
			summary["defective"] += item.Quantity
		case "待成品入库":
			summary["pending_stock_in"] += item.Quantity
		}
		if strings.Contains(item.CurrentProcess, "切") {
			summary["cutting"] += item.Quantity
		}
		if strings.Contains(item.CurrentProcess, "研磨") {
			summary["grinding"] += item.Quantity
		}
		if strings.Contains(item.CurrentProcess, "抛光") {
			summary["polishing"] += item.Quantity
		}
	}
	board, err := s.ListBoard(filters)
	if err != nil {
		return nil, err
	}
	return &WipDashboard{Summary: summary, Board: board}, nil
}

func (s *WipInventoryService) CreateInbound(input WipInboundInput) (*models.WipInbound, error) {
	if input.BatchNo == "" {
		input.BatchNo = s.BuildBatchNo(input.ProductionOrderNo, input.CurrentProcess, input.Specification, input.WidthSpec)
	}
	if input.BatchNo == "" {
		return nil, errors.New("批次号不能为空")
	}
	if input.Specification == "" {
		return nil, errors.New("规格不能为空")
	}
	if input.Quantity <= 0 {
		return nil, errors.New("入库数量必须大于0")
	}
	if input.Unit == "" {
		input.Unit = "PCS"
	}
	if input.CurrentProcess == "" {
		input.CurrentProcess = inferProcessByInboundType(input.InboundType)
	}
	if input.Status == "" {
		input.Status = "pending"
	}
	if input.WorkshopLocation == "" {
		input.WorkshopLocation = defaultWorkshopLocation(input.CurrentProcess, input.Status)
	}
	if input.StorageState == "" {
		input.StorageState = defaultStorageStateByScene(input.CurrentProcess, input.InboundType, input.Status, input.Remark)
	}
	input.WidthSpec, input.ThicknessSpec = normalizeSpecParts(input.Specification, input.WidthSpec, input.ThicknessSpec)
	operateAt := parseDateOrNow(input.InboundDate)
	item := &models.WipInbound{}
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repoTx := repository.NewWipInventoryRepository(tx)
		inboundNo := input.InboundNo
		var err error
		if inboundNo == "" {
			inboundNo, err = repoTx.GenerateInboundNo(operateAt)
			if err != nil {
				return err
			}
		}
		lineNo, err := repoTx.NextInboundLineNo(inboundNo)
		if err != nil {
			return err
		}
		*item = models.WipInbound{
			InboundNo:         inboundNo,
			LineNo:            lineNo,
			BatchNo:           input.BatchNo,
			ProductionOrderNo: input.ProductionOrderNo,
			DispatchNo:        input.DispatchNo,
			InboundType:       input.InboundType,
			SourceType:        input.SourceType,
			SourceNo:          input.SourceNo,
			ProductID:         input.ProductID,
			ProductCode:       input.ProductCode,
			ProductName:       input.ProductName,
			Specification:     input.Specification,
			WidthSpec:         input.WidthSpec,
			ThicknessSpec:     input.ThicknessSpec,
			Unit:              input.Unit,
			CurrentProcess:    input.CurrentProcess,
			NextProcess:       input.NextProcess,
			Status:            input.Status,
			WorkshopLocation:  input.WorkshopLocation,
			LocationDetail:    input.LocationDetail,
			StorageState:      input.StorageState,
			InboundDate:       &operateAt,
			Quantity:          input.Quantity,
			OperatorName:      input.OperatorName,
			Remark:            input.Remark,
		}
		if err := repoTx.CreateInbound(item); err != nil {
			return err
		}
		inv, err := repoTx.FindInventoryByBatchForUpdate(input.BatchNo)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				inv = &models.WipInventory{
					BatchNo:           input.BatchNo,
					ProductionOrderNo: input.ProductionOrderNo,
					DispatchNo:        input.DispatchNo,
					SourceType:        input.SourceType,
					SourceNo:          input.SourceNo,
					ProductID:         input.ProductID,
					ProductCode:       input.ProductCode,
					ProductName:       input.ProductName,
					Specification:     input.Specification,
					WidthSpec:         input.WidthSpec,
					ThicknessSpec:     input.ThicknessSpec,
					Unit:              input.Unit,
					ProcessRoute:      input.ProcessRoute,
					CurrentProcess:    input.CurrentProcess,
					NextProcess:       input.NextProcess,
					Status:            input.Status,
					Quantity:          input.Quantity,
					WorkshopLocation:  input.WorkshopLocation,
					LocationDetail:    input.LocationDetail,
					StorageState:      input.StorageState,
					OperatorName:      input.OperatorName,
					LastOperateAt:     operateAt,
					Remark:            input.Remark,
				}
				if err := repoTx.CreateInventory(inv); err != nil {
					return err
				}
			} else {
				return err
			}
		} else {
			inv.Quantity += input.Quantity
			inv.ProductionOrderNo = wipFirstNonEmpty(input.ProductionOrderNo, inv.ProductionOrderNo)
			inv.DispatchNo = wipFirstNonEmpty(input.DispatchNo, inv.DispatchNo)
			inv.SourceType = wipFirstNonEmpty(input.SourceType, inv.SourceType)
			inv.SourceNo = wipFirstNonEmpty(input.SourceNo, inv.SourceNo)
			inv.ProductID = preferProductID(input.ProductID, inv.ProductID)
			inv.ProductCode = wipFirstNonEmpty(input.ProductCode, inv.ProductCode)
			inv.ProductName = wipFirstNonEmpty(input.ProductName, inv.ProductName)
			inv.Specification = wipFirstNonEmpty(input.Specification, inv.Specification)
			inv.WidthSpec = wipFirstNonEmpty(input.WidthSpec, inv.WidthSpec)
			inv.ThicknessSpec = wipFirstNonEmpty(input.ThicknessSpec, inv.ThicknessSpec)
			inv.Unit = wipFirstNonEmpty(input.Unit, inv.Unit)
			inv.ProcessRoute = wipFirstNonEmpty(input.ProcessRoute, inv.ProcessRoute)
			inv.CurrentProcess = wipFirstNonEmpty(input.CurrentProcess, inv.CurrentProcess)
			inv.NextProcess = wipFirstNonEmpty(input.NextProcess, inv.NextProcess)
			inv.Status = wipFirstNonEmpty(input.Status, inv.Status)
			inv.WorkshopLocation = wipFirstNonEmpty(input.WorkshopLocation, inv.WorkshopLocation)
			inv.LocationDetail = wipFirstNonEmpty(input.LocationDetail, inv.LocationDetail)
			inv.StorageState = wipFirstNonEmpty(input.StorageState, inv.StorageState)
			inv.OperatorName = wipFirstNonEmpty(input.OperatorName, inv.OperatorName)
			inv.LastOperateAt = operateAt
			inv.Remark = wipFirstNonEmpty(input.Remark, inv.Remark)
			if err := repoTx.SaveInventory(inv); err != nil {
				return err
			}
		}
		return repoTx.CreateTrace(&models.WipTrace{
			BatchNo:           input.BatchNo,
			ProductionOrderNo: input.ProductionOrderNo,
			DispatchNo:        input.DispatchNo,
			TraceType:         "inbound",
			BizNo:             inboundNo,
			ToProcess:         input.CurrentProcess,
			ToLocation:        input.WorkshopLocation,
			Status:            input.Status,
			ChangeQty:         input.Quantity,
			BalanceQty:        readBalance(tx, input.BatchNo),
			OperatorName:      input.OperatorName,
			OperateAt:         &operateAt,
			Remark:            input.Remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *WipInventoryService) CreateOutbound(input WipOutboundInput) (*models.WipOutbound, error) {
	if input.BatchNo == "" {
		return nil, errors.New("批次号不能为空")
	}
	if input.Quantity <= 0 {
		return nil, errors.New("出库数量必须大于0")
	}
	if input.Status == "" {
		input.Status = "processing"
	}
	operateAt := parseDateOrNow(input.OutboundDate)
	item := &models.WipOutbound{}
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repoTx := repository.NewWipInventoryRepository(tx)
		inv, err := repoTx.FindInventoryByBatchForUpdate(input.BatchNo)
		if err != nil {
			return fmt.Errorf("批次不存在")
		}
		if inv.Quantity < input.Quantity {
			return fmt.Errorf("批次库存不足")
		}
		outboundNo := input.OutboundNo
		if outboundNo == "" {
			outboundNo, err = repoTx.GenerateOutboundNo(operateAt)
			if err != nil {
				return err
			}
		}
		lineNo, err := repoTx.NextOutboundLineNo(outboundNo)
		if err != nil {
			return err
		}
		if input.TargetProcess == "" {
			input.TargetProcess = inferNextProcessByCurrent(inv.CurrentProcess)
		}
		if input.TargetLocation == "" {
			input.TargetLocation = defaultWorkshopLocation(input.TargetProcess, input.Status)
		}
		*item = models.WipOutbound{
			OutboundNo:        outboundNo,
			LineNo:            lineNo,
			BatchNo:           input.BatchNo,
			ProductionOrderNo: wipFirstNonEmpty(input.ProductionOrderNo, inv.ProductionOrderNo),
			DispatchNo:        wipFirstNonEmpty(input.DispatchNo, inv.DispatchNo),
			OutboundType:      input.OutboundType,
			TargetProcess:     input.TargetProcess,
			TargetType:        input.TargetType,
			TargetNo:          input.TargetNo,
			ProductCode:       inv.ProductCode,
			ProductName:       inv.ProductName,
			Specification:     inv.Specification,
			WidthSpec:         inv.WidthSpec,
			ThicknessSpec:     inv.ThicknessSpec,
			Unit:              inv.Unit,
			CurrentProcess:    inv.CurrentProcess,
			TargetLocation:    input.TargetLocation,
			Status:            input.Status,
			OutboundDate:      &operateAt,
			Quantity:          input.Quantity,
			OperatorName:      input.OperatorName,
			Remark:            input.Remark,
		}
		if err := repoTx.CreateOutbound(item); err != nil {
			return err
		}
		fromProcess := inv.CurrentProcess
		fromLocation := inv.WorkshopLocation
		inv.Quantity -= input.Quantity
		if input.TargetProcess != "" {
			inv.CurrentProcess = input.TargetProcess
		}
		if input.TargetLocation != "" {
			inv.WorkshopLocation = input.TargetLocation
		}
		inv.Status = input.Status
		inv.StorageState = defaultStorageStateByScene(inv.CurrentProcess, input.OutboundType, input.Status, input.Remark)
		inv.OperatorName = wipFirstNonEmpty(input.OperatorName, inv.OperatorName)
		inv.LastOperateAt = operateAt
		if input.OutboundType == "scrap" {
			inv.ScrappedQty += input.Quantity
		}
		if input.OutboundType == "transfer_next" || input.OutboundType == "complete" {
			inv.CompletedQty += input.Quantity
		}
		if input.OutboundType == "production_return" {
			inv.MaterialReturned = true
		}
		if err := repoTx.SaveInventory(inv); err != nil {
			return err
		}
		return repoTx.CreateTrace(&models.WipTrace{
			BatchNo:           input.BatchNo,
			ProductionOrderNo: inv.ProductionOrderNo,
			DispatchNo:        inv.DispatchNo,
			TraceType:         "outbound",
			BizNo:             outboundNo,
			FromProcess:       fromProcess,
			ToProcess:         inv.CurrentProcess,
			FromLocation:      fromLocation,
			ToLocation:        inv.WorkshopLocation,
			Status:            input.Status,
			ChangeQty:         -input.Quantity,
			BalanceQty:        inv.Quantity,
			OperatorName:      input.OperatorName,
			OperateAt:         &operateAt,
			Remark:            input.Remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *WipInventoryService) CreateStocktake(input WipStocktakeInput) (*models.WipStocktake, error) {
	if input.BatchNo == "" {
		return nil, errors.New("批次号不能为空")
	}
	operateAt := parseDateOrNow(input.StocktakeDate)
	item := &models.WipStocktake{}
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repoTx := repository.NewWipInventoryRepository(tx)
		inv, err := repoTx.FindInventoryByBatchForUpdate(input.BatchNo)
		if err != nil {
			return fmt.Errorf("批次不存在")
		}
		stocktakeNo, err := repoTx.GenerateStocktakeNo(operateAt)
		if err != nil {
			return err
		}
		diffQty := input.ActualQuantity - inv.Quantity
		adjustNo := ""
		if diffQty != 0 {
			adjustNo = stocktakeNo + "-ADJ"
		}
		*item = models.WipStocktake{
			StocktakeNo:      stocktakeNo,
			AdjustNo:         adjustNo,
			BatchNo:          input.BatchNo,
			Specification:    inv.Specification,
			CurrentProcess:   inv.CurrentProcess,
			WorkshopLocation: inv.WorkshopLocation,
			BookQuantity:     inv.Quantity,
			ActualQuantity:   input.ActualQuantity,
			DiffQuantity:     diffQty,
			StocktakeDate:    &operateAt,
			OperatorName:     input.OperatorName,
			Remark:           input.Remark,
		}
		if err := repoTx.CreateStocktake(item); err != nil {
			return err
		}
		inv.Quantity = input.ActualQuantity
		inv.OperatorName = wipFirstNonEmpty(input.OperatorName, inv.OperatorName)
		inv.LastOperateAt = operateAt
		if err := repoTx.SaveInventory(inv); err != nil {
			return err
		}
		return repoTx.CreateTrace(&models.WipTrace{
			BatchNo:           input.BatchNo,
			ProductionOrderNo: inv.ProductionOrderNo,
			DispatchNo:        inv.DispatchNo,
			TraceType:         "stocktake",
			BizNo:             stocktakeNo,
			FromProcess:       inv.CurrentProcess,
			ToProcess:         inv.CurrentProcess,
			FromLocation:      inv.WorkshopLocation,
			ToLocation:        inv.WorkshopLocation,
			Status:            inv.Status,
			ChangeQty:         diffQty,
			BalanceQty:        inv.Quantity,
			OperatorName:      input.OperatorName,
			OperateAt:         &operateAt,
			Remark:            input.Remark,
		})
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *WipInventoryService) ListBoard(filters map[string]string) ([]WipOverviewCard, error) {
	boardFilters := copyFiltersWithoutPagination(filters)
	list, _, err := s.repo.ListInventories(boardFilters)
	if err != nil {
		return nil, err
	}
	resultMap := map[string]*WipOverviewCard{}
	for _, item := range list {
		key := strings.Join([]string{emptyAs(item.ProductName, "未设置品名"), emptyAs(item.Specification, "未设置规格"), emptyAs(item.WidthSpec, "未设宽度"), emptyAs(item.CurrentProcess, "未设工序"), emptyAs(item.WorkshopLocation, "未设库位"), emptyAs(item.StorageState, "未设状态")}, "|")
		card, ok := resultMap[key]
		if !ok {
			card = &WipOverviewCard{
				ProductName:      emptyAs(item.ProductName, "未设置品名"),
				Specification:    emptyAs(item.Specification, "未设置规格"),
				WidthSpec:        emptyAs(item.WidthSpec, "未设宽度"),
				CurrentProcess:   emptyAs(item.CurrentProcess, "未设工序"),
				WorkshopLocation: emptyAs(item.WorkshopLocation, "未设库位"),
				StorageState:     emptyAs(item.StorageState, "未设状态"),
			}
			resultMap[key] = card
		}
		card.TotalQuantity += item.Quantity
		card.BatchCount++
		switch item.Status {
		case "completed":
			card.CompletedQty += item.Quantity
		case "processing":
			card.ProcessingQty += item.Quantity
		default:
			card.PendingQty += item.Quantity
		}
	}
	result := make([]WipOverviewCard, 0, len(resultMap))
	for _, card := range resultMap {
		result = append(result, *card)
	}
	return result, nil
}

func (s *WipInventoryService) BuildBatchNo(productionOrderNo, currentProcess, specification, widthSpec string) string {
	parts := []string{strings.TrimSpace(productionOrderNo), strings.TrimSpace(currentProcess), strings.TrimSpace(specification), strings.TrimSpace(widthSpec)}
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			clean = append(clean, strings.ReplaceAll(part, " ", ""))
		}
	}
	return strings.Join(clean, "-")
}

func parseDateOrNow(raw string) time.Time {
	if raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			return t
		}
		if t, err := time.Parse(time.RFC3339, raw); err == nil {
			return t
		}
	}
	return time.Now()
}

func wipFirstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func preferProductID(values ...*int) *int {
	for _, value := range values {
		if value != nil && *value > 0 {
			return value
		}
	}
	return nil
}

func readBalance(tx *gorm.DB, batchNo string) float64 {
	var inv models.WipInventory
	if err := tx.Where("batch_no = ?", batchNo).First(&inv).Error; err != nil {
		return 0
	}
	return inv.Quantity
}

func defaultWorkshopLocation(process, status string) string {
	process = strings.TrimSpace(process)
	if process == "" {
		return "车间待处理区"
	}
	if status == "completed" {
		return process + "后暂存区"
	}
	if strings.Contains(process, "成品") {
		return "成品待入库区"
	}
	if strings.Contains(process, "不良") {
		return "不良品区"
	}
	return process + "前暂存区"
}

func defaultStorageStateByScene(process, bizType, status, remark string) string {
	combined := strings.TrimSpace(process + " " + bizType + " " + remark)
	if strings.Contains(combined, "不良") || strings.Contains(combined, "边皮") || strings.Contains(combined, "线痕") {
		return "不良品"
	}
	if strings.Contains(combined, "线上") || strings.Contains(combined, "留线") {
		return "线上暂存"
	}
	if strings.Contains(combined, "待入库") || strings.Contains(process, "成品") {
		return "待成品入库"
	}
	return defaultStorageState(status)
}

func defaultStorageState(status string) string {
	switch status {
	case "completed":
		return "已完工待转运"
	case "processing":
		return "加工中"
	default:
		return "待加工"
	}
}

func emptyAs(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func normalizeSpecParts(specification, widthSpec, thicknessSpec string) (string, string) {
	specification = strings.TrimSpace(specification)
	if specification == "" {
		return strings.TrimSpace(widthSpec), strings.TrimSpace(thicknessSpec)
	}
	parts := strings.FieldsFunc(specification, func(r rune) bool {
		return r == '*' || r == '×' || r == 'X' || r == 'x'
	})
	if strings.TrimSpace(widthSpec) == "" && len(parts) > 0 {
		widthSpec = strings.TrimSpace(parts[0])
	}
	if strings.TrimSpace(thicknessSpec) == "" && len(parts) > 1 {
		thicknessSpec = strings.TrimSpace(parts[len(parts)-1])
	}
	return strings.TrimSpace(widthSpec), strings.TrimSpace(thicknessSpec)
}

func inferProcessByInboundType(inboundType string) string {
	value := strings.TrimSpace(inboundType)
	switch {
	case strings.Contains(value, "切"):
		return "切割片"
	case strings.Contains(value, "研磨"):
		return "研磨片"
	case strings.Contains(value, "抛光"):
		return "抛光片"
	case strings.Contains(value, "待入库"):
		return "成品待入库"
	default:
		return value
	}
}

func inferNextProcessByCurrent(current string) string {
	value := strings.TrimSpace(current)
	switch {
	case strings.Contains(value, "切"):
		return "研磨片"
	case strings.Contains(value, "研磨"):
		return "抛光片"
	case strings.Contains(value, "抛光"):
		return "成品待入库"
	default:
		return ""
	}
}

func copyFiltersWithoutPagination(filters map[string]string) map[string]string {
	result := make(map[string]string, len(filters))
	for k, v := range filters {
		if k != "page" && k != "pageSize" {
			result[k] = v
		}
	}
	return result
}
