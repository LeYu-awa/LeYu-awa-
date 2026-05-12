package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"
	"time"
)

type SalesStatementService struct {
	repo *repository.SalesStatementRepository
}

func NewSalesStatementService(repo *repository.SalesStatementRepository) *SalesStatementService {
	return &SalesStatementService{repo: repo}
}

type SalesStatementVO struct {
	DeliveryNo      string  `json:"deliveryNo"`
	DeliveryDate    string  `json:"deliveryDate"`
	PurchaseOrderNo string  `json:"purchaseOrderNo"`
	ProductName     string  `json:"productName"`
	Spec            string  `json:"spec"`
	Unit            string  `json:"unit"`
	Quantity        int     `json:"quantity"`
	Price           float64 `json:"price"`
	Amount          float64 `json:"amount"`
}

type SalesStatementSummaryVO struct {
	CreatedCount   int                `json:"createdCount"`
	TotalQuantity  int                `json:"totalQuantity"`
	TotalAmount    float64            `json:"totalAmount"`
	SourceRowCount int                `json:"sourceRowCount"`
	Items          []SalesStatementVO `json:"items"`
}

func (s *SalesStatementService) List(customerName, startDate, endDate string) ([]SalesStatementVO, error) {
	start, err := parseSalesDate(startDate)
	if err != nil {
		return nil, errors.New("开始日期格式错误")
	}
	end, err := parseSalesDate(endDate)
	if err != nil {
		return nil, errors.New("结束日期格式错误")
	}
	if start != nil && end != nil && start.After(*end) {
		return nil, errors.New("开始日期不能晚于结束日期")
	}

	list, err := s.repo.FindByFilter(strings.TrimSpace(customerName), start, end)
	if err != nil {
		return nil, err
	}
	out := make([]SalesStatementVO, 0, len(list))
	for _, item := range list {
		out = append(out, toSalesVO(item))
	}
	return out, nil
}

func (s *SalesStatementService) GenerateSummary(customerName, startDate, endDate string) (SalesStatementSummaryVO, error) {
	customer := strings.TrimSpace(customerName)
	if customer == "" {
		return SalesStatementSummaryVO{}, errors.New("客户名称不能为空")
	}
	start, err := parseSalesDate(startDate)
	if err != nil || start == nil {
		return SalesStatementSummaryVO{}, errors.New("开始日期格式错误")
	}
	end, err := parseSalesDate(endDate)
	if err != nil || end == nil {
		return SalesStatementSummaryVO{}, errors.New("结束日期格式错误")
	}
	if start.After(*end) {
		return SalesStatementSummaryVO{}, errors.New("开始日期不能晚于结束日期")
	}

	result, err := s.repo.GenerateSummary(customer, *start, *end)
	if err != nil {
		return SalesStatementSummaryVO{}, err
	}
	items, err := s.List(customer, startDate, endDate)
	if err != nil {
		return SalesStatementSummaryVO{}, err
	}
	return SalesStatementSummaryVO{
		CreatedCount:   result.CreatedCount,
		TotalQuantity:  result.TotalQuantity,
		TotalAmount:    result.TotalAmount,
		SourceRowCount: result.SourceRowCount,
		Items:          items,
	}, nil
}

func parseSalesDate(value string) (*time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func toSalesVO(item models.SalesStatementItem) SalesStatementVO {
	return SalesStatementVO{
		DeliveryNo:      item.DeliveryNo,
		DeliveryDate:    item.DeliveryDate.Format("2006-01-02"),
		PurchaseOrderNo: item.PurchaseOrderNo,
		ProductName:     item.ProductName,
		Spec:            item.Specification,
		Unit:            item.Unit,
		Quantity:        item.Quantity,
		Price:           item.Price,
		Amount:          item.Amount,
	}
}
