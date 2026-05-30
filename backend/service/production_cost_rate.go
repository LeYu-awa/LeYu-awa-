package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type ProductionCostRateService struct {
	repo *repository.ProductionCostRateRepository
}

func NewProductionCostRateService(repo *repository.ProductionCostRateRepository) *ProductionCostRateService {
	return &ProductionCostRateService{repo: repo}
}

func (s *ProductionCostRateService) List(productType string) ([]models.ProductionCostRate, error) {
	return s.repo.List(productType)
}

func (s *ProductionCostRateService) GetByID(id uint) (*models.ProductionCostRate, error) {
	return s.repo.FindByID(id)
}

func (s *ProductionCostRateService) GetByProductType(productType string) (*models.ProductionCostRate, error) {
	return s.repo.FindByProductType(strings.TrimSpace(productType))
}

func (s *ProductionCostRateService) Create(item *models.ProductionCostRate) error {
	normalizeProductionCostRate(item)
	if err := validateProductionCostRate(item); err != nil {
		return err
	}
	if err := s.ensureUniqueProductType(item.ProductType, 0); err != nil {
		return err
	}
	return s.repo.Create(item)
}

func (s *ProductionCostRateService) Update(item *models.ProductionCostRate) error {
	normalizeProductionCostRate(item)
	if err := validateProductionCostRate(item); err != nil {
		return err
	}
	if err := s.ensureUniqueProductType(item.ProductType, item.ID); err != nil {
		return err
	}
	return s.repo.Update(item)
}

func (s *ProductionCostRateService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func normalizeProductionCostRate(item *models.ProductionCostRate) {
	item.ProductType = strings.TrimSpace(item.ProductType)
	item.Remark = strings.TrimSpace(item.Remark)
}

func validateProductionCostRate(item *models.ProductionCostRate) error {
	if item.ProductType == "" {
		return errors.New("产品类型不能为空")
	}
	if item.LaborCostPerUnit < 0 {
		return errors.New("单件人工费不能小于0")
	}
	if item.EquipmentCostPerUnit < 0 {
		return errors.New("单件设备费不能小于0")
	}
	if item.OverheadCostPerUnit < 0 {
		return errors.New("单件制造费用不能小于0")
	}
	return nil
}

func (s *ProductionCostRateService) ensureUniqueProductType(productType string, id uint) error {
	var err error
	if id > 0 {
		_, err = s.repo.FindByProductTypeExceptID(productType, id)
	} else {
		_, err = s.repo.FindByProductType(productType)
	}
	if err == nil {
		return errors.New("该产品类型的成本费率已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}
