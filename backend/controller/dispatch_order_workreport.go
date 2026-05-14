package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ListWorkReports(c *gin.Context) {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	dispatchNo := c.Query("dispatchNo")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	results, total, err := dispatchOrderService.ListWorkReports(startDate, endDate, dispatchNo, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":  results,
			"total": total,
		},
	})
}