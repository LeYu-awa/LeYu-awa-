package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type RoleRepository struct {
	DB *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

func (r *RoleRepository) FindAll() ([]models.Role, error) {
	var roles []models.Role
	err := r.DB.Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *RoleRepository) FindByID(id uint) (*models.Role, error) {
	var role models.Role
	err := r.DB.Preload("Permissions").First(&role, "role_id = ?", id).Error
	return &role, err
}

func (r *RoleRepository) Create(role *models.Role) error {
	return r.DB.Create(role).Error
}

func (r *RoleRepository) Update(role *models.Role) error {
	return r.DB.Save(role).Error
}

func (r *RoleRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Role{}, "role_id = ?", id).Error
}

func (r *RoleRepository) ReplacePermissions(roleID uint, permissionIDs []int) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var role models.Role
		if err := tx.First(&role, "role_id = ?", roleID).Error; err != nil {
			return err
		}

		var permissions []models.Permission
		if len(permissionIDs) > 0 {
			if err := tx.Find(&permissions, "permission_id IN ?", permissionIDs).Error; err != nil {
				return err
			}
		}

		return tx.Model(&role).Association("Permissions").Replace(permissions)
	})
}

type PermissionRepository struct {
	DB *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{DB: db}
}

func (r *PermissionRepository) FindAll() ([]models.Permission, error) {
	var permissions []models.Permission
	err := r.DB.Find(&permissions).Error
	return permissions, err
}
