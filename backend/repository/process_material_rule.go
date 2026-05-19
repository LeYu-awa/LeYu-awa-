package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type ProcessMaterialRuleRepository struct {
	DB *gorm.DB
}

func NewProcessMaterialRuleRepository(db *gorm.DB) *ProcessMaterialRuleRepository {
	return &ProcessMaterialRuleRepository{DB: db}
}

func (r *ProcessMaterialRuleRepository) List(processCode string, stepName string) ([]models.ProcessMaterialRule, error) {
	var rules []models.ProcessMaterialRule
	tx := r.DB.Model(&models.ProcessMaterialRule{}).Where("is_enabled = ?", true)
	if processCode != "" {
		tx = tx.Where("process_code = ?", processCode)
	}
	if stepName != "" {
		tx = tx.Where("step_name = ?", stepName)
	}
	return rules, tx.Order("process_code asc").Order("step_name asc").Order("material_code asc").Find(&rules).Error
}

func (r *ProcessMaterialRuleRepository) Replace(processCode string, stepName string, rules []models.ProcessMaterialRule) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_code = ? AND step_name = ?", processCode, stepName).Delete(&models.ProcessMaterialRule{}).Error; err != nil {
			return err
		}
		for index := range rules {
			rules[index].ProcessCode = processCode
			rules[index].StepName = stepName
			rules[index].IsEnabled = true
			if err := tx.Create(&rules[index]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
