package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var processParamService *service.ProcessParamService

func InitProcessParamService(repo *repository.ProcessParamRepository) {
	processParamService = service.NewProcessParamService(repo)
}

func ListProcessParamTemplates(c *gin.Context) {
	code := c.Query("process_code")
	step := c.Query("step_name")
	list, err := processParamService.ListTemplates(code, step)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ReplaceProcessParamTemplates(c *gin.Context) {
	var input service.ReplaceTemplateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processParamService.ReplaceTemplates(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK"})
}

func ListProcessParamValues(c *gin.Context) {
	code := c.Query("process_code")
	list, err := processParamService.ListValues(code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func SaveProcessParamValues(c *gin.Context) {
	var input service.SaveValuesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processParamService.SaveValues(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "saved"})
}

