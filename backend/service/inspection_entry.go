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
	repo     *repository.InspectionEntryRepository
	taskRepo *repository.ProcessTaskRepository
}

func NewInspectionEntryService(repo *repository.InspectionEntryRepository, taskRepo *repository.ProcessTaskRepository) *InspectionEntryService {
	return &InspectionEntryService{repo: repo, taskRepo: taskRepo}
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
	ProcessParams    string `json:"processParams"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

type InspectionEntryVO struct {
	InspectionID     int    `json:"inspectionId"`
	DispatchNo       string `json:"dispatch_no"`
	OrderNo          string `json:"order_no"`
	ProductName      string `json:"product_name"`
	Specification    string `json:"specification"`
	DispatchQuantity int    `json:"dispatch_quantity"`
	ProcessName      string `json:"process_name"`
	StepName         string `json:"step_name"`
	OperatorName     string `json:"operator_name"`
	Operator         string `json:"operator"`
	DispatchDate     string `json:"dispatch_date"`
	ProcessParams    string `json:"process_params"`
	Result           string `json:"result"`
	QualifiedQty     int    `json:"qualified_qty"`
	UnqualifiedQty   int    `json:"unqualified_qty"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

func (s *InspectionEntryService) GetDispatchInfo(dispatchNo string) (*InspectionEntryVO, error) {
	// 1. 先查派工任务表
	task, err := s.taskRepo.FindByDispatchNo(strings.TrimSpace(dispatchNo))
	if err == nil {
		// 查到了派工任务，需要关联查询生产订单获取产品信息
		var order models.ProductionOrder
		if err := s.taskRepo.DB.Where("production_no = ?", task.ProductionOrderNo).First(&order).Error; err == nil {
			return &InspectionEntryVO{
				DispatchNo:       task.DispatchNo,
				OrderNo:          task.ProductionOrderNo,
				ProductName:      order.ProductName,
				Specification:    order.Specification,
				DispatchQuantity: task.PlanQuantity,
				ProcessName:      task.StepName,
				StepName:         task.StepName,
				OperatorName:     task.OperatorName,
				Operator:         task.OperatorName,
				DispatchDate:     task.TaskDate.Format("2006-01-02"),
				ProcessParams:    task.ProcessParams,
			}, nil
		}
	}

	// 2. 如果没查到，查已有的检验记录（兼容逻辑）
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
		ProcessParams:    strings.TrimSpace(input.ProcessParams),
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
	item.ProcessParams = strings.TrimSpace(input.ProcessParams)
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
		OperatorName:     item.OperatorName,
		Operator:         item.OperatorName,
		Result:           item.Result,
		QualifiedQty:     item.QualifiedQty,
		UnqualifiedQty:   item.UnqualifiedQty,
		ProcessParams:    item.ProcessParams,
		Remark:           item.Remark,
		InspectionDate:   item.InspectionDate.Format("2006-01-02"),
	}
}
