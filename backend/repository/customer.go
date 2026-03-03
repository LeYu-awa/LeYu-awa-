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
	err := r.DB.Find(&customers).Error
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

func (r *CustomerRepository) Create(customer *models.Customer) error {
	return r.DB.Create(customer).Error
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
