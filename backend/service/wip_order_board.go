package service

import (
	"fmt"
	"strings"

	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type WipOrderBoardSummary struct {
	Label    string  `json:"label"`
	Quantity float64 `json:"quantity"`
}

type WipOrderBoardDetail struct {
	ProductName      string  `json:"productName"`
	Specification    string  `json:"specification"`
	CurrentProcess   string  `json:"currentProcess"`
	WorkshopLocation string  `json:"workshopLocation"`
	StorageState     string  `json:"storageState"`
	Quantity         float64 `json:"quantity"`
	BatchNo          string  `json:"batchNo"`
}

type WipOrderBoardItem struct {
	ProductionOrderNo string                 `json:"productionOrderNo"`
	DispatchNo        string                 `json:"dispatchNo"`
	ProductName       string                 `json:"productName"`
	ProductSpec       string                 `json:"productSpec"`
	ProcessName       string                 `json:"processName"`
	PlanQty           int                    `json:"planQty"`
	ReportedQty       int                    `json:"reportedQty"`
	RemainingQty      int                    `json:"remainingQty"`
	LineSideQty       int                    `json:"lineSideQty"`
	WipQty            int                    `json:"wipQty"`
	ReturnedQty       int                    `json:"returnedQty"`
	DefectiveQty      int                    `json:"defectiveQty"`
	PendingStockInQty float64                `json:"pendingStockInQty"`
	CurrentLocation   string                 `json:"currentLocation"`
	CurrentState      string                 `json:"currentState"`
	ProcessSummary    []WipOrderBoardSummary `json:"processSummary"`
	LocationSummary   []WipOrderBoardSummary `json:"locationSummary"`
	LineSideItems     []WipOrderBoardDetail  `json:"lineSideItems"`
	WipItems          []WipOrderBoardDetail  `json:"wipItems"`
	DefectiveItems    []WipOrderBoardDetail  `json:"defectiveItems"`
	PendingStockItems []WipOrderBoardDetail  `json:"pendingStockItems"`
}

func (s *WipInventoryService) ListOrderBoard(dispatchNo, productionOrderNo, productName, processName, pageStr, pageSizeStr string) ([]WipOrderBoardItem, int64, error) {
	repo := repository.NewDispatchOrderRepository(global.DB)

	var page, pageSize int
	page = 1
	pageSize = 0
	if v, err := parseInt(pageStr); err == nil && v > 0 {
		page = v
	}
	if v, err := parseInt(pageSizeStr); err == nil && v > 0 {
		pageSize = v
	}

	q := repository.DispatchOrderQuery{
		DispatchNo:        strings.TrimSpace(dispatchNo),
		ProductionOrderNo: strings.TrimSpace(productionOrderNo),
		Limit:             200,
		Offset:            0,
	}
	if pageSize > 0 {
		q.Limit = pageSize
		q.Offset = (page - 1) * pageSize
	}
	records, total, err := repo.ListDispatchOrders(q)
	if err != nil {
		return nil, 0, err
	}
	result := make([]WipOrderBoardItem, 0, len(records))
	for _, record := range records {
		dtos, err := buildDispatchBoardDTO(s, record)
		if err != nil {
			continue
		}
		// Apply additional frontend filters
		if productName != "" && !strings.Contains(dtos.ProductName, productName) {
			continue
		}
		if processName != "" && !strings.Contains(dtos.ProcessName, processName) {
			continue
		}
		result = append(result, dtos)
	}
	return result, total, nil
}

func parseInt(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("not an integer")
		}
		n = n*10 + int(c-'0')
	}
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	return n, nil
}

func buildDispatchBoardDTO(s *WipInventoryService, record models.DispatchRecord) (WipOrderBoardItem, error) {
	item := WipOrderBoardItem{}
	if record.ProcessTask == nil {
		return item, nil
	}
	task := record.ProcessTask
	orderRepo := repository.NewProductionOrderRepository(global.DB)
	order, _ := orderRepo.FindByProductionNo(task.ProductionOrderNo)
	item = WipOrderBoardItem{
		ProductionOrderNo: task.ProductionOrderNo,
		DispatchNo:        record.DispatchNo,
		ProcessName:       task.StepName,
		PlanQty:           record.DispatchQuantity,
		ReportedQty:       record.ReportedQuantity,
		RemainingQty:      maxDispatchRemain(record.DispatchQuantity-record.ReportedQuantity-record.ReturnedQty-record.LineSideQty-record.WipQty-record.ScrappedQty, 0),
		LineSideQty:       record.LineSideQty,
		WipQty:            record.WipQty,
		ReturnedQty:       record.ReturnedQty,
		DefectiveQty:      record.DefectQuantity,
		ProcessSummary:    []WipOrderBoardSummary{},
		LocationSummary:   []WipOrderBoardSummary{},
		LineSideItems:     []WipOrderBoardDetail{},
		WipItems:          []WipOrderBoardDetail{},
		DefectiveItems:    []WipOrderBoardDetail{},
		PendingStockItems: []WipOrderBoardDetail{},
	}
	if order != nil {
		item.ProductName = order.ProductName
		item.ProductSpec = order.Specification
	}
	invList, _, err := s.repo.ListInventories(map[string]string{"dispatchNo": record.DispatchNo})
	if err == nil && len(invList) > 0 {
		var pendingStockIn float64
		processMap := map[string]float64{}
		locationMap := map[string]float64{}
		for _, inv := range invList {
			detail := WipOrderBoardDetail{
				ProductName:      inv.ProductName,
				Specification:    inv.Specification,
				CurrentProcess:   inv.CurrentProcess,
				WorkshopLocation: inv.WorkshopLocation,
				StorageState:     inv.StorageState,
				Quantity:         inv.Quantity,
				BatchNo:          inv.BatchNo,
			}
			processMap[emptyAs(inv.CurrentProcess, "未设工序")] += inv.Quantity
			locationMap[emptyAs(inv.WorkshopLocation, "未设库位")] += inv.Quantity
			switch inv.StorageState {
			case "线上暂存":
				item.LineSideItems = append(item.LineSideItems, detail)
			case "不良品":
				item.DefectiveItems = append(item.DefectiveItems, detail)
			case "待成品入库":
				item.PendingStockItems = append(item.PendingStockItems, detail)
				pendingStockIn += inv.Quantity
			default:
				item.WipItems = append(item.WipItems, detail)
			}
		}
		item.ProcessSummary = summaryMapToList(processMap)
		item.LocationSummary = summaryMapToList(locationMap)
		item.PendingStockInQty = pendingStockIn
		item.CurrentLocation = invList[0].WorkshopLocation
		item.CurrentState = invList[0].StorageState
	}
	return item, nil
}

func summaryMapToList(source map[string]float64) []WipOrderBoardSummary {
	result := make([]WipOrderBoardSummary, 0, len(source))
	for label, qty := range source {
		result = append(result, WipOrderBoardSummary{Label: label, Quantity: qty})
	}
	return result
}

func maxDispatchRemain(a, b int) int {
	if a > b {
		return a
	}
	return b
}
