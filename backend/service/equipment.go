package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type EquipmentService struct {
	repo *repository.EquipmentRepository
}

func NewEquipmentService(repo *repository.EquipmentRepository) *EquipmentService {
	return &EquipmentService{repo: repo}
}

func (s *EquipmentService) ListEquipments(name, category string) ([]models.Equipment, error) {
	return s.repo.List(name, category)
}

func (s *EquipmentService) GetEquipmentByID(id uint) (*models.Equipment, error) {
	return s.repo.FindByID(id)
}

func (s *EquipmentService) CreateEquipment(item *models.Equipment) error {
	return s.repo.Create(item)
}

func (s *EquipmentService) UpdateEquipment(item *models.Equipment) error {
	return s.repo.Update(item)
}

func (s *EquipmentService) DeleteEquipment(id uint) error {
	return s.repo.Delete(id)
}
