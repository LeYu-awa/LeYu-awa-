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

func (r *TeamRepository) Delete(id uint) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 将属于该班组的用户关联置为空
		if err := tx.Model(&models.User{}).Where("team_id = ?", id).Update("team_id", nil).Error; err != nil {
			return err
		}
		// 2. 将属于该班组的员工关联置为空
		if err := tx.Model(&models.Employee{}).Where("team_id = ?", id).Update("team_id", nil).Error; err != nil {
			return err
		}
		// 3. 删除班组
		if err := tx.Delete(&models.Team{}, "team_id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}
