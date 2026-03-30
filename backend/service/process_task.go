package service

import (
	"erp-new/backend/repository"
	"time"
)

type ProcessTaskService struct {
	repo       *repository.ProcessTaskRepository
	routeRepo  *repository.ProcessRouteRepository
  paramRepo  *repository.ProcessParamRepository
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
  // 组装每个工序的参数JSON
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
    // 简单序列化为 JSON 对象字符串
    buf := "{"
    i := 0
    for k, val := range kv {
      if i > 0 {
        buf += ","
      }
      // 基本转义
      buf += `"` + k + `":"` + val + `"`
      i++
    }
    buf += "}"
    paramsMap[step] = buf
  }
	var d time.Time
	if input.TaskDate != "" {
		t, parseErr := time.Parse("2006-01-02", input.TaskDate)
		if parseErr == nil {
			d = t
		}
	}
  return s.repo.GenerateFromRoutes(input.ProductionOrderNo, input.ProcessCode, input.PlanQuantity, d, routes, paramsMap)
}

func (s *ProcessTaskService) List(dateStr, status string) (interface{}, error) {
	var d time.Time
	if dateStr != "" {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			d = t
		}
	}
	return s.repo.List(d, status)
}

func (s *ProcessTaskService) Dispatch(id int, shift, machine, operator string) error {
	return s.repo.UpdateDispatch(id, shift, machine, operator, time.Now())
}

func (s *ProcessTaskService) Save(items []struct {
  TaskID   int
  PlanDate string
  Quantity int
  Shift    string
}) error {
  for _, it := range items {
    var d time.Time
    if it.PlanDate != "" {
      if t, err := time.Parse("2006-01-02", it.PlanDate); err == nil {
        d = t
      }
    }
    if err := s.repo.UpdateTaskSchedule(it.TaskID, d, it.Quantity, it.Shift); err != nil {
      return err
    }
  }
  return nil
}
