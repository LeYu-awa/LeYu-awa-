package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var processMaterialRuleService *service.ProcessMaterialRuleService

func InitProcessMaterialRuleService(repo *repository.ProcessMaterialRuleRepository) {
	processMaterialRuleService = service.NewProcessMaterialRuleService(repo)
}

func ListProcessMaterialRules(c *gin.Context) {
	list, err := processMaterialRuleService.List(c.Query("process_code"), c.Query("step_name"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ReplaceProcessMaterialRules(c *gin.Context) {
	var input service.ProcessMaterialRuleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processMaterialRuleService.Replace(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK"})
}
