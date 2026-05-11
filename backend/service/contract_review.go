package service

import (
	"encoding/json"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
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
	ReviewNo              string  `json:"reviewNo"`
	ReviewStatus          string  `json:"reviewStatus"`
	ReviewDate            string  `json:"reviewDate"`
	CreatedBy             string  `json:"createdBy"`
	CreatedDept           string  `json:"createdDept"`
	SourceType            string  `json:"sourceType"`
	PurchaseOrderNo       string  `json:"purchaseOrderNo"`
	CustomerName          string  `json:"customerName"`
	CustomerContact       string  `json:"customerContact"`
	CustomerPhone         string  `json:"customerPhone"`
	CustomerOrderDate     string  `json:"customerOrderDate"`
	Remark                string  `json:"remark"`
	ProcessCode           string  `json:"processCode"`
	Quantity              int     `json:"quantity"`
	Unit                  string  `json:"unit"`
	CustomerMaterialNo    string  `json:"customerMaterialNo"`
	ProductID             int     `json:"productId"`
	ProductCode           string  `json:"productCode"`
	ProductName           string  `json:"productName"`
	ProductSpec           string  `json:"productSpec"`
	ProductDesc           string  `json:"productDesc"`
	PackageRequirement    string  `json:"packageRequirement"`
	ProductionConclusion  string  `json:"productionConclusion"`
	ProductionConfirmUser string  `json:"productionConfirmUser"`
	ProductionConfirmTime string  `json:"productionConfirmTime"`
	ProductionComment     string  `json:"productionComment"`
	CapacitySatisfied     string  `json:"capacitySatisfied"`
	DeliverySatisfied     string  `json:"deliverySatisfied"`
	MaterialReadyStatus   string  `json:"materialReadyStatus"`
	ProductionRiskLevel   string  `json:"productionRiskLevel"`
	ProductionRiskDesc    string  `json:"productionRiskDesc"`
	ReceiveDate           string  `json:"receiveDate"`
	SignBackDate          string  `json:"signBackDate"`
	StockStatus           string  `json:"stockStatus"`
	RepurchaseDate        string  `json:"repurchaseDate"`
	TechConclusion        string  `json:"techConclusion"`
	TechRequirement       string  `json:"techRequirement"`
	TechConfirmUser       string  `json:"techConfirmUser"`
	TechConfirmDate       string  `json:"techConfirmDate"`
	TechConfirmTime       string  `json:"techConfirmTime"`
	TechComment           string  `json:"techComment"`
	ProcessMature         string  `json:"processMature"`
	NeedSample            bool    `json:"needSample"`
	NeedSpecialEquipment  bool    `json:"needSpecialEquipment"`
	TechRiskLevel         string  `json:"techRiskLevel"`
	TechRiskDesc          string  `json:"techRiskDesc"`
	QualityConclusion     string  `json:"qualityConclusion"`
	QualityConfirmUser    string  `json:"qualityConfirmUser"`
	QualityConfirmDate    string  `json:"qualityConfirmDate"`
	QualityConfirmTime    string  `json:"qualityConfirmTime"`
	QualityComment        string  `json:"qualityComment"`
	InspectionStandard    string  `json:"inspectionStandard"`
	NeedInspectionReport  bool    `json:"needInspectionReport"`
	QualityRiskLevel      string  `json:"qualityRiskLevel"`
	QualityRiskDesc       string  `json:"qualityRiskDesc"`
	ApprovalStatus        string  `json:"approvalStatus"`
	ApprovalUser          string  `json:"approvalUser"`
	ApprovalTime          string  `json:"approvalTime"`
	ApprovalComment       string  `json:"approvalComment"`
	RejectReason          string  `json:"rejectReason"`
	IsApproved            bool    `json:"isApproved"`
	IssueStatus           string  `json:"issueStatus"`
	IsIssued              bool    `json:"isIssued"`
	IssuedBy              string  `json:"issuedBy"`
	IssuedTime            string  `json:"issuedTime"`
	IssueRemark           string  `json:"issueRemark"`
	ProductionOrderNo     string  `json:"productionOrderNo"`
	QualityRequirement    string  `json:"qualityRequirement"`
	OrderQuantity         int     `json:"orderQuantity"`
	Price                 float64 `json:"price"`
	DeliveryDate          string  `json:"deliveryDate"`
	Attachments           string  `json:"attachments"`
	OperationLogs         string  `json:"operationLogs"`
}

type ContractReviewVO struct {
	ReviewID              int     `json:"reviewId"`
	ReviewNo              string  `json:"reviewNo"`
	ReviewStatus          string  `json:"reviewStatus"`
	ReviewDate            string  `json:"reviewDate"`
	CreatedBy             string  `json:"createdBy"`
	CreatedDept           string  `json:"createdDept"`
	SourceType            string  `json:"sourceType"`
	PurchaseOrderNo       string  `json:"purchaseOrderNo"`
	CustomerName          string  `json:"customerName"`
	CustomerContact       string  `json:"customerContact"`
	CustomerPhone         string  `json:"customerPhone"`
	CustomerOrderDate     string  `json:"customerOrderDate"`
	Remark                string  `json:"remark"`
	ProcessCode           string  `json:"processCode"`
	Quantity              int     `json:"quantity"`
	Unit                  string  `json:"unit"`
	CustomerMaterialNo    string  `json:"customerMaterialNo"`
	ProductID             int     `json:"productId"`
	ProductCode           string  `json:"productCode"`
	ProductName           string  `json:"productName"`
	ProductSpec           string  `json:"productSpec"`
	ProductDesc           string  `json:"productDesc"`
	PackageRequirement    string  `json:"packageRequirement"`
	ProductionConclusion  string  `json:"productionConclusion"`
	ProductionConfirmUser string  `json:"productionConfirmUser"`
	ProductionConfirmTime string  `json:"productionConfirmTime"`
	ProductionComment     string  `json:"productionComment"`
	CapacitySatisfied     string  `json:"capacitySatisfied"`
	DeliverySatisfied     string  `json:"deliverySatisfied"`
	MaterialReadyStatus   string  `json:"materialReadyStatus"`
	ProductionRiskLevel   string  `json:"productionRiskLevel"`
	ProductionRiskDesc    string  `json:"productionRiskDesc"`
	ReceiveDate           string  `json:"receiveDate"`
	SignBackDate          string  `json:"signBackDate"`
	StockStatus           string  `json:"stockStatus"`
	RepurchaseDate        string  `json:"repurchaseDate"`
	TechConclusion        string  `json:"techConclusion"`
	TechRequirement       string  `json:"techRequirement"`
	TechConfirmUser       string  `json:"techConfirmUser"`
	TechConfirmDate       string  `json:"techConfirmDate"`
	TechConfirmTime       string  `json:"techConfirmTime"`
	TechComment           string  `json:"techComment"`
	ProcessMature         string  `json:"processMature"`
	NeedSample            bool    `json:"needSample"`
	NeedSpecialEquipment  bool    `json:"needSpecialEquipment"`
	TechRiskLevel         string  `json:"techRiskLevel"`
	TechRiskDesc          string  `json:"techRiskDesc"`
	QualityConclusion     string  `json:"qualityConclusion"`
	QualityConfirmUser    string  `json:"qualityConfirmUser"`
	QualityConfirmDate    string  `json:"qualityConfirmDate"`
	QualityConfirmTime    string  `json:"qualityConfirmTime"`
	QualityComment        string  `json:"qualityComment"`
	InspectionStandard    string  `json:"inspectionStandard"`
	NeedInspectionReport  bool    `json:"needInspectionReport"`
	QualityRiskLevel      string  `json:"qualityRiskLevel"`
	QualityRiskDesc       string  `json:"qualityRiskDesc"`
	ApprovalStatus        string  `json:"approvalStatus"`
	ApprovalUser          string  `json:"approvalUser"`
	ApprovalTime          string  `json:"approvalTime"`
	ApprovalComment       string  `json:"approvalComment"`
	RejectReason          string  `json:"rejectReason"`
	IsApproved            bool    `json:"isApproved"`
	IssueStatus           string  `json:"issueStatus"`
	IsIssued              bool    `json:"isIssued"`
	IssuedBy              string  `json:"issuedBy"`
	IssuedTime            string  `json:"issuedTime"`
	IssueRemark           string  `json:"issueRemark"`
	ProductionOrderNo     string  `json:"productionOrderNo"`
	QualityRequirement    string  `json:"qualityRequirement"`
	OrderQuantity         int     `json:"orderQuantity"`
	Price                 float64 `json:"price"`
	DeliveryDate          string  `json:"deliveryDate"`
	Attachments           string  `json:"attachments"`
	OperationLogs         string  `json:"operationLogs"`
}

type ContractReviewApprovalInput struct {
	ApprovalStatus  string `json:"approvalStatus"`
	ApprovalUser    string `json:"approvalUser"`
	ApprovalComment string `json:"approvalComment"`
	RejectReason    string `json:"rejectReason"`
}

type contractReviewLog struct {
	Time       string `json:"time"`
	Operator   string `json:"operator"`
	Action     string `json:"action"`
	FromStatus string `json:"fromStatus"`
	ToStatus   string `json:"toStatus"`
	Remark     string `json:"remark"`
}

func (s *ContractReviewService) ListContractReviews(purchaseOrderNo, customerName, isIssuedRaw, isApprovedRaw, reviewStatus, approvalStatus, issueStatus string) ([]ContractReviewVO, error) {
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

	list, err := s.repo.FindAll(strings.TrimSpace(purchaseOrderNo), strings.TrimSpace(customerName), isIssued, isApproved, normalizeReviewStatus(reviewStatus), normalizeApprovalStatus(approvalStatus), normalizeIssueStatus(issueStatus))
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

	if item.ReviewNo == "" {
		item.ReviewNo = generateContractReviewNo()
	}
	if item.ReviewDate == nil {
		now := time.Now()
		item.ReviewDate = &now
	}
	item.ReviewStatus = defaultString(normalizeReviewStatus(item.ReviewStatus), "draft")
	item.ApprovalStatus = defaultString(normalizeApprovalStatus(item.ApprovalStatus), "pending")
	item.IssueStatus = defaultString(normalizeIssueStatus(item.IssueStatus), "not_issued")
	item.IsApproved = item.ApprovalStatus == "approved" || item.ApprovalStatus == "conditional"
	item.IsIssued = item.IssueStatus == "issued"
	item.OperationLogs = appendContractReviewLog(item.OperationLogs, "创建合同评审", item.CreatedBy, "", item.ReviewStatus, "")

	if err := s.validateCoreFields(item); err != nil {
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
	if item.IssueStatus == "issued" || item.IsIssued {
		return nil, errors.New("contract review has been issued and cannot be edited")
	}

	updated, err := s.toModel(input)
	if err != nil {
		return nil, err
	}

	oldStatus := item.ReviewStatus
	updated.ReviewID = item.ReviewID
	updated.ReviewNo = defaultString(strings.TrimSpace(updated.ReviewNo), item.ReviewNo)
	updated.CreatedAt = item.CreatedAt
	updated.UpdatedAt = item.UpdatedAt
	updated.DeletedAt = item.DeletedAt
	updated.OperationLogs = appendContractReviewLog(item.OperationLogs, "更新合同评审", updated.CreatedBy, oldStatus, updated.ReviewStatus, "")
	if updated.ReviewDate == nil {
		updated.ReviewDate = item.ReviewDate
	}
	updated.ReviewStatus = defaultString(normalizeReviewStatus(updated.ReviewStatus), item.ReviewStatus)
	updated.ApprovalStatus = defaultString(normalizeApprovalStatus(updated.ApprovalStatus), item.ApprovalStatus)
	updated.IssueStatus = defaultString(normalizeIssueStatus(updated.IssueStatus), item.IssueStatus)
	updated.IsApproved = updated.ApprovalStatus == "approved" || updated.ApprovalStatus == "conditional"
	updated.IsIssued = updated.IssueStatus == "issued"
	updated.IssuedBy = item.IssuedBy
	updated.IssuedTime = item.IssuedTime
	updated.IssueRemark = item.IssueRemark
	if updated.ApprovalUser == "" {
		updated.ApprovalUser = item.ApprovalUser
	}
	if updated.ApprovalTime == nil {
		updated.ApprovalTime = item.ApprovalTime
	}
	if updated.ApprovalComment == "" {
		updated.ApprovalComment = item.ApprovalComment
	}
	if updated.RejectReason == "" {
		updated.RejectReason = item.RejectReason
	}

	if err := s.validateCoreFields(updated); err != nil {
		return nil, err
	}

	if err := s.repo.Update(updated); err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*updated)
	return &vo, nil
}

func (s *ContractReviewService) ApproveContractReview(idStr string, input ContractReviewApprovalInput) (*ContractReviewVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	status := normalizeApprovalStatus(input.ApprovalStatus)
	if status == "" {
		return nil, errors.New("approvalStatus is required")
	}
	if status == "rejected" && strings.TrimSpace(input.RejectReason) == "" {
		return nil, errors.New("rejectReason is required")
	}
	if strings.TrimSpace(input.ApprovalUser) == "" {
		return nil, errors.New("approvalUser is required")
	}

	oldStatus := item.ReviewStatus
	now := time.Now()
	item.ApprovalStatus = status
	item.ApprovalUser = strings.TrimSpace(input.ApprovalUser)
	item.ApprovalTime = &now
	item.ApprovalComment = strings.TrimSpace(input.ApprovalComment)
	item.RejectReason = strings.TrimSpace(input.RejectReason)
	item.IsApproved = status == "approved" || status == "conditional"
	if status == "rejected" {
		item.ReviewStatus = "rejected"
	} else {
		item.ReviewStatus = "approved"
	}
	item.OperationLogs = appendContractReviewLog(item.OperationLogs, "审批合同评审", item.ApprovalUser, oldStatus, item.ReviewStatus, localFirstNonEmpty(item.ApprovalComment, item.RejectReason))

	if err := s.repo.Update(item); err != nil {
		return nil, err
	}

	vo := toContractReviewVO(*item)
	return &vo, nil
}

func (s *ContractReviewService) UpdateIssuedStatus(idStr string, isIssued bool, productionOrderNo, issuedBy, issueRemark string) (*ContractReviewVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}

	item, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}
	if isIssued && !item.IsApproved {
		return nil, errors.New("contract review must be approved before issue")
	}
	if isIssued && strings.TrimSpace(productionOrderNo) == "" && strings.TrimSpace(item.ProductionOrderNo) == "" {
		return nil, errors.New("productionOrderNo is required")
	}

	oldStatus := item.ReviewStatus
	item.IsIssued = isIssued
	item.IssueRemark = strings.TrimSpace(issueRemark)
	if strings.TrimSpace(productionOrderNo) != "" {
		item.ProductionOrderNo = strings.TrimSpace(productionOrderNo)
	}
	if strings.TrimSpace(issuedBy) != "" {
		item.IssuedBy = strings.TrimSpace(issuedBy)
	}
	if isIssued {
		now := time.Now()
		item.IssuedTime = &now
		item.IssueStatus = "issued"
		item.ReviewStatus = "issued"
	} else {
		item.IssuedTime = nil
		item.IssueStatus = "not_issued"
		if item.IsApproved {
			item.ReviewStatus = "approved"
		} else {
			item.ReviewStatus = "reviewing"
		}
	}
	item.OperationLogs = appendContractReviewLog(item.OperationLogs, "更新下达状态", localFirstNonEmpty(item.IssuedBy, item.CreatedBy), oldStatus, item.ReviewStatus, item.IssueRemark)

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
	reviewDate, err := parseDateString(input.ReviewDate)
	if err != nil {
		return nil, errors.New("invalid reviewDate")
	}
	customerOrderDate, err := parseDateString(input.CustomerOrderDate)
	if err != nil {
		return nil, errors.New("invalid customerOrderDate")
	}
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
	productionConfirmTime, err := parseDateString(input.ProductionConfirmTime)
	if err != nil {
		return nil, errors.New("invalid productionConfirmTime")
	}
	techConfirmDate, err := parseDateString(input.TechConfirmDate)
	if err != nil {
		return nil, errors.New("invalid techConfirmDate")
	}
	techConfirmTime, err := parseDateString(input.TechConfirmTime)
	if err != nil {
		return nil, errors.New("invalid techConfirmTime")
	}
	qualityConfirmDate, err := parseDateString(input.QualityConfirmDate)
	if err != nil {
		return nil, errors.New("invalid qualityConfirmDate")
	}
	qualityConfirmTime, err := parseDateString(input.QualityConfirmTime)
	if err != nil {
		return nil, errors.New("invalid qualityConfirmTime")
	}
	approvalTime, err := parseDateString(input.ApprovalTime)
	if err != nil {
		return nil, errors.New("invalid approvalTime")
	}
	issuedTime, err := parseDateString(input.IssuedTime)
	if err != nil {
		return nil, errors.New("invalid issuedTime")
	}
	deliveryDate, err := parseDateString(input.DeliveryDate)
	if err != nil {
		return nil, errors.New("invalid deliveryDate")
	}

	return &models.ContractReview{
		ReviewNo:              strings.TrimSpace(input.ReviewNo),
		ReviewStatus:          defaultString(normalizeReviewStatus(input.ReviewStatus), "draft"),
		ReviewDate:            reviewDate,
		CreatedBy:             strings.TrimSpace(input.CreatedBy),
		CreatedDept:           strings.TrimSpace(input.CreatedDept),
		SourceType:            strings.TrimSpace(input.SourceType),
		PurchaseOrderNo:       strings.TrimSpace(input.PurchaseOrderNo),
		CustomerName:          strings.TrimSpace(input.CustomerName),
		CustomerContact:       strings.TrimSpace(input.CustomerContact),
		CustomerPhone:         strings.TrimSpace(input.CustomerPhone),
		CustomerOrderDate:     customerOrderDate,
		Remark:                strings.TrimSpace(input.Remark),
		ProcessCode:           strings.TrimSpace(input.ProcessCode),
		Quantity:              input.Quantity,
		Unit:                  strings.TrimSpace(input.Unit),
		CustomerMaterialNo:    strings.TrimSpace(input.CustomerMaterialNo),
		ProductID:             input.ProductID,
		ProductCode:           strings.TrimSpace(input.ProductCode),
		ProductName:           strings.TrimSpace(input.ProductName),
		ProductSpec:           strings.TrimSpace(input.ProductSpec),
		ProductDesc:           strings.TrimSpace(input.ProductDesc),
		PackageRequirement:    strings.TrimSpace(input.PackageRequirement),
		ProductionConclusion:  normalizeReviewConclusion(input.ProductionConclusion),
		ProductionConfirmUser: strings.TrimSpace(input.ProductionConfirmUser),
		ProductionConfirmTime: productionConfirmTime,
		ProductionComment:     strings.TrimSpace(input.ProductionComment),
		CapacitySatisfied:     normalizeYesNo(input.CapacitySatisfied),
		DeliverySatisfied:     normalizeYesNo(input.DeliverySatisfied),
		MaterialReadyStatus:   strings.TrimSpace(input.MaterialReadyStatus),
		ProductionRiskLevel:   normalizeRiskLevel(input.ProductionRiskLevel),
		ProductionRiskDesc:    strings.TrimSpace(input.ProductionRiskDesc),
		ReceiveDate:           receiveDate,
		SignBackDate:          signBackDate,
		StockStatus:           strings.TrimSpace(input.StockStatus),
		RepurchaseDate:        repurchaseDate,
		TechConclusion:        normalizeReviewConclusion(input.TechConclusion),
		TechRequirement:       strings.TrimSpace(input.TechRequirement),
		TechConfirmUser:       strings.TrimSpace(input.TechConfirmUser),
		TechConfirmDate:       techConfirmDate,
		TechConfirmTime:       techConfirmTime,
		TechComment:           strings.TrimSpace(input.TechComment),
		ProcessMature:         strings.TrimSpace(input.ProcessMature),
		NeedSample:            input.NeedSample,
		NeedSpecialEquipment:  input.NeedSpecialEquipment,
		TechRiskLevel:         normalizeRiskLevel(input.TechRiskLevel),
		TechRiskDesc:          strings.TrimSpace(input.TechRiskDesc),
		QualityConclusion:     normalizeReviewConclusion(input.QualityConclusion),
		QualityConfirmUser:    strings.TrimSpace(input.QualityConfirmUser),
		QualityConfirmDate:    qualityConfirmDate,
		QualityConfirmTime:    qualityConfirmTime,
		QualityComment:        strings.TrimSpace(input.QualityComment),
		InspectionStandard:    strings.TrimSpace(input.InspectionStandard),
		NeedInspectionReport:  input.NeedInspectionReport,
		QualityRiskLevel:      normalizeRiskLevel(input.QualityRiskLevel),
		QualityRiskDesc:       strings.TrimSpace(input.QualityRiskDesc),
		ApprovalStatus:        defaultString(normalizeApprovalStatus(input.ApprovalStatus), "pending"),
		ApprovalUser:          strings.TrimSpace(input.ApprovalUser),
		ApprovalTime:          approvalTime,
		ApprovalComment:       strings.TrimSpace(input.ApprovalComment),
		RejectReason:          strings.TrimSpace(input.RejectReason),
		IsApproved:            input.IsApproved,
		IssueStatus:           defaultString(normalizeIssueStatus(input.IssueStatus), "not_issued"),
		IsIssued:              input.IsIssued,
		IssuedBy:              strings.TrimSpace(input.IssuedBy),
		IssuedTime:            issuedTime,
		IssueRemark:           strings.TrimSpace(input.IssueRemark),
		ProductionOrderNo:     strings.TrimSpace(input.ProductionOrderNo),
		QualityRequirement:    strings.TrimSpace(input.QualityRequirement),
		OrderQuantity:         input.OrderQuantity,
		Price:                 input.Price,
		DeliveryDate:          deliveryDate,
		Attachments:           strings.TrimSpace(input.Attachments),
		OperationLogs:         strings.TrimSpace(input.OperationLogs),
	}, nil
}

func (s *ContractReviewService) validateCoreFields(item *models.ContractReview) error {
	if strings.TrimSpace(item.PurchaseOrderNo) == "" {
		return errors.New("purchaseOrderNo is required")
	}
	if strings.TrimSpace(item.CustomerName) == "" {
		return errors.New("customerName is required")
	}
	if strings.TrimSpace(item.ProductName) == "" {
		return errors.New("productName is required")
	}
	if item.Quantity <= 0 && item.OrderQuantity <= 0 {
		return errors.New("quantity is required")
	}
	if item.DeliveryDate == nil {
		return errors.New("deliveryDate is required")
	}
	if strings.TrimSpace(item.QualityRequirement) == "" {
		return errors.New("qualityRequirement is required")
	}
	if item.ReviewStatus != "draft" && strings.TrimSpace(item.ProcessCode) == "" {
		return errors.New("processCode is required")
	}
	return nil
}

func toContractReviewVO(item models.ContractReview) ContractReviewVO {
	return ContractReviewVO{
		ReviewID:              item.ReviewID,
		ReviewNo:              item.ReviewNo,
		ReviewStatus:          item.ReviewStatus,
		ReviewDate:            formatDate(item.ReviewDate),
		CreatedBy:             item.CreatedBy,
		CreatedDept:           item.CreatedDept,
		SourceType:            item.SourceType,
		PurchaseOrderNo:       item.PurchaseOrderNo,
		CustomerName:          item.CustomerName,
		CustomerContact:       item.CustomerContact,
		CustomerPhone:         item.CustomerPhone,
		CustomerOrderDate:     formatDate(item.CustomerOrderDate),
		Remark:                item.Remark,
		ProcessCode:           item.ProcessCode,
		Quantity:              item.Quantity,
		Unit:                  item.Unit,
		CustomerMaterialNo:    item.CustomerMaterialNo,
		ProductID:             item.ProductID,
		ProductCode:           item.ProductCode,
		ProductName:           item.ProductName,
		ProductSpec:           item.ProductSpec,
		ProductDesc:           item.ProductDesc,
		PackageRequirement:    item.PackageRequirement,
		ProductionConclusion:  item.ProductionConclusion,
		ProductionConfirmUser: item.ProductionConfirmUser,
		ProductionConfirmTime: formatDateTime(item.ProductionConfirmTime),
		ProductionComment:     item.ProductionComment,
		CapacitySatisfied:     item.CapacitySatisfied,
		DeliverySatisfied:     item.DeliverySatisfied,
		MaterialReadyStatus:   item.MaterialReadyStatus,
		ProductionRiskLevel:   item.ProductionRiskLevel,
		ProductionRiskDesc:    item.ProductionRiskDesc,
		ReceiveDate:           formatDate(item.ReceiveDate),
		SignBackDate:          formatDate(item.SignBackDate),
		StockStatus:           item.StockStatus,
		RepurchaseDate:        formatDate(item.RepurchaseDate),
		TechConclusion:        item.TechConclusion,
		TechRequirement:       item.TechRequirement,
		TechConfirmUser:       item.TechConfirmUser,
		TechConfirmDate:       formatDate(item.TechConfirmDate),
		TechConfirmTime:       formatDateTime(item.TechConfirmTime),
		TechComment:           item.TechComment,
		ProcessMature:         item.ProcessMature,
		NeedSample:            item.NeedSample,
		NeedSpecialEquipment:  item.NeedSpecialEquipment,
		TechRiskLevel:         item.TechRiskLevel,
		TechRiskDesc:          item.TechRiskDesc,
		QualityConclusion:     item.QualityConclusion,
		QualityConfirmUser:    item.QualityConfirmUser,
		QualityConfirmDate:    formatDate(item.QualityConfirmDate),
		QualityConfirmTime:    formatDateTime(item.QualityConfirmTime),
		QualityComment:        item.QualityComment,
		InspectionStandard:    item.InspectionStandard,
		NeedInspectionReport:  item.NeedInspectionReport,
		QualityRiskLevel:      item.QualityRiskLevel,
		QualityRiskDesc:       item.QualityRiskDesc,
		ApprovalStatus:        item.ApprovalStatus,
		ApprovalUser:          item.ApprovalUser,
		ApprovalTime:          formatDateTime(item.ApprovalTime),
		ApprovalComment:       item.ApprovalComment,
		RejectReason:          item.RejectReason,
		IsApproved:            item.IsApproved,
		IssueStatus:           item.IssueStatus,
		IsIssued:              item.IsIssued,
		IssuedBy:              item.IssuedBy,
		IssuedTime:            formatDateTime(item.IssuedTime),
		IssueRemark:           item.IssueRemark,
		ProductionOrderNo:     item.ProductionOrderNo,
		QualityRequirement:    item.QualityRequirement,
		OrderQuantity:         item.OrderQuantity,
		Price:                 item.Price,
		DeliveryDate:          formatDate(item.DeliveryDate),
		Attachments:           item.Attachments,
		OperationLogs:         item.OperationLogs,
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
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
	}

	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, v, time.Local)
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

func formatDateTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02 15:04:05")
}

func parseBoolLike(value string) (bool, error) {
	v := strings.TrimSpace(strings.ToLower(value))
	switch v {
	case "true", "1", "yes", "y", "是":
		return true, nil
	case "false", "0", "no", "n", "否":
		return false, nil
	default:
		return false, errors.New("invalid boolean value")
	}
}

func normalizeReviewStatus(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "draft", "草稿":
		return "draft"
	case "reviewing", "评审中", "submitted", "已提交":
		return "reviewing"
	case "approved", "已通过", "通过":
		return "approved"
	case "rejected", "已驳回", "驳回":
		return "rejected"
	case "issued", "已下达", "下达":
		return "issued"
	case "cancelled", "作废", "已作废":
		return "cancelled"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeApprovalStatus(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "pending", "待审批":
		return "pending"
	case "approved", "审批通过", "通过":
		return "approved"
	case "rejected", "审批驳回", "驳回":
		return "rejected"
	case "conditional", "有条件通过":
		return "conditional"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeIssueStatus(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "not_issued", "未下达":
		return "not_issued"
	case "issued", "已下达", "下达":
		return "issued"
	case "cancelled", "取消下达", "已取消":
		return "cancelled"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeReviewConclusion(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "pending", "待确认":
		return "pending"
	case "pass", "approved", "通过":
		return "pass"
	case "conditional", "有条件通过":
		return "conditional"
	case "reject", "rejected", "不通过", "驳回":
		return "reject"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeRiskLevel(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "none", "无":
		return "none"
	case "low", "低":
		return "low"
	case "medium", "中":
		return "medium"
	case "high", "高":
		return "high"
	default:
		return strings.TrimSpace(value)
	}
}

func normalizeYesNo(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "unknown", "待确认":
		return "unknown"
	case "yes", "true", "是", "满足":
		return "yes"
	case "no", "false", "否", "不满足":
		return "no"
	case "partial", "部分":
		return "partial"
	default:
		return strings.TrimSpace(value)
	}
}

func generateContractReviewNo() string {
	now := time.Now()
	return fmt.Sprintf("CR%s%06d", now.Format("20060102"), now.UnixNano()%1000000)
}

func appendContractReviewLog(raw, action, operator, fromStatus, toStatus, remark string) string {
	logs := make([]contractReviewLog, 0)
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &logs)
	}
	logs = append(logs, contractReviewLog{
		Time:       time.Now().Format("2006-01-02 15:04:05"),
		Operator:   strings.TrimSpace(operator),
		Action:     action,
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Remark:     strings.TrimSpace(remark),
	})
	b, err := json.Marshal(logs)
	if err != nil {
		return raw
	}
	return string(b)
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func localFirstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
