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
