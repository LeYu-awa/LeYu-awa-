package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"gorm.io/gorm"
)

type DispatchService struct {
	repo *repository.DispatchRepository
}

func NewDispatchService(repo *repository.DispatchRepository) *DispatchService {
	return &DispatchService{repo: repo}
}

type WorkOrderOption struct {
	WorkOrderID int    `json:"work_order_id"`
	WorkOrderNo string `json:"work_order_no"`
}

func (s *DispatchService) ListWorkOrderOptions() ([]WorkOrderOption, error) {
	list, err := s.repo.ListWorkOrders(200)
	if err != nil {
		return nil, err
	}
	out := make([]WorkOrderOption, 0, len(list))
	for _, wo := range list {
		out = append(out, WorkOrderOption{
			WorkOrderID: wo.WorkOrderID,
			WorkOrderNo: wo.WorkOrderNo,
		})
	}
	return out, nil
}

type DispatchReference struct {
	DispatchNo   string `json:"dispatch_no"`
	DispatchDate string `json:"dispatch_date"`
}

func (s *DispatchService) GetDispatchReference() DispatchReference {
	return DispatchReference{
		DispatchNo:   generateDispatchNo(),
		DispatchDate: time.Now().Format("2006-01-02"),
	}
}

type CreateDispatchInput struct {
	DispatchNo   string `json:"dispatch_no"`
	WorkOrderID  int    `json:"work_order_id" binding:"required"`
	TeamID       int    `json:"team_id" binding:"required"`
	OperatorID   int    `json:"operator_id" binding:"required"`
	DispatchDate string `json:"dispatch_date" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required"`
	Remark       string `json:"remark"`
}

func (s *DispatchService) CreateDispatch(input CreateDispatchInput) (*models.Dispatch, error) {
	if input.Quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}
	dispatchDate, err := time.Parse("2006-01-02", input.DispatchDate)
	if err != nil {
		return nil, errors.New("invalid dispatch_date")
	}

	dispatchNo := input.DispatchNo
	if dispatchNo == "" {
		dispatchNo = generateDispatchNo()
	}

	var created *models.Dispatch
	err = s.repo.DB.Transaction(func(tx *gorm.DB) error {
		tr := repository.NewDispatchRepository(tx)

		wo, err := tr.GetWorkOrderByID(input.WorkOrderID)
		if err != nil {
			return err
		}
		_, err = tr.GetTeamByID(input.TeamID)
		if err != nil {
			return err
		}
		emp, err := tr.GetEmployeeByID(input.OperatorID)
		if err != nil {
			return err
		}
		if emp.TeamID == nil || *emp.TeamID != input.TeamID {
			return errors.New("operator not in team")
		}

		dispatch := &models.Dispatch{
			DispatchNo:   dispatchNo,
			WorkOrderID:  wo.WorkOrderID,
			TeamID:       input.TeamID,
			OperatorID:   input.OperatorID,
			DispatchDate: dispatchDate,
			Quantity:     input.Quantity,
			Remark:       input.Remark,
		}

		if err := tr.CreateDispatch(dispatch); err != nil {
			return err
		}

		if err := tx.Model(&models.WorkOrder{}).
			Where("work_order_id = ?", wo.WorkOrderID).
			Updates(map[string]any{
				"team_id":     input.TeamID,
				"work_status": "dispatched",
			}).Error; err != nil {
			return err
		}

		if err := tx.Create(&models.WorkOrderExec{
			WorkOrderID:    wo.WorkOrderID,
			EmployeeID:     input.OperatorID,
			ExecDate:       dispatchDate,
			ActualQuantity: input.Quantity,
		}).Error; err != nil {
			return err
		}

		created = dispatch
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func generateDispatchNo() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("PG%s-%03d", time.Now().Format("200601"), r.Intn(1000))
}
