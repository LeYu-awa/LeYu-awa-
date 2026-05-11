package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strings"
)

type ProcessRouteService struct {
	repo      *repository.ProcessRouteRepository
	paramRepo *repository.ProcessParamRepository
}

func NewProcessRouteService(repo *repository.ProcessRouteRepository, paramRepo ...*repository.ProcessParamRepository) *ProcessRouteService {
	service := &ProcessRouteService{repo: repo}
	if len(paramRepo) > 0 {
		service.paramRepo = paramRepo[0]
	}
	return service
}

type ProcessRouteItem struct {
	Sequence  int    `json:"sequence"`
	StepName  string `json:"step_name"`
	StepGroup string `json:"step_group"`
}

type ProcessRouteInput struct {
	ProcessCode string             `json:"process_code"`
	Routes      []ProcessRouteItem `json:"routes"`
}

type CopyProcessRouteInput struct {
	SourceProcessCode string `json:"source_process_code"`
	TargetProcessCode string `json:"target_process_code"`
	CopyParams        bool   `json:"copy_params"`
	Overwrite         bool   `json:"overwrite"`
}

func (s *ProcessRouteService) List(processCode string) ([]models.ProcessRoute, error) {
	return s.repo.ListByProcessCode(processCode)
}

func (s *ProcessRouteService) Replace(input ProcessRouteInput) error {
	rows := make([]models.ProcessRoute, 0, len(input.Routes))
	for _, it := range input.Routes {
		rows = append(rows, models.ProcessRoute{
			ProcessCode: input.ProcessCode,
			Sequence:    it.Sequence,
			StepName:    it.StepName,
			StepGroup:   it.StepGroup,
		})
	}
	return s.repo.Replace(input.ProcessCode, rows)
}

func (s *ProcessRouteService) Copy(input CopyProcessRouteInput) error {
	sourceCode := strings.TrimSpace(input.SourceProcessCode)
	targetCode := strings.TrimSpace(input.TargetProcessCode)
	if sourceCode == "" || targetCode == "" {
		return errors.New("源工艺编码和目标工艺编码不能为空")
	}
	if sourceCode == targetCode {
		return errors.New("源工艺编码和目标工艺编码不能相同")
	}
	routes, err := s.repo.ListByProcessCode(sourceCode)
	if err != nil {
		return err
	}
	if len(routes) == 0 {
		return errors.New("源工艺路线不存在")
	}
	exists, err := s.repo.Exists(targetCode)
	if err != nil {
		return err
	}
	if exists && !input.Overwrite {
		return errors.New("目标工艺编码已存在，请更换编码或允许覆盖")
	}
	rows := make([]models.ProcessRoute, 0, len(routes))
	for _, route := range routes {
		rows = append(rows, models.ProcessRoute{
			ProcessCode: targetCode,
			Sequence:    route.Sequence,
			StepName:    route.StepName,
			StepGroup:   route.StepGroup,
		})
	}
	if err := s.repo.Replace(targetCode, rows); err != nil {
		return err
	}
	if input.CopyParams && s.paramRepo != nil {
		templates, err := s.paramRepo.ListTemplates(sourceCode, "")
		if err != nil {
			return err
		}
		copiedTemplates := make([]models.ProcessParamTemplate, 0, len(templates))
		for _, template := range templates {
			copiedTemplates = append(copiedTemplates, models.ProcessParamTemplate{
				ProcessCode:  targetCode,
				StepName:     template.StepName,
				ParamName:    template.ParamName,
				ParamField:   template.ParamField,
				ParamType:    template.ParamType,
				ParamUnit:    template.ParamUnit,
				IsRequired:   template.IsRequired,
				SortOrder:    template.SortOrder,
				DefaultValue: template.DefaultValue,
				Options:      template.Options,
			})
		}
		return s.paramRepo.ReplaceTemplates(targetCode, copiedTemplates)
	}
	return nil
}
