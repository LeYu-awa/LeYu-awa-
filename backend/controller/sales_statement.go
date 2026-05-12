package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var salesStatementService *service.SalesStatementService

func InitSalesStatementService(repo *repository.SalesStatementRepository) {
	salesStatementService = service.NewSalesStatementService(repo)
}

func ListSalesStatement(c *gin.Context) {
	customerName := c.Query("customerName")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	list, err := salesStatementService.List(customerName, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

type SummaryStatementInput struct {
	CustomerName string `json:"customerName" binding:"required"`
	StartDate    string `json:"startDate" binding:"required"`
	EndDate      string `json:"endDate" binding:"required"`
}

func SummarySalesStatement(c *gin.Context) {
	var input SummaryStatementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	result, err := salesStatementService.GenerateSummary(input.CustomerName, input.StartDate, input.EndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "汇总失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "汇总成功", "data": result})
}
