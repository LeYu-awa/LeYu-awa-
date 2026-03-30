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
		if t, err := time.Parse("2006-01-02", input.PlanDate); err == nil {
			d = t
		}
	}
	if d.IsZero() {
		d = time.Now()
	}
	return s.taskRepo.ScheduleOrderTasks(input.ProductionOrderNo, d)
}

type ScheduleItem struct {
  TaskID   int
  PlanDate string
  Quantity int
  Shift    string
}

func (s *ProcessScheduleService) Save(items []ScheduleItem) error {
  for _, it := range items {
    var d time.Time
    if it.PlanDate != "" {
      if t, err := time.Parse("2006-01-02", it.PlanDate); err == nil {
        d = t
      }
    }
    if err := s.taskRepo.UpdateTaskSchedule(it.TaskID, d, it.Quantity, it.Shift); err != nil {
      return err
    }
  }
  return nil
}

func (s *ProcessScheduleService) GenerateToday(orderNo, dateStr string) error {
  var d time.Time
  if dateStr != "" {
    if t, err := time.Parse("2006-01-02", dateStr); err == nil {
      d = t
    }
  }
  if d.IsZero() {
    d = time.Now()
  }
  return s.taskRepo.GenerateToday(orderNo, d)
}
