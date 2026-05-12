package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"

	"gorm.io/gorm"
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

func (s *ProcessCatalogService) Ensure(code, remark string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return errors.New("process code is required")
	}

	existing, err := s.repo.FindByProcessCode(code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.repo.Create(&models.ProcessCatalog{
				ProcessCode: code,
				Remark:      strings.TrimSpace(remark),
			})
		}
		return err
	}

	return s.repo.Update(uint(existing.CatalogID), &models.ProcessCatalog{
		ProcessCode: code,
		Remark:      strings.TrimSpace(remark),
	})
}

func (s *ProcessCatalogService) DeleteByProcessCode(code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil
	}
	return s.repo.DeleteByProcessCode(code)
}

