package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type ProcessRouteService struct {
	repo *repository.ProcessRouteRepository
}

func NewProcessRouteService(repo *repository.ProcessRouteRepository) *ProcessRouteService {
	return &ProcessRouteService{repo: repo}
}

type ProcessRouteItem struct {
	Sequence  int    `json:"sequence"`
	StepName  string `json:"step_name"`
	StepGroup string `json:"step_group"`
}

type ProcessRouteInput struct {
	ProcessCode string             `json:"process_code"`
	Routes      []ProcessRouteItem `json:"routes"`
}

func (s *ProcessRouteService) List(processCode string) ([]models.ProcessRoute, error) {
	return s.repo.ListByProcessCode(processCode)
}

func (s *ProcessRouteService) Replace(input ProcessRouteInput) error {
	rows := make([]models.ProcessRoute, 0, len(input.Routes))
	for _, it := range input.Routes {
		rows = append(rows, models.ProcessRoute{
			ProcessCode: input.ProcessCode,
			Sequence:    it.Sequence,
			StepName:    it.StepName,
			StepGroup:   it.StepGroup,
		})
	}
	return s.repo.Replace(input.ProcessCode, rows)
}

