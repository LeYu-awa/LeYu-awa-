package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type CustomerRepository struct {
	DB *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{DB: db}
}

func (r *CustomerRepository) FindAll() ([]models.Customer, error) {
	var customers []models.Customer
	err := r.DB.Order("customer_id DESC").Find(&customers).Error
	return customers, err
}

func (r *CustomerRepository) FindByID(id uint) (*models.Customer, error) {
	var customer models.Customer
	err := r.DB.First(&customer, id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepository) FindByCode(code string) (*models.Customer, error) {
	var customer models.Customer
	err := r.DB.Where("customer_code = ?", code).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepository) FindByName(name string) (*models.Customer, error) {
	var customer models.Customer
	err := r.DB.Where("customer_name = ?", name).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepository) Create(customer *models.Customer) error {
	return r.DB.Create(customer).Error
}

func (r *CustomerRepository) ExistsByCode(code string, excludeID int) (bool, error) {
	var count int64
	query := r.DB.Unscoped().Model(&models.Customer{}).Where("customer_code = ?", code)
	if excludeID > 0 {
		query = query.Where("customer_id <> ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *CustomerRepository) ListAllCodes() ([]string, error) {
	var rows []struct {
		CustomerCode string `gorm:"column:customer_code"`
	}
	err := r.DB.Unscoped().Model(&models.Customer{}).Select("customer_code").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	codes := make([]string, 0, len(rows))
	for i := range rows {
		if rows[i].CustomerCode != "" {
			codes = append(codes, rows[i].CustomerCode)
		}
	}
	return codes, nil
}

func (r *CustomerRepository) Update(customer *models.Customer) error {
	return r.DB.Save(customer).Error
}

func (r *CustomerRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Customer{}, id).Error
}

func (r *CustomerRepository) CountByPrefix(prefix string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Customer{}).
		Where("customer_code LIKE ?", prefix+"%").
		Count(&count).Error
	return count, err
}
