package service

import (
	"erp-new/backend/repository"
	"time"
)

type ProcessScheduleService struct {
	taskRepo *repository.ProcessTaskRepository
}

func NewProcessScheduleService(taskRepo *repository.ProcessTaskRepository) *ProcessScheduleService {
	return &ProcessScheduleService{taskRepo: taskRepo}
}

type GenerateScheduleInput struct {
	ProductionOrderNo string `json:"production_order_no"`
	PlanDate          string `json:"plan_date"`
}

func (s *ProcessScheduleService) Generate(input GenerateScheduleInput) error {
	var d time.Time
	if input.PlanDate != "" {
		if t, err := parseDateOnly(input.PlanDate); err == nil {
			d = t
		}
	}
	if d.IsZero() {
		d = time.Now()
	}
	return s.taskRepo.ScheduleOrderTasks(input.ProductionOrderNo, d)
}

type ScheduleItem struct {
	TaskID         int    `json:"task_id"`
	PlanDate       string `json:"plan_date"`
	Quantity       int    `json:"plan_quantity"`
	Shift          string `json:"shift"`
	MachineName    string `json:"machine_name"`
	DispatchStatus string `json:"dispatch_status"`
}

func (s *ProcessScheduleService) Save(items []ScheduleItem) error {
	for _, it := range items {
		var d time.Time
		if it.PlanDate != "" {
			if t, err := parseDateOnly(it.PlanDate); err == nil {
				d = t
			}
		}
		if err := s.taskRepo.SaveScheduleItem(it.TaskID, d, it.Quantity, it.Shift, it.MachineName, it.DispatchStatus); err != nil {
			return err
		}
	}
	return nil
}

func (s *ProcessScheduleService) GenerateToday(orderNo, dateStr string) error {
	var d time.Time
	if dateStr != "" {
		if t, err := parseDateOnly(dateStr); err == nil {
			d = t
		}
	}
	if d.IsZero() {
		d = time.Now()
	}
	return s.taskRepo.GenerateToday(orderNo, d)
}
