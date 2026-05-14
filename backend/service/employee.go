package service

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type EmployeeService struct {
	employeeRepo *repository.EmployeeRepository
	teamRepo     *repository.TeamRepository
}

func NewEmployeeService(employeeRepo *repository.EmployeeRepository, teamRepo *repository.TeamRepository) *EmployeeService {
	return &EmployeeService{
		employeeRepo: employeeRepo,
		teamRepo:     teamRepo,
	}
}

type CreateEmployeeInput struct {
	EmployeeName string `json:"employee_name" binding:"required"`
	EmployeeNo   string `json:"employee_no"`
	TeamID       int    `json:"team_id" binding:"required"`
	Position     string `json:"position"`
}

type BatchCreateEmployeeInput struct {
	TeamID int      `json:"team_id" binding:"required"`
	Names  []string `json:"names" binding:"required"`
}

type EmployeeListItem struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	EmployeeID string `json:"employeeId"`
	TeamID     int    `json:"teamId"`
	TeamName   string `json:"teamName"`
	Position   string `json:"position"`
}

func (s *EmployeeService) GetTeamMembers(teamIDStr string) ([]EmployeeListItem, error) {
	teamID, err := strconv.ParseUint(teamIDStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid team id")
	}
	employees, err := s.employeeRepo.FindByTeamID(uint(teamID))
	if err != nil {
		return nil, err
	}
	items := make([]EmployeeListItem, 0, len(employees))
	for _, employee := range employees {
		item := EmployeeListItem{
			ID:         employee.EmployeeID,
			Name:       employee.EmployeeName,
			EmployeeID: employee.EmployeeNo,
			Position:   employee.Position,
		}
		if employee.Team != nil {
			item.TeamID = employee.Team.TeamID
			item.TeamName = employee.Team.TeamName
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *EmployeeService) GetAllEmployees() ([]EmployeeListItem, error) {
	employees, err := s.employeeRepo.FindAll()
	if err != nil {
		return nil, err
	}
	items := make([]EmployeeListItem, 0, len(employees))
	for _, employee := range employees {
		item := EmployeeListItem{
			ID:         employee.EmployeeID,
			Name:       employee.EmployeeName,
			EmployeeID: employee.EmployeeNo,
			Position:   employee.Position,
		}
		if employee.Team != nil {
			item.TeamID = employee.Team.TeamID
			item.TeamName = employee.Team.TeamName
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *EmployeeService) CreateEmployee(input CreateEmployeeInput) (*models.Employee, error) {
	name := strings.TrimSpace(input.EmployeeName)
	if name == "" {
		return nil, errors.New("employee_name is required")
	}
	if _, err := s.teamRepo.FindByID(uint(input.TeamID)); err != nil {
		return nil, errors.New("team not found")
	}
	// Check if employee name already exists
	_, findErr := s.employeeRepo.FindByName(strings.TrimSpace(input.EmployeeName))
	if findErr == nil {
		return nil, errors.New("姓名已存在，请不要重复添加")
	}

	employeeNo := strings.TrimSpace(input.EmployeeNo)
	if employeeNo == "" {
		no, err := s.employeeRepo.NextEmployeeNo()
		if err != nil {
			return nil, err
		}
		employeeNo = no
	} else {
		_, err := s.employeeRepo.FindByNo(employeeNo)
		if err == nil {
			return nil, errors.New("工号已存在")
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	employee := &models.Employee{
		EmployeeName: name,
		EmployeeNo:   employeeNo,
		TeamID:       &input.TeamID,
		Position:     strings.TrimSpace(input.Position),
	}
	if err := s.employeeRepo.Create(employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *EmployeeService) BatchCreateEmployee(input BatchCreateEmployeeInput) (int, error) {
	if len(input.Names) == 0 {
		return 0, errors.New("names is required")
	}
	if _, err := s.teamRepo.FindByID(uint(input.TeamID)); err != nil {
		return 0, errors.New("team not found")
	}
	count := 0
	for _, name := range input.Names {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		_, err := s.CreateEmployee(CreateEmployeeInput{
			EmployeeName: trimmed,
			TeamID:       input.TeamID,
		})
		if err != nil {
			return 0, err
		}
		count++
	}
	if count == 0 {
		return 0, errors.New("no valid names")
	}
	return count, nil
}

func (s *EmployeeService) DeleteEmployee(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.employeeRepo.Delete(uint(id))
}
