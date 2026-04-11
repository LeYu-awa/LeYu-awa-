package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var processScheduleService *service.ProcessScheduleService

func InitProcessScheduleService(taskRepo *repository.ProcessTaskRepository, machineRepo *repository.ProcessScheduleMachineRepository) {
	processScheduleService = service.NewProcessScheduleService(taskRepo, machineRepo)
}

func GenerateProcessSchedule(c *gin.Context) {
	var input service.GenerateScheduleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processScheduleService.Generate(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "scheduled"})
}

// 兼容路径：POST /api/schedule/save
func SaveSchedule(c *gin.Context) {
	var body []service.ScheduleItem
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processScheduleService.Save(body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "saved"})
}

func ListScheduleMachines(c *gin.Context) {
	orderNo := c.Query("production_order_no")
	if orderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "production_order_no is required"})
		return
	}

	list, err := processScheduleService.ListMachines(orderNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func SaveScheduleMachines(c *gin.Context) {
	var input service.SaveScheduleMachinesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if input.ProductionOrderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "production_order_no is required"})
		return
	}
	if err := processScheduleService.SaveMachines(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "saved"})
}

// 兼容路径：POST /api/schedule/generate-today
func GenerateToday(c *gin.Context) {
	var body struct {
		ProductionOrderNo string `json:"production_order_no"`
		Date              string `json:"date"`
	}
	_ = c.ShouldBindJSON(&body)
	if err := processScheduleService.GenerateToday(body.ProductionOrderNo, body.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "generated"})
}
