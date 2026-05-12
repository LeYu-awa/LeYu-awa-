package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type ProcessRepository struct {
	DB *gorm.DB
}

func NewProcessRepository(db *gorm.DB) *ProcessRepository {
	return &ProcessRepository{DB: db}
}

type ProcessQuery struct {
	Name          string
	ProcessCode   string
	MaterialCode  string
	ProductType   string
	Customer      string
	Specification string
}

func (r *ProcessRepository) FindAll(query ProcessQuery) ([]models.Process, error) {
	var processes []models.Process
	tx := r.DB.Preload("Parameters").Order("process_id desc")
	if query.Name != "" {
		tx = tx.Where("process_name LIKE ?", "%"+query.Name+"%")
	}
	if query.ProcessCode != "" {
		tx = tx.Where("process_code LIKE ?", "%"+query.ProcessCode+"%")
	}
	if query.ProductType != "" {
		tx = tx.Where("product_type LIKE ?", "%"+query.ProductType+"%")
	}
	if query.MaterialCode != "" {
		tx = tx.Where("EXISTS (SELECT 1 FROM process_parameters pp WHERE pp.process_id = processes.process_id AND pp.param_name = ? AND pp.param_value LIKE ?)", "material_code", "%"+query.MaterialCode+"%")
	}
	if query.Customer != "" {
		tx = tx.Where("EXISTS (SELECT 1 FROM process_parameters pp WHERE pp.process_id = processes.process_id AND pp.param_name = ? AND pp.param_value LIKE ?)", "customer", "%"+query.Customer+"%")
	}
	if query.Specification != "" {
		tx = tx.Where("EXISTS (SELECT 1 FROM process_parameters pp WHERE pp.process_id = processes.process_id AND pp.param_name = ? AND pp.param_value LIKE ?)", "specification", "%"+query.Specification+"%")
	}
	err := tx.Find(&processes).Error
	return processes, err
}

func (r *ProcessRepository) FindByID(id uint) (*models.Process, error) {
	var process models.Process
	err := r.DB.Preload("Parameters").First(&process, "process_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &process, nil
}

func (r *ProcessRepository) FindByCode(processCode string) (*models.Process, error) {
	var process models.Process
	err := r.DB.Preload("Parameters").First(&process, "process_code = ?", processCode).Error
	if err != nil {
		return nil, err
	}
	return &process, nil
}

func (r *ProcessRepository) CreateWithParams(process *models.Process, params map[string]string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(process).Error; err != nil {
			return err
		}
		rows := make([]models.ProcessParameter, 0, len(params))
		for key, value := range params {
			rows = append(rows, models.ProcessParameter{
				ProcessID:   process.ProcessID,
				ProcessStep: "custom",
				ParamName:   key,
				ParamValue:  value,
			})
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessRepository) UpdateWithParams(id uint, process *models.Process, params map[string]string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Process{}).Where("process_id = ?", id).Updates(process).Error; err != nil {
			return err
		}
		if err := tx.Where("process_id = ?", id).Delete(&models.ProcessParameter{}).Error; err != nil {
			return err
		}
		rows := make([]models.ProcessParameter, 0, len(params))
		for key, value := range params {
			rows = append(rows, models.ProcessParameter{
				ProcessID:   int(id),
				ProcessStep: "custom",
				ParamName:   key,
				ParamValue:  value,
			})
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *ProcessRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("process_id = ?", id).Delete(&models.ProcessParameter{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Process{}, "process_id = ?", id).Error
	})
}
