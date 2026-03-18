package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"
	"time"
)

type MaterialRecordService struct {
	repo *repository.MaterialRecordRepository
}

func NewMaterialRecordService(repo *repository.MaterialRecordRepository) *MaterialRecordService {
	return &MaterialRecordService{repo: repo}
}

type MaterialRecordInput struct {
	Date             string  `json:"date"`
	InboundDate      string  `json:"inboundDate"`
	InboundNo        string  `json:"inboundNo"`
	RefOrderNo       string  `json:"refOrderNo"`
	MaterialCode     string  `json:"materialCode"`
	SupplierCode     string  `json:"supplierCode"`
	Manufacturer     string  `json:"manufacturer"`
	MaterialName     string  `json:"materialName"`
	MaterialCategory string  `json:"materialCategory"`
	MaterialType     string  `json:"materialType"`
	MaterialType1    string  `json:"materialType1"`
	MaterialType2    string  `json:"materialType2"`
	ProductType      string  `json:"productType"`
	ProductName      string  `json:"productName"`
	Spec             string  `json:"spec"`
	Unit             string  `json:"unit"`
	Location         string  `json:"location"`
	SourceType       string  `json:"sourceType"`
	InboundQty       int     `json:"inboundQty"`
	ReceivedQty      int     `json:"receivedQty"`
	StockQty         int     `json:"stockQty"`
	MinStock         int     `json:"minStock"`
	OutboundQty      int     `json:"outboundQty"`
	ReturnQty        int     `json:"returnQty"`
	OrderedQty       int     `json:"orderedQty"`
	Price            float64 `json:"price"`
	Description      string  `json:"description"`
	Remark           string  `json:"remark"`
	Operator         string  `json:"operator"`
	Receiver         string  `json:"receiver"`
	OutboundPerson   string  `json:"outboundPerson"`
	ReturnOperator   string  `json:"returnOperator"`
	OutboundDate     string  `json:"outboundDate"`
	ReturnDate       string  `json:"returnDate"`
}

type MaterialUseInput struct {
	RecordID       int    `json:"recordId" binding:"required"`
	OutboundQty    int    `json:"outboundQty" binding:"required"`
	Receiver       string `json:"receiver"`
	Operator       string `json:"operator"`
	OutboundDate   string `json:"outboundDate"`
	OutboundPerson string `json:"outboundPerson"`
}

type MaterialReturnInput struct {
	RecordID       int    `json:"recordId" binding:"required"`
	ReturnQty      int    `json:"returnQty" binding:"required"`
	ReturnOperator string `json:"returnOperator"`
	ReturnDate     string `json:"returnDate"`
}

type MaterialRecordVO struct {
	RecordID         int     `json:"recordId"`
	Date             string  `json:"date"`
	InboundDate      string  `json:"inboundDate"`
	InboundNo        string  `json:"inboundNo"`
	RefOrderNo       string  `json:"refOrderNo"`
	MaterialCode     string  `json:"materialCode"`
	SupplierCode     string  `json:"supplierCode"`
	Manufacturer     string  `json:"manufacturer"`
	MaterialName     string  `json:"materialName"`
	MaterialCategory string  `json:"materialCategory"`
	MaterialType     string  `json:"materialType"`
	MaterialType1    string  `json:"materialType1"`
	MaterialType2    string  `json:"materialType2"`
	ProductType      string  `json:"productType"`
	ProductName      string  `json:"productName"`
	Spec             string  `json:"spec"`
	Unit             string  `json:"unit"`
	Location         string  `json:"location"`
	SourceType       string  `json:"sourceType"`
	InboundQty       int     `json:"inboundQty"`
	ReceivedQty      int     `json:"receivedQty"`
	StockQty         int     `json:"stockQty"`
	MinStock         int     `json:"minStock"`
	OutboundQty      int     `json:"outboundQty"`
	ReturnQty        int     `json:"returnQty"`
	OrderedQty       int     `json:"orderedQty"`
	Price            float64 `json:"price"`
	Description      string  `json:"description"`
	Remark           string  `json:"remark"`
	Operator         string  `json:"operator"`
	Receiver         string  `json:"receiver"`
	OutboundPerson   string  `json:"outboundPerson"`
	ReturnOperator   string  `json:"returnOperator"`
	OutboundDate     string  `json:"outboundDate"`
	ReturnDate       string  `json:"returnDate"`
	Alarm            string  `json:"alarm"`
}

func (s *MaterialRecordService) List(filters map[string]string) ([]MaterialRecordVO, error) {
	list, err := s.repo.FindAll(filters)
	if err != nil {
		return nil, err
	}
	out := make([]MaterialRecordVO, 0, len(list))
	for _, item := range list {
		out = append(out, toMaterialVO(item))
	}
	return out, nil
}

func (s *MaterialRecordService) Create(input MaterialRecordInput) (*MaterialRecordVO, error) {
	model, err := s.inputToModel(input)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(model); err != nil {
		return nil, err
	}
	vo := toMaterialVO(*model)
	return &vo, nil
}

func (s *MaterialRecordService) Update(idStr string, input MaterialRecordInput) (*MaterialRecordVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	updated, err := s.inputToModel(input)
	if err != nil {
		return nil, err
	}
	updated.RecordID = item.RecordID
	updated.CreatedAt = item.CreatedAt
	updated.UpdatedAt = item.UpdatedAt
	updated.DeletedAt = item.DeletedAt

	if err := s.repo.Update(updated); err != nil {
		return nil, err
	}
	vo := toMaterialVO(*updated)
	return &vo, nil
}

func (s *MaterialRecordService) Delete(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}

func (s *MaterialRecordService) Use(input MaterialUseInput) (*MaterialRecordVO, error) {
	if input.OutboundQty <= 0 {
		return nil, errors.New("outboundQty must be greater than 0")
	}
	item, err := s.repo.FindByID(uint(input.RecordID))
	if err != nil {
		return nil, err
	}
	if item.StockQty < input.OutboundQty {
		return nil, errors.New("stockQty is not enough")
	}

	item.OutboundQty += input.OutboundQty
	item.StockQty -= input.OutboundQty
	item.Receiver = strings.TrimSpace(input.Receiver)
	item.Operator = strings.TrimSpace(input.Operator)
	item.OutboundPerson = strings.TrimSpace(input.OutboundPerson)

	outboundDate, err := parseMaterialDate(input.OutboundDate)
	if err != nil {
		return nil, errors.New("invalid outboundDate")
	}
	if outboundDate == nil {
		now := time.Now()
		item.OutboundDate = &now
	} else {
		item.OutboundDate = outboundDate
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	vo := toMaterialVO(*item)
	return &vo, nil
}

func (s *MaterialRecordService) Return(input MaterialReturnInput) (*MaterialRecordVO, error) {
	if input.ReturnQty <= 0 {
		return nil, errors.New("returnQty must be greater than 0")
	}
	item, err := s.repo.FindByID(uint(input.RecordID))
	if err != nil {
		return nil, err
	}

	item.ReturnQty += input.ReturnQty
	item.StockQty += input.ReturnQty
	item.ReturnOperator = strings.TrimSpace(input.ReturnOperator)

	returnDate, err := parseMaterialDate(input.ReturnDate)
	if err != nil {
		return nil, errors.New("invalid returnDate")
	}
	if returnDate == nil {
		now := time.Now()
		item.ReturnDate = &now
	} else {
		item.ReturnDate = returnDate
	}

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	vo := toMaterialVO(*item)
	return &vo, nil
}

func (s *MaterialRecordService) inputToModel(input MaterialRecordInput) (*models.MaterialRecord, error) {
	recordDate, err := parseMaterialDate(input.Date)
	if err != nil {
		return nil, errors.New("invalid date")
	}
	inboundDate, err := parseMaterialDate(input.InboundDate)
	if err != nil {
		return nil, errors.New("invalid inboundDate")
	}
	outboundDate, err := parseMaterialDate(input.OutboundDate)
	if err != nil {
		return nil, errors.New("invalid outboundDate")
	}
	returnDate, err := parseMaterialDate(input.ReturnDate)
	if err != nil {
		return nil, errors.New("invalid returnDate")
	}

	return &models.MaterialRecord{
		RecordDate:       recordDate,
		InboundDate:      inboundDate,
		InboundNo:        strings.TrimSpace(input.InboundNo),
		RefOrderNo:       strings.TrimSpace(input.RefOrderNo),
		MaterialCode:     strings.TrimSpace(input.MaterialCode),
		SupplierCode:     strings.TrimSpace(input.SupplierCode),
		Manufacturer:     strings.TrimSpace(input.Manufacturer),
		MaterialName:     strings.TrimSpace(input.MaterialName),
		MaterialCategory: strings.TrimSpace(input.MaterialCategory),
		MaterialType:     strings.TrimSpace(input.MaterialType),
		MaterialType1:    strings.TrimSpace(input.MaterialType1),
		MaterialType2:    strings.TrimSpace(input.MaterialType2),
		ProductType:      strings.TrimSpace(input.ProductType),
		ProductName:      strings.TrimSpace(input.ProductName),
		Specification:    strings.TrimSpace(input.Spec),
		Unit:             strings.TrimSpace(input.Unit),
		Location:         strings.TrimSpace(input.Location),
		SourceType:       strings.TrimSpace(input.SourceType),
		InboundQty:       input.InboundQty,
		ReceivedQty:      input.ReceivedQty,
		StockQty:         input.StockQty,
		MinStock:         input.MinStock,
		OutboundQty:      input.OutboundQty,
		ReturnQty:        input.ReturnQty,
		OrderedQty:       input.OrderedQty,
		Price:            input.Price,
		Description:      strings.TrimSpace(input.Description),
		Remark:           strings.TrimSpace(input.Remark),
		Operator:         strings.TrimSpace(input.Operator),
		Receiver:         strings.TrimSpace(input.Receiver),
		OutboundPerson:   strings.TrimSpace(input.OutboundPerson),
		ReturnOperator:   strings.TrimSpace(input.ReturnOperator),
		OutboundDate:     outboundDate,
		ReturnDate:       returnDate,
	}, nil
}

func toMaterialVO(item models.MaterialRecord) MaterialRecordVO {
	alarm := ""
	if item.StockQty <= item.MinStock && item.MinStock > 0 {
		if item.StockQty <= 0 {
			alarm = "紧急采购"
		} else {
			alarm = "低仓库"
		}
	}

	return MaterialRecordVO{
		RecordID:         item.RecordID,
		Date:             formatMaterialDate(item.RecordDate),
		InboundDate:      formatMaterialDate(item.InboundDate),
		InboundNo:        item.InboundNo,
		RefOrderNo:       item.RefOrderNo,
		MaterialCode:     item.MaterialCode,
		SupplierCode:     item.SupplierCode,
		Manufacturer:     item.Manufacturer,
		MaterialName:     item.MaterialName,
		MaterialCategory: item.MaterialCategory,
		MaterialType:     item.MaterialType,
		MaterialType1:    item.MaterialType1,
		MaterialType2:    item.MaterialType2,
		ProductType:      item.ProductType,
		ProductName:      item.ProductName,
		Spec:             item.Specification,
		Unit:             item.Unit,
		Location:         item.Location,
		SourceType:       item.SourceType,
		InboundQty:       item.InboundQty,
		ReceivedQty:      item.ReceivedQty,
		StockQty:         item.StockQty,
		MinStock:         item.MinStock,
		OutboundQty:      item.OutboundQty,
		ReturnQty:        item.ReturnQty,
		OrderedQty:       item.OrderedQty,
		Price:            item.Price,
		Description:      item.Description,
		Remark:           item.Remark,
		Operator:         item.Operator,
		Receiver:         item.Receiver,
		OutboundPerson:   item.OutboundPerson,
		ReturnOperator:   item.ReturnOperator,
		OutboundDate:     formatMaterialDate(item.OutboundDate),
		ReturnDate:       formatMaterialDate(item.ReturnDate),
		Alarm:            alarm,
	}
}

func parseMaterialDate(value string) (*time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return nil, nil
	}
	layouts := []string{"2006-01-02", "2006/01/02", time.RFC3339}
	for _, layout := range layouts {
		t, err := time.Parse(layout, v)
		if err == nil {
			return &t, nil
		}
	}
	return nil, errors.New("invalid date")
}

func formatMaterialDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006/01/02")
}
