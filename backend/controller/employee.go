package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

var employeeService *service.EmployeeService

func InitEmployeeService(employeeRepo *repository.EmployeeRepository, teamRepo *repository.TeamRepository) {
	employeeService = service.NewEmployeeService(employeeRepo, teamRepo)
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

// @Summary 获取班组成员列表
// @Description 根据班组ID获取成员列表
// @Tags employee
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "班组ID"
// @Success 200 {object} map[string]interface{}
// @Router /team/{id}/members [get]
func ListEmployees(c *gin.Context) {
	employees, err := employeeService.GetAllEmployees()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": employees})
}

func ListTeamMembers(c *gin.Context) {
	teamID := c.Param("id")
	members, err := employeeService.GetTeamMembers(teamID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": members})
}

// @Summary 新增人员
// @Description 新增单个人员
// @Tags employee
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateEmployeeInput true "人员信息"
// @Success 200 {object} map[string]interface{}
// @Router /employee [post]
func CreateEmployee(c *gin.Context) {
	var input CreateEmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	employee, err := employeeService.CreateEmployee(service.CreateEmployeeInput{
		EmployeeName: input.EmployeeName,
		EmployeeNo:   input.EmployeeNo,
		TeamID:       input.TeamID,
		Position:     input.Position,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Employee created", "data": employee})
}

// @Summary 批量新增人员
// @Description 按班组批量新增人员
// @Tags employee
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BatchCreateEmployeeInput true "批量人员信息"
// @Success 200 {object} map[string]interface{}
// @Router /employee/batch [post]
func BatchCreateEmployee(c *gin.Context) {
	var input BatchCreateEmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	count, err := employeeService.BatchCreateEmployee(service.BatchCreateEmployeeInput{
		TeamID: input.TeamID,
		Names:  input.Names,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Employees created", "data": gin.H{"count": count}})
}

// @Summary 删除人员
// @Description 根据ID删除人员
// @Tags employee
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "人员ID"
// @Success 200 {object} map[string]interface{}
// @Router /employee/{id} [delete]
func DeleteEmployee(c *gin.Context) {
	id := c.Param("id")
	if err := employeeService.DeleteEmployee(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Employee deleted"})
}
