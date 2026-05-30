package service

import (
	"erp-new/backend/repository"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type StatisticService struct {
	repo *repository.StatisticRepository
}

func NewStatisticService(repo *repository.StatisticRepository) *StatisticService {
	return &StatisticService{repo: repo}
}

type HomeOverviewVO struct {
	SalesAmount             float64 `json:"sales_amount"`
	SalesCount              int64   `json:"sales_count"`
	PurchaseCount           int64   `json:"purchase_count"`
	StockInTaskCount        int64   `json:"stock_in_task_count"`
	StockOutTaskCount       int64   `json:"stock_out_task_count"`
	InventoryWarningCount   int64   `json:"inventory_warning_count"`
	ArrearsReceivableAmount float64 `json:"arrears_receivable_amount"`
	ArrearsPayableAmount    float64 `json:"arrears_payable_amount"`
}

type InventoryBusinessOverviewVO struct {
	StartDate              string  `json:"start_date"`
	EndDate                string  `json:"end_date"`
	ProductItemCount       int     `json:"product_item_count"`
	ProductOutboundQty     float64 `json:"product_outbound_qty"`
	ProductReturnQty       float64 `json:"product_return_qty"`
	ProductNetQty          float64 `json:"product_net_qty"`
	ProductOutboundAmount  float64 `json:"product_outbound_amount"`
	ProductReturnAmount    float64 `json:"product_return_amount"`
	ProductNetAmount       float64 `json:"product_net_amount"`
	MaterialItemCount      int     `json:"material_item_count"`
	MaterialOutboundQty    float64 `json:"material_outbound_qty"`
	MaterialReturnQty      float64 `json:"material_return_qty"`
	MaterialNetQty         float64 `json:"material_net_qty"`
	MaterialOutboundAmount float64 `json:"material_outbound_amount"`
	MaterialReturnAmount   float64 `json:"material_return_amount"`
	MaterialNetAmount      float64 `json:"material_net_amount"`
	CombinedNetAmount      float64 `json:"combined_net_amount"`
}

type ProductOutboundSummaryVO struct {
	ProductCode    string  `json:"product_code"`
	MaterialName   string  `json:"material_name"`
	ProductType    string  `json:"product_type"`
	Specification  string  `json:"specification"`
	Unit           string  `json:"unit"`
	CustomerCode   string  `json:"customer_code"`
	Customer       string  `json:"customer"`
	OutboundQty    float64 `json:"outbound_qty"`
	ReturnQty      float64 `json:"return_qty"`
	NetQty         float64 `json:"net_qty"`
	AvgPrice       float64 `json:"avg_price"`
	OutboundAmount float64 `json:"outbound_amount"`
	ReturnAmount   float64 `json:"return_amount"`
	NetAmount      float64 `json:"net_amount"`
}

type MaterialUsageSummaryVO struct {
	MaterialCode          string  `json:"material_code"`
	MaterialName          string  `json:"material_name"`
	MaterialCategory      string  `json:"material_category"`
	MaterialCategoryLabel string  `json:"material_category_label"`
	ProductType           string  `json:"product_type"`
	Specification         string  `json:"specification"`
	Unit                  string  `json:"unit"`
	OutboundQty           float64 `json:"outbound_qty"`
	ReturnQty             float64 `json:"return_qty"`
	NetQty                float64 `json:"net_qty"`
	AvgPrice              float64 `json:"avg_price"`
	OutboundAmount        float64 `json:"outbound_amount"`
	ReturnAmount          float64 `json:"return_amount"`
	NetAmount             float64 `json:"net_amount"`
}

type InventoryBusinessReportVO struct {
	Overview        InventoryBusinessOverviewVO `json:"overview"`
	ProductSummary  []ProductOutboundSummaryVO  `json:"product_summary"`
	MaterialSummary []MaterialUsageSummaryVO    `json:"material_summary"`
}

type ProductionOrderCostOverviewVO struct {
	OrderNo              string  `json:"order_no"`
	ProductionNo         string  `json:"production_no"`
	CustomerName         string  `json:"customer_name"`
	CustomerOrderNo      string  `json:"customer_order_no"`
	CustomerMaterialNo   string  `json:"customer_material_no"`
	ProductName          string  `json:"product_name"`
	Specification        string  `json:"specification"`
	ProductType          string  `json:"product_type"`
	OrderStatus          string  `json:"order_status"`
	DeliveryDate         string  `json:"delivery_date"`
	ProductionPlanDate   string  `json:"production_plan_date"`
	OrderQuantity        int     `json:"order_quantity"`
	PlanQuantity         int     `json:"plan_quantity"`
	DispatchedQty        int     `json:"dispatched_qty"`
	ReportedQty          int     `json:"reported_qty"`
	QualifiedQty         int     `json:"qualified_qty"`
	StockInQty           int     `json:"stock_in_qty"`
	ReportedStockInQty   int     `json:"reported_stock_in_qty"`
	ShippedQty           int     `json:"shipped_qty"`
	Price                float64 `json:"price"`
	YieldRate            float64 `json:"yield_rate"`
	MaterialOutboundQty  float64 `json:"material_outbound_qty"`
	MaterialReturnQty    float64 `json:"material_return_qty"`
	MaterialNetQty       float64 `json:"material_net_qty"`
	MaterialOutboundCost float64 `json:"material_outbound_cost"`
	MaterialReturnCost   float64 `json:"material_return_cost"`
	MaterialNetCost      float64 `json:"material_net_cost"`
	LaborCostPerUnit     float64 `json:"labor_cost_per_unit"`
	EquipmentCostPerUnit float64 `json:"equipment_cost_per_unit"`
	OverheadCostPerUnit  float64 `json:"overhead_cost_per_unit"`
	LaborCostTotal       float64 `json:"labor_cost_total"`
	EquipmentCostTotal   float64 `json:"equipment_cost_total"`
	OverheadCostTotal    float64 `json:"overhead_cost_total"`
	OtherCostTotal       float64 `json:"other_cost_total"`
	TotalCost            float64 `json:"total_cost"`
	OutputQtyBase        int     `json:"output_qty_base"`
	UnitMaterialCost     float64 `json:"unit_material_cost"`
	UnitTotalCost        float64 `json:"unit_total_cost"`
	EstimatedRevenue     float64 `json:"estimated_revenue"`
	EstimatedGrossProfit float64 `json:"estimated_gross_profit"`
	CompletionRate       float64 `json:"completion_rate"`
	QualifiedRate        float64 `json:"qualified_rate"`
}

type ProductionOrderProcessSummaryVO struct {
	StepName       string  `json:"step_name"`
	Sequence       int     `json:"sequence"`
	PlanQuantity   int     `json:"plan_quantity"`
	DispatchedQty  int     `json:"dispatched_qty"`
	ReportedQty    int     `json:"reported_qty"`
	QualifiedQty   int     `json:"qualified_qty"`
	ReportedInQty  int     `json:"reported_in_qty"`
	ProcessInQty   int     `json:"process_in_qty"`
	ReportRate     float64 `json:"report_rate"`
	QualifiedRate  float64 `json:"qualified_rate"`
	CompletionRate float64 `json:"completion_rate"`
}

type ProductionOrderCostReportVO struct {
	Overview        ProductionOrderCostOverviewVO     `json:"overview"`
	MaterialSummary []MaterialUsageSummaryVO          `json:"material_summary"`
	ProcessSummary  []ProductionOrderProcessSummaryVO `json:"process_summary"`
}

type ProductionCostRateSnapshot struct {
	ProductType          string
	LaborCostPerUnit     float64
	EquipmentCostPerUnit float64
	OverheadCostPerUnit  float64
}

func (s *StatisticService) HomeOverview() (HomeOverviewVO, error) {
	start, end := todayRange()

	salesAmount, err := s.repo.SumSalesAmount(start, end)
	if err != nil {
		return HomeOverviewVO{}, err
	}
	salesCount, err := s.repo.CountOrders(start, end)
	if err != nil {
		return HomeOverviewVO{}, err
	}

	stockOutTasks, err := s.repo.CountStockOutTasks()
	if err != nil {
		return HomeOverviewVO{}, err
	}

	stockInTasks, err := s.repo.CountStockInTasksByWorkOrderStatus([]string{"completed", "done", "finished"})
	if err != nil {
		return HomeOverviewVO{}, err
	}

	inventoryWarn, err := s.repo.CountInventoryWarning(inventoryWarningThreshold())
	if err != nil {
		return HomeOverviewVO{}, err
	}

	return HomeOverviewVO{
		SalesAmount:             salesAmount,
		SalesCount:              salesCount,
		PurchaseCount:           0,
		StockInTaskCount:        stockInTasks,
		StockOutTaskCount:       stockOutTasks,
		InventoryWarningCount:   inventoryWarn,
		ArrearsReceivableAmount: 0,
		ArrearsPayableAmount:    0,
	}, nil
}

func (s *StatisticService) SalesTrend(startDate string, endDate string) ([]repository.SalesTrendRow, error) {
	start, end := parseRangeOrDefault(startDate, endDate, 7)
	return s.repo.SalesTrend(start, end)
}

func (s *StatisticService) SalesTopTen(startDate string, endDate string) ([]repository.SalesTopTenRow, error) {
	start, end := parseRangeOrDefault(startDate, endDate, 7)
	return s.repo.SalesTopTen(start, end, 10)
}

func (s *StatisticService) InventoryBusinessReport(startDate string, endDate string, customerCode string, productKeyword string, materialKeyword string, productionOrderNo string) (InventoryBusinessReportVO, error) {
	start, endExclusive, displayStart, displayEnd := parseMonthRangeOrDefault(startDate, endDate)

	productOutRows, err := s.repo.ListProductOutboundSummary(start, endExclusive, strings.TrimSpace(customerCode), strings.TrimSpace(productKeyword))
	if err != nil {
		return InventoryBusinessReportVO{}, err
	}
	productReturnRows, err := s.repo.ListProductReturnSummary(start, endExclusive, strings.TrimSpace(customerCode), strings.TrimSpace(productKeyword))
	if err != nil {
		return InventoryBusinessReportVO{}, err
	}
	materialOutRows, err := s.repo.ListMaterialOutboundSummary(start, endExclusive, strings.TrimSpace(materialKeyword), strings.TrimSpace(productionOrderNo))
	if err != nil {
		return InventoryBusinessReportVO{}, err
	}
	materialReturnRows, err := s.repo.ListMaterialReturnSummary(start, endExclusive, strings.TrimSpace(materialKeyword), strings.TrimSpace(productionOrderNo))
	if err != nil {
		return InventoryBusinessReportVO{}, err
	}

	productSummary := mergeProductBusinessSummary(productOutRows, productReturnRows)
	materialSummary := mergeMaterialBusinessSummary(materialOutRows, materialReturnRows)

	overview := InventoryBusinessOverviewVO{
		StartDate:         displayStart,
		EndDate:           displayEnd,
		ProductItemCount:  len(productSummary),
		MaterialItemCount: len(materialSummary),
	}

	for _, item := range productSummary {
		overview.ProductOutboundQty += item.OutboundQty
		overview.ProductReturnQty += item.ReturnQty
		overview.ProductNetQty += item.NetQty
		overview.ProductOutboundAmount += item.OutboundAmount
		overview.ProductReturnAmount += item.ReturnAmount
		overview.ProductNetAmount += item.NetAmount
	}
	for _, item := range materialSummary {
		overview.MaterialOutboundQty += item.OutboundQty
		overview.MaterialReturnQty += item.ReturnQty
		overview.MaterialNetQty += item.NetQty
		overview.MaterialOutboundAmount += item.OutboundAmount
		overview.MaterialReturnAmount += item.ReturnAmount
		overview.MaterialNetAmount += item.NetAmount
	}
	overview.CombinedNetAmount = overview.ProductNetAmount + overview.MaterialNetAmount

	return InventoryBusinessReportVO{
		Overview:        overview,
		ProductSummary:  productSummary,
		MaterialSummary: materialSummary,
	}, nil
}

func (s *StatisticService) ProductionOrderCostReport(productionOrderNo string) (ProductionOrderCostReportVO, error) {
	productionOrderNo = strings.TrimSpace(productionOrderNo)
	if productionOrderNo == "" {
		return ProductionOrderCostReportVO{}, gormErr("生产单号不能为空")
	}

	overviewRow, err := s.repo.GetProductionOrderCostOverview(productionOrderNo)
	if err != nil {
		return ProductionOrderCostReportVO{}, err
	}
	materialOutRows, err := s.repo.ListProductionOrderMaterialOutboundSummary(productionOrderNo)
	if err != nil {
		return ProductionOrderCostReportVO{}, err
	}
	materialReturnRows, err := s.repo.ListProductionOrderMaterialReturnSummary(productionOrderNo)
	if err != nil {
		return ProductionOrderCostReportVO{}, err
	}
	processRows, err := s.repo.ListProductionOrderProcessSummary(productionOrderNo)
	if err != nil {
		return ProductionOrderCostReportVO{}, err
	}

	materialSummary := mergeMaterialBusinessSummary(materialOutRows, materialReturnRows)
	outputQtyBase := overviewRow.StockInQty
	if outputQtyBase <= 0 {
		outputQtyBase = overviewRow.QualifiedQty
	}

	rate := ProductionCostRateSnapshot{}
	if overviewRow.ProductType != "" {
		if item, err := NewProductionCostRateService(repository.NewProductionCostRateRepository(s.repo.DB)).GetByProductType(overviewRow.ProductType); err == nil && item != nil {
			rate.ProductType = item.ProductType
			rate.LaborCostPerUnit = item.LaborCostPerUnit
			rate.EquipmentCostPerUnit = item.EquipmentCostPerUnit
			rate.OverheadCostPerUnit = item.OverheadCostPerUnit
		}
	}

	overview := ProductionOrderCostOverviewVO{
		OrderNo:              overviewRow.OrderNo,
		ProductionNo:         overviewRow.ProductionNo,
		CustomerName:         overviewRow.CustomerName,
		CustomerOrderNo:      overviewRow.CustomerOrderNo,
		CustomerMaterialNo:   overviewRow.CustomerMaterialNo,
		ProductName:          overviewRow.ProductName,
		Specification:        overviewRow.Specification,
		ProductType:          overviewRow.ProductType,
		OrderStatus:          overviewRow.OrderStatus,
		DeliveryDate:         formatDatePtr(overviewRow.DeliveryDate),
		ProductionPlanDate:   formatDatePtr(overviewRow.ProductionPlanDate),
		OrderQuantity:        overviewRow.OrderQuantity,
		PlanQuantity:         overviewRow.PlanQuantity,
		DispatchedQty:        overviewRow.DispatchedQty,
		ReportedQty:          overviewRow.ReportedQty,
		QualifiedQty:         overviewRow.QualifiedQty,
		StockInQty:           overviewRow.StockInQty,
		ReportedStockInQty:   overviewRow.ReportedStockInQty,
		ShippedQty:           overviewRow.ShippedQty,
		Price:                overviewRow.Price,
		YieldRate:            overviewRow.YieldRate,
		MaterialOutboundQty:  overviewRow.MaterialOutboundQty,
		MaterialReturnQty:    overviewRow.MaterialReturnQty,
		MaterialNetQty:       overviewRow.MaterialNetQty,
		MaterialOutboundCost: overviewRow.MaterialOutboundCost,
		MaterialReturnCost:   overviewRow.MaterialReturnCost,
		MaterialNetCost:      overviewRow.MaterialNetCost,
		LaborCostPerUnit:     rate.LaborCostPerUnit,
		EquipmentCostPerUnit: rate.EquipmentCostPerUnit,
		OverheadCostPerUnit:  rate.OverheadCostPerUnit,
		OutputQtyBase:        outputQtyBase,
	}
	if outputQtyBase > 0 {
		overview.UnitMaterialCost = overview.MaterialNetCost / float64(outputQtyBase)
		overview.LaborCostTotal = rate.LaborCostPerUnit * float64(outputQtyBase)
		overview.EquipmentCostTotal = rate.EquipmentCostPerUnit * float64(outputQtyBase)
		overview.OverheadCostTotal = rate.OverheadCostPerUnit * float64(outputQtyBase)
		overview.OtherCostTotal = overview.LaborCostTotal + overview.EquipmentCostTotal + overview.OverheadCostTotal
		overview.TotalCost = overview.MaterialNetCost + overview.OtherCostTotal
		overview.UnitTotalCost = overview.TotalCost / float64(outputQtyBase)
		overview.EstimatedRevenue = float64(outputQtyBase) * overview.Price
	} else {
		overview.LaborCostTotal = 0
		overview.EquipmentCostTotal = 0
		overview.OverheadCostTotal = 0
		overview.OtherCostTotal = 0
		overview.TotalCost = overview.MaterialNetCost
	}
	if overview.TotalCost == 0 {
		overview.TotalCost = overview.MaterialNetCost + overview.LaborCostTotal + overview.EquipmentCostTotal + overview.OverheadCostTotal
	}
	overview.EstimatedGrossProfit = overview.EstimatedRevenue - overview.TotalCost
	if overview.PlanQuantity > 0 {
		overview.CompletionRate = float64(overview.StockInQty) / float64(overview.PlanQuantity) * 100
		if overview.CompletionRate > 100 {
			overview.CompletionRate = 100
		}
	}
	if overview.ReportedQty > 0 {
		overview.QualifiedRate = float64(overview.QualifiedQty) / float64(overview.ReportedQty) * 100
	}

	processSummary := make([]ProductionOrderProcessSummaryVO, 0, len(processRows))
	for _, row := range processRows {
		item := ProductionOrderProcessSummaryVO{
			StepName:      row.StepName,
			Sequence:      row.Sequence,
			PlanQuantity:  row.PlanQuantity,
			DispatchedQty: row.DispatchedQty,
			ReportedQty:   row.ReportedQty,
			QualifiedQty:  row.QualifiedQty,
			ReportedInQty: row.ReportedInQty,
			ProcessInQty:  row.ProcessInQty,
		}
		reportBaseQty := item.DispatchedQty
		if reportBaseQty <= 0 {
			reportBaseQty = item.PlanQuantity
		}
		if reportBaseQty > 0 {
			item.ReportRate = float64(item.ReportedQty) / float64(reportBaseQty) * 100
			if item.ReportRate > 100 {
				item.ReportRate = 100
			}
		}
		if item.PlanQuantity > 0 {
			item.CompletionRate = float64(maxInt(item.ProcessInQty, item.ReportedInQty)) / float64(item.PlanQuantity) * 100
			if item.CompletionRate > 100 {
				item.CompletionRate = 100
			}
		}
		if item.ReportedQty > 0 {
			item.QualifiedRate = float64(item.QualifiedQty) / float64(item.ReportedQty) * 100
		}
		processSummary = append(processSummary, item)
	}

	return ProductionOrderCostReportVO{
		Overview:        overview,
		MaterialSummary: materialSummary,
		ProcessSummary:  processSummary,
	}, nil
}

func todayRange() (time.Time, time.Time) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return start, start.Add(24 * time.Hour)
}

func parseRangeOrDefault(startDate string, endDate string, defaultDays int) (time.Time, time.Time) {
	now := time.Now()
	end := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Add(24 * time.Hour)
	start := end.Add(time.Duration(-defaultDays) * 24 * time.Hour)

	if startDate != "" {
		if t, err := time.ParseInLocation("2006-01-02", startDate, now.Location()); err == nil {
			start = t
		}
	}
	if endDate != "" {
		if t, err := time.ParseInLocation("2006-01-02", endDate, now.Location()); err == nil {
			end = t
		}
	}
	return start, end
}

func inventoryWarningThreshold() int {
	v := os.Getenv("INVENTORY_WARNING_THRESHOLD")
	if v == "" {
		return 10
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 10
	}
	return n
}

func parseMonthRangeOrDefault(startDate string, endDate string) (time.Time, time.Time, string, string) {
	now := time.Now()
	location := now.Location()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, location)
	monthEndExclusive := monthStart.AddDate(0, 1, 0)

	start := monthStart
	endExclusive := monthEndExclusive

	if strings.TrimSpace(startDate) != "" {
		if t, err := time.ParseInLocation("2006-01-02", startDate, location); err == nil {
			start = t
		}
	}
	if strings.TrimSpace(endDate) != "" {
		if t, err := time.ParseInLocation("2006-01-02", endDate, location); err == nil {
			endExclusive = t.Add(24 * time.Hour)
		}
	}
	if !endExclusive.After(start) {
		endExclusive = start.Add(24 * time.Hour)
	}

	return start, endExclusive, start.Format("2006-01-02"), endExclusive.Add(-24 * time.Hour).Format("2006-01-02")
}

func mergeProductBusinessSummary(outRows []repository.ProductPeriodAggregateRow, returnRows []repository.ProductPeriodAggregateRow) []ProductOutboundSummaryVO {
	resultMap := make(map[string]*ProductOutboundSummaryVO)
	for _, row := range outRows {
		key := strings.Join([]string{row.ProductCode, row.MaterialName, row.ProductType, row.Specification, row.Unit, row.CustomerCode, row.Customer}, "\x1f")
		resultMap[key] = &ProductOutboundSummaryVO{
			ProductCode:    row.ProductCode,
			MaterialName:   row.MaterialName,
			ProductType:    row.ProductType,
			Specification:  row.Specification,
			Unit:           row.Unit,
			CustomerCode:   row.CustomerCode,
			Customer:       row.Customer,
			OutboundQty:    row.Quantity,
			OutboundAmount: row.Amount,
		}
	}
	for _, row := range returnRows {
		key := strings.Join([]string{row.ProductCode, row.MaterialName, row.ProductType, row.Specification, row.Unit, row.CustomerCode, row.Customer}, "\x1f")
		item, exists := resultMap[key]
		if !exists {
			item = &ProductOutboundSummaryVO{
				ProductCode:   row.ProductCode,
				MaterialName:  row.MaterialName,
				ProductType:   row.ProductType,
				Specification: row.Specification,
				Unit:          row.Unit,
				CustomerCode:  row.CustomerCode,
				Customer:      row.Customer,
			}
			resultMap[key] = item
		}
		item.ReturnQty += row.Quantity
		item.ReturnAmount += row.Amount
	}

	out := make([]ProductOutboundSummaryVO, 0, len(resultMap))
	for _, item := range resultMap {
		item.NetQty = item.OutboundQty - item.ReturnQty
		item.NetAmount = item.OutboundAmount - item.ReturnAmount
		if item.OutboundQty > 0 {
			item.AvgPrice = item.OutboundAmount / item.OutboundQty
		}
		out = append(out, *item)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].NetAmount == out[j].NetAmount {
			return out[i].NetQty > out[j].NetQty
		}
		return out[i].NetAmount > out[j].NetAmount
	})
	return out
}

func mergeMaterialBusinessSummary(outRows []repository.MaterialPeriodAggregateRow, returnRows []repository.MaterialPeriodAggregateRow) []MaterialUsageSummaryVO {
	resultMap := make(map[string]*MaterialUsageSummaryVO)
	for _, row := range outRows {
		key := strings.Join([]string{row.MaterialCode, row.MaterialName, row.MaterialCategory, row.ProductType, row.Specification, row.Unit}, "\x1f")
		resultMap[key] = &MaterialUsageSummaryVO{
			MaterialCode:          row.MaterialCode,
			MaterialName:          row.MaterialName,
			MaterialCategory:      row.MaterialCategory,
			MaterialCategoryLabel: materialCategoryDisplay(row.MaterialCategory),
			ProductType:           row.ProductType,
			Specification:         row.Specification,
			Unit:                  row.Unit,
			OutboundQty:           row.Quantity,
			OutboundAmount:        row.Amount,
		}
	}
	for _, row := range returnRows {
		key := strings.Join([]string{row.MaterialCode, row.MaterialName, row.MaterialCategory, row.ProductType, row.Specification, row.Unit}, "\x1f")
		item, exists := resultMap[key]
		if !exists {
			item = &MaterialUsageSummaryVO{
				MaterialCode:          row.MaterialCode,
				MaterialName:          row.MaterialName,
				MaterialCategory:      row.MaterialCategory,
				MaterialCategoryLabel: materialCategoryDisplay(row.MaterialCategory),
				ProductType:           row.ProductType,
				Specification:         row.Specification,
				Unit:                  row.Unit,
			}
			resultMap[key] = item
		}
		item.ReturnQty += row.Quantity
		item.ReturnAmount += row.Amount
	}

	out := make([]MaterialUsageSummaryVO, 0, len(resultMap))
	for _, item := range resultMap {
		item.NetQty = item.OutboundQty - item.ReturnQty
		item.NetAmount = item.OutboundAmount - item.ReturnAmount
		if item.OutboundQty > 0 {
			item.AvgPrice = item.OutboundAmount / item.OutboundQty
		}
		out = append(out, *item)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].NetAmount == out[j].NetAmount {
			return out[i].NetQty > out[j].NetQty
		}
		return out[i].NetAmount > out[j].NetAmount
	})
	return out
}

func materialCategoryDisplay(value string) string {
	switch strings.TrimSpace(value) {
	case "raw_material":
		return "原材料"
	case "main_aux_material":
		return "主辅材料"
	case "other":
		return "其他"
	default:
		return strings.TrimSpace(value)
	}
}

func formatDatePtr(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02")
}

func maxInt(a int, b int) int {
	if a >= b {
		return a
	}
	return b
}

func gormErr(message string) error {
	return &statisticValidationError{message: message}
}

type statisticValidationError struct {
	message string
}

func (e *statisticValidationError) Error() string {
	return e.message
}
