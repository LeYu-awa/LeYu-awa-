package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type DispatchRepository struct {
	DB *gorm.DB
}

func NewDispatchRepository(db *gorm.DB) *DispatchRepository {
	return &DispatchRepository{DB: db}
}

func (r *DispatchRepository) ListWorkOrders(limit int) ([]models.WorkOrder, error) {
	if limit <= 0 {
		limit = 200
	}
	var list []models.WorkOrder
	err := r.DB.
		Select("work_order_id", "work_order_no", "planned_quantity", "work_status").
		Order("work_order_id desc").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *DispatchRepository) GetWorkOrderByID(id int) (*models.WorkOrder, error) {
	var wo models.WorkOrder
	err := r.DB.First(&wo, id).Error
	if err != nil {
		return nil, err
	}
	return &wo, nil
}

func (r *DispatchRepository) GetTeamByID(id int) (*models.Team, error) {
	var team models.Team
	err := r.DB.First(&team, id).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *DispatchRepository) GetEmployeeByID(id int) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.First(&emp, id).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *DispatchRepository) FindByDispatchNo(dispatchNo string) (*models.Dispatch, error) {
	var dispatch models.Dispatch
	err := r.DB.Where("dispatch_no = ?", dispatchNo).First(&dispatch).Error
	if err != nil {
		return nil, err
	}
	return &dispatch, nil
}

func (r *DispatchRepository) CreateDispatch(dispatch *models.Dispatch) error {
	return r.DB.Create(dispatch).Error
}
