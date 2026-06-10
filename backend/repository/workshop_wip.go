package repository

import (
	"erp-new/backend/models"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkshopWipRepository struct {
	DB *gorm.DB
}

type WorkshopWipQuery struct {
	ProductionOrderNo string
	ProcessName       string
	Status            string
	Limit             int
	Offset            int
}

func NewWorkshopWipRepository(db *gorm.DB) *WorkshopWipRepository {
	return &WorkshopWipRepository{DB: db}
}

func (r *WorkshopWipRepository) db(tx *gorm.DB) *gorm.DB {
	if tx != nil {
		return tx
	}
	return r.DB
}

func (r *WorkshopWipRepository) previousTask(tx *gorm.DB, task models.ProcessTask) (*models.ProcessTask, error) {
	db := r.db(tx)
	var previous models.ProcessTask
	err := db.Where("production_order_no = ? AND process_code = ? AND sequence < ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Order("sequence desc").
		First(&previous).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &previous, nil
}

func (r *WorkshopWipRepository) nextTask(tx *gorm.DB, task models.ProcessTask) (*models.ProcessTask, error) {
	db := r.db(tx)
	var next models.ProcessTask
	err := db.Where("production_order_no = ? AND process_code = ? AND sequence > ?", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Order("sequence asc").
		First(&next).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &next, nil
}

func (r *WorkshopWipRepository) SumAvailableForTask(tx *gorm.DB, task models.ProcessTask) (int, error) {
	previous, err := r.previousTask(tx, task)
	if err != nil || previous == nil {
		return 0, err
	}
	var total int
	err = r.db(tx).Model(&models.WorkshopWipBalance{}).
		Where("production_order_no = ? AND process_code = ? AND next_sequence = ? AND quantity > 0", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return total, err
}

func (r *WorkshopWipRepository) SumOutputByDispatchNo(tx *gorm.DB, dispatchNo string) (int, error) {
	dispatchNo = strings.TrimSpace(dispatchNo)
	if dispatchNo == "" {
		return 0, nil
	}
	var total int
	err := r.db(tx).Model(&models.WorkshopWipTransaction{}).
		Where("dispatch_no = ? AND transaction_type = ?", dispatchNo, "qualified_in").
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return total, err
}

func (r *WorkshopWipRepository) AddOutputFromSettlement(tx *gorm.DB, task models.ProcessTask, record models.DispatchRecord, qty int, operator, remark string) (int, error) {
	if qty <= 0 {
		return 0, nil
	}
	next, err := r.nextTask(tx, task)
	if err != nil || next == nil {
		return 0, err
	}
	return r.addToBalance(tx, task, *next, record.DispatchNo, qty, "qualified_in", operator, remark)
}

func (r *WorkshopWipRepository) ReturnHeldInput(tx *gorm.DB, task models.ProcessTask, record models.DispatchRecord, qty int, operator, remark string) error {
	if qty <= 0 {
		return nil
	}
	previous, err := r.previousTask(tx, task)
	if err != nil {
		return err
	}
	if previous == nil {
		return errors.New("first process cannot hold semi-finished input")
	}
	_, err = r.addToBalance(tx, *previous, task, record.DispatchNo, qty, "hold_return", operator, remark)
	return err
}

func (r *WorkshopWipRepository) RecordInputScrap(tx *gorm.DB, task models.ProcessTask, record models.DispatchRecord, qty int, operator, remark string) error {
	if qty <= 0 {
		return nil
	}
	previous, err := r.previousTask(tx, task)
	if err != nil || previous == nil {
		return err
	}
	transaction := models.WorkshopWipTransaction{
		ProductionOrderNo: task.ProductionOrderNo,
		ProcessCode:       task.ProcessCode,
		TaskID:            task.TaskID,
		DispatchNo:        record.DispatchNo,
		CompletedSequence: previous.Sequence,
		CompletedProcess:  previous.StepName,
		NextTaskID:        task.TaskID,
		NextSequence:      task.Sequence,
		NextProcess:       task.StepName,
		TransactionType:   "scrap",
		Quantity:          qty,
		OperatorName:      operator,
		Remark:            remark,
		TransactionAt:     time.Now(),
	}
	return r.db(tx).Create(&transaction).Error
}

func (r *WorkshopWipRepository) AllocateForDispatch(tx *gorm.DB, task models.ProcessTask, qty int, dispatchNo, operator string) error {
	if qty <= 0 {
		return nil
	}
	previous, err := r.previousTask(tx, task)
	if err != nil || previous == nil {
		return err
	}

	db := r.db(tx)
	var balances []models.WorkshopWipBalance
	if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("production_order_no = ? AND process_code = ? AND next_sequence = ? AND quantity > 0", task.ProductionOrderNo, task.ProcessCode, task.Sequence).
		Order("last_transaction_at asc, balance_id asc").
		Find(&balances).Error; err != nil {
		return err
	}

	remaining := qty
	for _, balance := range balances {
		if remaining <= 0 {
			break
		}
		useQty := balance.Quantity
		if useQty > remaining {
			useQty = remaining
		}
		balance.Quantity -= useQty
		balance.DispatchedQty += useQty
		balance.Status = "available"
		if balance.Quantity <= 0 {
			balance.Status = "depleted"
		}
		balance.LastSourceDispatchNo = dispatchNo
		balance.OperatorName = operator
		balance.LastTransactionAt = time.Now()
		if err := db.Save(&balance).Error; err != nil {
			return err
		}
		transaction := models.WorkshopWipTransaction{
			BalanceID:         balance.BalanceID,
			ProductionOrderNo: balance.ProductionOrderNo,
			ProcessCode:       balance.ProcessCode,
			TaskID:            task.TaskID,
			DispatchNo:        dispatchNo,
			CompletedSequence: balance.CompletedSequence,
			CompletedProcess:  balance.CompletedProcess,
			NextTaskID:        task.TaskID,
			NextSequence:      task.Sequence,
			NextProcess:       task.StepName,
			TransactionType:   "dispatch_out",
			Quantity:          useQty,
			BalanceAfter:      balance.Quantity,
			OperatorName:      operator,
			TransactionAt:     time.Now(),
		}
		if err := db.Create(&transaction).Error; err != nil {
			return err
		}
		remaining -= useQty
	}

	if remaining > 0 {
		return fmt.Errorf("车间在制品不足，当前还差%d", remaining)
	}
	return nil
}

func (r *WorkshopWipRepository) addToBalance(tx *gorm.DB, completedTask models.ProcessTask, nextTask models.ProcessTask, dispatchNo string, qty int, txType string, operator, remark string) (int, error) {
	if qty <= 0 {
		return 0, nil
	}
	db := r.db(tx)
	now := time.Now()
	productName := ""
	productSpec := ""
	var order models.ProductionOrder
	if err := db.Select("product_name", "specification").Where("production_no = ?", completedTask.ProductionOrderNo).First(&order).Error; err == nil {
		productName = order.ProductName
		productSpec = order.Specification
	}
	var balance models.WorkshopWipBalance
	err := db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("production_order_no = ? AND process_code = ? AND completed_sequence = ? AND next_sequence = ?", completedTask.ProductionOrderNo, completedTask.ProcessCode, completedTask.Sequence, nextTask.Sequence).
		First(&balance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		balance = models.WorkshopWipBalance{
			ProductionOrderNo:    completedTask.ProductionOrderNo,
			ProductName:          productName,
			ProductSpec:          productSpec,
			ProcessCode:          completedTask.ProcessCode,
			CompletedTaskID:      completedTask.TaskID,
			CompletedSequence:    completedTask.Sequence,
			CompletedProcess:     completedTask.StepName,
			NextTaskID:           nextTask.TaskID,
			NextSequence:         nextTask.Sequence,
			NextProcess:          nextTask.StepName,
			Quantity:             qty,
			LastSourceDispatchNo: dispatchNo,
			OperatorName:         operator,
			Status:               "available",
			LastTransactionAt:    now,
		}
		if err := db.Create(&balance).Error; err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	} else {
		balance.Quantity += qty
		if strings.TrimSpace(balance.ProductName) == "" {
			balance.ProductName = productName
		}
		if strings.TrimSpace(balance.ProductSpec) == "" {
			balance.ProductSpec = productSpec
		}
		balance.LastSourceDispatchNo = dispatchNo
		balance.OperatorName = operator
		balance.Status = "available"
		balance.LastTransactionAt = now
		if err := db.Save(&balance).Error; err != nil {
			return 0, err
		}
	}

	transaction := models.WorkshopWipTransaction{
		BalanceID:         balance.BalanceID,
		ProductionOrderNo: balance.ProductionOrderNo,
		ProcessCode:       balance.ProcessCode,
		TaskID:            completedTask.TaskID,
		DispatchNo:        dispatchNo,
		CompletedSequence: completedTask.Sequence,
		CompletedProcess:  completedTask.StepName,
		NextTaskID:        nextTask.TaskID,
		NextSequence:      nextTask.Sequence,
		NextProcess:       nextTask.StepName,
		TransactionType:   txType,
		Quantity:          qty,
		BalanceAfter:      balance.Quantity,
		OperatorName:      operator,
		Remark:            remark,
		TransactionAt:     now,
	}
	if err := db.Create(&transaction).Error; err != nil {
		return 0, err
	}
	return qty, nil
}

func (r *WorkshopWipRepository) List(q WorkshopWipQuery) ([]models.WorkshopWipBalance, int64, error) {
	var items []models.WorkshopWipBalance
	var total int64
	tx := r.DB.Model(&models.WorkshopWipBalance{})
	if strings.TrimSpace(q.ProductionOrderNo) != "" {
		tx = tx.Where("production_order_no LIKE ?", "%"+strings.TrimSpace(q.ProductionOrderNo)+"%")
	}
	if strings.TrimSpace(q.ProcessName) != "" {
		keyword := "%" + strings.TrimSpace(q.ProcessName) + "%"
		tx = tx.Where("completed_process LIKE ? OR next_process LIKE ?", keyword, keyword)
	}
	if strings.TrimSpace(q.Status) != "" {
		tx = tx.Where("status = ?", strings.TrimSpace(q.Status))
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if q.Limit <= 0 {
		q.Limit = 50
	}
	err := tx.Order("last_transaction_at desc, balance_id desc").Offset(q.Offset).Limit(q.Limit).Find(&items).Error
	return items, total, err
}
