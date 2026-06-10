package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type WorkshopWipService struct {
	repo *repository.WorkshopWipRepository
}

func NewWorkshopWipService(repo *repository.WorkshopWipRepository) *WorkshopWipService {
	return &WorkshopWipService{repo: repo}
}

func (s *WorkshopWipService) List(page, pageSize int, productionOrderNo, processName, status string) (map[string]interface{}, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	items, total, err := s.repo.List(repository.WorkshopWipQuery{
		ProductionOrderNo: productionOrderNo,
		ProcessName:       processName,
		Status:            status,
		Limit:             pageSize,
		Offset:            (page - 1) * pageSize,
	})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.WorkshopWipBalance{}
	}
	return map[string]interface{}{
		"data":  items,
		"total": total,
	}, nil
}
