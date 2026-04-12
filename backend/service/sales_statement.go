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

func (s *SalesStatementService) List(customerName, startDate, endDate string) ([]SalesStatementVO, error) {
	start, err := parseSalesDate(startDate)
	if err != nil {
		return nil, errors.New("invalid startDate")
	}
	end, err := parseSalesDate(endDate)
	if err != nil {
		return nil, errors.New("invalid endDate")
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

func (s *SalesStatementService) GenerateSummary(customerName, startDate, endDate string) error {
	start, err := parseSalesDate(startDate)
	if err != nil || start == nil {
		return errors.New("invalid startDate")
	}
	end, err := parseSalesDate(endDate)
	if err != nil || end == nil {
		return errors.New("invalid endDate")
	}

	return s.repo.GenerateSummary(strings.TrimSpace(customerName), *start, *end)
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
