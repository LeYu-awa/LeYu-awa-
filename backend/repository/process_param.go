package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type ProcessParamRepository struct {
	DB *gorm.DB
}

func NewProcessParamRepository(db *gorm.DB) *ProcessParamRepository {
	return &ProcessParamRepository{DB: db}
}

func (r *ProcessParamRepository) ListTemplates(processCode string, stepName string) ([]models.ProcessParamTemplate, error) {
	var list []models.ProcessParamTemplate
	tx := r.DB.Model(&models.ProcessParamTemplate{}).Where("process_code = ?", processCode)
	if stepName != "" {
		tx = tx.Where("step_name = ?", stepName)
	}
	err := tx.Order("step_name asc, sort_order asc").Find(&list).Error
	return list, err
}

func (r *ProcessParamRepository) ReplaceTemplates(processCode string, templates []models.ProcessParamTemplate) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_code = ?", processCode).Delete(&models.ProcessParamTemplate{}).Error; err != nil {
			return err
		}
		if len(templates) > 0 {
			if err := tx.Create(&templates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessParamRepository) ListValues(processCode string) ([]models.ProcessParamValue, error) {
	var list []models.ProcessParamValue
	err := r.DB.Model(&models.ProcessParamValue{}).Where("process_code = ?", processCode).Order("step_name asc").Find(&list).Error
	return list, err
}

func (r *ProcessParamRepository) SaveValues(processCode string, values []models.ProcessParamValue) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		for _, v := range values {
			var existed models.ProcessParamValue
			err := tx.Where("process_code = ? AND step_name = ? AND param_field = ?", processCode, v.StepName, v.ParamField).First(&existed).Error
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					if err := tx.Create(&v).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			} else {
				existed.ParamValue = v.ParamValue
				existed.ParamUnit = v.ParamUnit
				if err := tx.Save(&existed).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *ProcessParamRepository) ReplaceValues(processCode string, values []models.ProcessParamValue) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_code = ?", processCode).Delete(&models.ProcessParamValue{}).Error; err != nil {
			return err
		}
		if len(values) > 0 {
			if err := tx.Create(&values).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
