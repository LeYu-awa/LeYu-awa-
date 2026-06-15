package service

import (
	"encoding/json"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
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
	if len(routes) == 0 {
		return errors.New("当前工艺未配置工序路线，无法生成生产任务")
	}

	paramsMap := map[string]string{}
	byStep := map[string]map[string]string{}
	templates, _ := s.paramRepo.ListTemplates(input.ProcessCode, "")
	for _, tpl := range templates {
		if _, ok := byStep[tpl.StepName]; !ok {
			byStep[tpl.StepName] = map[string]string{}
		}
		if strings.TrimSpace(tpl.DefaultValue) != "" {
			byStep[tpl.StepName][tpl.ParamField] = tpl.DefaultValue
		}
	}
	values, _ := s.paramRepo.ListValues(input.ProcessCode)
	for _, v := range values {
		if _, ok := byStep[v.StepName]; !ok {
			byStep[v.StepName] = map[string]string{}
		}
		byStep[v.StepName][v.ParamField] = v.ParamValue
	}
	for step, kv := range byStep {
		payload, err := json.Marshal(kv)
		if err != nil {
			return err
		}
		paramsMap[step] = string(payload)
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
	PlanQuantity              int                              `json:"plan_quantity"`
	RemainingDispatchQuantity int                              `json:"remaining_dispatch_quantity"`
	AvailableDispatchQuantity int                              `json:"available_dispatch_quantity"`
	OpenDispatchQuantity      int                              `json:"open_dispatch_quantity"`
	WipQty                    int                              `json:"wip_qty"`
	WipAvailableQty           int                              `json:"wip_available_qty"`
	PendingMaterialQty        int                              `json:"pending_material_qty"`
	ReworkDispatchQuantity    int                              `json:"rework_dispatch_quantity"`
	HasNextProcess            bool                             `json:"has_next_process"`
	HasPendingProductInbound  bool                             `json:"has_pending_product_inbound"`
	MaterialRequirements      []models.TaskMaterialRequirement `json:"material_requirements,omitempty"`
	MaterialProgress          []models.TaskMaterialProgress    `json:"material_progress,omitempty"`
	MaterialWaitRecords       []models.MaterialWaitRecord      `json:"material_wait_records,omitempty"`
}

func mapProcessTasks(tasks []models.ProcessTask, requirementMap map[int][]models.TaskMaterialRequirement, progressMap map[int][]models.TaskMaterialProgress, materialWaitMap map[int][]models.MaterialWaitRecord, availabilityMap map[int]repository.DispatchAvailability, hasNextProcessMap map[int]bool) []ProcessTaskDTO {
	result := make([]ProcessTaskDTO, 0, len(tasks))
	for _, task := range tasks {
		availability := availabilityMap[task.TaskID]
		result = append(result, ProcessTaskDTO{
			ProcessTask:               task,
			PlanQuantity:              task.TargetQuantity,
			RemainingDispatchQuantity: availability.AvailableDispatchQuantity,
			AvailableDispatchQuantity: availability.AvailableDispatchQuantity,
			OpenDispatchQuantity:      availability.OpenDispatchQuantity,
			WipQty:                    availability.WipQty,
			WipAvailableQty:           availability.WipAvailableQty,
			PendingMaterialQty:        availability.PendingMaterialQty,
			ReworkDispatchQuantity:    availability.ReworkDispatchQuantity,
			HasNextProcess:            hasNextProcessMap[task.TaskID],
			HasPendingProductInbound:  !hasNextProcessMap[task.TaskID] && task.GoodQuantity > 0 && task.InboundQty < task.GoodQuantity,
			MaterialRequirements:      requirementMap[task.TaskID],
			MaterialProgress:          progressMap[task.TaskID],
			MaterialWaitRecords:       materialWaitMap[task.TaskID],
		})
	}
	return result
}

func (s *ProcessTaskService) buildRequirementMap(tasks []models.ProcessTask) map[int][]models.TaskMaterialRequirement {
	result := make(map[int][]models.TaskMaterialRequirement)
	if len(tasks) == 0 {
		return result
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var requirements []models.TaskMaterialRequirement
	if err := s.repo.DB.Where("task_id IN ?", taskIDs).Order("task_id asc, requirement_id asc").Find(&requirements).Error; err != nil && err != gorm.ErrRecordNotFound {
		return result
	}
	for _, item := range requirements {
		result[item.TaskID] = append(result[item.TaskID], item)
	}
	return result
}

func (s *ProcessTaskService) buildProgressMap(tasks []models.ProcessTask) map[int][]models.TaskMaterialProgress {
	result := make(map[int][]models.TaskMaterialProgress)
	if len(tasks) == 0 {
		return result
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var progressItems []models.TaskMaterialProgress
	if err := s.repo.DB.Where("task_id IN ?", taskIDs).Order("task_id asc, material_id asc").Find(&progressItems).Error; err != nil && err != gorm.ErrRecordNotFound {
		return result
	}
	for _, item := range progressItems {
		result[item.TaskID] = append(result[item.TaskID], item)
	}
	return result
}

func (s *ProcessTaskService) buildMaterialWaitMap(tasks []models.ProcessTask) map[int][]models.MaterialWaitRecord {
	result := make(map[int][]models.MaterialWaitRecord)
	if len(tasks) == 0 {
		return result
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var waitRecords []models.MaterialWaitRecord
	if err := s.repo.DB.Where("task_id IN ?", taskIDs).Order("task_id asc, wait_at desc, record_id desc").Find(&waitRecords).Error; err != nil && err != gorm.ErrRecordNotFound {
		return result
	}
	for _, item := range waitRecords {
		result[item.TaskID] = append(result[item.TaskID], item)
	}
	return result
}

func (s *ProcessTaskService) buildAvailabilityMap(tasks []models.ProcessTask) map[int]repository.DispatchAvailability {
	result := make(map[int]repository.DispatchAvailability)
	for _, task := range tasks {
		availability, err := s.repo.CalculateDispatchAvailability(nil, task)
		if err != nil {
			fallback := task.TargetQuantity - task.DispatchedQuantity
			if fallback < 0 {
				fallback = 0
			}
			availability.AvailableDispatchQuantity = fallback
		}
		result[task.TaskID] = availability
	}
	return result
}

func (s *ProcessTaskService) buildHasNextProcessMap(tasks []models.ProcessTask) map[int]bool {
	result := make(map[int]bool)
	for _, task := range tasks {
		var count int64
		if err := s.repo.DB.Model(&models.ProcessTask{}).
			Where("production_order_no = ? AND process_code = ? AND sequence > ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
			Count(&count).Error; err != nil {
			continue
		}
		result[task.TaskID] = count > 0
	}
	return result
}

func (s *ProcessTaskService) refreshTaskClosureForQuery(query repository.ProcessTaskListQuery) error {
	query.Status = ""
	tasks, err := s.repo.List(query)
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if task.DispatchRecordCount <= 0 && task.DispatchedQuantity <= 0 && task.ReportedQuantity <= 0 && task.InboundQty <= 0 {
			continue
		}
		if err := s.repo.RecalculateTaskClosure(task.TaskID); err != nil {
			return err
		}
	}
	return nil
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
		if err := s.refreshTaskClosureForQuery(repoQuery); err != nil {
			return nil, err
		}
		tasks, err := s.repo.List(repoQuery)
		if err != nil {
			return nil, err
		}
		return mapProcessTasks(tasks, s.buildRequirementMap(tasks), s.buildProgressMap(tasks), s.buildMaterialWaitMap(tasks), s.buildAvailabilityMap(tasks), s.buildHasNextProcessMap(tasks)), nil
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

	if repoQuery.Date != nil || repoQuery.StartDate != nil || repoQuery.EndDate != nil || repoQuery.ProductionOrderNo != "" {
		if err := s.refreshTaskClosureForQuery(repoQuery); err != nil {
			return nil, err
		}
	}

	tasks, err := s.repo.List(repoQuery)
	if err != nil {
		return nil, err
	}
	return mapProcessTasks(tasks, s.buildRequirementMap(tasks), s.buildProgressMap(tasks), s.buildMaterialWaitMap(tasks), s.buildAvailabilityMap(tasks), s.buildHasNextProcessMap(tasks)), nil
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
