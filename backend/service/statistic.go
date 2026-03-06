package service

import (
	"erp-new/backend/repository"
	"os"
	"strconv"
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
