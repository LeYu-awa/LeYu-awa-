package service

import (
	"erp-new/backend/repository"
	"strings"
	"time"
)

type ProcessScheduleService struct {
	taskRepo    *repository.ProcessTaskRepository
	machineRepo *repository.ProcessScheduleMachineRepository
}

func NewProcessScheduleService(
	taskRepo *repository.ProcessTaskRepository,
	machineRepo *repository.ProcessScheduleMachineRepository,
) *ProcessScheduleService {
	return &ProcessScheduleService{
		taskRepo:    taskRepo,
		machineRepo: machineRepo,
	}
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

type ScheduleMachineGroup struct {
	Sequence     int      `json:"sequence"`
	MachineNames []string `json:"machine_names"`
}

type SaveScheduleMachinesInput struct {
	ProductionOrderNo string                 `json:"production_order_no"`
	Machines          []ScheduleMachineGroup `json:"machines"`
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

func (s *ProcessScheduleService) ListMachines(orderNo string) ([]ScheduleMachineGroup, error) {
	if s.machineRepo == nil {
		return []ScheduleMachineGroup{}, nil
	}
	groups, err := s.machineRepo.ListByProductionOrderNo(orderNo)
	if err != nil {
		return nil, err
	}

	result := make([]ScheduleMachineGroup, 0, len(groups))
	for _, group := range groups {
		result = append(result, ScheduleMachineGroup{
			Sequence:     group.Sequence,
			MachineNames: group.MachineNames,
		})
	}
	return result, nil
}

func (s *ProcessScheduleService) SaveMachines(input SaveScheduleMachinesInput) error {
	if s.machineRepo == nil {
		return nil
	}

	orderNo := strings.TrimSpace(input.ProductionOrderNo)
	if orderNo == "" {
		return nil
	}

	groups := make([]repository.ScheduleMachineGroup, 0, len(input.Machines))
	for _, item := range input.Machines {
		groups = append(groups, repository.ScheduleMachineGroup{
			Sequence:     item.Sequence,
			MachineNames: item.MachineNames,
		})
	}
	return s.machineRepo.ReplaceByProductionOrderNo(orderNo, groups)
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
