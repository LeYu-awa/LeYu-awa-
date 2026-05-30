package repository

import (
	"erp-new/backend/models"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

type EmployeeRepository struct {
	DB *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{DB: db}
}

func (r *EmployeeRepository) FindAll() ([]models.Employee, error) {
	var employees []models.Employee
	err := r.DB.
		Order("employee_id asc").
		Preload("Team").
		Find(&employees).Error
	return employees, err
}

func (r *EmployeeRepository) FindByTeamID(teamID uint) ([]models.Employee, error) {
	var employees []models.Employee
	err := r.DB.
		Where("team_id = ?", teamID).
		Order("employee_id asc").
		Preload("Team").
		Find(&employees).Error
	return employees, err
}

func (r *EmployeeRepository) FindByNo(employeeNo string) (*models.Employee, error) {
	var employee models.Employee
	err := r.DB.Where("employee_no = ?", employeeNo).First(&employee).Error
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *EmployeeRepository) FindByName(employeeName string) (*models.Employee, error) {
	var employee models.Employee
	err := r.DB.Where("employee_name = ?", employeeName).First(&employee).Error
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *EmployeeRepository) Create(employee *models.Employee) error {
	return r.DB.Create(employee).Error
}

func (r *EmployeeRepository) BatchCreate(employees []models.Employee) error {
	if len(employees) == 0 {
		return nil
	}
	return r.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&employees).Error
	})
}

func (r *EmployeeRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Team{}).Where("team_leader_id = ?", id).Update("team_leader_id", nil).Error; err != nil {
			return err
		}
		return tx.Unscoped().Delete(&models.Employee{}, "employee_id = ?", id).Error
	})
}

func (r *EmployeeRepository) NextEmployeeNo() (string, error) {
	var employee models.Employee
	err := r.DB.Unscoped().Order("employee_id desc").First(&employee).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "E001", nil
		}
		return "", err
	}
	var index int
	_, scanErr := fmt.Sscanf(employee.EmployeeNo, "E%d", &index)
	if scanErr != nil || index < 0 {
		index = 0
	}
	return fmt.Sprintf("E%03d", index+1), nil
}
