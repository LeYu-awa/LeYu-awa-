package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type SupplierService struct {
	repo *repository.SupplierRepository
}

func NewSupplierService(repo *repository.SupplierRepository) *SupplierService {
	return &SupplierService{repo: repo}
}

func (s *SupplierService) ListSuppliers(name, code string) ([]models.Supplier, error) {
	return s.repo.List(name, code)
}

func (s *SupplierService) GetSupplierByID(id uint) (*models.Supplier, error) {
	return s.repo.FindByID(id)
}

func (s *SupplierService) CreateSupplier(item *models.Supplier) error {
	return s.repo.Create(item)
}

func (s *SupplierService) UpdateSupplier(item *models.Supplier) error {
	return s.repo.Update(item)
}

func (s *SupplierService) DeleteSupplier(id uint) error {
	return s.repo.Delete(id)
}
