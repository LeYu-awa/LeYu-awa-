package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type UserRoleRepository struct {
	DB *gorm.DB
}

func NewUserRoleRepository(db *gorm.DB) *UserRoleRepository {
	return &UserRoleRepository{DB: db}
}

func (r *UserRoleRepository) FindAll() ([]models.UserRole, error) {
	var userRoles []models.UserRole
	err := r.DB.Preload("Employee").Preload("Role").Preload("Employee.Team").Find(&userRoles).Error
	return userRoles, err
}

func (r *UserRoleRepository) Create(ur *models.UserRole) error {
	return r.DB.Create(ur).Error
}

func (r *UserRoleRepository) Update(ur *models.UserRole) error {
	return r.DB.Save(ur).Error
}

func (r *UserRoleRepository) DeleteByEmployeeID(employeeID int) error {
	return r.DB.Delete(&models.UserRole{}, "employee_id = ?", employeeID).Error
}
