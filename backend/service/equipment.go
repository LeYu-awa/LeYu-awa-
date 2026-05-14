package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type EquipmentService struct {
	repo *repository.EquipmentRepository
}

func NewEquipmentService(repo *repository.EquipmentRepository) *EquipmentService {
	return &EquipmentService{repo: repo}
}

func (s *EquipmentService) ListEquipments(name, category, statusText string) ([]models.Equipment, error) {
	statuses := make([]string, 0)
	seen := make(map[string]struct{})
	for _, item := range strings.Split(statusText, ",") {
		status := strings.TrimSpace(item)
		if status == "" {
			continue
		}
		if _, exists := seen[status]; exists {
			continue
		}
		seen[status] = struct{}{}
		statuses = append(statuses, status)
	}
	return s.repo.List(name, category, statuses)
}

func (s *EquipmentService) GetEquipmentByID(id uint) (*models.Equipment, error) {
	return s.repo.FindByID(id)
}

func (s *EquipmentService) CreateEquipment(item *models.Equipment) error {
	normalizeEquipment(item)
	if err := s.validateEquipment(item); err != nil {
		return err
	}
	if err := s.ensureUniqueName(item.EquipmentName, 0); err != nil {
		return err
	}
	if err := s.ensureUniqueCode(item.EquipmentCode, 0); err != nil {
		return err
	}
	return s.repo.Create(item)
}

func (s *EquipmentService) UpdateEquipment(item *models.Equipment) error {
	normalizeEquipment(item)
	if err := s.validateEquipment(item); err != nil {
		return err
	}
	if err := s.ensureUniqueName(item.EquipmentName, item.ID); err != nil {
		return err
	}
	if err := s.ensureUniqueCode(item.EquipmentCode, item.ID); err != nil {
		return err
	}
	return s.repo.Update(item)
}

func (s *EquipmentService) DeleteEquipment(id uint) error {
	return s.repo.Delete(id)
}

func normalizeEquipment(item *models.Equipment) {
	item.EquipmentName = strings.TrimSpace(item.EquipmentName)
	item.EquipmentCode = strings.TrimSpace(item.EquipmentCode)
	item.Category = strings.TrimSpace(item.Category)
	item.Status = strings.TrimSpace(item.Status)
	item.Location = strings.TrimSpace(item.Location)
	item.Remark = strings.TrimSpace(item.Remark)
}

func (s *EquipmentService) validateEquipment(item *models.Equipment) error {
	if item.EquipmentName == "" {
		return errors.New("设备名称不能为空")
	}
	if item.EquipmentCode == "" {
		return errors.New("设备编码不能为空")
	}
	if item.Category == "" {
		return errors.New("设备类别不能为空")
	}
	if item.Status == "" {
		return errors.New("运行状态不能为空")
	}
	return nil
}

func (s *EquipmentService) ensureUniqueName(name string, id uint) error {
	var err error
	if id > 0 {
		_, err = s.repo.FindByNameExceptID(name, id)
	} else {
		_, err = s.repo.FindByName(name)
	}
	if err == nil {
		return errors.New("设备名称已存在，请更换后再保存")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}

func (s *EquipmentService) ensureUniqueCode(code string, id uint) error {
	var err error
	if id > 0 {
		_, err = s.repo.FindByCodeExceptID(code, id)
	} else {
		_, err = s.repo.FindByCode(code)
	}
	if err == nil {
		return errors.New("设备编码已存在，请更换后再保存")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return nil
}
