package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type TeamService struct {
	repo *repository.TeamRepository
}

func NewTeamService(repo *repository.TeamRepository) *TeamService {
	return &TeamService{repo: repo}
}

type CreateTeamInput struct {
	TeamName string `json:"team_name" binding:"required"`
}

func (s *TeamService) GetAllTeams() ([]models.Team, error) {
	return s.repo.FindAll()
}

func (s *TeamService) CreateTeam(input CreateTeamInput) (*models.Team, error) {
	name := strings.TrimSpace(input.TeamName)
	if name == "" {
		return nil, errors.New("team_name is required")
	}
	_, err := s.repo.FindByName(name)
	if err == nil {
		return nil, errors.New("team already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	team := &models.Team{TeamName: name}
	if err := s.repo.Create(team); err != nil {
		return nil, err
	}
	return team, nil
}

func (s *TeamService) DeleteTeam(id uint) error {
	return s.repo.Delete(id)
}
