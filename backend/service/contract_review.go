package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"
	"time"
)

type ContractReviewService struct {
	repo *repository.ContractReviewRepository
}

func NewContractReviewService(repo *repository.ContractReviewRepository) *ContractReviewService {
	return &ContractReviewService{repo: repo}
}

type ContractReviewInput struct {
	PurchaseOrderNo       string  `json:"purchaseOrderNo"`
	CustomerName          string  `json:"customerName"`
	Remark                string  `json:"remark"`
	ProcessCode           string  `json:"processCode"`
	Quantity              int     `json:"quantity"`
	CustomerMaterialNo    string  `json:"customerMaterialNo"`
	ProductID             int     `json:"productId"`
	ProductCode           string  `json:"productCode"`
	ProductName           string  `json:"productName"`
	ProductSpec           string  `json:"productSpec"`
	ProductDesc           string  `json:"productDesc"`
	ProductionConfirmUser string  `json:"productionConfirmUser"`
	ReceiveDate           string  `json:"receiveDate"`
	SignBackDate          string  `json:"signBackDate"`
	StockStatus           string  `json:"stockStatus"`
	RepurchaseDate        string  `json:"repurchaseDate"`
	TechRequirement       string  `json:"techRequirement"`
	TechConfirmUser       string  `json:"techConfirmUser"`
	TechConfirmDate       string  `json:"techConfirmDate"`
	QualityConfirmUser    string  `json:"qualityConfirmUser"`
	QualityConfirmDate    string  `json:"qualityConfirmDate"`
	IsApproved            bool    `json:"isApproved"`
	IsIssued              bool    `json:"isIssued"`
	ProductionOrderNo     string  `json:"productionOrderNo"`
	QualityRequirement    string  `json:"qualityRequirement"`
	OrderQuantity         int     `json:"orderQuantity"`
	Price                 float64 `json:"price"`
	DeliveryDate          string  `json:"deliveryDate"`
}

type ContractReviewVO struct {
	ReviewID              int     `json:"reviewId"`
	PurchaseOrderNo       string  `json:"purchaseOrderNo"`
	CustomerName          string  `json:"customerName"`
	Remark                string  `json:"remark"`
	ProcessCode           string  `json:"processCode"`
	Quantity              int     `json:"quantity"`
	CustomerMaterialNo    string  `json:"customerMaterialNo"`
	ProductID             int     `json:"productId"`
	ProductCode           string  `json:"productCode"`
	ProductName           string  `json:"productName"`
	ProductSpec           string  `json:"productSpec"`
	ProductDesc           string  `json:"productDesc"`
	ProductionConfirmUser string  `json:"productionConfirmUser"`
	ReceiveDate           string  `json:"receiveDate"`
	SignBackDate          string  `json:"signBackDate"`
	StockStatus           string  `json:"stockStatus"`
	RepurchaseDate        string  `json:"repurchaseDate"`
	TechRequirement       string  `json:"techRequirement"`
	TechConfirmUser       string  `json:"techConfirmUser"`
	TechConfirmDate       string  `json:"techConfirmDate"`
	QualityConfirmUser    string  `json:"qualityConfirmUser"`
	QualityConfirmDate    string  `json:"qualityConfirmDate"`
	IsApproved            bool    `json:"isApproved"`
	IsIssued              bool    `json:"isIssued"`
	ProductionOrderNo     string  `json:"productionOrderNo"`
	QualityRequirement    string  `json:"qualityRequirement"`
	OrderQuantity         int     `json:"orderQuantity"`
	Price                 float64 `json:"price"`
	DeliveryDate          string  `json:"deliveryDate"`
}

func (s *ContractReviewService) ListContractReviews(purchaseOrderNo, customerName, isIssuedRaw, isApprovedRaw string) ([]ContractReviewVO, error) {
	var isIssued *bool
	if strings.TrimSpace(isIssuedRaw) != "" {
		value, err := parseBoolLike(isIssuedRaw)
		if err != nil {
			return nil, err
		}
		isIssued = &value
	}

	var isApproved *bool
	if strings.TrimSpace(isApprovedRaw) != "" {
		value, err := parseBoolLike(isApprovedRaw)
		if err != nil {
			return nil, err
		}
		isApproved = &value
	}

	list, err := s.repo.FindAll(strings.TrimSpace(purchaseOrderNo), strings.TrimSpace(customerName), isIssued, isApproved)
	if err != nil {
		return nil, err
	}

	result := make([]ContractReviewVO, 0, len(list))
	for _, item := range list {
		result = append(result, toContractReviewVO(item))
	}
	return result, nil
}

func (s *ContractReviewService) GetContractReviewByID(idStr string) (*ContractReviewVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*item)
	return &vo, nil
}

func (s *ContractReviewService) CreateContractReview(input ContractReviewInput) (*ContractReviewVO, error) {
	item, err := s.toModel(input)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(item); err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*item)
	return &vo, nil
}

func (s *ContractReviewService) UpdateContractReview(idStr string, input ContractReviewInput) (*ContractReviewVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	updated, err := s.toModel(input)
	if err != nil {
		return nil, err
	}

	updated.ReviewID = item.ReviewID
	updated.CreatedAt = item.CreatedAt
	updated.UpdatedAt = item.UpdatedAt
	updated.DeletedAt = item.DeletedAt

	if err := s.repo.Update(updated); err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*updated)
	return &vo, nil
}

func (s *ContractReviewService) UpdateIssuedStatus(idStr string, isIssued bool, productionOrderNo string) (*ContractReviewVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	item.IsIssued = isIssued
	if strings.TrimSpace(productionOrderNo) != "" {
		item.ProductionOrderNo = strings.TrimSpace(productionOrderNo)
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*item)
	return &vo, nil
}

func (s *ContractReviewService) DeleteContractReview(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}

func (s *ContractReviewService) toModel(input ContractReviewInput) (*models.ContractReview, error) {
	receiveDate, err := parseDateString(input.ReceiveDate)
	if err != nil {
		return nil, errors.New("invalid receiveDate")
	}
	signBackDate, err := parseDateString(input.SignBackDate)
	if err != nil {
		return nil, errors.New("invalid signBackDate")
	}
	repurchaseDate, err := parseDateString(input.RepurchaseDate)
	if err != nil {
		return nil, errors.New("invalid repurchaseDate")
	}
	techConfirmDate, err := parseDateString(input.TechConfirmDate)
	if err != nil {
		return nil, errors.New("invalid techConfirmDate")
	}
	qualityConfirmDate, err := parseDateString(input.QualityConfirmDate)
	if err != nil {
		return nil, errors.New("invalid qualityConfirmDate")
	}
	deliveryDate, err := parseDateString(input.DeliveryDate)
	if err != nil {
		return nil, errors.New("invalid deliveryDate")
	}

	return &models.ContractReview{
		PurchaseOrderNo:       strings.TrimSpace(input.PurchaseOrderNo),
		CustomerName:          strings.TrimSpace(input.CustomerName),
		Remark:                strings.TrimSpace(input.Remark),
		ProcessCode:           strings.TrimSpace(input.ProcessCode),
		Quantity:              input.Quantity,
		CustomerMaterialNo:    strings.TrimSpace(input.CustomerMaterialNo),
		ProductID:             input.ProductID,
		ProductCode:           strings.TrimSpace(input.ProductCode),
		ProductName:           strings.TrimSpace(input.ProductName),
		ProductSpec:           strings.TrimSpace(input.ProductSpec),
		ProductDesc:           strings.TrimSpace(input.ProductDesc),
		ProductionConfirmUser: strings.TrimSpace(input.ProductionConfirmUser),
		ReceiveDate:           receiveDate,
		SignBackDate:          signBackDate,
		StockStatus:           strings.TrimSpace(input.StockStatus),
		RepurchaseDate:        repurchaseDate,
		TechRequirement:       strings.TrimSpace(input.TechRequirement),
		TechConfirmUser:       strings.TrimSpace(input.TechConfirmUser),
		TechConfirmDate:       techConfirmDate,
		QualityConfirmUser:    strings.TrimSpace(input.QualityConfirmUser),
		QualityConfirmDate:    qualityConfirmDate,
		IsApproved:            input.IsApproved,
		IsIssued:              input.IsIssued,
		ProductionOrderNo:     strings.TrimSpace(input.ProductionOrderNo),
		QualityRequirement:    strings.TrimSpace(input.QualityRequirement),
		OrderQuantity:         input.OrderQuantity,
		Price:                 input.Price,
		DeliveryDate:          deliveryDate,
	}, nil
}

func toContractReviewVO(item models.ContractReview) ContractReviewVO {
	return ContractReviewVO{
		ReviewID:              item.ReviewID,
		PurchaseOrderNo:       item.PurchaseOrderNo,
		CustomerName:          item.CustomerName,
		Remark:                item.Remark,
		ProcessCode:           item.ProcessCode,
		Quantity:              item.Quantity,
		CustomerMaterialNo:    item.CustomerMaterialNo,
		ProductID:             item.ProductID,
		ProductCode:           item.ProductCode,
		ProductName:           item.ProductName,
		ProductSpec:           item.ProductSpec,
		ProductDesc:           item.ProductDesc,
		ProductionConfirmUser: item.ProductionConfirmUser,
		ReceiveDate:           formatDate(item.ReceiveDate),
		SignBackDate:          formatDate(item.SignBackDate),
		StockStatus:           item.StockStatus,
		RepurchaseDate:        formatDate(item.RepurchaseDate),
		TechRequirement:       item.TechRequirement,
		TechConfirmUser:       item.TechConfirmUser,
		TechConfirmDate:       formatDate(item.TechConfirmDate),
		QualityConfirmUser:    item.QualityConfirmUser,
		QualityConfirmDate:    formatDate(item.QualityConfirmDate),
		IsApproved:            item.IsApproved,
		IsIssued:              item.IsIssued,
		ProductionOrderNo:     item.ProductionOrderNo,
		QualityRequirement:    item.QualityRequirement,
		OrderQuantity:         item.OrderQuantity,
		Price:                 item.Price,
		DeliveryDate:          formatDate(item.DeliveryDate),
	}
}

func parseDateString(value string) (*time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, nil
	}

	layouts := []string{
		"2006-01-02",
		"2006/01/02",
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
	}

	for _, layout := range layouts {
		t, err := time.Parse(layout, v)
		if err == nil {
			return &t, nil
		}
	}

	return nil, errors.New("invalid date format")
}

func formatDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}

func parseBoolLike(value string) (bool, error) {
	v := strings.TrimSpace(strings.ToLower(value))
	switch v {
	case "true", "1", "yes", "y", "是":
		return true, nil
	case "false", "0", "no", "n", "否":
		return false, nil
	default:
		return false, errors.New("invalid isIssued")
	}
}
