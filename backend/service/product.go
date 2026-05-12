package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"strings"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

var (
	ErrProductNameRequired = errors.New("product name is required")
	ErrProductCodeExists   = errors.New("product code already exists")
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

type CreateProductInput struct {
	ProductName        string `json:"product_name"`
	ProductCode        string `json:"product_code"`
	Specification      string `json:"specification"`
	ProductType        string `json:"product_type"`
	Unit               string `json:"unit"`
	DefaultProcessID   *int   `json:"default_process_id"`
	DefaultProcessCode string `json:"default_process_code"`
	Remark             string `json:"remark"`
	IsEnabled          *bool  `json:"is_enabled"`
}

type UpdateProductInput struct {
	ProductName        string `json:"product_name"`
	ProductCode        string `json:"product_code"`
	Specification      string `json:"specification"`
	ProductType        string `json:"product_type"`
	Unit               string `json:"unit"`
	DefaultProcessID   *int   `json:"default_process_id"`
	DefaultProcessCode string `json:"default_process_code"`
	Remark             string `json:"remark"`
	IsEnabled          *bool  `json:"is_enabled"`
}

func (s *ProductService) ListProducts(keyword, productType, enabledRaw string) ([]models.Product, error) {
	var enabled *bool
	text := strings.TrimSpace(strings.ToLower(enabledRaw))
	if text != "" {
		value := text == "1" || text == "true" || text == "yes"
		enabled = &value
	}
	return s.repo.List(keyword, productType, enabled)
}

func (s *ProductService) GetProductByID(id uint) (*models.Product, error) {
	return s.repo.FindByID(id)
}

func (s *ProductService) GetProductByCode(code string) (*models.Product, error) {
	return s.repo.FindByCode(code)
}

func (s *ProductService) CreateProduct(input CreateProductInput) (*models.Product, error) {
	productName := strings.TrimSpace(input.ProductName)
	if productName == "" {
		return nil, ErrProductNameRequired
	}

	productCode := strings.ToUpper(strings.TrimSpace(input.ProductCode))
	if productCode != "" {
		exists, err := s.repo.ExistsByCode(productCode, 0)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrProductCodeExists
		}
	} else {
		nextCode, err := s.generateNextProductCode()
		if err != nil {
			return nil, err
		}
		productCode = nextCode
	}

	isEnabled := true
	if input.IsEnabled != nil {
		isEnabled = *input.IsEnabled
	}

	item := &models.Product{
		ProductName:        productName,
		ProductCode:        productCode,
		Specification:      strings.TrimSpace(input.Specification),
		ProductType:        strings.TrimSpace(input.ProductType),
		Unit:               pickFirstNonEmpty(input.Unit, "PCS"),
		DefaultProcessCode: strings.TrimSpace(input.DefaultProcessCode),
		Remark:             strings.TrimSpace(input.Remark),
		IsEnabled:          isEnabled,
	}
	if input.DefaultProcessID != nil && *input.DefaultProcessID > 0 {
		item.DefaultProcessID = input.DefaultProcessID
	}

	err := s.repo.Create(item)
	if err != nil {
		if isDuplicateProductCodeError(err) {
			return nil, ErrProductCodeExists
		}
		return nil, err
	}
	return item, nil
}

func (s *ProductService) UpdateProduct(id uint, input UpdateProductInput) (*models.Product, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(input.ProductName) != "" {
		item.ProductName = strings.TrimSpace(input.ProductName)
	}
	if strings.TrimSpace(input.ProductCode) != "" {
		productCode := strings.ToUpper(strings.TrimSpace(input.ProductCode))
		if productCode != item.ProductCode {
			exists, existsErr := s.repo.ExistsByCode(productCode, item.ProductID)
			if existsErr != nil {
				return nil, existsErr
			}
			if exists {
				return nil, ErrProductCodeExists
			}
			item.ProductCode = productCode
		}
	}
	if input.Specification != "" {
		item.Specification = strings.TrimSpace(input.Specification)
	}
	if input.ProductType != "" {
		item.ProductType = strings.TrimSpace(input.ProductType)
	}
	if input.Unit != "" {
		item.Unit = strings.TrimSpace(input.Unit)
	}
	if input.DefaultProcessID != nil {
		if *input.DefaultProcessID > 0 {
			item.DefaultProcessID = input.DefaultProcessID
		} else {
			item.DefaultProcessID = nil
		}
	}
	if input.DefaultProcessCode != "" || strings.TrimSpace(item.DefaultProcessCode) != "" {
		item.DefaultProcessCode = strings.TrimSpace(input.DefaultProcessCode)
	}
	if input.Remark != "" || strings.TrimSpace(item.Remark) != "" {
		item.Remark = strings.TrimSpace(input.Remark)
	}
	if input.IsEnabled != nil {
		item.IsEnabled = *input.IsEnabled
	}

	if strings.TrimSpace(item.ProductName) == "" {
		return nil, ErrProductNameRequired
	}

	if err := s.repo.Update(item); err != nil {
		if isDuplicateProductCodeError(err) {
			return nil, ErrProductCodeExists
		}
		return nil, err
	}
	return item, nil
}

func (s *ProductService) DeleteProduct(id uint) error {
	return s.repo.Delete(id)
}

func (s *ProductService) ResolveProductReference(productID int, productName, specification, productType string) (*models.Product, error) {
	if productID > 0 {
		if item, err := s.repo.FindByID(uint(productID)); err == nil {
			return item, nil
		}
	}

	name := strings.TrimSpace(productName)
	spec := strings.TrimSpace(specification)
	pType := strings.TrimSpace(productType)
	if name == "" {
		return nil, ErrProductNameRequired
	}

	if item, err := s.repo.FindByIdentity(name, spec, pType); err == nil {
		return item, nil
	}

	created, err := s.CreateProduct(CreateProductInput{
		ProductName:   name,
		Specification: spec,
		ProductType:   pType,
		Unit:          "PCS",
		IsEnabled:     boolPtr(true),
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *ProductService) generateNextProductCode() (string, error) {
	codes, err := s.repo.ListAllCodes()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("PRD%04d", nextGlobalSequence(codes)), nil
}

func isDuplicateProductCodeError(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1062
	}
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "duplicate") && strings.Contains(errMsg, "product_code")
}

func boolPtr(value bool) *bool {
	return &value
}
