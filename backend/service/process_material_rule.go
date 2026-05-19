package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
)

type ProcessMaterialRuleService struct {
	repo *repository.ProcessMaterialRuleRepository
}

type ProcessMaterialRuleInput struct {
	ProcessCode string `json:"process_code"`
	StepName    string `json:"step_name"`
	Rules       []struct {
		ProcessName   string  `json:"process_name"`
		MaterialID    uint    `json:"material_id"`
		MaterialCode  string  `json:"material_code"`
		MaterialName  string  `json:"material_name"`
		Specification string  `json:"specification"`
		Unit          string  `json:"unit"`
		UnitUsage     float64 `json:"unit_usage"`
		Remark        string  `json:"remark"`
	} `json:"rules"`
}

func NewProcessMaterialRuleService(repo *repository.ProcessMaterialRuleRepository) *ProcessMaterialRuleService {
	return &ProcessMaterialRuleService{repo: repo}
}

func (s *ProcessMaterialRuleService) List(processCode string, stepName string) ([]models.ProcessMaterialRule, error) {
	return s.repo.List(processCode, stepName)
}

func (s *ProcessMaterialRuleService) Replace(input ProcessMaterialRuleInput) error {
	if input.ProcessCode == "" || input.StepName == "" {
		return errors.New("process_code and step_name are required")
	}
	rules := make([]models.ProcessMaterialRule, 0, len(input.Rules))
	for _, item := range input.Rules {
		if item.MaterialID == 0 || item.UnitUsage <= 0 {
			continue
		}
		rules = append(rules, models.ProcessMaterialRule{
			ProcessCode:   input.ProcessCode,
			ProcessName:   item.ProcessName,
			StepName:      input.StepName,
			MaterialID:    item.MaterialID,
			MaterialCode:  item.MaterialCode,
			MaterialName:  item.MaterialName,
			Specification: item.Specification,
			Unit:          item.Unit,
			UnitUsage:     item.UnitUsage,
			Remark:        item.Remark,
			IsEnabled:     true,
		})
	}
	return s.repo.Replace(input.ProcessCode, input.StepName, rules)
}
