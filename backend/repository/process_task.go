package repository

import (
	"erp-new/backend/models"
	"fmt"
	"time"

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

func NewProcessTaskRepository(db *gorm.DB) *ProcessTaskRepository {
	return &ProcessTaskRepository{DB: db}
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
		tx = tx.Where("production_order_no = ?", query.ProductionOrderNo)
	}
	if query.Date != nil {
		startOfDay := time.Date(query.Date.Year(), query.Date.Month(), query.Date.Day(), 0, 0, 0, 0, query.Date.Location())
		endOfDay := startOfDay.Add(24 * time.Hour)

		if query.Status == "pending" || query.Status == "material_missing" || query.Status == "" {
			// Include all past delayed tasks up to the end of the selected day
			tx = tx.Where("task_date < ?", endOfDay)
		} else {
			// For other specific statuses (like done, in_progress), only show the exact day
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
	return tasks, err
}

func (r *ProcessTaskRepository) Dispatch(taskID int, dispatchNo string, qty int, shift, machine, operator string, when time.Time, execOperator string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 获取大派工单
		var task models.ProcessTask
		if err := tx.Where("task_id = ?", taskID).First(&task).Error; err != nil {
			return err
		}

		// 2. 创建小派工单 (DispatchRecord)
		record := models.DispatchRecord{
			TaskID:           taskID,
			DispatchNo:       dispatchNo,
			DispatchQuantity: qty,
			MachineName:      machine,
			OperatorName:     operator,
			Shift:            shift,
			DispatchTime:     &when,
			Status:           "pending", // 小派工单状态：待报工
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}

		// 3. 更新大派工单状态为进行中
		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", taskID).
			Updates(map[string]interface{}{
				"dispatch_status": "in_progress",
			}).Error; err != nil {
			return err
		}

		// 4. 记录日志
		log := models.TaskLog{
			TaskID:    taskID,
			Timestamp: time.Now(),
			Content:   fmt.Sprintf("正式派工 (派工单号: %s, 数量: %d)", dispatchNo, qty),
			Type:      "success",
			Operator:  execOperator,
		}
		return tx.Create(&log).Error
	})
}

func (r *ProcessTaskRepository) FindByDispatchNo(dispatchNo string) (*models.DispatchRecord, error) {
	var record models.DispatchRecord
	err := r.DB.Preload("ProcessTask").Where("dispatch_no = ?", dispatchNo).First(&record).Error
	return &record, err
}

func (r *ProcessTaskRepository) UpdateStatusByDispatchNo(dispatchNo string, status string) error {
	// Not used much anymore, dispatch status is managed via report.
	return nil
}

func (r *ProcessTaskRepository) UpdateStatusByTaskID(id int, status string, operator string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.ProcessTask{}).
			Where("task_id = ?", id).
			Update("dispatch_status", status).Error; err != nil {
			return err
		}

		logContent := "更新状态为: " + status
		if status == "material_missing" {
			logContent = "标记为 待料(缺料)"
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
	return r.DB.Model(&models.ProcessTask{}).
		Where("task_id = ?", id).
		Updates(updates).Error
}

func (r *ProcessTaskRepository) CloneTaskWithSchedule(id int, planDate time.Time, planQty int, shift, machine, dispatchStatus string) error {
	var src models.ProcessTask
	if err := r.DB.Where("task_id = ?", id).First(&src).Error; err != nil {
		return err
	}

	clone := src
	clone.TaskID = 0

	if planQty > 0 {
		clone.TargetQuantity = planQty
	}

	if dispatchStatus == "unplanned" {
		clone.DispatchStatus = "unplanned"
		if !planDate.IsZero() {
			clone.TaskDate = planDate
		}
		if shift != "" {
			clone.Shift = shift
		}
		if machine != "" {
			clone.MachineName = machine
		}
	} else {
		if dispatchStatus == "material_missing" {
			clone.DispatchStatus = "material_missing"
		} else {
			clone.DispatchStatus = "pending"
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
	}

	return r.DB.Create(&clone).Error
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
