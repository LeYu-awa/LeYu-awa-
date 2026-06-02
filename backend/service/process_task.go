package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"time"
)

func parseDateOnly(value string) (time.Time, error) {
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", value, time.Local); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", value, time.Local); err == nil {
		now := time.Now()
		return time.Date(t.Year(), t.Month(), t.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.Local), nil
	}
	return time.Time{}, &time.ParseError{Layout: "2006-01-02", Value: value}
}

type ProcessTaskService struct {
	repo      *repository.ProcessTaskRepository
	routeRepo *repository.ProcessRouteRepository
	paramRepo *repository.ProcessParamRepository
}

func NewProcessTaskService(repo *repository.ProcessTaskRepository, routeRepo *repository.ProcessRouteRepository, paramRepo *repository.ProcessParamRepository) *ProcessTaskService {
	return &ProcessTaskService{repo: repo, routeRepo: routeRepo, paramRepo: paramRepo}
}

type GenerateTaskInput struct {
	ProductionOrderNo string `json:"production_order_no"`
	ProcessCode       string `json:"process_code"`
	PlanQuantity      int    `json:"plan_quantity"`
	TaskDate          string `json:"task_date"`
}

func (s *ProcessTaskService) Generate(input GenerateTaskInput) error {
	routes, err := s.routeRepo.ListByProcessCode(input.ProcessCode)
	if err != nil {
		return err
	}

	paramsMap := map[string]string{}
	values, _ := s.paramRepo.ListValues(input.ProcessCode)
	byStep := map[string]map[string]string{}
	for _, v := range values {
		if _, ok := byStep[v.StepName]; !ok {
			byStep[v.StepName] = map[string]string{}
		}
		byStep[v.StepName][v.ParamField] = v.ParamValue
	}
	for step, kv := range byStep {
		buf := "{"
		i := 0
		for k, val := range kv {
			if i > 0 {
				buf += ","
			}
			buf += `"` + k + `":"` + val + `"`
			i++
		}
		buf += "}"
		paramsMap[step] = buf
	}

	var d time.Time
	if input.TaskDate != "" {
		t, parseErr := parseDateOnly(input.TaskDate)
		if parseErr == nil {
			d = t
		}
	}
	return s.repo.GenerateFromRoutes(input.ProductionOrderNo, input.ProcessCode, input.PlanQuantity, d, routes, paramsMap)
}

type ProcessTaskQuery struct {
	Date              string
	StartDate         string
	EndDate           string
	Status            string
	ProductionOrderNo string
}

type ProcessTaskDTO struct {
	models.ProcessTask
	PlanQuantity              int `json:"plan_quantity"`
	RemainingDispatchQuantity int `json:"remaining_dispatch_quantity"`
}

func mapProcessTasks(tasks []models.ProcessTask) []ProcessTaskDTO {
	result := make([]ProcessTaskDTO, 0, len(tasks))
	for _, task := range tasks {
		remainingDispatchQuantity := task.TargetQuantity - task.DispatchedQuantity
		if remainingDispatchQuantity < 0 {
			remainingDispatchQuantity = 0
		}
		result = append(result, ProcessTaskDTO{
			ProcessTask:               task,
			PlanQuantity:              task.TargetQuantity,
			RemainingDispatchQuantity: remainingDispatchQuantity,
		})
	}
	return result
}

func (s *ProcessTaskService) List(query ProcessTaskQuery) ([]ProcessTaskDTO, error) {
	repoQuery := repository.ProcessTaskListQuery{
		Status:            query.Status,
		ProductionOrderNo: query.ProductionOrderNo,
	}

	if query.Date != "" {
		if t, err := parseDateOnly(query.Date); err == nil {
			repoQuery.Date = &t
		}
		tasks, err := s.repo.List(repoQuery)
		if err != nil {
			return nil, err
		}
		return mapProcessTasks(tasks), nil
	}

	if query.StartDate != "" {
		if t, err := parseDateOnly(query.StartDate); err == nil {
			repoQuery.StartDate = &t
		}
	}
	if query.EndDate != "" {
		if t, err := parseDateOnly(query.EndDate); err == nil {
			repoQuery.EndDate = &t
		}
	}

	tasks, err := s.repo.List(repoQuery)
	if err != nil {
		return nil, err
	}
	return mapProcessTasks(tasks), nil
}

func (s *ProcessTaskService) Dispatch(taskID int, dispatchNo string, qty int, shift, machine, operator string, execOperator string) (string, error) {
	return s.repo.Dispatch(taskID, dispatchNo, qty, shift, machine, operator, time.Now(), execOperator)
}

func (s *ProcessTaskService) UpdateStatus(id int, status string, operator string) error {
	return s.repo.UpdateStatusByTaskID(id, status, operator)
}

func (s *ProcessTaskService) UpdateStatusWithMaterialWait(id int, status string, operator string, reason string, materialInfo string) error {
	return s.repo.UpdateStatusByTaskIDWithMaterialWait(id, status, operator, reason, materialInfo)
}

func (s *ProcessTaskService) CheckMaterial(id int, operator string, autoUpdate bool) (*repository.MaterialCheckResult, error) {
	return s.repo.CheckMaterialByTaskID(id, operator, autoUpdate)
}

func (s *ProcessTaskService) Save(items []struct {
	TaskID         int
	PlanDate       string
	Quantity       int
	Shift          string
	MachineName    string
	DispatchStatus string
}) error {
	for _, it := range items {
		var d time.Time
		if it.PlanDate != "" {
			if t, err := parseDateOnly(it.PlanDate); err == nil {
				d = t
			}
		}
		if err := s.repo.UpdateTaskSchedule(it.TaskID, d, it.Quantity, it.Shift, it.MachineName, it.DispatchStatus); err != nil {
			return err
		}
	}
	return nil
}
