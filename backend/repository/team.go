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
		// 2. 删除该班组下的员工，避免残留为“未分组”后继续出现在业务页面
		if err := tx.Model(&models.Team{}).Where("team_leader_id IN (?)",
			tx.Model(&models.Employee{}).Select("employee_id").Where("team_id = ?", id),
		).Update("team_leader_id", nil).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Delete(&models.Employee{}, "team_id = ?", id).Error; err != nil {
			return err
		}
		// 3. 删除班组
		if err := tx.Delete(&models.Team{}, "team_id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}
