package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type InspectionEntryService struct {
	repo *repository.InspectionEntryRepository
}

func NewInspectionEntryService(repo *repository.InspectionEntryRepository) *InspectionEntryService {
	return &InspectionEntryService{repo: repo}
}

type InspectionEntryInput struct {
	DispatchNo       string `json:"dispatchNo" binding:"required"`
	OrderNo          string `json:"orderNo"`
	ProductName      string `json:"productName"`
	Specification    string `json:"specification"`
	DispatchQuantity int    `json:"dispatchQuantity"`
	TeamName         string `json:"teamName"`
	OperatorName     string `json:"operatorName"`
	Result           string `json:"result"`
	QualifiedQty     int    `json:"qualifiedQty"`
	UnqualifiedQty   int    `json:"unqualifiedQty"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

type InspectionEntryVO struct {
	InspectionID     int    `json:"inspectionId"`
	DispatchNo       string `json:"dispatchNo"`
	OrderNo          string `json:"orderNo"`
	ProductName      string `json:"productName"`
	Specification    string `json:"specification"`
	DispatchQuantity int    `json:"dispatchQuantity"`
	TeamName         string `json:"teamName"`
	OperatorName     string `json:"operatorName"`
	Result           string `json:"result"`
	QualifiedQty     int    `json:"qualifiedQty"`
	UnqualifiedQty   int    `json:"unqualifiedQty"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

func (s *InspectionEntryService) GetDispatchInfo(dispatchNo string) (*InspectionEntryVO, error) {
	item, err := s.repo.FindByDispatchNo(strings.TrimSpace(dispatchNo))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("dispatch not found")
		}
		return nil, err
	}
	vo := toInspectionVO(*item)
	return &vo, nil
}

func (s *InspectionEntryService) List(dispatchNo string) ([]InspectionEntryVO, error) {
	list, err := s.repo.FindAll(strings.TrimSpace(dispatchNo))
	if err != nil {
		return nil, err
	}
	out := make([]InspectionEntryVO, 0, len(list))
	for _, item := range list {
		out = append(out, toInspectionVO(item))
	}
	return out, nil
}

func (s *InspectionEntryService) Create(input InspectionEntryInput) (*InspectionEntryVO, error) {
	if strings.TrimSpace(input.DispatchNo) == "" {
		return nil, errors.New("dispatchNo is required")
	}
	if input.DispatchQuantity > 0 && input.QualifiedQty+input.UnqualifiedQty != input.DispatchQuantity {
		return nil, errors.New("qualifiedQty + unqualifiedQty must equal dispatchQuantity")
	}

	inspectionDate := time.Now()
	if strings.TrimSpace(input.InspectionDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(input.InspectionDate))
		if err != nil {
			return nil, errors.New("invalid inspectionDate")
		}
		inspectionDate = parsed
	}

	item := &models.InspectionEntry{
		DispatchNo:       strings.TrimSpace(input.DispatchNo),
		OrderNo:          strings.TrimSpace(input.OrderNo),
		ProductName:      strings.TrimSpace(input.ProductName),
		Specification:    strings.TrimSpace(input.Specification),
		DispatchQuantity: input.DispatchQuantity,
		TeamName:         strings.TrimSpace(input.TeamName),
		OperatorName:     strings.TrimSpace(input.OperatorName),
		Result:           strings.TrimSpace(input.Result),
		QualifiedQty:     input.QualifiedQty,
		UnqualifiedQty:   input.UnqualifiedQty,
		Remark:           strings.TrimSpace(input.Remark),
		InspectionDate:   inspectionDate,
	}

	if err := s.repo.Create(item); err != nil {
		return nil, err
	}

	vo := toInspectionVO(*item)
	return &vo, nil
}

func (s *InspectionEntryService) Update(idStr string, input InspectionEntryInput) (*InspectionEntryVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(input.DispatchNo) != "" {
		item.DispatchNo = strings.TrimSpace(input.DispatchNo)
	}
	item.OrderNo = strings.TrimSpace(input.OrderNo)
	item.ProductName = strings.TrimSpace(input.ProductName)
	item.Specification = strings.TrimSpace(input.Specification)
	item.DispatchQuantity = input.DispatchQuantity
	item.TeamName = strings.TrimSpace(input.TeamName)
	item.OperatorName = strings.TrimSpace(input.OperatorName)
	item.Result = strings.TrimSpace(input.Result)
	item.QualifiedQty = input.QualifiedQty
	item.UnqualifiedQty = input.UnqualifiedQty
	item.Remark = strings.TrimSpace(input.Remark)

	if strings.TrimSpace(input.InspectionDate) != "" {
		parsed, parseErr := time.Parse("2006-01-02", strings.TrimSpace(input.InspectionDate))
		if parseErr != nil {
			return nil, errors.New("invalid inspectionDate")
		}
		item.InspectionDate = parsed
	}

	if item.DispatchQuantity > 0 && item.QualifiedQty+item.UnqualifiedQty != item.DispatchQuantity {
		return nil, errors.New("qualifiedQty + unqualifiedQty must equal dispatchQuantity")
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}

	vo := toInspectionVO(*item)
	return &vo, nil
}

func (s *InspectionEntryService) Delete(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}

func toInspectionVO(item models.InspectionEntry) InspectionEntryVO {
	return InspectionEntryVO{
		InspectionID:     item.InspectionID,
		DispatchNo:       item.DispatchNo,
		OrderNo:          item.OrderNo,
		ProductName:      item.ProductName,
		Specification:    item.Specification,
		DispatchQuantity: item.DispatchQuantity,
		TeamName:         item.TeamName,
		OperatorName:     item.OperatorName,
		Result:           item.Result,
		QualifiedQty:     item.QualifiedQty,
		UnqualifiedQty:   item.UnqualifiedQty,
		Remark:           item.Remark,
		InspectionDate:   item.InspectionDate.Format("2006-01-02"),
	}
}
