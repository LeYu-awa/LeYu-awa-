package repository

import (
	"erp-new/backend/models"
	"sort"
	"strings"

	"gorm.io/gorm"
)

type ScheduleMachineGroup struct {
	Sequence     int
	MachineNames []string
}

type ProcessScheduleMachineRepository struct {
	DB *gorm.DB
}

func NewProcessScheduleMachineRepository(db *gorm.DB) *ProcessScheduleMachineRepository {
	return &ProcessScheduleMachineRepository{DB: db}
}

func (r *ProcessScheduleMachineRepository) ListByProductionOrderNo(orderNo string) ([]ScheduleMachineGroup, error) {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return []ScheduleMachineGroup{}, nil
	}

	var rows []models.ProcessScheduleMachine
	if err := r.DB.
		Where("production_order_no = ?", orderNo).
		Order("sequence asc").
		Order("sort_order asc").
		Order("config_id asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	grouped := make(map[int][]string)
	sequenceSet := make(map[int]struct{})
	for _, row := range rows {
		name := strings.TrimSpace(row.MachineName)
		if row.Sequence <= 0 || name == "" {
			continue
		}
		grouped[row.Sequence] = append(grouped[row.Sequence], name)
		sequenceSet[row.Sequence] = struct{}{}
	}

	sequences := make([]int, 0, len(sequenceSet))
	for sequence := range sequenceSet {
		sequences = append(sequences, sequence)
	}
	sort.Ints(sequences)

	result := make([]ScheduleMachineGroup, 0, len(sequences))
	for _, sequence := range sequences {
		result = append(result, ScheduleMachineGroup{
			Sequence:     sequence,
			MachineNames: uniqueMachineNames(grouped[sequence]),
		})
	}
	return result, nil
}

func (r *ProcessScheduleMachineRepository) ReplaceByProductionOrderNo(orderNo string, groups []ScheduleMachineGroup) error {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" {
		return nil
	}

	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().
			Where("production_order_no = ?", orderNo).
			Delete(&models.ProcessScheduleMachine{}).Error; err != nil {
			return err
		}

		sort.Slice(groups, func(i, j int) bool {
			return groups[i].Sequence < groups[j].Sequence
		})

		records := make([]models.ProcessScheduleMachine, 0)
		for _, group := range groups {
			if group.Sequence <= 0 {
				continue
			}

			names := uniqueMachineNames(group.MachineNames)
			for index, machineName := range names {
				records = append(records, models.ProcessScheduleMachine{
					ProductionOrderNo: orderNo,
					Sequence:          group.Sequence,
					MachineName:       machineName,
					SortOrder:         index + 1,
				})
			}
		}

		if len(records) == 0 {
			return nil
		}
		return tx.Create(&records).Error
	})
}

func uniqueMachineNames(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	return result
}
