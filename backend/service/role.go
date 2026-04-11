package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type RoleService struct {
	repo           *repository.RoleRepository
	permissionRepo *repository.PermissionRepository
}

func NewRoleService(repo *repository.RoleRepository, permissionRepo *repository.PermissionRepository) *RoleService {
	return &RoleService{repo: repo, permissionRepo: permissionRepo}
}

func (s *RoleService) GetAllRoles() ([]models.Role, error) {
	return s.repo.FindAll()
}

func (s *RoleService) CreateRole(name string, description string) (*models.Role, error) {
	role := &models.Role{
		RoleName:    name,
		Description: description,
	}
	err := s.repo.Create(role)
	return role, err
}

func (s *RoleService) UpdateRole(id uint, name string, description string) (*models.Role, error) {
	role, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	role.RoleName = name
	role.Description = description
	err = s.repo.Update(role)
	return role, err
}

func (s *RoleService) DeleteRole(id uint) error {
	return s.repo.Delete(id)
}

func (s *RoleService) SetRolePermissions(roleID uint, permissionIDs []int) error {
	return s.repo.ReplacePermissions(roleID, permissionIDs)
}

func (s *RoleService) GetAllPermissions() ([]models.Permission, error) {
	return s.permissionRepo.FindAll()
}
