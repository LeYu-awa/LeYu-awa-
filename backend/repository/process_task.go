package repository

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"erp-new/backend/models"

	"gorm.io/gorm"
)

type ProcessTaskRepository struct {
	DB *gorm.DB
}

type ProcessTaskListQuery struct {
	Date              *time.Time
	StartDate         *time.Time
	EndDate           *time.Time
	Status            string
	ProductionOrderNo string
}

type MaterialCheckShortage struct {
	MaterialID         uint    `json:"material_id"`
	MaterialCode       string  `json:"material_code"`
	MaterialName       string  `json:"material_name"`
	Specification      string  `json:"specification"`
	Unit               string  `json:"unit"`
	RequiredQty        float64 `json:"required_qty"`
	CurrentStock       float64 `json:"current_stock"`
	MinStock           float64 `json:"min_stock"`
	AvailableForPlan   float64 `json:"available_for_plan"`
	ShortageQty        float64 `json:"shortage_qty"`
	IsEnough           bool    `json:"is_enough"`
	LastOutboundNo     string  `json:"last_outbound_no,omitempty"`
	PendingMaterialQty float64 `json:"pending_material_qty,omitempty"`
}

type MaterialCheckResult struct {
	Task               models.ProcessTask               `json:"task"`
	ProductionOrder    *models.ProductionOrder          `json:"production_order,omitempty"`
	Items              []MaterialCheckShortage          `json:"items"`
	PendingMaterialQty int                              `json:"pending_material_qty"`
	RequiredTotal      float64                          `json:"required_total"`
	CurrentStockTotal  float64                          `json:"current_stock_total"`
	MaterialLines      int                              `json:"material_lines"`
	ShortageLines      int                              `json:"shortage_lines"`
	CheckedAt          string                           `json:"checked_at"`
	CheckedBy          string                           `json:"checked_by"`
	Message            string                           `json:"message"`
	IsEnough           bool                             `json:"is_enough"`
	Availability       DispatchAvailability             `json:"availability"`
	Requirements       []models.TaskMaterialRequirement `json:"requirements,omitempty"`
}

type DispatchAvailability struct {
	AvailableDispatchQuantity int
	OpenDispatchQuantity      int
	WipQty                    int
	WipAvailableQty           int
	PendingMaterialQty        int
	ReworkDispatchQuantity    int
}

func NewProcessTaskRepository(db *gorm.DB) *ProcessTaskRepository {
	return &ProcessTaskRepository{DB: db}
}

func dispatchRecordOpenQty(record models.DispatchRecord) int {
	openQty := record.DispatchQuantity - record.ReportedQuantity - record.ScrappedQty - record.ReturnedQty - record.LineSideQty - record.WipQty
	if openQty < 0 {
		return 0
	}
	return openQty
}

func wipProcessNameForTask(stepName string) string {
	value := strings.TrimSpace(stepName)
	switch {
	case strings.Contains(value, "切"):
		return "切割片"
	case strings.Contains(value, "研磨"):
		return "研磨片"
	case strings.Contains(value, "抛光") || strings.Contains(value, "粗抛") || strings.Contains(value, "精抛"):
		return "抛光片"
	default:
		return value
	}
}

func (r *ProcessTaskRepository) UpsertByOrderAndProcess(orderNo, processCode string, targetQty int) (*models.ProcessTask, error) {
	var task models.ProcessTask
	err := r.DB.Where("production_order_no = ? AND process_code = ?", orderNo, processCode).First(&task).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		task = models.ProcessTask{
			ProductionOrderNo: orderNo,
			ProcessCode:       processCode,
			StepName:          processCode,
			TargetQuantity:    targetQty,
			DispatchStatus:    "pending",
		}
		if err := r.DB.Create(&task).Error; err != nil {
			return nil, err
		}
		return &task, nil
	}
	if err != nil {
		return nil, err
	}
	if targetQty > 0 {
		task.TargetQuantity = targetQty
		if err := r.DB.Save(&task).Error; err != nil {
			return nil, err
		}
	}
	return &task, nil
}

func (r *ProcessTaskRepository) GenerateFromRoutes(orderNo, processCode string, targetQty int, taskDate time.Time, routes []models.ProcessRoute, paramsMap map[string]string) error {
	orderNo = strings.TrimSpace(orderNo)
	processCode = strings.TrimSpace(processCode)
	if orderNo == "" {
		return errors.New("生产单号不能为空")
	}
	if processCode == "" {
		return errors.New("工艺编码不能为空")
	}
	if len(routes) == 0 {
		return errors.New("工艺路线不能为空")
	}
	if targetQty <= 0 {
		var order models.ProductionOrder
		if err := r.DB.Where("production_no = ?", orderNo).First(&order).Error; err != nil {
			return err
		}
		targetQty = order.PlanQuantity
		if targetQty <= 0 {
			targetQty = order.Quantity
		}
	}
	if targetQty < 0 {
		targetQty = 0
	}
	if taskDate.IsZero() {
		taskDate = time.Now()
	}

	return r.DB.Transaction(func(tx *gorm.DB) error {
		for _, route := range routes {
			var task models.ProcessTask
			err := tx.Where("production_order_no = ? AND process_code = ? AND sequence = ?", orderNo, processCode, route.Sequence).First(&task).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				task = models.ProcessTask{
					ProductionOrderNo: orderNo,
					ProcessCode:       processCode,
					Sequence:          route.Sequence,
					StepName:          route.StepName,
					StepGroup:         route.StepGroup,
					TargetQuantity:    targetQty,
					TaskDate:          taskDate,
					ProcessParams:     paramsMap[route.StepName],
					DispatchStatus:    "pending",
					PrintStatus:       "unprinted",
					InboundStatus:     "none",
					ReportStatus:      "none",
				}
				if err := tx.Create(&task).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				updates := map[string]interface{}{
					"step_name":       route.StepName,
					"step_group":      route.StepGroup,
					"target_quantity": targetQty,
					"task_date":       taskDate,
					"process_params":  paramsMap[route.StepName],
				}
				if strings.TrimSpace(task.DispatchStatus) == "" {
					updates["dispatch_status"] = "pending"
				}
				if err := tx.Model(&models.ProcessTask{}).Where("task_id = ?", task.TaskID).Updates(updates).Error; err != nil {
					return err
				}
				task.StepName = route.StepName
				task.StepGroup = route.StepGroup
				task.TargetQuantity = targetQty
				task.TaskDate = taskDate
				task.ProcessParams = paramsMap[route.StepName]
			}

			if err := r.replaceTaskMaterialRequirements(tx, task, targetQty); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessTaskRepository) replaceTaskMaterialRequirements(tx *gorm.DB, task models.ProcessTask, targetQty int) error {
	if err := tx.Where("task_id = ?", task.TaskID).Delete(&models.TaskMaterialRequirement{}).Error; err != nil {
		return err
	}

	var rules []models.ProcessMaterialRule
	if err := tx.Where("process_code = ? AND step_name = ? AND is_enabled = ?", task.ProcessCode, task.StepName, true).Order("material_code asc").Find(&rules).Error; err != nil {
		return err
	}
	for _, rule := range rules {
		requirement := models.TaskMaterialRequirement{
			TaskID:            task.TaskID,
			ProductionOrderNo: task.ProductionOrderNo,
			ProcessName:       task.StepName,
			MaterialID:        rule.MaterialID,
			MaterialCode:      rule.MaterialCode,
			MaterialName:      rule.MaterialName,
			Specification:     rule.Specification,
			Unit:              rule.Unit,
			RequiredQty:       float64(targetQty) * rule.UnitUsage,
			Remark:            rule.Remark,
		}
		if err := tx.Create(&requirement).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *ProcessTaskRepository) ScheduleOrderTasks(orderNo string, taskDate time.Time) error {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return errors.New("生产单号不能为空")
	}

	var order models.ProductionOrder
	if err := r.DB.Where("production_no = ?", orderNo).First(&order).Error; err != nil {
		return err
	}

	var catalog models.ProcessCatalog
	if err := r.DB.Where("catalog_id = ?", order.ProcessID).First(&catalog).Error; err != nil {
		return err
	}

	var routes []models.ProcessRoute
	if err := r.DB.Where("process_code = ?", catalog.ProcessCode).Order("sequence asc").Find(&routes).Error; err != nil {
		return err
	}
	if len(routes) == 0 {
		return errors.New("当前工艺未配置工序路线，无法生成生产任务")
	}

	targetQty := order.PlanQuantity
	if targetQty <= 0 {
		targetQty = order.Quantity
	}
	return r.GenerateFromRoutes(orderNo, catalog.ProcessCode, targetQty, taskDate, routes, map[string]string{})
}

func (r *ProcessTaskRepository) GenerateToday(orderNo string, taskDate time.Time) error {
	return r.ScheduleOrderTasks(orderNo, taskDate)
}

func (r *ProcessTaskRepository) SaveScheduleItem(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	return r.UpdateTaskSchedule(id, planDate, planQty, shift, machine, dispatchStatus)
}

func (r *ProcessTaskRepository) UpdateTaskSchedule(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	updates := map[string]interface{}{}
	if !planDate.IsZero() {
		updates["task_date"] = planDate
	}
	if planQty > 0 {
		updates["target_quantity"] = planQty
		updates["plan_quantity"] = planQty
	}
	if strings.TrimSpace(shift) != "" {
		updates["shift"] = strings.TrimSpace(shift)
	}
	if strings.TrimSpace(machine) != "" {
		updates["machine_name"] = strings.TrimSpace(machine)
	}
	if strings.TrimSpace(dispatchStatus) != "" {
		updates["dispatch_status"] = strings.TrimSpace(dispatchStatus)
	}
	if len(updates) == 0 {
		return nil
	}
	return r.DB.Model(&models.ProcessTask{}).Where("task_id = ?", id).Updates(updates).Error
}

func (r *ProcessTaskRepository) FindByID(id int) (*models.ProcessTask, error) {
	var task models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *ProcessTaskRepository) FindByIDs(ids []int) ([]models.ProcessTask, error) {
	if len(ids) == 0 {
		return []models.ProcessTask{}, nil
	}
	var tasks []models.ProcessTask
	if err := r.DB.Where("task_id IN ?", ids).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *ProcessTaskRepository) List(query ProcessTaskListQuery) ([]models.ProcessTask, error) {
	var tasks []models.ProcessTask
	tx := r.DB.Model(&models.ProcessTask{})
	if query.ProductionOrderNo != "" {
		keyword := strings.TrimSpace(query.ProductionOrderNo)
		if strings.ContainsAny(keyword, "%_") {
			tx = tx.Where("production_order_no LIKE ?", keyword)
		} else {
			tx = tx.Where("production_order_no = ?", keyword)
		}
	}
	if query.Status != "" {
		tx = tx.Where("dispatch_status = ?", query.Status)
	}
	if query.Date != nil {
		start := time.Date(query.Date.Year(), query.Date.Month(), query.Date.Day(), 0, 0, 0, 0, query.Date.Location())
		end := start.Add(24 * time.Hour)
		tx = tx.Where("task_date >= ? AND task_date < ?", start, end)
	}
	if query.StartDate != nil {
		start := time.Date(query.StartDate.Year(), query.StartDate.Month(), query.StartDate.Day(), 0, 0, 0, 0, query.StartDate.Location())
		tx = tx.Where("task_date >= ?", start)
	}
	if query.EndDate != nil {
		end := time.Date(query.EndDate.Year(), query.EndDate.Month(), query.EndDate.Day(), 0, 0, 0, 0, query.EndDate.Location()).Add(24 * time.Hour)
		tx = tx.Where("task_date < ?", end)
	}
	if err := tx.Order("task_date asc, production_order_no asc, sequence asc, task_id asc").Find(&tasks).Error; err != nil {
		return nil, err
	}

	if len(tasks) == 0 {
		return tasks, nil
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var records []models.DispatchRecord
	if err := r.DB.Where("task_id IN ?", taskIDs).Order("record_id asc").Find(&records).Error; err != nil {
		return nil, err
	}

	recordsByTaskID := make(map[int][]models.DispatchRecord)
	for _, record := range records {
		recordsByTaskID[record.TaskID] = append(recordsByTaskID[record.TaskID], record)
	}

	for index := range tasks {
		taskRecords := recordsByTaskID[tasks[index].TaskID]
		tasks[index].DispatchRecordCount = len(taskRecords)
		for _, record := range taskRecords {
			tasks[index].DispatchedQuantity += record.DispatchQuantity
			if record.DispatchNo != "" {
				if tasks[index].DispatchNo == "" {
					tasks[index].DispatchNo = record.DispatchNo
				} else {
					tasks[index].DispatchNo += ", " + record.DispatchNo
				}
			}
			if record.OperatorName != "" {
				if tasks[index].OperatorName == "" {
					tasks[index].OperatorName = record.OperatorName
				} else {
					tasks[index].OperatorName += ", " + record.OperatorName
				}
			}
		}
	}

	return tasks, nil
}

func (r *ProcessTaskRepository) CalculateDispatchAvailability(tx *gorm.DB, task models.ProcessTask) (DispatchAvailability, error) {
	db := tx
	if db == nil {
		db = r.DB
	}

	var previousSequence int
	if err := db.Model(&models.ProcessTask{}).
		Where("production_order_no = ? AND process_code = ? AND sequence < ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&previousSequence).Error; err != nil {
		return DispatchAvailability{}, err
	}

	var taskIDs []int
	if previousSequence > 0 {
		if err := db.Model(&models.ProcessTask{}).
			Where("production_order_no = ? AND process_code = ? AND sequence = ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
			Pluck("task_id", &taskIDs).Error; err != nil {
			return DispatchAvailability{}, err
		}
	}
	if len(taskIDs) == 0 {
		taskIDs = []int{task.TaskID}
	}

	var records []models.DispatchRecord
	if err := db.Where("task_id IN ?", taskIDs).Find(&records).Error; err != nil {
		return DispatchAvailability{}, err
	}

	handledQty := 0
	activeOpenQty := 0
	reworkDispatchQty := 0
	for _, record := range records {
		handledQty += record.ReportedQuantity + record.ScrappedQty + record.ReturnedQty + record.LineSideQty
		activeOpenQty += dispatchRecordOpenQty(record)
		reworkDispatchQty += record.WipQty
	}

	var progressRows []models.TaskMaterialProgress
	if err := db.Where("task_id = ?", task.TaskID).Find(&progressRows).Error; err != nil {
		return DispatchAvailability{}, err
	}
	pendingMaterialQty := 0
	for _, progress := range progressRows {
		pending := progress.PickedQty - progress.ReturnedQty - progress.ConsumedQty - progress.LineSideQty
		if pending > 0 {
			pendingMaterialQty += int(math.Ceil(pending))
		}
	}

	sourceQty := task.TargetQuantity
	wipAvailableQty := 0
	if previousSequence > 0 {
		var previousGoodQty int
		if err := db.Model(&models.ProcessTask{}).
			Where("production_order_no = ? AND process_code = ? AND sequence = ?", task.ProductionOrderNo, task.ProcessCode, previousSequence).
			Select("COALESCE(SUM(good_quantity), 0)").
			Scan(&previousGoodQty).Error; err != nil {
			return DispatchAvailability{}, err
		}
		var sameProcessWipQty int
		if err := db.Model(&models.DispatchRecord{}).
			Joins("JOIN process_tasks pt ON pt.task_id = dispatch_records.task_id").
			Where("pt.production_order_no = ? AND pt.process_code = ? AND pt.sequence = ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
			Select("COALESCE(SUM(dispatch_records.wip_qty), 0)").
			Scan(&sameProcessWipQty).Error; err != nil {
			return DispatchAvailability{}, err
		}
		wipProcessNames := []string{strings.TrimSpace(task.StepName)}
		if normalized := wipProcessNameForTask(task.StepName); normalized != "" && normalized != wipProcessNames[0] {
			wipProcessNames = append(wipProcessNames, normalized)
		}
		var pendingWipQty int
		if err := db.Model(&models.WipInventory{}).
			Where("production_order_no = ? AND next_process IN ? AND status = ? AND quantity > 0", task.ProductionOrderNo, wipProcessNames, "pending").
			Select("COALESCE(CEIL(SUM(quantity)), 0)").
			Scan(&pendingWipQty).Error; err != nil {
			return DispatchAvailability{}, err
		}
		sourceQty = previousGoodQty + sameProcessWipQty + pendingWipQty
		wipAvailableQty = sameProcessWipQty + pendingWipQty
	} else if pendingMaterialQty > 0 {
		sourceQty = pendingMaterialQty
	}

	availableQty := sourceQty - handledQty - activeOpenQty + reworkDispatchQty
	if availableQty < 0 {
		availableQty = 0
	}

	return DispatchAvailability{
		AvailableDispatchQuantity: availableQty,
		OpenDispatchQuantity:      activeOpenQty,
		WipQty:                    wipAvailableQty,
		WipAvailableQty:           wipAvailableQty,
		PendingMaterialQty:        pendingMaterialQty,
		ReworkDispatchQuantity:    reworkDispatchQty,
	}, nil
}

func (r *ProcessTaskRepository) nextDispatchNo(tx *gorm.DB) (string, error) {
	now := time.Now()
	prefix := fmt.Sprintf("PG%s", now.Format("0601")) // PG + YYMM

	var records []models.DispatchRecord
	if err := tx.Unscoped().Select("dispatch_no").Where("dispatch_no LIKE ?", prefix+"%").Find(&records).Error; err != nil {
		return "", err
	}

	pattern := regexp.MustCompile(`^` + prefix + `([0-9]{4})$`)
	maxSeq := 0
	for _, record := range records {
		matches := pattern.FindStringSubmatch(strings.TrimSpace(record.DispatchNo))
		if len(matches) != 2 {
			continue
		}
		seq, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}
		if seq > maxSeq {
			maxSeq = seq
		}
	}

	return fmt.Sprintf("%s%04d", prefix, maxSeq+1), nil
}

func (r *ProcessTaskRepository) Dispatch(taskID int, dispatchNo string, qty int, shift, machine, operator string, when time.Time, execOperator string) (string, error) {
	normalizedDispatchNo := ""
	err := r.DB.Transaction(func(tx *gorm.DB) error {
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}

		availability, err := r.CalculateDispatchAvailability(tx, task)
		if err != nil {
			return err
		}
		if qty > availability.AvailableDispatchQuantity {
			return fmt.Errorf("派工数量超出剩余可派数量，当前剩余可派数量为%d", availability.AvailableDispatchQuantity)
		}

		normalizedDispatchNo = strings.TrimSpace(dispatchNo)
		if normalizedDispatchNo == "" {
			var err error
			normalizedDispatchNo, err = r.nextDispatchNo(tx)
			if err != nil {
				return err
			}
		} else {
			var count int64
			if err := tx.Unscoped().Model(&models.DispatchRecord{}).Where("dispatch_no = ?", normalizedDispatchNo).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errors.New("派工单号已存在，请重新获取派工单号")
			}
		}
		for retry := 0; retry < 3; retry++ {
			var count int64
			if err := tx.Unscoped().Model(&models.DispatchRecord{}).Where("dispatch_no = ?", normalizedDispatchNo).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
			var err error
			normalizedDispatchNo, err = r.nextDispatchNo(tx)
			if err != nil {
				return err
			}
		}

		record := models.DispatchRecord{
			TaskID:           taskID,
			DispatchNo:       normalizedDispatchNo,
			DispatchQuantity: qty,
			MachineName:      machine,
			OperatorName:     operator,
			Shift:            shift,
			DispatchTime:     &when,
			Status:           "pending",
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", taskID).
			Updates(map[string]interface{}{
				"dispatch_status": "in_progress",
			}).Error; err != nil {
			return err
		}

		log := models.TaskLog{
			TaskID:    taskID,
			Timestamp: when,
			Content:   fmt.Sprintf("派工 %d，执行单%s", qty, normalizedDispatchNo),
			Type:      "primary",
			Operator:  execOperator,
		}
		if execOperator == "" {
			log.Operator = operator
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}

		if err := r.RecalculateTaskClosureWithTx(tx, taskID); err != nil {
			return err
		}
		return nil
	})
	return normalizedDispatchNo, err
}

func (r *ProcessTaskRepository) UpdateStatusByTaskID(taskID int, status string, operator string) error {
	status = strings.TrimSpace(status)
	if status == "" {
		return nil
	}
	allowedStatus := map[string]bool{
		"pending":          true,
		"material_missing": true,
		"unplanned":        true,
		"in_progress":      true,
		"done":             true,
	}
	if !allowedStatus[status] {
		return fmt.Errorf("invalid dispatch status: %s", status)
	}
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.ProcessTask{}).Where("task_id = ?", taskID).Update("dispatch_status", status).Error; err != nil {
			return err
		}
		if operator == "" {
			operator = "system"
		}
		remark := fmt.Sprintf("状态更新为 %s", status)
		log := models.TaskLog{
			TaskID:    taskID,
			Timestamp: time.Now(),
			Content:   remark,
			Type:      "info",
			Operator:  operator,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *ProcessTaskRepository) UpdateStatusByTaskIDWithMaterialWait(taskID int, status string, operator string, reason string, materialInfo string) error {
	status = strings.TrimSpace(status)
	if status == "" {
		return nil
	}
	allowedStatus := map[string]bool{
		"pending":          true,
		"material_missing": true,
		"unplanned":        true,
		"in_progress":      true,
		"done":             true,
	}
	if !allowedStatus[status] {
		return fmt.Errorf("invalid dispatch status: %s", status)
	}
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}
		previousStatus := strings.TrimSpace(task.DispatchStatus)
		if err := tx.Model(&models.ProcessTask{}).Where("task_id = ?", taskID).Update("dispatch_status", status).Error; err != nil {
			return err
		}
		if operator == "" {
			operator = "system"
		}
		remark := fmt.Sprintf("状态更新为 %s", status)
		if strings.TrimSpace(reason) != "" {
			remark = fmt.Sprintf("%s，原因：%s", remark, strings.TrimSpace(reason))
		}
		log := models.TaskLog{
			TaskID:    taskID,
			Timestamp: time.Now(),
			Content:   remark,
			Type:      "info",
			Operator:  operator,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}

		now := time.Now()
		switch status {
		case "material_missing":
			waitRecord := models.MaterialWaitRecord{
				TaskID:          taskID,
				Status:          "waiting",
				Reason:          strings.TrimSpace(reason),
				MaterialInfo:    strings.TrimSpace(materialInfo),
				WaitOperator:    operator,
				WaitAt:          now,
				ResolveAt:       nil,
				ResolveOperator: "",
			}
			if err := tx.Create(&waitRecord).Error; err != nil {
				return err
			}
		case "pending":
			if previousStatus == "material_missing" {
				updates := map[string]interface{}{
					"status":           "resolved",
					"resolve_operator": operator,
					"resolve_at":       now,
				}
				if err := tx.Model(&models.MaterialWaitRecord{}).
					Where("task_id = ? AND status = ?", taskID, "waiting").
					Updates(updates).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *ProcessTaskRepository) CheckMaterialByTaskID(taskID int, operator string, autoUpdate bool) (*MaterialCheckResult, error) {
	var task models.ProcessTask
	if err := r.DB.Where("task_id = ?", taskID).First(&task).Error; err != nil {
		return nil, err
	}

	orderRepo := NewProductionOrderRepository(r.DB)
	order, err := orderRepo.FindByProductionNo(task.ProductionOrderNo)
	if err != nil {
		return nil, err
	}

	availability, err := r.CalculateDispatchAvailability(nil, task)
	if err != nil {
		return nil, err
	}

	requiredQty := availability.AvailableDispatchQuantity
	if requiredQty <= 0 {
		requiredQty = task.TargetQuantity - task.DispatchedQuantity
		if requiredQty < 0 {
			requiredQty = 0
		}
	}

	var requirements []models.TaskMaterialRequirement
	if err := r.DB.Where("task_id = ?", taskID).Find(&requirements).Error; err != nil {
		return nil, err
	}

	inventoryRepo := NewMaterialInventoryRepository(r.DB)
	items := make([]MaterialCheckShortage, 0, len(requirements))
	requiredTotal := 0.0
	currentStockTotal := 0.0
	shortageLines := 0
	pendingMaterialQty := 0
	checkedBy := strings.TrimSpace(operator)
	if checkedBy == "" {
		checkedBy = "system"
	}
	checkedAt := time.Now()

	progressMap := map[uint]models.TaskMaterialProgress{}
	var progressRows []models.TaskMaterialProgress
	if err := r.DB.Where("task_id = ?", taskID).Find(&progressRows).Error; err == nil {
		for _, row := range progressRows {
			progressMap[row.MaterialID] = row
		}
	}

	for _, req := range requirements {
		var material *models.Material
		if req.MaterialID > 0 {
			material, _ = inventoryRepo.FindMaterialByID(req.MaterialID)
		}
		unitUsage := 1.0
		var rule models.ProcessMaterialRule
		if req.MaterialID > 0 {
			if err := r.DB.Where("process_code = ? AND material_id = ? AND is_enabled = ?", task.ProcessCode, req.MaterialID, true).First(&rule).Error; err == nil && rule.UnitUsage > 0 {
				unitUsage = rule.UnitUsage
			}
		}
		required := float64(requiredQty) * unitUsage
		currentStock := 0.0
		minStock := 0.0
		availableForPlan := 0.0
		materialCode := req.MaterialCode
		materialName := req.MaterialName
		specification := req.Specification
		unit := req.Unit
		if material != nil {
			currentStock = material.CurrentStock
			minStock = material.MinStock
			availableForPlan = material.CurrentStock - material.MinStock
			materialCode = material.MaterialCode
			materialName = material.MaterialName
			if specification == "" {
				specification = material.Specification
			}
			if unit == "" {
				unit = material.Unit
			}
		}
		if availableForPlan < 0 {
			availableForPlan = 0
		}
		shortage := required - availableForPlan
		isEnough := shortage <= 0.000001
		if shortage < 0 {
			shortage = 0
		}
		if !isEnough {
			shortageLines++
		}
		requiredTotal += required
		currentStockTotal += currentStock
		progress := progressMap[req.MaterialID]
		pendingLineQty := progress.PickedQty - progress.ReturnedQty - progress.ConsumedQty - progress.LineSideQty
		if pendingLineQty > 0 {
			pendingMaterialQty += int(math.Ceil(pendingLineQty))
		}
		item := MaterialCheckShortage{
			MaterialID:         req.MaterialID,
			MaterialCode:       materialCode,
			MaterialName:       materialName,
			Specification:      specification,
			Unit:               unit,
			RequiredQty:        required,
			CurrentStock:       currentStock,
			MinStock:           minStock,
			AvailableForPlan:   availableForPlan,
			ShortageQty:        shortage,
			IsEnough:           isEnough,
			LastOutboundNo:     progress.LastOutboundNo,
			PendingMaterialQty: pendingLineQty,
		}
		items = append(items, item)

		if autoUpdate {
			updates := map[string]interface{}{
				"required_qty":       required,
				"current_stock":      currentStock,
				"min_stock":          minStock,
				"available_for_plan": availableForPlan,
				"shortage_qty":       shortage,
				"is_enough":          isEnough,
				"checked_at":         checkedAt,
				"checked_by":         checkedBy,
			}
			if progress.MaterialID > 0 {
				if err := r.DB.Model(&models.TaskMaterialProgress{}).
					Where("task_id = ? AND material_id = ?", taskID, req.MaterialID).
					Updates(updates).Error; err != nil {
					return nil, err
				}
			} else {
				progressRow := models.TaskMaterialProgress{
					TaskID:            taskID,
					ProductionOrderNo: task.ProductionOrderNo,
					MaterialID:        req.MaterialID,
					MaterialCode:      materialCode,
					MaterialName:      materialName,
					RequiredQty:       required,
					ShortageQty:       shortage,
					Status:            map[bool]string{true: "done", false: "pending"}[isEnough],
					LastHandledAt:     checkedAt,
					OperatorName:      checkedBy,
				}
				if err := r.DB.Create(&progressRow).Error; err != nil {
					return nil, err
				}
			}
		}
	}

	isEnough := shortageLines == 0
	message := "物料不足，请先备料"
	if isEnough {
		message = "物料齐套，可派工"
	}

	if autoUpdate {
		nextStatus := task.DispatchStatus
		switch {
		case !isEnough:
			nextStatus = "material_missing"
		case task.DispatchStatus == "material_missing":
			nextStatus = "pending"
		}
		if nextStatus != task.DispatchStatus {
			if err := r.UpdateStatusByTaskIDWithMaterialWait(taskID, nextStatus, checkedBy, message, message); err != nil {
				return nil, err
			}
			if refreshedTask, err := r.FindByID(taskID); err == nil && refreshedTask != nil {
				task = *refreshedTask
			}
		}
	}

	return &MaterialCheckResult{
		Task:               task,
		ProductionOrder:    order,
		Items:              items,
		PendingMaterialQty: pendingMaterialQty,
		RequiredTotal:      requiredTotal,
		CurrentStockTotal:  currentStockTotal,
		MaterialLines:      len(items),
		ShortageLines:      shortageLines,
		CheckedAt:          checkedAt.Format("2006-01-02 15:04:05"),
		CheckedBy:          checkedBy,
		Message:            message,
		IsEnough:           isEnough,
		Availability:       availability,
		Requirements:       requirements,
	}, nil
}

func (r *ProcessTaskRepository) FindByDispatchNo(dispatchNo string) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("dispatch_no = ?", strings.TrimSpace(dispatchNo)).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *ProcessTaskRepository) RecalculateTaskClosure(taskID int) error {
	return r.RecalculateTaskClosureWithTx(nil, taskID)
}

func (r *ProcessTaskRepository) RecalculateTaskClosureWithTx(tx *gorm.DB, taskID int) error {
	db := tx
	if db == nil {
		db = r.DB
	}
	return db.Transaction(func(innerTx *gorm.DB) error {
		var task models.ProcessTask
		if err := innerTx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}

		type qtyResult struct {
			Value int
		}
		var reportedQty qtyResult
		if err := innerTx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(reported_quantity), 0) AS value").
			Scan(&reportedQty).Error; err != nil {
			return err
		}
		var goodQty qtyResult
		if err := innerTx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(good_quantity), 0) AS value").
			Scan(&goodQty).Error; err != nil {
			return err
		}
		var closedQty qtyResult
		if err := innerTx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(reported_quantity + returned_qty + line_side_qty + wip_qty), 0) AS value").
			Scan(&closedQty).Error; err != nil {
			return err
		}
		var activityQty qtyResult
		if err := innerTx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(reported_quantity + scrapped_qty + returned_qty + line_side_qty + wip_qty), 0) AS value").
			Scan(&activityQty).Error; err != nil {
			return err
		}

		reportClosed := closedQty.Value >= task.TargetQuantity && task.TargetQuantity > 0

		nextStatus := task.DispatchStatus
		switch {
		case reportClosed:
			nextStatus = "done"
		case activityQty.Value > 0 || task.DispatchedQuantity > 0 || task.DispatchRecordCount > 0:
			if task.DispatchStatus != "material_missing" {
				nextStatus = "in_progress"
			}
		default:
			if task.DispatchStatus != "material_missing" && task.DispatchStatus != "unplanned" {
				nextStatus = "pending"
			}
		}

		updates := map[string]interface{}{
			"reported_quantity": reportedQty.Value,
			"good_quantity":     goodQty.Value,
			"dispatch_status":   nextStatus,
		}
		if err := innerTx.Model(&models.ProcessTask{}).Where("task_id = ?", taskID).Updates(updates).Error; err != nil {
			return err
		}
		return nil
	})
}
