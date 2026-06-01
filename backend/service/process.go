package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"
)

type ProcessService struct {
	repo        *repository.ProcessRepository
	routeRepo   *repository.ProcessRouteRepository
	paramRepo   *repository.ProcessParamRepository
	catalogRepo *repository.ProcessCatalogRepository
}

func NewProcessService(repo *repository.ProcessRepository, routeRepo ...*repository.ProcessRouteRepository) *ProcessService {
	service := &ProcessService{repo: repo}
	if len(routeRepo) > 0 {
		service.routeRepo = routeRepo[0]
	}
	return service
}

func (s *ProcessService) SetParamRepo(paramRepo *repository.ProcessParamRepository) {
	s.paramRepo = paramRepo
}

func (s *ProcessService) SetCatalogRepo(catalogRepo *repository.ProcessCatalogRepository) {
	s.catalogRepo = catalogRepo
}

type ProcessInput struct {
	ProcessCode               string                    `json:"process_code" binding:"required"`
	MaterialCode              string                    `json:"material_code"`
	ProductName               string                    `json:"product_name" binding:"required"`
	Customer                  string                    `json:"customer"`
	CustomerMaterialNo        string                    `json:"customer_material_no"`
	ProductType               string                    `json:"product_type" binding:"required"`
	Specification             string                    `json:"specification"`
	Supplier                  string                    `json:"supplier"`
	IncomingSize              string                    `json:"incoming_size"`
	Cutting                   string                    `json:"cutting"`
	CuttingTolerance          string                    `json:"cutting_tolerance"`
	Shaping                   string                    `json:"shaping"`
	ShapingTolerance          string                    `json:"shaping_tolerance"`
	Rounding                  string                    `json:"rounding"`
	RoundingTolerance         string                    `json:"rounding_tolerance"`
	Engraving                 string                    `json:"engraving"`
	EngravingTolerance        string                    `json:"engraving_tolerance"`
	WireCutSpec               string                    `json:"wire_cut_spec"`
	GrindingSpec              string                    `json:"grinding_spec"`
	GrindingCenterThickness   string                    `json:"grinding_center_thickness"`
	GrindingTolerance         string                    `json:"grinding_tolerance"`
	RoughPolishSpec           string                    `json:"rough_polish_spec"`
	PolishingCenterThickness  string                    `json:"polishing_center_thickness"`
	RoughPolishTolerance      string                    `json:"rough_polish_tolerance"`
	Roughness                 string                    `json:"roughness"`
	FinePolishSpec            string                    `json:"fine_polish_spec"`
	FinePolishCenterThickness string                    `json:"fine_polish_center_thickness"`
	FinePolishTolerance       string                    `json:"fine_polish_tolerance"`
	Remark                    string                    `json:"remark"`
	Routes                    []ProcessRouteItem        `json:"routes"`
	ParamTemplates            []ProcessParamTemplateDTO `json:"param_templates"`
	ParamValues               []ProcessParamValueDTO    `json:"param_values"`
}

type ProcessParamTemplateDTO struct {
	StepName     string `json:"step_name"`
	ParamName    string `json:"param_name"`
	ParamField   string `json:"param_field"`
	ParamType    string `json:"param_type"`
	ParamUnit    string `json:"param_unit"`
	IsRequired   bool   `json:"is_required"`
	SortOrder    int    `json:"sort_order"`
	DefaultValue string `json:"default_value"`
	Options      string `json:"options"`
}

type ProcessParamValueDTO struct {
	StepName   string `json:"step_name"`
	ParamField string `json:"param_field"`
	ParamValue string `json:"param_value"`
	ParamUnit  string `json:"param_unit"`
}

type ProcessListResult struct {
	List     []ProcessVO `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type ProcessVO struct {
	ProcessID                 int                       `json:"process_id"`
	ProcessCode               string                    `json:"process_code"`
	MaterialCode              string                    `json:"material_code"`
	ProductName               string                    `json:"product_name"`
	Customer                  string                    `json:"customer"`
	CustomerMaterialNo        string                    `json:"customer_material_no"`
	ProductType               string                    `json:"product_type"`
	Specification             string                    `json:"specification"`
	Supplier                  string                    `json:"supplier"`
	IncomingSize              string                    `json:"incoming_size"`
	Cutting                   string                    `json:"cutting"`
	CuttingTolerance          string                    `json:"cutting_tolerance"`
	Shaping                   string                    `json:"shaping"`
	ShapingTolerance          string                    `json:"shaping_tolerance"`
	Rounding                  string                    `json:"rounding"`
	RoundingTolerance         string                    `json:"rounding_tolerance"`
	Engraving                 string                    `json:"engraving"`
	EngravingTolerance        string                    `json:"engraving_tolerance"`
	WireCutSpec               string                    `json:"wire_cut_spec"`
	GrindingSpec              string                    `json:"grinding_spec"`
	GrindingCenterThickness   string                    `json:"grinding_center_thickness"`
	GrindingTolerance         string                    `json:"grinding_tolerance"`
	RoughPolishSpec           string                    `json:"rough_polish_spec"`
	PolishingCenterThickness  string                    `json:"polishing_center_thickness"`
	RoughPolishTolerance      string                    `json:"rough_polish_tolerance"`
	Roughness                 string                    `json:"roughness"`
	FinePolishSpec            string                    `json:"fine_polish_spec"`
	FinePolishCenterThickness string                    `json:"fine_polish_center_thickness"`
	FinePolishTolerance       string                    `json:"fine_polish_tolerance"`
	Remark                    string                    `json:"remark"`
	Routes                    []ProcessRouteItem        `json:"routes"`
	ParamTemplates            []ProcessParamTemplateDTO `json:"param_templates"`
	ParamValues               []ProcessParamValueDTO    `json:"param_values"`
}

func (s *ProcessService) ListProcess(query repository.ProcessQuery) (ProcessListResult, error) {
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	pageResult, err := s.repo.FindPage(query)
	if err != nil {
		return ProcessListResult{}, err
	}
	list := make([]ProcessVO, 0, len(pageResult.List))
	for _, process := range pageResult.List {
		vo := s.toVO(process)
		if query.WithRelated {
			if err := s.fillRelated(&vo); err != nil {
				return ProcessListResult{}, err
			}
		}
		list = append(list, vo)
	}
	return ProcessListResult{List: list, Total: pageResult.Total, Page: page, PageSize: pageSize}, nil
}

func (s *ProcessService) GetProcessByID(idStr string) (*ProcessVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	process, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}
	vo := s.toVO(*process)
	if err := s.fillRelated(&vo); err != nil {
		return nil, err
	}
	return &vo, nil
}

func (s *ProcessService) GetProcessByCode(processCode string) (*ProcessVO, error) {
	code := strings.TrimSpace(processCode)
	if code == "" {
		return nil, errors.New("process_code is required")
	}
	process, err := s.repo.FindByCode(code)
	if err != nil {
		return nil, err
	}
	vo := s.toVO(*process)
	if err := s.fillRelated(&vo); err != nil {
		return nil, err
	}
	return &vo, nil
}

func (s *ProcessService) CreateProcess(input ProcessInput) (*ProcessVO, error) {
	if strings.TrimSpace(input.ProcessCode) == "" || strings.TrimSpace(input.ProductName) == "" || strings.TrimSpace(input.ProductType) == "" {
		return nil, errors.New("process_code, product_name, product_type are required")
	}
	process := &models.Process{
		ProcessCode: strings.TrimSpace(input.ProcessCode),
		ProcessName: strings.TrimSpace(input.ProductName),
		ProductType: strings.TrimSpace(input.ProductType),
	}
	if err := s.repo.CreateWithParams(process, s.toParamMap(input)); err != nil {
		return nil, err
	}
	if err := s.saveRelated(input); err != nil {
		return nil, err
	}
	if err := s.ensureCatalog(input); err != nil {
		return nil, err
	}
	saved, err := s.repo.FindByID(uint(process.ProcessID))
	if err != nil {
		return nil, err
	}
	vo := s.toVO(*saved)
	if err := s.fillRelated(&vo); err != nil {
		return nil, err
	}
	return &vo, nil
}

func (s *ProcessService) UpdateProcess(idStr string, input ProcessInput) (*ProcessVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	oldProcess, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}
	process := &models.Process{
		ProcessCode: strings.TrimSpace(input.ProcessCode),
		ProcessName: strings.TrimSpace(input.ProductName),
		ProductType: strings.TrimSpace(input.ProductType),
	}
	if err := s.repo.UpdateWithParams(uint(id), process, s.toParamMap(input)); err != nil {
		return nil, err
	}
	if oldProcess.ProcessCode != process.ProcessCode {
		if s.routeRepo != nil {
			_ = s.routeRepo.DeleteByProcessCode(oldProcess.ProcessCode)
		}
		if s.paramRepo != nil {
			_ = s.paramRepo.ReplaceTemplates(oldProcess.ProcessCode, []models.ProcessParamTemplate{})
			_ = s.paramRepo.ReplaceValues(oldProcess.ProcessCode, []models.ProcessParamValue{})
		}
	}
	if err := s.saveRelated(input); err != nil {
		return nil, err
	}
	if oldProcess.ProcessCode != process.ProcessCode && s.catalogRepo != nil {
		catalogService := NewProcessCatalogService(s.catalogRepo)
		if err := catalogService.DeleteByProcessCode(oldProcess.ProcessCode); err != nil {
			return nil, err
		}
	}
	if err := s.ensureCatalog(input); err != nil {
		return nil, err
	}
	saved, err := s.repo.FindByID(uint(id))
	if err != nil {
		return nil, err
	}
	vo := s.toVO(*saved)
	if err := s.fillRelated(&vo); err != nil {
		return nil, err
	}
	return &vo, nil
}

func (s *ProcessService) DeleteProcess(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	process, err := s.repo.FindByID(uint(id))
	if err == nil {
		if s.routeRepo != nil {
			_ = s.routeRepo.DeleteByProcessCode(process.ProcessCode)
		}
		if s.paramRepo != nil {
			_ = s.paramRepo.ReplaceTemplates(process.ProcessCode, []models.ProcessParamTemplate{})
			_ = s.paramRepo.ReplaceValues(process.ProcessCode, []models.ProcessParamValue{})
		}
		if s.catalogRepo != nil {
			_ = NewProcessCatalogService(s.catalogRepo).DeleteByProcessCode(process.ProcessCode)
		}
	}
	return s.repo.Delete(uint(id))
}

func (s *ProcessService) ensureCatalog(input ProcessInput) error {
	if s.catalogRepo == nil {
		return nil
	}
	remark := strings.TrimSpace(input.ProductName)
	if strings.TrimSpace(input.Specification) != "" {
		remark = strings.TrimSpace(input.ProductName) + " / " + strings.TrimSpace(input.Specification)
	}
	return NewProcessCatalogService(s.catalogRepo).Ensure(input.ProcessCode, remark)
}

func (s *ProcessService) SyncCatalogs() error {
	if s.catalogRepo == nil {
		return nil
	}

	processes, err := s.repo.FindAll(repository.ProcessQuery{})
	if err != nil {
		return err
	}

	catalogService := NewProcessCatalogService(s.catalogRepo)
	for _, process := range processes {
		vo := s.toVO(process)
		remark := strings.TrimSpace(vo.ProductName)
		if strings.TrimSpace(vo.Specification) != "" {
			remark = strings.TrimSpace(vo.ProductName) + " / " + strings.TrimSpace(vo.Specification)
		}
		if err := catalogService.Ensure(process.ProcessCode, remark); err != nil {
			return err
		}
	}

	return nil
}

func (s *ProcessService) saveRelated(input ProcessInput) error {
	processCode := strings.TrimSpace(input.ProcessCode)
	if s.routeRepo != nil {
		routes := make([]models.ProcessRoute, 0, len(input.Routes))
		for _, route := range input.Routes {
			if route.Sequence <= 0 || strings.TrimSpace(route.StepName) == "" {
				continue
			}
			routes = append(routes, models.ProcessRoute{
				ProcessCode: processCode,
				Sequence:    route.Sequence,
				StepName:    strings.TrimSpace(route.StepName),
				StepGroup:   strings.TrimSpace(route.StepGroup),
			})
		}
		if err := s.routeRepo.Replace(processCode, routes); err != nil {
			return err
		}
	}
	if s.paramRepo != nil {
		templates := make([]models.ProcessParamTemplate, 0, len(input.ParamTemplates))
		for _, item := range input.ParamTemplates {
			if strings.TrimSpace(item.StepName) == "" || strings.TrimSpace(item.ParamField) == "" {
				continue
			}
			templates = append(templates, models.ProcessParamTemplate{
				ProcessCode:  processCode,
				StepName:     strings.TrimSpace(item.StepName),
				ParamName:    strings.TrimSpace(item.ParamName),
				ParamField:   strings.TrimSpace(item.ParamField),
				ParamType:    strings.TrimSpace(item.ParamType),
				ParamUnit:    strings.TrimSpace(item.ParamUnit),
				IsRequired:   item.IsRequired,
				SortOrder:    item.SortOrder,
				DefaultValue: strings.TrimSpace(item.DefaultValue),
				Options:      strings.TrimSpace(item.Options),
			})
		}
		if err := s.paramRepo.ReplaceTemplates(processCode, templates); err != nil {
			return err
		}
		values := make([]models.ProcessParamValue, 0, len(input.ParamValues))
		for _, item := range input.ParamValues {
			if strings.TrimSpace(item.StepName) == "" || strings.TrimSpace(item.ParamField) == "" {
				continue
			}
			values = append(values, models.ProcessParamValue{
				ProcessCode: processCode,
				StepName:    strings.TrimSpace(item.StepName),
				ParamField:  strings.TrimSpace(item.ParamField),
				ParamValue:  strings.TrimSpace(item.ParamValue),
				ParamUnit:   strings.TrimSpace(item.ParamUnit),
			})
		}
		if err := s.paramRepo.ReplaceValues(processCode, values); err != nil {
			return err
		}
	}
	return nil
}

func (s *ProcessService) fillRelated(vo *ProcessVO) error {
	if s.routeRepo != nil {
		routes, err := s.routeRepo.ListByProcessCode(vo.ProcessCode)
		if err != nil {
			return err
		}
		vo.Routes = make([]ProcessRouteItem, 0, len(routes))
		for _, route := range routes {
			vo.Routes = append(vo.Routes, ProcessRouteItem{Sequence: route.Sequence, StepName: route.StepName, StepGroup: route.StepGroup})
		}
	}
	if s.paramRepo != nil {
		templates, err := s.paramRepo.ListTemplates(vo.ProcessCode, "")
		if err != nil {
			return err
		}
		vo.ParamTemplates = make([]ProcessParamTemplateDTO, 0, len(templates))
		for _, item := range templates {
			vo.ParamTemplates = append(vo.ParamTemplates, ProcessParamTemplateDTO{StepName: item.StepName, ParamName: item.ParamName, ParamField: item.ParamField, ParamType: item.ParamType, ParamUnit: item.ParamUnit, IsRequired: item.IsRequired, SortOrder: item.SortOrder, DefaultValue: item.DefaultValue, Options: item.Options})
		}
		values, err := s.paramRepo.ListValues(vo.ProcessCode)
		if err != nil {
			return err
		}
		vo.ParamValues = make([]ProcessParamValueDTO, 0, len(values))
		for _, item := range values {
			vo.ParamValues = append(vo.ParamValues, ProcessParamValueDTO{StepName: item.StepName, ParamField: item.ParamField, ParamValue: item.ParamValue, ParamUnit: item.ParamUnit})
		}
	}
	return nil
}

func (s *ProcessService) toParamMap(input ProcessInput) map[string]string {
	return map[string]string{
		"material_code":                strings.TrimSpace(input.MaterialCode),
		"customer":                     strings.TrimSpace(input.Customer),
		"customer_material_no":         strings.TrimSpace(input.CustomerMaterialNo),
		"specification":                strings.TrimSpace(input.Specification),
		"supplier":                     strings.TrimSpace(input.Supplier),
		"incoming_size":                strings.TrimSpace(input.IncomingSize),
		"cutting":                      strings.TrimSpace(input.Cutting),
		"cutting_tolerance":            strings.TrimSpace(input.CuttingTolerance),
		"shaping":                      strings.TrimSpace(input.Shaping),
		"shaping_tolerance":            strings.TrimSpace(input.ShapingTolerance),
		"rounding":                     strings.TrimSpace(input.Rounding),
		"rounding_tolerance":           strings.TrimSpace(input.RoundingTolerance),
		"engraving":                    strings.TrimSpace(input.Engraving),
		"engraving_tolerance":          strings.TrimSpace(input.EngravingTolerance),
		"wire_cut_spec":                strings.TrimSpace(input.WireCutSpec),
		"grinding_spec":                strings.TrimSpace(input.GrindingSpec),
		"grinding_center_thickness":    strings.TrimSpace(input.GrindingCenterThickness),
		"grinding_tolerance":           strings.TrimSpace(input.GrindingTolerance),
		"rough_polish_spec":            strings.TrimSpace(input.RoughPolishSpec),
		"polishing_center_thickness":   strings.TrimSpace(input.PolishingCenterThickness),
		"rough_polish_tolerance":       strings.TrimSpace(input.RoughPolishTolerance),
		"roughness":                    strings.TrimSpace(input.Roughness),
		"fine_polish_spec":             strings.TrimSpace(input.FinePolishSpec),
		"fine_polish_center_thickness": strings.TrimSpace(input.FinePolishCenterThickness),
		"fine_polish_tolerance":        strings.TrimSpace(input.FinePolishTolerance),
		"remark":                       strings.TrimSpace(input.Remark),
	}
}

func (s *ProcessService) toVO(process models.Process) ProcessVO {
	params := map[string]string{}
	for _, item := range process.Parameters {
		params[item.ParamName] = item.ParamValue
	}
	return ProcessVO{
		ProcessID:                 process.ProcessID,
		ProcessCode:               process.ProcessCode,
		MaterialCode:              params["material_code"],
		ProductName:               process.ProcessName,
		Customer:                  params["customer"],
		CustomerMaterialNo:        params["customer_material_no"],
		ProductType:               process.ProductType,
		Specification:             params["specification"],
		Supplier:                  params["supplier"],
		IncomingSize:              params["incoming_size"],
		Cutting:                   params["cutting"],
		CuttingTolerance:          params["cutting_tolerance"],
		Shaping:                   params["shaping"],
		ShapingTolerance:          params["shaping_tolerance"],
		Rounding:                  params["rounding"],
		RoundingTolerance:         params["rounding_tolerance"],
		Engraving:                 params["engraving"],
		EngravingTolerance:        params["engraving_tolerance"],
		WireCutSpec:               params["wire_cut_spec"],
		GrindingSpec:              params["grinding_spec"],
		GrindingCenterThickness:   params["grinding_center_thickness"],
		GrindingTolerance:         params["grinding_tolerance"],
		RoughPolishSpec:           params["rough_polish_spec"],
		PolishingCenterThickness:  params["polishing_center_thickness"],
		RoughPolishTolerance:      params["rough_polish_tolerance"],
		Roughness:                 params["roughness"],
		FinePolishSpec:            params["fine_polish_spec"],
		FinePolishCenterThickness: params["fine_polish_center_thickness"],
		FinePolishTolerance:       params["fine_polish_tolerance"],
		Remark:                    params["remark"],
	}
}
