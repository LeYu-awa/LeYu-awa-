package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var workshopWipService *service.WorkshopWipService

func InitWorkshopWipService(repo *repository.WorkshopWipRepository) {
	workshopWipService = service.NewWorkshopWipService(repo)
}

func ListWorkshopWip(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	res, err := workshopWipService.List(
		page,
		pageSize,
		c.Query("production_order_no"),
		c.Query("process_name"),
		c.Query("status"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res["data"], "total": res["total"]})
}
