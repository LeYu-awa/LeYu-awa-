package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type ProcessCatalogService struct {
	repo *repository.ProcessCatalogRepository
}

func NewProcessCatalogService(repo *repository.ProcessCatalogRepository) *ProcessCatalogService {
	return &ProcessCatalogService{repo: repo}
}

func (s *ProcessCatalogService) List() ([]models.ProcessCatalog, error) {
	return s.repo.List()
}

func (s *ProcessCatalogService) Create(code, remark string) error {
	return s.repo.Create(&models.ProcessCatalog{
		ProcessCode: code,
		Remark:      remark,
	})
}

func (s *ProcessCatalogService) Update(id uint, code, remark string) error {
	return s.repo.Update(id, &models.ProcessCatalog{
		ProcessCode: code,
		Remark:      remark,
	})
}

func (s *ProcessCatalogService) Delete(id uint) error {
	return s.repo.Delete(id)
}

