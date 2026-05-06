package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

type ProcessParamService struct {
	repo *repository.ProcessParamRepository
}

func NewProcessParamService(repo *repository.ProcessParamRepository) *ProcessParamService {
	return &ProcessParamService{repo: repo}
}

func (s *ProcessParamService) ListTemplates(processCode, stepName string) ([]models.ProcessParamTemplate, error) {
	return s.repo.ListTemplates(processCode, stepName)
}

type ReplaceTemplateInput struct {
	ProcessCode string `json:"process_code"`
	Templates   []struct {
		StepName     string `json:"step_name"`
		ParamName    string `json:"param_name"`
		ParamField   string `json:"param_field"`
		ParamType    string `json:"param_type"`
		ParamUnit    string `json:"param_unit"`
		IsRequired   bool   `json:"is_required"`
		SortOrder    int    `json:"sort_order"`
		DefaultValue string `json:"default_value"`
		Options      string `json:"options"`
	} `json:"templates"`
}

func (s *ProcessParamService) ReplaceTemplates(input ReplaceTemplateInput) error {
	rows := make([]models.ProcessParamTemplate, 0, len(input.Templates))
	for _, t := range input.Templates {
		rows = append(rows, models.ProcessParamTemplate{
			ProcessCode: input.ProcessCode,
			StepName:    t.StepName,
			ParamName:   t.ParamName,
			ParamField:  t.ParamField,
			ParamType:   t.ParamType,
			ParamUnit:   t.ParamUnit,
			IsRequired:  t.IsRequired,
			SortOrder:   t.SortOrder,
			DefaultValue: t.DefaultValue,
			Options:     t.Options,
		})
	}
	return s.repo.ReplaceTemplates(input.ProcessCode, rows)
}

func (s *ProcessParamService) ListValues(processCode string) ([]models.ProcessParamValue, error) {
	return s.repo.ListValues(processCode)
}

type SaveValuesInput struct {
	ProcessCode string `json:"process_code"`
	Values      []struct {
		StepName   string `json:"step_name"`
		ParamField string `json:"param_field"`
		ParamValue string `json:"param_value"`
		ParamUnit  string `json:"param_unit"`
	} `json:"values"`
}

func (s *ProcessParamService) SaveValues(input SaveValuesInput) error {
	rows := make([]models.ProcessParamValue, 0, len(input.Values))
	for _, v := range input.Values {
		rows = append(rows, models.ProcessParamValue{
			ProcessCode: input.ProcessCode,
			StepName:    v.StepName,
			ParamField:  v.ParamField,
			ParamValue:  v.ParamValue,
			ParamUnit:   v.ParamUnit,
		})
	}
	return s.repo.SaveValues(input.ProcessCode, rows)
}

