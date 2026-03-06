package repository

import (
	"erp-new/backend/models"
	"gorm.io/gorm"
)

type TeamRepository struct {
	DB *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{DB: db}
}

func (r *TeamRepository) FindAll() ([]models.Team, error) {
	var teams []models.Team
	err := r.DB.Order("team_id asc").Find(&teams).Error
	return teams, err
}

func (r *TeamRepository) FindByID(id uint) (*models.Team, error) {
	var team models.Team
	err := r.DB.First(&team, "team_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *TeamRepository) FindByName(name string) (*models.Team, error) {
	var team models.Team
	err := r.DB.Where("team_name = ?", name).First(&team).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *TeamRepository) Create(team *models.Team) error {
	return r.DB.Create(team).Error
}
