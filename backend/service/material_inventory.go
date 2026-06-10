package service

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"erp-new/backend/models"
	"erp-new/backend/repository"

	"gorm.io/gorm"
)

type MaterialInventoryService struct {
	repo *repository.MaterialInventoryRepository
}

func NewMaterialInventoryService(repo *repository.MaterialInventoryRepository) *MaterialInventoryService {
	return &MaterialInventoryService{repo: repo}
}

type MaterialInboundInput struct {
	InboundNo         string  `json:"inboundNo"`
	LineNo            int     `json:"lineNo"`
	InboundType       string  `json:"inboundType"`
	SourceType        string  `json:"sourceType"`
	Date              string  `json:"date"`
	InboundDate       string  `json:"inboundDate"`
	InboundBy         string  `json:"inboundBy"`
	Operator          string  `json:"operator"`
	SupplierID        uint    `json:"supplierId"`
	SupplierCode      string  `json:"supplierCode"`
	SupplierName      string  `json:"supplierName"`
	Manufacturer      string  `json:"manufacturer"`
	MaterialID        uint    `json:"materialId"`
	MaterialCode      string  `json:"materialCode"`
	MaterialCategory  string  `json:"materialCategory"`
	MaterialType      string  `json:"materialType"`
	ProductType       string  `json:"productType"`
	ProductName       string  `json:"productName"`
	MaterialName      string  `json:"materialName"`
	Specification     string  `json:"specification"`
	Spec              string  `json:"spec"`
	Unit              string  `json:"unit"`
	ReceivedQty       float64 `json:"receivedQty"`
	InboundQty        float64 `json:"inboundQty"`
	UnitPrice         float64 `json:"unitPrice"`
	Price             float64 `json:"price"`
	Amount            float64 `json:"amount"`
	WarehouseLocation string  `json:"warehouseLocation"`
	Location          string  `json:"location"`
	ReturnQty         float64 `json:"returnQty"`
	ReturnDate        string  `json:"returnDate"`
	Description       string  `json:"description"`
	Remark            string  `json:"remark"`
	MinStock          float64 `json:"minStock"`
}

type MaterialUseInput struct {
	RecordID           int     `json:"recordId"`
	TaskID             int     `json:"taskId"`
	MaterialID         uint    `json:"materialId"`
	MaterialCode       string  `json:"materialCode"`
	SourceInboundID    uint    `json:"sourceInboundId"`
	OutboundNo         string  `json:"outboundNo"`
	LineNo             int     `json:"lineNo"`
	OutboundType       string  `json:"outboundType"`
	ProductionOrderNo  string  `json:"productionOrderNo"`
	OutboundQty        float64 `json:"outboundQty" binding:"required"`
	ReceiverName       string  `json:"receiverName"`
	Receiver           string  `json:"receiver"`
	ReceiverDepartment string  `json:"receiverDepartment"`
	OutboundBy         string  `json:"outboundBy"`
	Operator           string  `json:"operator"`
	OutboundPerson     string  `json:"outboundPerson"`
	OutboundDate       string  `json:"outboundDate"`
	Remark             string  `json:"remark"`
}

type MaterialReturnInput struct {
	RecordID       int     `json:"recordId"`
	OutboundID     uint    `json:"outboundId"`
	ReturnQty      float64 `json:"returnQty"`
	LineSideQty    float64 `json:"lineSideQty"`
	ReturnBy       string  `json:"returnBy"`
	ReturnOperator string  `json:"returnOperator"`
	ReturnDate     string  `json:"returnDate"`
	Remark         string  `json:"remark"`
}

type MaterialInboundVO struct {
	ID                    uint    `json:"id"`
	InboundNo             string  `json:"inboundNo"`
	LineNo                int     `json:"lineNo"`
	InboundType           string  `json:"inboundType"`
	InboundTypeLabel      string  `json:"inboundTypeLabel"`
	Date                  string  `json:"date"`
	InboundDate           string  `json:"inboundDate"`
	InboundBy             string  `json:"inboundBy"`
	Operator              string  `json:"operator"`
	SupplierID            *uint   `json:"supplierId"`
	SupplierCode          string  `json:"supplierCode"`
	SupplierName          string  `json:"supplierName"`
	Manufacturer          string  `json:"manufacturer"`
	MaterialID            uint    `json:"materialId"`
	MaterialCode          string  `json:"materialCode"`
	MaterialCategory      string  `json:"materialCategory"`
	MaterialCategoryLabel string  `json:"materialCategoryLabel"`
	MaterialType          string  `json:"materialType"`
	ProductType           string  `json:"productType"`
	ProductName           string  `json:"productName"`
	MaterialName          string  `json:"materialName"`
	Spec                  string  `json:"spec"`
	Unit                  string  `json:"unit"`
	ReceivedQty           float64 `json:"receivedQty"`
	InboundQty            float64 `json:"inboundQty"`
	UnitPrice             float64 `json:"unitPrice"`
	Price                 float64 `json:"price"`
	Amount                float64 `json:"amount"`
	WarehouseLocation     string  `json:"warehouseLocation"`
	Location              string  `json:"location"`
	ReturnQty             float64 `json:"returnQty"`
	ReturnDate            string  `json:"returnDate"`
	Description           string  `json:"description"`
	Remark                string  `json:"remark"`
	CurrentStock          float64 `json:"currentStock,omitempty"`
}

type MaterialOutboundVO struct {
	ID                    uint    `json:"id"`
	OutboundNo            string  `json:"outboundNo"`
	LineNo                int     `json:"lineNo"`
	OutboundType          string  `json:"outboundType"`
	OutboundTypeLabel     string  `json:"outboundTypeLabel"`
	ProductionOrderNo     string  `json:"productionOrderNo"`
	TaskID                *uint   `json:"taskId"`
	OutboundDate          string  `json:"outboundDate"`
	SourceInboundID       *uint   `json:"sourceInboundId"`
	SourceInboundNo       string  `json:"sourceInboundNo"`
	SourceInboundDate     string  `json:"sourceInboundDate"`
	InboundNo             string  `json:"inboundNo"`
	InboundDate           string  `json:"inboundDate"`
	MaterialID            uint    `json:"materialId"`
	MaterialCode          string  `json:"materialCode"`
	MaterialCategory      string  `json:"materialCategory"`
	MaterialCategoryLabel string  `json:"materialCategoryLabel"`
	MaterialType          string  `json:"materialType"`
	ProductType           string  `json:"productType"`
	MaterialName          string  `json:"materialName"`
	Spec                  string  `json:"spec"`
	Unit                  string  `json:"unit"`
	BeforeStockQty        float64 `json:"beforeStockQty"`
	AfterStockQty         float64 `json:"afterStockQty"`
	StockQty              float64 `json:"stockQty"`
	OutboundQty           float64 `json:"outboundQty"`
	ReceiverName          string  `json:"receiverName"`
	Receiver              string  `json:"receiver"`
	ReceiverDepartment    string  `json:"receiverDepartment"`
	OutboundBy            string  `json:"outboundBy"`
	Operator              string  `json:"operator"`
	OutboundPerson        string  `json:"outboundPerson"`
	ReturnQty             float64 `json:"returnQty"`
	LineSideQty           float64 `json:"lineSideQty"`
	ReturnBy              string  `json:"returnBy"`
	ReturnOperator        string  `json:"returnOperator"`
	ReturnDate            string  `json:"returnDate"`
	Remark                string  `json:"remark"`
}

type MaterialReturnRecordVO struct {
	ID                   uint    `json:"id"`
	OutboundID           uint    `json:"outboundId"`
	TaskID               *uint   `json:"taskId"`
	ReturnQty            float64 `json:"returnQty"`
	LineSideQty          float64 `json:"lineSideQty"`
	ReturnedTotalAfter   float64 `json:"returnedTotalAfter"`
	LineSideBalanceAfter float64 `json:"lineSideBalanceAfter"`
	ReturnableQtyAfter   float64 `json:"returnableQtyAfter"`
	ReturnBy             string  `json:"returnBy"`
	ReturnDate           string  `json:"returnDate"`
	Remark               string  `json:"remark"`
}

type MaterialStockVO struct {
	ID                    uint    `json:"id"`
	Date                  string  `json:"date"`
	SupplierID            *uint   `json:"supplierId"`
	SupplierCode          string  `json:"supplierCode"`
	SupplierName          string  `json:"supplierName"`
	Manufacturer          string  `json:"manufacturer"`
	MaterialCode          string  `json:"materialCode"`
	MaterialCategory      string  `json:"materialCategory"`
	MaterialCategoryLabel string  `json:"materialCategoryLabel"`
	MaterialType          string  `json:"materialType"`
	MaterialType1         string  `json:"materialType1"`
	ProductType           string  `json:"productType"`
	ProductName           string  `json:"productName"`
	MaterialName          string  `json:"materialName"`
	MaterialType2         string  `json:"materialType2"`
	Spec                  string  `json:"spec"`
	Unit                  string  `json:"unit"`
	MinStock              float64 `json:"minStock"`
	CurrentStock          float64 `json:"currentStock"`
	StockQty              float64 `json:"stockQty"`
	UnitPrice             float64 `json:"unitPrice"`
	Price                 float64 `json:"price"`
	WarningStatus         string  `json:"warningStatus"`
	Alarm                 string  `json:"alarm"`
	Remark                string  `json:"remark"`
	IsEnabled             bool    `json:"isEnabled"`
}

type MaterialQueryVO struct {
	Date           string  `json:"date"`
	MaterialCode   string  `json:"materialCode"`
	InboundNo      string  `json:"inboundNo"`
	Manufacturer   string  `json:"manufacturer"`
	MaterialType   string  `json:"materialType"`
	MaterialName   string  `json:"materialName"`
	ProductType    string  `json:"productType"`
	Spec           string  `json:"spec"`
	Unit           string  `json:"unit"`
	InboundQty     float64 `json:"inboundQty"`
	OutboundQty    float64 `json:"outboundQty"`
	OutboundPerson string  `json:"outboundPerson"`
	StockQty       float64 `json:"stockQty"`
}

type materialQueryAggregate struct {
	MaterialCode      string
	LatestInboundDate *time.Time
	LatestInboundNo   string
	Manufacturer      string
	MaterialType      string
	MaterialName      string
	ProductType       string
	Spec              string
	Unit              string
	InboundQty        float64
	OutboundQty       float64
	OutboundPerson    string
	LatestOutboundAt  time.Time
}

func (s *MaterialInventoryService) ListInbound(filters map[string]string) ([]MaterialInboundVO, error) {
	inbounds, err := s.repo.ListInbounds(normalizeFilterMap(filters))
	if err != nil {
		return nil, err
	}
	materialStocks, err := s.materialStockMap(materialIDsFromInbounds(inbounds))
	if err != nil {
		return nil, err
	}
	out := make([]MaterialInboundVO, 0, len(inbounds))
	for _, inbound := range inbounds {
		vo := toMaterialInboundVO(inbound)
		vo.CurrentStock = materialStocks[inbound.MaterialID]
		out = append(out, vo)
	}
	return out, nil
}

func (s *MaterialInventoryService) CreateInbound(input MaterialInboundInput) (*MaterialInboundVO, error) {
	var created models.MaterialInbound
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		inbound, err := s.createInboundInTx(txRepo, input)
		if err != nil {
			return err
		}
		created = *inbound
		return nil
	})
	if err != nil {
		return nil, err
	}
	vo := toMaterialInboundVO(created)
	if material, err := s.repo.FindMaterialByID(created.MaterialID); err == nil {
		vo.CurrentStock = material.CurrentStock
	}
	return &vo, nil
}

func (s *MaterialInventoryService) UpdateInbound(idStr string, input MaterialInboundInput) (*MaterialInboundVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	var updated models.MaterialInbound
	err = s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		existing, err := txRepo.FindInboundByIDForUpdate(uint(id))
		if err != nil {
			return err
		}
		outboundRefCount, err := txRepo.CountOutboundsBySourceInboundID(existing.ID)
		if err != nil {
			return err
		}
		newMaterial, supplierID, err := s.resolveMaterialForInbound(txRepo, input)
		if err != nil {
			return err
		}
		oldMaterial, err := txRepo.FindMaterialByIDForUpdate(existing.MaterialID)
		if err != nil {
			return err
		}
		updatedModel, err := s.buildInboundModel(txRepo, input, existing, newMaterial, supplierID)
		if err != nil {
			return err
		}
		if outboundRefCount > 0 {
			if err := validateInboundUpdateWithOutboundRefs(existing, updatedModel); err != nil {
				return err
			}
		}
		oldNet := inboundNetQty(existing)
		newNet := inboundNetQty(updatedModel)
		if existing.MaterialID == updatedModel.MaterialID {
			if err := applyMaterialDelta(oldMaterial, newNet-oldNet); err != nil {
				return err
			}
			if err := txRepo.SaveMaterial(oldMaterial); err != nil {
				return err
			}
		} else {
			if err := applyMaterialDelta(oldMaterial, -oldNet); err != nil {
				return err
			}
			if err := txRepo.SaveMaterial(oldMaterial); err != nil {
				return err
			}
			newLockedMaterial, err := txRepo.FindMaterialByIDForUpdate(updatedModel.MaterialID)
			if err != nil {
				return err
			}
			if err := applyMaterialDelta(newLockedMaterial, newNet); err != nil {
				return err
			}
			if err := txRepo.SaveMaterial(newLockedMaterial); err != nil {
				return err
			}
		}
		if err := txRepo.SaveInbound(updatedModel); err != nil {
			return err
		}
		updated = *updatedModel
		return nil
	})
	if err != nil {
		return nil, err
	}
	vo := toMaterialInboundVO(updated)
	if material, err := s.repo.FindMaterialByID(updated.MaterialID); err == nil {
		vo.CurrentStock = material.CurrentStock
	}
	return &vo, nil
}

func (s *MaterialInventoryService) DeleteInbound(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		inbound, err := txRepo.FindInboundByIDForUpdate(uint(id))
		if err != nil {
			return err
		}
		outboundRefCount, err := txRepo.CountOutboundsBySourceInboundID(inbound.ID)
		if err != nil {
			return err
		}
		if outboundRefCount > 0 {
			return errors.New("cannot delete inbound record with outbound history")
		}
		material, err := txRepo.FindMaterialByIDForUpdate(inbound.MaterialID)
		if err != nil {
			return err
		}
		if err := applyMaterialDelta(material, -inboundNetQty(inbound)); err != nil {
			return err
		}
		if err := txRepo.SaveMaterial(material); err != nil {
			return err
		}
		return txRepo.DeleteInbound(inbound.ID)
	})
}

func (s *MaterialInventoryService) ListOutbound(filters map[string]string) ([]MaterialOutboundVO, error) {
	outbounds, err := s.repo.ListOutbounds(normalizeFilterMap(filters))
	if err != nil {
		return nil, err
	}
	materialStocks, err := s.materialStockMap(materialIDsFromOutbounds(outbounds))
	if err != nil {
		return nil, err
	}
	out := make([]MaterialOutboundVO, 0, len(outbounds))
	for _, outbound := range outbounds {
		vo := toMaterialOutboundVO(outbound)
		vo.StockQty = materialStocks[outbound.MaterialID]
		out = append(out, vo)
	}
	return out, nil
}

func (s *MaterialInventoryService) ListOutboundReturnRecords(outboundID uint) ([]MaterialReturnRecordVO, error) {
	records, err := s.repo.ListOutboundReturnRecords(outboundID)
	if err != nil {
		return nil, err
	}
	out := make([]MaterialReturnRecordVO, 0, len(records))
	for _, record := range records {
		out = append(out, toMaterialReturnRecordVO(record))
	}
	return out, nil
}

func (s *MaterialInventoryService) UseMaterial(input MaterialUseInput) (*MaterialOutboundVO, error) {
	if input.OutboundQty <= 0 {
		return nil, errors.New("outboundQty must be greater than 0")
	}
	var created models.MaterialOutbound
	var autoMarkMaterialWait bool
	var materialWaitOperator string
	var materialWaitReason string
	var materialWaitInfo string
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		material, sourceInbound, err := s.resolveMaterialForOutbound(txRepo, input)
		if err != nil {
			return err
		}
		lockedMaterial, err := txRepo.FindMaterialByIDForUpdate(material.ID)
		if err != nil {
			return err
		}
		outboundType := normalizeOutboundType(input.OutboundType)
		if lockedMaterial.CurrentStock < input.OutboundQty {
			if input.TaskID > 0 && outboundType == "production" {
				autoMarkMaterialWait = true
				materialWaitOperator = firstNonEmpty(strings.TrimSpace(input.Operator), strings.TrimSpace(input.OutboundBy), strings.TrimSpace(input.OutboundPerson), strings.TrimSpace(input.ReceiverName), strings.TrimSpace(input.Receiver))
				materialWaitReason = fmt.Sprintf("生产领料库存不足，当前库存 %.4f%s，申请领料 %.4f%s", lockedMaterial.CurrentStock, lockedMaterial.Unit, input.OutboundQty, lockedMaterial.Unit)
				materialWaitInfo = fmt.Sprintf("物料编码:%s，物料名称:%s，规格:%s，当前库存:%.4f%s，申请领料:%.4f%s",
					strings.TrimSpace(lockedMaterial.MaterialCode),
					strings.TrimSpace(lockedMaterial.MaterialName),
					strings.TrimSpace(lockedMaterial.Specification),
					lockedMaterial.CurrentStock,
					lockedMaterial.Unit,
					input.OutboundQty,
					lockedMaterial.Unit,
				)
			}
			return errors.New("insufficient stock")
		}
		outboundDate, err := parseFlexibleDate(input.OutboundDate)
		if err != nil {
			return errors.New("invalid outboundDate")
		}
		if outboundDate == nil {
			now := time.Now()
			outboundDate = &now
		}
		outboundNo := strings.TrimSpace(input.OutboundNo)
		if outboundNo == "" {
			outboundNo = generateMaterialNo("CK")
		}
		lineNo := input.LineNo
		if lineNo <= 0 {
			count, err := txRepo.CountOutboundLines(outboundNo)
			if err != nil {
				return err
			}
			lineNo = int(count) + 1
		}
		beforeStock := lockedMaterial.CurrentStock
		afterStock := beforeStock - input.OutboundQty
		lockedMaterial.CurrentStock = afterStock
		lockedMaterial.WarningStatus = calculateWarningStatus(afterStock, lockedMaterial.MinStock)
		if err := txRepo.SaveMaterial(lockedMaterial); err != nil {
			return err
		}
		outbound := &models.MaterialOutbound{
			OutboundNo:         outboundNo,
			LineNo:             lineNo,
			OutboundType:       outboundType,
			ProductionOrderNo:  strings.TrimSpace(input.ProductionOrderNo),
			TaskID:             intToUintPtr(input.TaskID),
			OutboundDate:       outboundDate,
			MaterialID:         lockedMaterial.ID,
			MaterialCode:       lockedMaterial.MaterialCode,
			MaterialCategory:   lockedMaterial.MaterialCategory,
			ProductType:        lockedMaterial.ProductType,
			MaterialName:       lockedMaterial.MaterialName,
			Specification:      lockedMaterial.Specification,
			Unit:               lockedMaterial.Unit,
			BeforeStockQty:     beforeStock,
			OutboundQty:        input.OutboundQty,
			AfterStockQty:      afterStock,
			ReceiverName:       firstNonEmpty(strings.TrimSpace(input.ReceiverName), strings.TrimSpace(input.Receiver)),
			ReceiverDepartment: strings.TrimSpace(input.ReceiverDepartment),
			OutboundBy:         firstNonEmpty(strings.TrimSpace(input.OutboundBy), strings.TrimSpace(input.Operator), strings.TrimSpace(input.OutboundPerson)),
			Remark:             strings.TrimSpace(input.Remark),
		}
		if outbound.OutboundType == "" {
			outbound.OutboundType = "receive_use"
		}
		if sourceInbound != nil {
			outbound.SourceInboundID = &sourceInbound.ID
			outbound.SourceInboundNo = sourceInbound.InboundNo
			outbound.SourceInboundDate = sourceInbound.InboundDate
		}
		if err := txRepo.CreateOutbound(outbound); err != nil {
			return err
		}
		created = *outbound
		return nil
	})
	if err != nil {
		if autoMarkMaterialWait {
			if markErr := repository.NewProcessTaskRepository(s.repo.DB).UpdateStatusByTaskIDWithMaterialWait(input.TaskID, "material_missing", materialWaitOperator, materialWaitReason, materialWaitInfo); markErr != nil {
				return nil, markErr
			}
			return nil, errors.New("库存不足，已自动标记该工序为待料")
		}
		return nil, err
	}
	vo := toMaterialOutboundVO(created)
	if material, err := s.repo.FindMaterialByID(created.MaterialID); err == nil {
		vo.StockQty = material.CurrentStock
	}
	return &vo, nil
}

func (s *MaterialInventoryService) ReturnMaterial(input MaterialReturnInput) (*MaterialOutboundVO, error) {
	if input.ReturnQty < 0 {
		return nil, errors.New("returnQty cannot be negative")
	}
	if input.LineSideQty < 0 {
		return nil, errors.New("lineSideQty cannot be negative")
	}
	if input.ReturnQty <= 0 && input.LineSideQty <= 0 {
		return nil, errors.New("returnQty and lineSideQty cannot both be zero")
	}
	recordID := input.OutboundID
	if recordID == 0 && input.RecordID > 0 {
		recordID = uint(input.RecordID)
	}
	if recordID == 0 {
		return nil, errors.New("outboundId is required")
	}
	var updated models.MaterialOutbound
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		outbound, err := txRepo.FindOutboundByIDForUpdate(recordID)
		if err != nil {
			return err
		}
		material, err := txRepo.FindMaterialByIDForUpdate(outbound.MaterialID)
		if err != nil {
			return err
		}
		returnDate, err := parseFlexibleDate(input.ReturnDate)
		if err != nil {
			return errors.New("invalid returnDate")
		}
		if returnDate == nil {
			now := time.Now()
			returnDate = &now
		}
		newReturnedTotal := outbound.ReturnQty + input.ReturnQty
		if newReturnedTotal > outbound.OutboundQty {
			return errors.New("returnQty exceeds outbound quantity")
		}
		newLineSideBalance := outbound.LineSideQty
		if input.ReturnQty > 0 {
			newLineSideBalance = maxFloat(newLineSideBalance-input.ReturnQty, 0) + input.LineSideQty
		} else {
			newLineSideBalance += input.LineSideQty
		}
		if newReturnedTotal+newLineSideBalance > outbound.OutboundQty {
			return errors.New("returnQty and lineSideQty exceed outbound quantity")
		}
		newReturnableQty := maxFloat(outbound.OutboundQty-newReturnedTotal, 0)
		returnBy := firstNonEmpty(strings.TrimSpace(input.ReturnBy), strings.TrimSpace(input.ReturnOperator))
		record := &models.MaterialReturnRecord{
			OutboundID:           outbound.ID,
			TaskID:               outbound.TaskID,
			ReturnQty:            input.ReturnQty,
			LineSideQty:          input.LineSideQty,
			ReturnedTotalAfter:   newReturnedTotal,
			LineSideBalanceAfter: newLineSideBalance,
			ReturnableQtyAfter:   newReturnableQty,
			ReturnBy:             returnBy,
			ReturnDate:           returnDate,
			Remark:               strings.TrimSpace(input.Remark),
		}
		if err := txRepo.CreateOutboundReturnRecord(record); err != nil {
			return err
		}
		outbound.ReturnQty = newReturnedTotal
		outbound.LineSideQty = newLineSideBalance
		outbound.ReturnBy = returnBy
		outbound.ReturnDate = returnDate
		if err := txRepo.SaveOutbound(outbound); err != nil {
			return err
		}
		if input.ReturnQty > 0 {
			material.CurrentStock += input.ReturnQty
			material.WarningStatus = calculateWarningStatus(material.CurrentStock, material.MinStock)
			if err := txRepo.SaveMaterial(material); err != nil {
				return err
			}
		}
		updated = *outbound
		return nil
	})
	if err != nil {
		return nil, err
	}
	vo := toMaterialOutboundVO(updated)
	if material, err := s.repo.FindMaterialByID(updated.MaterialID); err == nil {
		vo.StockQty = material.CurrentStock
	}
	return &vo, nil
}

func (s *MaterialInventoryService) ListStock() ([]MaterialStockVO, error) {
	return s.ListStockWithFilters(map[string]string{})
}

func (s *MaterialInventoryService) ListStockWithFilters(filters map[string]string) ([]MaterialStockVO, error) {
	materials, err := s.repo.ListMaterials(normalizeFilterMap(filters))
	if err != nil {
		return nil, err
	}
	out := make([]MaterialStockVO, 0, len(materials))
	for _, material := range materials {
		out = append(out, toMaterialStockVO(material))
	}
	return out, nil
}

func (s *MaterialInventoryService) ListAlarm() ([]MaterialStockVO, error) {
	materials, err := s.repo.ListMaterials(map[string]string{})
	if err != nil {
		return nil, err
	}
	out := make([]MaterialStockVO, 0)
	for _, material := range materials {
		if material.WarningStatus == "normal" {
			continue
		}
		out = append(out, toMaterialStockVO(material))
	}
	return out, nil
}

func (s *MaterialInventoryService) UpdateStockConfig(idStr string, minStock float64) (*MaterialStockVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	var material *models.Material
	err = s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		m, err := txRepo.FindMaterialByIDForUpdate(uint(id))
		if err != nil {
			return err
		}
		m.MinStock = minStock
		m.WarningStatus = calculateWarningStatus(m.CurrentStock, m.MinStock)
		if err := txRepo.SaveMaterial(m); err != nil {
			return err
		}
		material = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	vo := toMaterialStockVO(*material)
	return &vo, nil
}

func (s *MaterialInventoryService) DeleteStock(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return errors.New("invalid id")
	}

	return s.repo.DB.Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		material, err := txRepo.FindMaterialByIDForUpdate(uint(id))
		if err != nil {
			return err
		}

		outboundCount, err := txRepo.CountOutboundsByMaterialID(material.ID)
		if err != nil {
			return err
		}
		if outboundCount > 0 {
			return errors.New("material with outbound history cannot be deleted")
		}

		ruleCount, err := txRepo.CountProcessMaterialRulesByMaterialID(material.ID)
		if err != nil {
			return err
		}
		if ruleCount > 0 {
			return errors.New("material used by process material rules cannot be deleted")
		}

		if err := txRepo.DeleteInboundsByMaterialID(material.ID); err != nil {
			return err
		}

		return txRepo.DeleteMaterial(material.ID)
	})
}

func (s *MaterialInventoryService) ListQuery(filters map[string]string, queryMode string) ([]MaterialQueryVO, float64, float64, error) {
	normFilters := normalizeFilterMap(filters)
	inbounds, err := s.repo.ListInbounds(normFilters)
	if err != nil {
		return nil, 0, 0, err
	}
	outbounds, err := s.repo.ListOutbounds(normFilters)
	if err != nil {
		return nil, 0, 0, err
	}
	materialIDs := appendMissingMaterialIDs(materialIDsFromInbounds(inbounds), materialIDsFromOutbounds(outbounds))
	materialStocks, err := s.materialStockMap(materialIDs)
	if err != nil {
		return nil, 0, 0, err
	}
	reportMap := make(map[uint]*materialQueryAggregate)
	for _, inbound := range inbounds {
		aggregate := ensureMaterialQueryAggregate(reportMap, inbound.MaterialID, &inbound)
		aggregate.InboundQty += inbound.InboundQty
		if inbound.InboundDate != nil && (aggregate.LatestInboundDate == nil || inbound.InboundDate.After(*aggregate.LatestInboundDate)) {
			ts := *inbound.InboundDate
			aggregate.LatestInboundDate = &ts
			aggregate.LatestInboundNo = inbound.InboundNo
			aggregate.Manufacturer = inbound.SupplierName
		}
	}
	for _, outbound := range outbounds {
		aggregate := ensureMaterialQueryAggregate(reportMap, outbound.MaterialID, nil)
		aggregate.OutboundQty += outbound.OutboundQty
		if outbound.OutboundDate != nil {
			if aggregate.LatestOutboundAt.IsZero() || outbound.OutboundDate.After(aggregate.LatestOutboundAt) {
				aggregate.LatestOutboundAt = *outbound.OutboundDate
				aggregate.OutboundPerson = firstNonEmpty(outbound.ReceiverName, outbound.OutboundBy)
			}
		}
	}
	var totalInbound, totalOutbound float64
	report := make([]MaterialQueryVO, 0, len(reportMap))
	for materialID, aggregate := range reportMap {
		totalInbound += aggregate.InboundQty
		totalOutbound += aggregate.OutboundQty
		switch queryMode {
		case "inbound":
			if aggregate.InboundQty <= 0 {
				continue
			}
		case "outbound":
			if aggregate.OutboundQty <= 0 {
				continue
			}
		}
		vo := MaterialQueryVO{
			Date:           formatMaterialDate(aggregate.LatestInboundDate),
			MaterialCode:   aggregate.MaterialCode,
			InboundNo:      aggregate.LatestInboundNo,
			Manufacturer:   aggregate.Manufacturer,
			MaterialType:   aggregate.MaterialType,
			MaterialName:   aggregate.MaterialName,
			ProductType:    aggregate.ProductType,
			Spec:           aggregate.Spec,
			Unit:           aggregate.Unit,
			OutboundPerson: aggregate.OutboundPerson,
			StockQty:       materialStocks[materialID],
		}
		if queryMode == "outbound" {
			vo.OutboundQty = aggregate.OutboundQty
		} else if queryMode == "inbound" {
			vo.InboundQty = aggregate.InboundQty
		} else {
			vo.InboundQty = aggregate.InboundQty
			vo.OutboundQty = aggregate.OutboundQty
		}
		report = append(report, vo)
	}
	sortMaterialQueryReport(report)
	return report, totalInbound, totalOutbound, nil
}

func (s *MaterialInventoryService) createInboundInTx(txRepo *repository.MaterialInventoryRepository, input MaterialInboundInput) (*models.MaterialInbound, error) {
	material, supplierID, err := s.resolveMaterialForInbound(txRepo, input)
	if err != nil {
		return nil, err
	}
	lockedMaterial, err := txRepo.FindMaterialByIDForUpdate(material.ID)
	if err != nil {
		return nil, err
	}
	inbound, err := s.buildInboundModel(txRepo, input, nil, lockedMaterial, supplierID)
	if err != nil {
		return nil, err
	}
	if err := applyMaterialDelta(lockedMaterial, inboundNetQty(inbound)); err != nil {
		return nil, err
	}
	if err := txRepo.SaveMaterial(lockedMaterial); err != nil {
		return nil, err
	}
	if err := txRepo.CreateInbound(inbound); err != nil {
		return nil, err
	}
	return inbound, nil
}

func (s *MaterialInventoryService) buildInboundModel(txRepo *repository.MaterialInventoryRepository, input MaterialInboundInput, existing *models.MaterialInbound, material *models.Material, supplierID *uint) (*models.MaterialInbound, error) {
	inboundType := normalizeInboundType(firstNonEmpty(strings.TrimSpace(input.InboundType), strings.TrimSpace(input.SourceType)))
	if inboundType == "" {
		inboundType = "purchase"
	}
	inboundDateValue := firstNonEmpty(strings.TrimSpace(input.InboundDate), strings.TrimSpace(input.Date))
	inboundDate, err := parseFlexibleDate(inboundDateValue)
	if err != nil {
		return nil, errors.New("invalid inboundDate")
	}
	if inboundDate == nil {
		now := time.Now()
		inboundDate = &now
	}
	returnDate, err := parseFlexibleDate(input.ReturnDate)
	if err != nil {
		return nil, errors.New("invalid returnDate")
	}
	inboundNo := strings.TrimSpace(input.InboundNo)
	if existing != nil && inboundNo == "" {
		inboundNo = existing.InboundNo
	}
	if inboundNo == "" {
		inboundNo, err = s.generateInboundNo(txRepo, material.SupplierCode, inboundDate)
		if err != nil {
			return nil, err
		}
	}
	lineNo := input.LineNo
	if existing != nil && lineNo <= 0 {
		lineNo = existing.LineNo
	}
	if lineNo <= 0 {
		count, err := txRepo.CountInboundLines(inboundNo)
		if err != nil {
			return nil, err
		}
		lineNo = int(count) + 1
	}
	unitPrice := nonZeroFloat(input.UnitPrice, input.Price, material.UnitPrice)
	inboundQty := input.InboundQty
	receivedQty := input.ReceivedQty
	returnQty := input.ReturnQty
	if receivedQty == 0 {
		receivedQty = inboundQty
	}
	amount := input.Amount
	if amount == 0 {
		amount = inboundQty * unitPrice
	}
	model := &models.MaterialInbound{
		InboundNo:         inboundNo,
		LineNo:            lineNo,
		InboundType:       inboundType,
		InboundDate:       inboundDate,
		InboundBy:         firstNonEmpty(strings.TrimSpace(input.InboundBy), strings.TrimSpace(input.Operator)),
		SupplierID:        supplierID,
		SupplierCode:      material.SupplierCode,
		SupplierName:      material.SupplierName,
		MaterialID:        material.ID,
		MaterialCode:      material.MaterialCode,
		MaterialCategory:  material.MaterialCategory,
		ProductType:       material.ProductType,
		MaterialName:      material.MaterialName,
		Specification:     material.Specification,
		Unit:              material.Unit,
		ReceivedQty:       receivedQty,
		InboundQty:        inboundQty,
		UnitPrice:         unitPrice,
		Amount:            amount,
		WarehouseLocation: firstNonEmpty(strings.TrimSpace(input.WarehouseLocation), strings.TrimSpace(input.Location)),
		ReturnQty:         returnQty,
		ReturnDate:        returnDate,
		Description:       strings.TrimSpace(input.Description),
		Remark:            strings.TrimSpace(input.Remark),
	}
	if existing != nil {
		model.ID = existing.ID
		model.CreatedAt = existing.CreatedAt
		model.UpdatedAt = existing.UpdatedAt
		model.DeletedAt = existing.DeletedAt
	}
	return model, nil
}

func (s *MaterialInventoryService) resolveMaterialForInbound(txRepo *repository.MaterialInventoryRepository, input MaterialInboundInput) (*models.Material, *uint, error) {
	supplier, err := s.resolveOrCreateSupplier(txRepo, input.SupplierID, strings.TrimSpace(input.SupplierCode), firstNonEmpty(strings.TrimSpace(input.SupplierName), strings.TrimSpace(input.Manufacturer)))
	if err != nil {
		return nil, nil, err
	}
	var material *models.Material
	if input.MaterialID > 0 {
		material, err = txRepo.FindMaterialByID(input.MaterialID)
		if err != nil {
			return nil, nil, err
		}
	} else {
		code := strings.TrimSpace(input.MaterialCode)
		if code == "" {
			return nil, nil, errors.New("materialCode is required")
		}
		material, err = txRepo.FindMaterialByCode(code)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
	}
	category := normalizeMaterialCategory(firstNonEmpty(strings.TrimSpace(input.MaterialCategory), strings.TrimSpace(input.MaterialType)))
	productType := strings.TrimSpace(firstNonEmpty(input.ProductType, input.ProductName))
	materialName := strings.TrimSpace(input.MaterialName)
	specification := strings.TrimSpace(firstNonEmpty(input.Specification, input.Spec))
	unit := strings.TrimSpace(input.Unit)
	unitPrice := nonZeroFloat(input.UnitPrice, input.Price)
	minStock := input.MinStock
	remark := strings.TrimSpace(input.Remark)
	if material == nil {
		material = &models.Material{
			MaterialCode:     strings.TrimSpace(input.MaterialCode),
			MaterialCategory: firstNonEmpty(category, "raw_material"),
			ProductType:      productType,
			MaterialName:     materialName,
			Specification:    specification,
			Unit:             unit,
			UnitPrice:        unitPrice,
			MinStock:         minStock,
			CurrentStock:     0,
			WarningStatus:    calculateWarningStatus(0, minStock),
			Remark:           remark,
			IsEnabled:        true,
		}
		if supplier != nil {
			material.SupplierID = &supplier.ID
			material.SupplierCode = supplier.SupplierCode
			material.SupplierName = supplier.SupplierName
		}
		if material.MaterialName == "" {
			material.MaterialName = material.MaterialCode
		}
		if err := txRepo.CreateMaterial(material); err != nil {
			return nil, nil, err
		}
	} else {
		if category != "" {
			material.MaterialCategory = category
		}
		if productType != "" {
			material.ProductType = productType
		}
		if materialName != "" {
			material.MaterialName = materialName
		}
		if specification != "" {
			material.Specification = specification
		}
		if unit != "" {
			material.Unit = unit
		}
		if unitPrice > 0 {
			material.UnitPrice = unitPrice
		}
		if minStock > 0 {
			material.MinStock = minStock
		}
		if remark != "" {
			material.Remark = remark
		}
		if supplier != nil {
			material.SupplierID = &supplier.ID
			material.SupplierCode = supplier.SupplierCode
			material.SupplierName = supplier.SupplierName
		}
		material.WarningStatus = calculateWarningStatus(material.CurrentStock, material.MinStock)
		if err := txRepo.SaveMaterial(material); err != nil {
			return nil, nil, err
		}
	}
	if material.MaterialCategory == "" {
		material.MaterialCategory = "raw_material"
		material.WarningStatus = calculateWarningStatus(material.CurrentStock, material.MinStock)
		if err := txRepo.SaveMaterial(material); err != nil {
			return nil, nil, err
		}
	}
	return material, material.SupplierID, nil
}

func (s *MaterialInventoryService) resolveMaterialForOutbound(txRepo *repository.MaterialInventoryRepository, input MaterialUseInput) (*models.Material, *models.MaterialInbound, error) {
	if input.SourceInboundID == 0 && input.RecordID > 0 {
		input.SourceInboundID = uint(input.RecordID)
	}
	var sourceInbound *models.MaterialInbound
	var material *models.Material
	var err error
	if input.SourceInboundID > 0 {
		sourceInbound, err = txRepo.FindInboundByID(input.SourceInboundID)
		if err != nil {
			return nil, nil, err
		}
		material, err = txRepo.FindMaterialByID(sourceInbound.MaterialID)
		if err != nil {
			return nil, nil, err
		}
		return material, sourceInbound, nil
	}
	if input.MaterialID > 0 {
		material, err = txRepo.FindMaterialByID(input.MaterialID)
		if err == nil {
			if inbound, inboundErr := txRepo.FindLatestInboundByMaterialID(material.ID); inboundErr == nil {
				sourceInbound = inbound
			}
			return material, sourceInbound, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
	}
	if code := strings.TrimSpace(input.MaterialCode); code != "" {
		material, err = txRepo.FindMaterialByCode(code)
		if err == nil {
			if inbound, inboundErr := txRepo.FindLatestInboundByMaterialID(material.ID); inboundErr == nil {
				sourceInbound = inbound
			}
			return material, sourceInbound, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
	}
	return nil, nil, errors.New("material not found")
}

func (s *MaterialInventoryService) resolveOrCreateSupplier(txRepo *repository.MaterialInventoryRepository, supplierID uint, supplierCode, supplierName string) (*models.Supplier, error) {
	if supplierID > 0 && supplierCode != "" {
		supplier, err := txRepo.FindSupplierByCode(strings.TrimSpace(supplierCode))
		if err == nil {
			return supplier, nil
		}
	}
	supplierCode = strings.TrimSpace(supplierCode)
	supplierName = strings.TrimSpace(supplierName)
	if supplierCode == "" && supplierName == "" {
		return nil, nil
	}
	var supplier *models.Supplier
	var err error
	if supplierCode != "" {
		supplier, err = txRepo.FindSupplierByCode(supplierCode)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if supplier == nil && supplierName != "" {
		supplier, err = txRepo.FindSupplierByName(supplierName)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if supplier == nil {
		supplier = &models.Supplier{
			SupplierCode: firstNonEmpty(supplierCode, supplierName),
			SupplierName: firstNonEmpty(supplierName, supplierCode),
			IsEnabled:    true,
		}
		if err := txRepo.CreateSupplier(supplier); err != nil {
			return nil, err
		}
		return supplier, nil
	}
	if supplierCode != "" {
		supplier.SupplierCode = supplierCode
	}
	if supplierName != "" {
		supplier.SupplierName = supplierName
	}
	if supplier.SupplierCode == "" {
		supplier.SupplierCode = supplier.SupplierName
	}
	if supplier.SupplierName == "" {
		supplier.SupplierName = supplier.SupplierCode
	}
	supplier.IsEnabled = true
	if err := txRepo.SaveSupplier(supplier); err != nil {
		return nil, err
	}
	return supplier, nil
}

func (s *MaterialInventoryService) materialStockMap(materialIDs []uint) (map[uint]float64, error) {
	materials, err := s.repo.ListMaterialsByIDs(materialIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uint]float64, len(materials))
	for _, material := range materials {
		out[material.ID] = material.CurrentStock
	}
	return out, nil
}

func toMaterialInboundVO(inbound models.MaterialInbound) MaterialInboundVO {
	label := materialCategoryLabel(inbound.MaterialCategory)
	return MaterialInboundVO{
		ID:                    inbound.ID,
		InboundNo:             inbound.InboundNo,
		LineNo:                inbound.LineNo,
		InboundType:           inbound.InboundType,
		InboundTypeLabel:      inboundTypeLabel(inbound.InboundType),
		Date:                  formatMaterialDate(inbound.InboundDate),
		InboundDate:           formatMaterialDate(inbound.InboundDate),
		InboundBy:             inbound.InboundBy,
		Operator:              inbound.InboundBy,
		SupplierID:            inbound.SupplierID,
		SupplierCode:          inbound.SupplierCode,
		SupplierName:          inbound.SupplierName,
		Manufacturer:          inbound.SupplierName,
		MaterialID:            inbound.MaterialID,
		MaterialCode:          inbound.MaterialCode,
		MaterialCategory:      inbound.MaterialCategory,
		MaterialCategoryLabel: label,
		MaterialType:          label,
		ProductType:           inbound.ProductType,
		ProductName:           inbound.ProductType,
		MaterialName:          inbound.MaterialName,
		Spec:                  inbound.Specification,
		Unit:                  inbound.Unit,
		ReceivedQty:           inbound.ReceivedQty,
		InboundQty:            inbound.InboundQty,
		UnitPrice:             inbound.UnitPrice,
		Price:                 inbound.UnitPrice,
		Amount:                inbound.Amount,
		WarehouseLocation:     inbound.WarehouseLocation,
		Location:              inbound.WarehouseLocation,
		ReturnQty:             inbound.ReturnQty,
		ReturnDate:            formatMaterialDate(inbound.ReturnDate),
		Description:           inbound.Description,
		Remark:                inbound.Remark,
	}
}

func toMaterialOutboundVO(outbound models.MaterialOutbound) MaterialOutboundVO {
	label := materialCategoryLabel(outbound.MaterialCategory)
	return MaterialOutboundVO{
		ID:                    outbound.ID,
		OutboundNo:            outbound.OutboundNo,
		LineNo:                outbound.LineNo,
		OutboundType:          outbound.OutboundType,
		OutboundTypeLabel:     outboundTypeLabel(outbound.OutboundType),
		ProductionOrderNo:     outbound.ProductionOrderNo,
		TaskID:                outbound.TaskID,
		OutboundDate:          formatMaterialDate(outbound.OutboundDate),
		SourceInboundID:       outbound.SourceInboundID,
		SourceInboundNo:       outbound.SourceInboundNo,
		SourceInboundDate:     formatMaterialDate(outbound.SourceInboundDate),
		InboundNo:             outbound.SourceInboundNo,
		InboundDate:           formatMaterialDate(outbound.SourceInboundDate),
		MaterialID:            outbound.MaterialID,
		MaterialCode:          outbound.MaterialCode,
		MaterialCategory:      outbound.MaterialCategory,
		MaterialCategoryLabel: label,
		MaterialType:          label,
		ProductType:           outbound.ProductType,
		MaterialName:          outbound.MaterialName,
		Spec:                  outbound.Specification,
		Unit:                  outbound.Unit,
		BeforeStockQty:        outbound.BeforeStockQty,
		AfterStockQty:         outbound.AfterStockQty,
		StockQty:              outbound.AfterStockQty,
		OutboundQty:           outbound.OutboundQty,
		ReceiverName:          outbound.ReceiverName,
		Receiver:              outbound.ReceiverName,
		ReceiverDepartment:    outbound.ReceiverDepartment,
		OutboundBy:            outbound.OutboundBy,
		Operator:              outbound.OutboundBy,
		OutboundPerson:        outbound.OutboundBy,
		ReturnQty:             outbound.ReturnQty,
		LineSideQty:           outbound.LineSideQty,
		ReturnBy:              outbound.ReturnBy,
		ReturnOperator:        outbound.ReturnBy,
		ReturnDate:            formatMaterialDate(outbound.ReturnDate),
		Remark:                outbound.Remark,
	}
}

func toMaterialReturnRecordVO(record models.MaterialReturnRecord) MaterialReturnRecordVO {
	return MaterialReturnRecordVO{
		ID:                   record.ID,
		OutboundID:           record.OutboundID,
		TaskID:               record.TaskID,
		ReturnQty:            record.ReturnQty,
		LineSideQty:          record.LineSideQty,
		ReturnedTotalAfter:   record.ReturnedTotalAfter,
		LineSideBalanceAfter: record.LineSideBalanceAfter,
		ReturnableQtyAfter:   record.ReturnableQtyAfter,
		ReturnBy:             record.ReturnBy,
		ReturnDate:           formatMaterialDate(record.ReturnDate),
		Remark:               record.Remark,
	}
}

func toMaterialStockVO(material models.Material) MaterialStockVO {
	label := materialCategoryLabel(material.MaterialCategory)
	return MaterialStockVO{
		ID:                    material.ID,
		Date:                  material.UpdatedAt.Format("2006/01/02"),
		SupplierID:            material.SupplierID,
		SupplierCode:          material.SupplierCode,
		SupplierName:          material.SupplierName,
		Manufacturer:          material.SupplierName,
		MaterialCode:          material.MaterialCode,
		MaterialCategory:      material.MaterialCategory,
		MaterialCategoryLabel: label,
		MaterialType:          label,
		MaterialType1:         label,
		ProductType:           material.ProductType,
		ProductName:           material.ProductType,
		MaterialName:          material.MaterialName,
		MaterialType2:         material.MaterialName,
		Spec:                  material.Specification,
		Unit:                  material.Unit,
		MinStock:              material.MinStock,
		CurrentStock:          material.CurrentStock,
		StockQty:              material.CurrentStock,
		UnitPrice:             material.UnitPrice,
		Price:                 material.UnitPrice,
		WarningStatus:         material.WarningStatus,
		Alarm:                 warningStatusLabel(material.WarningStatus),
		Remark:                material.Remark,
		IsEnabled:             material.IsEnabled,
	}
}

func materialIDsFromInbounds(inbounds []models.MaterialInbound) []uint {
	seen := make(map[uint]struct{})
	out := make([]uint, 0, len(inbounds))
	for _, inbound := range inbounds {
		if _, ok := seen[inbound.MaterialID]; ok {
			continue
		}
		seen[inbound.MaterialID] = struct{}{}
		out = append(out, inbound.MaterialID)
	}
	return out
}

func materialIDsFromOutbounds(outbounds []models.MaterialOutbound) []uint {
	seen := make(map[uint]struct{})
	out := make([]uint, 0, len(outbounds))
	for _, outbound := range outbounds {
		if _, ok := seen[outbound.MaterialID]; ok {
			continue
		}
		seen[outbound.MaterialID] = struct{}{}
		out = append(out, outbound.MaterialID)
	}
	return out
}

func appendMissingMaterialIDs(base []uint, more []uint) []uint {
	seen := make(map[uint]struct{}, len(base))
	for _, id := range base {
		seen[id] = struct{}{}
	}
	for _, id := range more {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		base = append(base, id)
	}
	return base
}

func ensureMaterialQueryAggregate(reportMap map[uint]*materialQueryAggregate, materialID uint, inbound *models.MaterialInbound) *materialQueryAggregate {
	if aggregate, ok := reportMap[materialID]; ok {
		return aggregate
	}
	aggregate := &materialQueryAggregate{}
	if inbound != nil {
		aggregate.MaterialCode = inbound.MaterialCode
		aggregate.LatestInboundNo = inbound.InboundNo
		aggregate.Manufacturer = inbound.SupplierName
		aggregate.MaterialType = materialCategoryLabel(inbound.MaterialCategory)
		aggregate.MaterialName = inbound.MaterialName
		aggregate.ProductType = inbound.ProductType
		aggregate.Spec = inbound.Specification
		aggregate.Unit = inbound.Unit
		if inbound.InboundDate != nil {
			ts := *inbound.InboundDate
			aggregate.LatestInboundDate = &ts
		}
	}
	reportMap[materialID] = aggregate
	return aggregate
}

func sortMaterialQueryReport(report []MaterialQueryVO) {
	sort.Slice(report, func(i, j int) bool {
		if report[i].Date == report[j].Date {
			return report[i].MaterialCode < report[j].MaterialCode
		}
		return report[i].Date > report[j].Date
	})
}

func validateInboundUpdateWithOutboundRefs(existing, updated *models.MaterialInbound) error {
	if existing == nil || updated == nil {
		return nil
	}
	if existing.MaterialID != updated.MaterialID {
		return errors.New("cannot change material of inbound record with outbound history")
	}
	if existing.InboundQty != updated.InboundQty {
		return errors.New("cannot change inboundQty of inbound record with outbound history")
	}
	if existing.ReturnQty != updated.ReturnQty {
		return errors.New("cannot change returnQty of inbound record with outbound history")
	}
	return nil
}

func normalizeFilterMap(filters map[string]string) map[string]string {
	out := make(map[string]string, len(filters))
	for key, value := range filters {
		out[key] = strings.TrimSpace(value)
	}
	if out["supplierName"] == "" {
		out["supplierName"] = firstNonEmpty(out["manufacturer"])
	}
	if out["materialCategory"] == "" {
		out["materialCategory"] = normalizeMaterialCategory(out["queryItem"])
	}
	if out["materialCategory"] == "" {
		out["materialCategory"] = normalizeMaterialCategory(out["materialType"])
	}
	return out
}

func normalizeMaterialCategory(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "all", "全部", "所有":
		return ""
	case "raw_material", "原材料":
		return "raw_material"
	case "main_aux_material", "主辅材料", "主辅料", "主辅材":
		return "main_aux_material"
	case "other", "其他":
		return "other"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeInboundType(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "purchase", "外购":
		return "purchase"
	case "self_made", "自制":
		return "self_made"
	case "outsource", "外协":
		return "outsource"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeOutboundType(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "receive_use", "领用", "领料":
		return "receive_use"
	case "production", "生产领料", "生产用料":
		return "production"
	case "office", "办公用品", "办公领用":
		return "office"
	case "other_use", "other", "其他领用", "非生产领用":
		return "other_use"
	case "return_to_stock", "退库":
		return "return_to_stock"
	case "adjust_out", "调整出库":
		return "adjust_out"
	default:
		return strings.TrimSpace(value)
	}
}

func (s *MaterialInventoryService) generateInboundNo(txRepo *repository.MaterialInventoryRepository, supplierCode string, inboundDate *time.Time) (string, error) {
	dateValue := time.Now()
	if inboundDate != nil {
		dateValue = *inboundDate
	}
	prefix := fmt.Sprintf("RK%s%s", extractSupplierCodeLetters(supplierCode), dateValue.Format("20060102"))
	count, err := txRepo.CountInboundsByNoPrefix(prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%03d", prefix, count+1), nil
}

func extractSupplierCodeLetters(value string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if unicode.IsLetter(r) && r <= unicode.MaxASCII {
			builder.WriteRune(unicode.ToUpper(r))
		}
	}
	if builder.Len() == 0 {
		return "X"
	}
	return builder.String()
}

func materialCategoryLabel(value string) string {
	switch normalizeMaterialCategory(value) {
	case "raw_material":
		return "原材料"
	case "main_aux_material":
		return "主辅材料"
	case "other":
		return "其他"
	default:
		return value
	}
}

func inboundTypeLabel(value string) string {
	switch normalizeInboundType(value) {
	case "self_made":
		return "自制"
	case "purchase":
		return "外购"
	case "outsource":
		return "外协"
	default:
		return value
	}
}

func outboundTypeLabel(value string) string {
	switch normalizeOutboundType(value) {
	case "receive_use":
		return "领用"
	case "return_to_stock":
		return "退库"
	case "adjust_out":
		return "调整出库"
	default:
		return value
	}
}

func calculateWarningStatus(currentStock, minStock float64) string {
	if currentStock <= 0 {
		return "out_of_stock"
	}
	if minStock > 0 && currentStock <= minStock {
		return "low_stock"
	}
	return "normal"
}

func warningStatusLabel(value string) string {
	switch value {
	case "out_of_stock":
		return "紧急采购"
	case "low_stock":
		return "低库存"
	default:
		return "正常"
	}
}

func applyMaterialDelta(material *models.Material, delta float64) error {
	next := material.CurrentStock + delta
	if next < 0 {
		return fmt.Errorf("stock of material %s is not enough", material.MaterialCode)
	}
	material.CurrentStock = next
	material.WarningStatus = calculateWarningStatus(material.CurrentStock, material.MinStock)
	return nil
}

func inboundNetQty(inbound *models.MaterialInbound) float64 {
	if inbound == nil {
		return 0
	}
	return inbound.InboundQty - inbound.ReturnQty
}

func parseFlexibleDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	layouts := []string{"2006-01-02", "2006/01/02", time.RFC3339}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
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

func generateMaterialNo(prefix string) string {
	return fmt.Sprintf("%s%s%04d", prefix, time.Now().Format("20060102"), time.Now().UnixNano()%10000)
}

func intToUintPtr(v int) *uint {
	if v <= 0 {
		return nil
	}
	u := uint(v)
	return &u
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func nonZeroFloat(values ...float64) float64 {
	for _, value := range values {
		if value != 0 {
			return value
		}
	}
	return 0
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
