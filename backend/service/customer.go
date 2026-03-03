package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/utils"
	"errors"
	"strconv"
)

type CustomerService struct {
	repo *repository.CustomerRepository
}

func NewCustomerService(repo *repository.CustomerRepository) *CustomerService {
	return &CustomerService{repo: repo}
}

type CreateCustomerInput struct {
	CustomerName  string `json:"customer_name" binding:"required"`
	CustomerCode  string `json:"customer_code"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}

type UpdateCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}

func (s *CustomerService) GetAllCustomers() ([]models.Customer, error) {
	return s.repo.FindAll()
}

func (s *CustomerService) GetCustomerByID(id uint) (*models.Customer, error) {
	return s.repo.FindByID(id)
}

func (s *CustomerService) GetCustomerByIDString(idStr string) (*models.Customer, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.repo.FindByID(uint(id))
}

func (s *CustomerService) CreateCustomer(input CreateCustomerInput) (*models.Customer, error) {
	customer := &models.Customer{
		CustomerName:  input.CustomerName,
		ContactPerson: input.ContactPerson,
		ContactPhone:  input.ContactPhone,
	}

	if input.CustomerCode == "" {
		prefix := utils.GetFirstLetter(input.CustomerName)
		if prefix == "" {
			prefix = "KH"
		}
		count, _ := s.repo.CountByPrefix(prefix)
		seq := count + 1
		customer.CustomerCode = prefix + strconv.FormatInt(seq, 10)
	} else {
		customer.CustomerCode = input.CustomerCode
	}

	err := s.repo.Create(customer)
	return customer, err
}

func (s *CustomerService) UpdateCustomer(id uint, input UpdateCustomerInput) (*models.Customer, error) {
	customer, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.CustomerName != "" {
		customer.CustomerName = input.CustomerName
	}
	if input.ContactPerson != "" {
		customer.ContactPerson = input.ContactPerson
	}
	if input.ContactPhone != "" {
		customer.ContactPhone = input.ContactPhone
	}

	err = s.repo.Update(customer)
	return customer, err
}

func (s *CustomerService) UpdateCustomerString(idStr string, input UpdateCustomerInput) (*models.Customer, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	return s.UpdateCustomer(uint(id), input)
}

func (s *CustomerService) DeleteCustomer(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.Delete(uint(id))
}
