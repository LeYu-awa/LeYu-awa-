package repository

import (
	"erp-new/backend/models"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ProcessTaskRepository struct {
	DB *gorm.DB
}

type DispatchAvailability struct {
	AvailableDispatchQuantity int
	OpenDispatchQuantity      int
	WipQty                    int
	WipAvailableQty           int
	PendingMaterialQty        int
}

type ProcessTaskListQuery struct {
	Date              *time.Time
	StartDate         *time.Time
	EndDate           *time.Time
	Status            string
	ProductionOrderNo string
}

func NewProcessTaskRepository(db *gorm.DB) *ProcessTaskRepository {
	return &ProcessTaskRepository{DB: db}
}

func maxInt(value int, fallback int) int {
	if value < fallback {
		return fallback
	}
	return value
}

func dispatchRecordOpenQty(record models.DispatchRecord) int {
	return maxInt(record.DispatchQuantity-record.ReportedQuantity-record.ScrappedQty-record.ReturnedQty-record.LineSideQty-record.WipQty, 0)
}

func (r *ProcessTaskRepository) GenerateFromRoutes(orderNo, processCode string, planQty int, taskDate time.Time, routes []models.ProcessRoute, params map[string]string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var existing []models.ProcessTask
		if err := tx.Where("production_order_no = ? AND process_code = ?", orderNo, processCode).Order("task_id asc").Find(&existing).Error; err != nil {
			return err
		}

		routeBySequence := make(map[int]models.ProcessRoute, len(routes))
		for _, rt := range routes {
			routeBySequence[rt.Sequence] = rt
		}

		existingBySequence := make(map[int][]models.ProcessTask, len(existing))
		for _, task := range existing {
			if _, ok := routeBySequence[task.Sequence]; !ok {
				if task.DispatchStatus == "unplanned" || task.DispatchStatus == "pending" {
					if err := tx.Where("task_id = ?", task.TaskID).Delete(&models.ProcessTask{}).Error; err != nil {
						return err
					}
				}
				continue
			}
			existingBySequence[task.Sequence] = append(existingBySequence[task.Sequence], task)
		}

		for _, rt := range routes {
			if currentList, ok := existingBySequence[rt.Sequence]; ok && len(currentList) > 0 {
				for _, current := range currentList {
					updates := map[string]interface{}{
						"step_name":      rt.StepName,
						"step_group":     rt.StepGroup,
						"process_params": params[rt.StepName],
					}
					if current.DispatchStatus == "unplanned" || current.DispatchStatus == "pending" {
						updates["target_quantity"] = planQty
					}
					if current.TaskDate.IsZero() && !taskDate.IsZero() {
						updates["task_date"] = taskDate
						updates["dispatch_status"] = "pending"
					}
					if err := tx.Model(&models.ProcessTask{}).
						Where("task_id = ?", current.TaskID).
						Updates(updates).Error; err != nil {
						return err
					}
					current.StepName = rt.StepName
					current.StepGroup = rt.StepGroup
					if quantity, ok := updates["target_quantity"].(int); ok {
						current.TargetQuantity = quantity
					}
					if err := r.EnsureTaskMaterialRequirements(tx, current); err != nil {
						return err
					}
				}
				continue
			}

			storedTaskDate := taskDate
			if storedTaskDate.IsZero() {
				storedTaskDate = time.Now()
			}

			task := models.ProcessTask{
				ProductionOrderNo: orderNo,
				ProcessCode:       processCode,
				Sequence:          rt.Sequence,
				StepName:          rt.StepName,
				StepGroup:         rt.StepGroup,
				TargetQuantity:    planQty,
				TaskDate:          storedTaskDate,
				ProcessParams:     params[rt.StepName],
				DispatchStatus: func() string {
					if taskDate.IsZero() {
						return "unplanned"
					}
					return "pending"
				}(),
			}
			if err := tx.Create(&task).Error; err != nil {
				return err
			}
			if err := r.EnsureTaskMaterialRequirements(tx, task); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessTaskRepository) ScheduleOrderTasks(orderNo string, date time.Time) error {
	return r.DB.Model(&models.ProcessTask{}).
		Where("production_order_no = ? AND dispatch_status = ?", orderNo, "unplanned").
		Updates(map[string]interface{}{
			"task_date":       date,
			"dispatch_status": "pending",
			"shift":           gorm.Expr("CASE WHEN `shift` IS NULL OR `shift` = '' THEN ? ELSE `shift` END", "白班"),
			"machine_name":    gorm.Expr("CASE WHEN machine_name IS NULL OR machine_name = '' THEN ? ELSE machine_name END", "机台1"),
		}).Error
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
	if query.Date != nil {
		startOfDay := time.Date(query.Date.Year(), query.Date.Month(), query.Date.Day(), 0, 0, 0, 0, query.Date.Location())
		endOfDay := startOfDay.Add(24 * time.Hour)

		if query.Status == "pending" || query.Status == "material_missing" || query.Status == "" {
			tx = tx.Where("task_date < ?", endOfDay)
		} else {
			tx = tx.Where("task_date >= ? AND task_date < ?", startOfDay, endOfDay)
		}
	} else {
		if query.StartDate != nil {
			tx = tx.Where("task_date >= ?", *query.StartDate)
		}
		if query.EndDate != nil {
			endOfDay := time.Date(query.EndDate.Year(), query.EndDate.Month(), query.EndDate.Day(), 0, 0, 0, 0, query.EndDate.Location()).Add(24 * time.Hour)
			tx = tx.Where("task_date < ?", endOfDay)
		}
	}
	if query.Status != "" {
		tx = tx.Where("dispatch_status = ?", query.Status)
	}
	err := tx.Order("task_date asc").Order("sequence asc").Order("machine_name asc").Find(&tasks).Error
	if err != nil {
		return tasks, err
	}
	if len(tasks) == 0 {
		return tasks, nil
	}

	taskIDs := make([]int, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.TaskID)
	}

	var records []models.DispatchRecord
	if err := r.DB.Where("task_id IN ?", taskIDs).Order("dispatch_time asc").Find(&records).Error; err != nil {
		return tasks, err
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
	for _, record := range records {
		handledQty += record.ReportedQuantity + record.ScrappedQty + record.ReturnedQty + record.LineSideQty + record.WipQty
		activeOpenQty += dispatchRecordOpenQty(record)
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
		sourceQty = previousGoodQty + sameProcessWipQty
	} else if pendingMaterialQty > 0 {
		sourceQty = pendingMaterialQty
	}

	availableQty := sourceQty - handledQty - activeOpenQty
	if availableQty < 0 {
		availableQty = 0
	}
	if previousSequence > 0 {
		wipAvailableQty = availableQty
	}

	return DispatchAvailability{
		AvailableDispatchQuantity: availableQty,
		OpenDispatchQuantity:      activeOpenQty,
		WipQty:                    wipAvailableQty,
		WipAvailableQty:           wipAvailableQty,
		PendingMaterialQty:        pendingMaterialQty,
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
			Timestamp: time.Now(),
			Content:   fmt.Sprintf("正式派工 (派工单号: %s, 数量: %d)", normalizedDispatchNo, qty),
			Type:      "success",
			Operator:  execOperator,
		}
		return tx.Create(&log).Error
	})
	return normalizedDispatchNo, err
}

func (r *ProcessTaskRepository) FindByDispatchNo(dispatchNo string) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("dispatch_no = ?", dispatchNo).First(&record).Error
	return &record, err
}

func (r *ProcessTaskRepository) UpdateStatusByDispatchNo(dispatchNo string, status string) error {
	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id IN (?)", r.DB.Model(&models.DispatchRecord{}).Select("task_id").Where("dispatch_no = ?", dispatchNo)).
		Update("dispatch_status", status).Error
}

type MaterialCheckItem struct {
	MaterialID       uint    `json:"material_id"`
	MaterialCode     string  `json:"material_code"`
	MaterialName     string  `json:"material_name"`
	Specification    string  `json:"specification"`
	Unit             string  `json:"unit"`
	RequiredQty      float64 `json:"required_qty"`
	CurrentStock     float64 `json:"current_stock"`
	MinStock         float64 `json:"min_stock"`
	AvailableForPlan float64 `json:"available_for_plan"`
	ShortageQty      float64 `json:"shortage_qty"`
	IsEnough         bool    `json:"is_enough"`
}

type MaterialCheckResult struct {
	TaskID            int                 `json:"task_id"`
	ProductionOrderNo string              `json:"production_order_no"`
	ProcessName       string              `json:"process_name"`
	HasRequirement    bool                `json:"has_requirement"`
	IsEnough          bool                `json:"is_enough"`
	Message           string              `json:"message"`
	Items             []MaterialCheckItem `json:"items"`
}

func (r *ProcessTaskRepository) EnsureTaskMaterialRequirements(tx *gorm.DB, task models.ProcessTask) error {
	var rules []models.ProcessMaterialRule
	if err := tx.Where("process_code = ? AND step_name = ? AND is_enabled = ?", task.ProcessCode, task.StepName, true).Find(&rules).Error; err != nil {
		return err
	}

	if err := tx.Where("task_id = ?", task.TaskID).Delete(&models.TaskMaterialRequirement{}).Error; err != nil {
		return err
	}
	if len(rules) == 0 {
		return nil
	}

	for _, rule := range rules {
		requiredQty := math.Ceil(float64(task.TargetQuantity)*rule.UnitUsage*10000) / 10000
		requirement := models.TaskMaterialRequirement{
			TaskID:            task.TaskID,
			ProductionOrderNo: task.ProductionOrderNo,
			ProcessName:       task.StepName,
			MaterialID:        rule.MaterialID,
			MaterialCode:      rule.MaterialCode,
			MaterialName:      rule.MaterialName,
			Specification:     rule.Specification,
			Unit:              rule.Unit,
			RequiredQty:       requiredQty,
			Remark:            rule.Remark,
		}
		if err := tx.Create(&requirement).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *ProcessTaskRepository) CheckMaterialByTaskID(id int, operator string, autoUpdate bool) (*MaterialCheckResult, error) {
	var task models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&task).Error; err != nil {
		return nil, err
	}
	if err := r.EnsureTaskMaterialRequirements(r.DB, task); err != nil {
		return nil, err
	}

	var requirements []models.TaskMaterialRequirement
	if err := r.DB.Where("task_id = ?", id).Find(&requirements).Error; err != nil {
		return nil, err
	}

	result := &MaterialCheckResult{
		TaskID:            task.TaskID,
		ProductionOrderNo: task.ProductionOrderNo,
		ProcessName:       task.StepName,
		HasRequirement:    len(requirements) > 0,
		IsEnough:          true,
		Items:             []MaterialCheckItem{},
	}
	if len(requirements) == 0 {
		result.IsEnough = false
		result.Message = "暂无物料需求，需先维护任务用料后才能自动齐套检查"
		return result, nil
	}

	type materialRequirementSummary struct {
		MaterialID    uint
		MaterialCode  string
		MaterialName  string
		Specification string
		Unit          string
		RequiredQty   float64
	}

	summaryMap := make(map[string]*materialRequirementSummary)
	orderedCodes := make([]string, 0)
	for _, requirement := range requirements {
		key := strings.TrimSpace(requirement.MaterialCode)
		if key == "" {
			key = fmt.Sprintf("ID:%d", requirement.MaterialID)
		}
		if _, ok := summaryMap[key]; !ok {
			orderedCodes = append(orderedCodes, key)
			summaryMap[key] = &materialRequirementSummary{
				MaterialID:    requirement.MaterialID,
				MaterialCode:  requirement.MaterialCode,
				MaterialName:  requirement.MaterialName,
				Specification: requirement.Specification,
				Unit:          requirement.Unit,
			}
		}
		summaryMap[key].RequiredQty += requirement.RequiredQty
	}

	missingParts := make([]string, 0)
	for _, key := range orderedCodes {
		summary := summaryMap[key]
		var material models.Material
		if summary.MaterialCode != "" {
			if err := r.DB.Where("material_code = ?", summary.MaterialCode).First(&material).Error; err != nil {
				return nil, err
			}
		} else if err := r.DB.Where("id = ?", summary.MaterialID).First(&material).Error; err != nil {
			return nil, err
		}
		availableForPlan := material.CurrentStock - material.MinStock
		if availableForPlan < 0 {
			availableForPlan = 0
		}
		shortageQty := summary.RequiredQty - availableForPlan
		if shortageQty < 0 {
			shortageQty = 0
		}
		isEnough := shortageQty <= 0
		if !isEnough {
			result.IsEnough = false
			missingParts = append(missingParts, fmt.Sprintf("%s缺%.2f%s", summary.MaterialName, shortageQty, summary.Unit))
		}
		result.Items = append(result.Items, MaterialCheckItem{
			MaterialID:       summary.MaterialID,
			MaterialCode:     summary.MaterialCode,
			MaterialName:     summary.MaterialName,
			Specification:    summary.Specification,
			Unit:             summary.Unit,
			RequiredQty:      summary.RequiredQty,
			CurrentStock:     material.CurrentStock,
			MinStock:         material.MinStock,
			AvailableForPlan: availableForPlan,
			ShortageQty:      shortageQty,
			IsEnough:         isEnough,
		})
	}

	if result.IsEnough {
		result.Message = "物料齐套，可派工"
	} else {
		result.Message = "物料不足：" + strings.Join(missingParts, "；")
	}

	if autoUpdate {
		if result.IsEnough {
			if task.DispatchStatus == "material_missing" {
				if err := r.UpdateStatusByTaskIDWithMaterialWait(id, "pending", operator, "", ""); err != nil {
					return nil, err
				}
			}
		} else {
			if err := r.UpdateStatusByTaskIDWithMaterialWait(id, "material_missing", operator, result.Message, result.Message); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

func (r *ProcessTaskRepository) RecalculateTaskClosure(taskID int) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}

		var materialWaitCount int64
		if err := tx.Model(&models.MaterialWaitRecord{}).Where("task_id = ? AND status = ?", taskID, "waiting").Count(&materialWaitCount).Error; err != nil {
			return err
		}
		if materialWaitCount > 0 {
			return tx.Model(&models.ProcessTask{}).Where("task_id = ?", taskID).Updates(map[string]interface{}{
				"dispatch_status": "material_missing",
			}).Error
		}

		var requirementCount int64
		if err := tx.Model(&models.TaskMaterialRequirement{}).Where("task_id = ?", taskID).Count(&requirementCount).Error; err != nil {
			return err
		}
		var doneMaterialCount int64
		if requirementCount > 0 {
			if err := tx.Model(&models.TaskMaterialProgress{}).Where("task_id = ? AND status = ?", taskID, "done").Count(&doneMaterialCount).Error; err != nil {
				return err
			}
		}
		materialClosed := requirementCount == 0 || doneMaterialCount >= requirementCount

		var closedQty struct {
			Value int
		}
		if err := tx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(reported_quantity + returned_qty), 0) AS value").
			Scan(&closedQty).Error; err != nil {
			return err
		}

		var activityQty struct {
			Value int
		}
		if err := tx.Model(&models.DispatchRecord{}).
			Where("task_id = ?", taskID).
			Select("COALESCE(SUM(reported_quantity + scrapped_qty + returned_qty + line_side_qty + wip_qty), 0) AS value").
			Scan(&activityQty).Error; err != nil {
			return err
		}

		reportClosed := closedQty.Value >= task.TargetQuantity && task.TargetQuantity > 0

		dispatchStatus := task.DispatchStatus
		switch {
		case reportClosed && materialClosed:
			dispatchStatus = "done"
		case activityQty.Value > 0 || task.InboundQty > 0:
			dispatchStatus = "partial"
		default:
			dispatchStatus = "in_progress"
		}

		inboundStatus := "none"
		switch {
		case task.InboundQty <= 0:
			inboundStatus = "none"
		case task.GoodQuantity > 0 && task.InboundQty >= task.GoodQuantity:
			inboundStatus = "completed"
		default:
			inboundStatus = "partial"
		}

		reportStatus := "none"
		if task.ReportedQuantity > 0 {
			reportStatus = "reported"
		}

		return tx.Model(&models.ProcessTask{}).Where("task_id = ?", taskID).Updates(map[string]interface{}{
			"dispatch_status": dispatchStatus,
			"inbound_status":  inboundStatus,
			"report_status":   reportStatus,
		}).Error
	})
}

func (r *ProcessTaskRepository) UpdateStatusByTaskID(id int, status string, operator string) error {
	return r.UpdateStatusByTaskIDWithMaterialWait(id, status, operator, "", "")
}

func (r *ProcessTaskRepository) UpdateStatusByTaskIDWithMaterialWait(id int, status string, operator string, reason string, materialInfo string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", id).First(&task).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", id).
			Update("dispatch_status", status).Error; err != nil {
			return err
		}

		logContent := "更新状态为: " + status
		if status == "material_missing" {
			logContent = "标记为 待料(缺料)"
			if reason != "" {
				logContent += "，原因：" + reason
			}
		} else if status == "pending" {
			logContent = "更新为 待派工"
		} else if status == "in_progress" {
			logContent = "开始生产"
		} else if status == "done" {
			logContent = "完成派工"
		}

		logType := "primary"
		if status == "material_missing" {
			logType = "danger"
		} else if status == "done" {
			logType = "success"
		}

		if status == "material_missing" {
			waitRecord := models.MaterialWaitRecord{
				TaskID:            task.TaskID,
				ProductionOrderNo: task.ProductionOrderNo,
				ProcessName:       task.StepName,
				Reason:            reason,
				MaterialInfo:      materialInfo,
				Status:            "waiting",
				WaitOperator:      operator,
				WaitAt:            time.Now(),
			}
			if err := tx.Create(&waitRecord).Error; err != nil {
				return err
			}
		}

		if status == "pending" {
			now := time.Now()
			if err := tx.Model(&models.MaterialWaitRecord{}).
				Where("task_id = ? AND status = ?", id, "waiting").
				Updates(map[string]interface{}{
					"status":           "resolved",
					"resolve_operator": operator,
					"resolve_at":       &now,
				}).Error; err != nil {
				return err
			}
		}

		log := models.TaskLog{
			TaskID:    id,
			Timestamp: time.Now(),
			Content:   logContent,
			Type:      logType,
			Operator:  operator,
		}
		return tx.Create(&log).Error
	})
}

func (r *ProcessTaskRepository) UpdateTaskSchedule(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	updates := map[string]interface{}{}
	if dispatchStatus == "unplanned" {
		updates["dispatch_status"] = "unplanned"
		if !planDate.IsZero() {
			updates["task_date"] = planDate
		}
		if shift != "" {
			updates["shift"] = shift
		}
		if machine != "" {
			updates["machine_name"] = machine
		}
	} else {
		if dispatchStatus == "pending" || dispatchStatus == "material_missing" {
			updates["dispatch_status"] = dispatchStatus
		}
		if !planDate.IsZero() {
			updates["task_date"] = planDate
			if dispatchStatus == "material_missing" {
				updates["dispatch_status"] = "material_missing"
			} else {
				updates["dispatch_status"] = "pending"
			}
		}
		if shift != "" {
			updates["shift"] = shift
		}
		if machine != "" {
			updates["machine_name"] = machine
		}
	}
	if planQty > 0 {
		updates["target_quantity"] = planQty
	}
	if len(updates) == 0 {
		return nil
	}
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", id).
			Updates(updates).Error; err != nil {
			return err
		}
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", id).First(&task).Error; err != nil {
			return err
		}
		return r.EnsureTaskMaterialRequirements(tx, task)
	})
}

func (r *ProcessTaskRepository) CloneTaskWithSchedule(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	var src models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&src).Error; err != nil {
		return err
	}

	clone := src
	clone.TaskID = 0
	clone.DispatchStatus = "pending"
	clone.GoodQuantity = 0
	clone.DefectQuantity = 0
	clone.ReportedQuantity = 0
	clone.ReportStatus = "none"
	clone.InboundStatus = "none"
	clone.InboundQty = 0
	clone.PrintStatus = "unprinted"
	clone.PrintedAt = nil

	if planQty > 0 {
		clone.TargetQuantity = planQty
	}
	if !planDate.IsZero() {
		clone.TaskDate = planDate
	}
	if shift != "" {
		clone.Shift = shift
	}
	if machine != "" {
		clone.MachineName = machine
	}
	if dispatchStatus == "material_missing" {
		clone.DispatchStatus = "material_missing"
	} else if dispatchStatus == "unplanned" {
		clone.DispatchStatus = "unplanned"
	}

	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&clone).Error; err != nil {
			return err
		}
		return r.EnsureTaskMaterialRequirements(tx, clone)
	})
}

func (r *ProcessTaskRepository) SaveScheduleItem(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	var src models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&src).Error; err != nil {
		return err
	}

	if !planDate.IsZero() && shift != "" && machine != "" {
		var matched models.ProcessTask
		err := r.DB.
			Where("production_order_no = ? AND sequence = ? AND task_date = ? AND shift = ? AND machine_name = ? AND dispatch_status <> ?",
				src.ProductionOrderNo, src.Sequence, planDate, shift, machine, "done").
			Order("task_id desc").
			First(&matched).Error
		if err == nil {
			// If we matched an existing scheduled task, we update its quantity directly to the new requested quantity,
			// instead of cloning or adding to it, to ensure idempotency.
			return r.UpdateTaskSchedule(matched.TaskID, planDate, planQty, shift, machine, dispatchStatus)
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}
	}

	// 如果源任务尚未分配机台，或者状态为未计划（即它是原始占位任务），直接更新它，避免产生多余的克隆数据
	if src.DispatchStatus == "unplanned" || (src.MachineName == "" && src.Shift == "") || (src.MachineName == "机台1" && src.Shift == "白班") {
		return r.UpdateTaskSchedule(src.TaskID, planDate, planQty, shift, machine, dispatchStatus)
	}

	// Make sure we only clone if it's really necessary to split a task. But normally, saving schedule should be idempotent.
	// Since we already matched existing by date+shift+machine above, if it reaches here it means it's a new date/shift/machine combination
	// that we are splitting from an existing pending task.
	return r.CloneTaskWithSchedule(id, planDate, planQty, shift, machine, dispatchStatus)
}

func (r *ProcessTaskRepository) GenerateToday(orderNo string, date time.Time) error {
	if orderNo != "" {
		r.DB.Model(&models.ProcessTask{}).
			Where("production_order_no = ? AND dispatch_status = ?", orderNo, "unplanned").
			Updates(map[string]interface{}{
				"task_date":       date,
				"dispatch_status": "pending",
				"shift":           gorm.Expr("CASE WHEN `shift` IS NULL OR `shift` = '' THEN ? ELSE `shift` END", "白班"),
				"machine_name":    gorm.Expr("CASE WHEN machine_name IS NULL OR machine_name = '' THEN ? ELSE machine_name END", "机台1"),
			})
	}

	tx := r.DB.Model(&models.ProcessTask{}).
		Where("task_date = ?", date).
		Where("dispatch_status = ?", "unplanned")
	if orderNo != "" {
		tx = tx.Where("production_order_no = ?", orderNo)
	}
	return tx.Updates(map[string]interface{}{
		"dispatch_status": "pending",
		"shift":           gorm.Expr("CASE WHEN `shift` IS NULL OR `shift` = '' THEN ? ELSE `shift` END", "白班"),
		"machine_name":    gorm.Expr("CASE WHEN machine_name IS NULL OR machine_name = '' THEN ? ELSE machine_name END", "机台1"),
	}).Error
}
