package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"strings"
)

type EquipmentService struct {
	repo *repository.EquipmentRepository
}

func NewEquipmentService(repo *repository.EquipmentRepository) *EquipmentService {
	return &EquipmentService{repo: repo}
}

func (s *EquipmentService) ListEquipments(name, category, statusText string) ([]models.Equipment, error) {
	statuses := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(statusText, ",") {
		status := strings.TrimSpace(item)
		if status == "" {
			continue
		}
		if _, exists := seen[status]; exists {
			continue
		}
		seen[status] = struct{}{}
		statuses = append(statuses, status)
	}
	return s.repo.List(name, category, statuses)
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
