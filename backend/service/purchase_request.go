package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"fmt"
	"strings"
	"time"
)

type PurchaseRequestService struct {
	repo *repository.PurchaseRequestRepository
}

func NewPurchaseRequestService(repo *repository.PurchaseRequestRepository) *PurchaseRequestService {
	return &PurchaseRequestService{repo: repo}
}

type CreatePurchaseRequestInput struct {
	PurchaseName   string                           `json:"purchase_name"`
	PurchaseDetail string                           `json:"purchase_detail"`
	Department     string                           `json:"department" binding:"required"`
	RequestDate    time.Time                        `json:"request_date"`
	Items          []CreatePurchaseRequestItemInput `json:"items" binding:"required,min=1"`
	Remark         string                           `json:"remark"`
	ApplicantID    int                              `json:"applicant_id"`
}

type CreatePurchaseRequestItemInput struct {
	MaterialName  string     `json:"material_name" binding:"required"`
	Specification string     `json:"specification"`
	Quantity      int        `json:"quantity" binding:"required,min=1"`
	Unit          string     `json:"unit" binding:"required"`
	DeliveryDate  *time.Time `json:"delivery_date,omitempty"`
	Usage         string     `json:"usage"`
}

type UpdatePurchaseRequestInput struct {
	PurchaseName   string                           `json:"purchase_name"`
	PurchaseDetail string                           `json:"purchase_detail"`
	Department     string                           `json:"department"`
	RequestDate    time.Time                        `json:"request_date"`
	Items          []CreatePurchaseRequestItemInput `json:"items"`
	Remark         string                           `json:"remark"`
}

func (s *PurchaseRequestService) GetAllRequests(requestNo, department string) ([]models.PurchaseRequest, error) {
	return s.repo.FindAll(requestNo, department)
}

func (s *PurchaseRequestService) GetRequestByID(id uint) (*models.PurchaseRequest, error) {
	return s.repo.FindByID(id)
}

func (s *PurchaseRequestService) GetRequestByRequestNo(requestNo string) (*models.PurchaseRequest, error) {
	return s.repo.FindByRequestNo(requestNo)
}

func (s *PurchaseRequestService) CreateRequest(input CreatePurchaseRequestInput) (*models.PurchaseRequest, error) {
	requestNo := s.generateRequestNo()

	request := &models.PurchaseRequest{
		RequestNo:      requestNo,
		PurchaseName:   strings.TrimSpace(input.PurchaseName),
		PurchaseDetail: strings.TrimSpace(input.PurchaseDetail),
		Department:     input.Department,
		RequestDate:    input.RequestDate,
		RequestStatus:  "pending",
		ApplicantID:    input.ApplicantID,
		Remark:         strings.TrimSpace(input.Remark),
		TotalItems:     len(input.Items),
		Items:          make([]models.PurchaseRequestItem, len(input.Items)),
	}

	for i, item := range input.Items {
		request.Items[i] = models.PurchaseRequestItem{
			MaterialName:  item.MaterialName,
			Specification: item.Specification,
			Quantity:      item.Quantity,
			Unit:          item.Unit,
			Usage:         item.Usage,
		}
		if item.DeliveryDate != nil {
			request.Items[i].DeliveryDate = item.DeliveryDate
		}
	}

	err := s.repo.CreateWithItems(request)
	if err != nil {
		return nil, err
	}

	return request, nil
}

func (s *PurchaseRequestService) UpdateRequest(id uint, input UpdatePurchaseRequestInput) (*models.PurchaseRequest, error) {
	request, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.Department != "" {
		request.Department = input.Department
	}
	if input.PurchaseName != "" {
		request.PurchaseName = strings.TrimSpace(input.PurchaseName)
	}
	if input.PurchaseDetail != "" {
		request.PurchaseDetail = strings.TrimSpace(input.PurchaseDetail)
	}
	if !input.RequestDate.IsZero() {
		request.RequestDate = input.RequestDate
	}
	if input.Remark != "" {
		request.Remark = strings.TrimSpace(input.Remark)
	}
	if len(input.Items) > 0 {
		request.Items = make([]models.PurchaseRequestItem, len(input.Items))
		for i, item := range input.Items {
			request.Items[i] = models.PurchaseRequestItem{
				MaterialName:  item.MaterialName,
				Specification: item.Specification,
				Quantity:      item.Quantity,
				Unit:          item.Unit,
				Usage:         item.Usage,
			}
			if item.DeliveryDate != nil {
				request.Items[i].DeliveryDate = item.DeliveryDate
			}
		}
		request.TotalItems = len(input.Items)
	}

	err = s.repo.UpdateWithItems(request)
	if err != nil {
		return nil, err
	}

	return request, nil
}

func (s *PurchaseRequestService) DeleteRequest(id uint) error {
	return s.repo.Delete(id)
}

func (s *PurchaseRequestService) ApproveRequest(id uint, remark string) error {
	request, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if request.RequestStatus != "pending" {
		return fmt.Errorf("cannot approve request with status: %s", request.RequestStatus)
	}

	return s.repo.UpdateStatusAndRemark(id, "approved", mergeReviewRemark(request.Remark, "审批通过", remark))
}

func (s *PurchaseRequestService) RejectRequest(id uint, result string, remark string) error {
	request, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if request.RequestStatus != "pending" {
		return fmt.Errorf("cannot reject request with status: %s", request.RequestStatus)
	}

	decisionLabel := rejectResultLabel(result)
	return s.repo.UpdateStatusAndRemark(id, "rejected", mergeReviewRemark(request.Remark, decisionLabel, remark))
}

func (s *PurchaseRequestService) GetRequestsByStatus(status string) ([]models.PurchaseRequest, error) {
	return s.repo.ListByStatus(status)
}

func (s *PurchaseRequestService) GetRequestsByDepartment(department string) ([]models.PurchaseRequest, error) {
	return s.repo.ListByDepartment(department)
}

func (s *PurchaseRequestService) generateRequestNo() string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("PR%s%04d", timestamp, time.Now().UnixNano()%10000)
}

func mergeReviewRemark(currentRemark, decisionLabel, reviewRemark string) string {
	nextRemark := strings.TrimSpace(currentRemark)
	decisionLabel = strings.TrimSpace(decisionLabel)
	reviewRemark = strings.TrimSpace(reviewRemark)

	if decisionLabel != "" {
		if nextRemark != "" {
			nextRemark += "\n"
		}
		nextRemark += "审核结果：" + decisionLabel
	}
	if reviewRemark != "" {
		if nextRemark != "" {
			nextRemark += "\n"
		}
		nextRemark += "审核备注：" + reviewRemark
	}

	return nextRemark
}

func rejectResultLabel(value string) string {
	switch strings.TrimSpace(value) {
	case "adjust_pass":
		return "调整通过"
	case "not_pass":
		return "不通过"
	default:
		return ""
	}
}
