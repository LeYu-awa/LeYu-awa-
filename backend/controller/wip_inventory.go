package controller

import (
	"net/http"

	"erp-new/backend/service"

	"github.com/gin-gonic/gin"
)

var wipInventoryService *service.WipInventoryService

func InitWipInventoryService(svc *service.WipInventoryService) {
	wipInventoryService = svc
}

func ListWipOverview(c *gin.Context) {
	filters := map[string]string{
		"specification":    c.Query("specification"),
		"currentProcess":   c.Query("currentProcess"),
		"batchNo":          c.Query("batchNo"),
		"status":           c.Query("status"),
		"productCode":      c.Query("productCode"),
		"productName":      c.Query("productName"),
		"workshopLocation": c.Query("workshopLocation"),
		"storageState":     c.Query("storageState"),
		"dispatchNo":       c.Query("dispatchNo"),
		"page":             c.Query("page"),
		"pageSize":         c.Query("pageSize"),
	}
	list, total, err := wipInventoryService.ListOverview(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func ListWipLocationStocks(c *gin.Context) {
	filters := map[string]string{
		"productName":      c.Query("productName"),
		"productType":      c.Query("productType"),
		"specification":    c.Query("specification"),
		"currentProcess":   c.Query("currentProcess"),
		"workshopLocation": c.Query("workshopLocation"),
		"storageState":     c.Query("storageState"),
		"page":             c.Query("page"),
		"pageSize":         c.Query("pageSize"),
	}
	list, total, err := wipInventoryService.ListLocationStocks(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func GetWipDashboard(c *gin.Context) {
	filters := map[string]string{
		"specification":    c.Query("specification"),
		"currentProcess":   c.Query("currentProcess"),
		"batchNo":          c.Query("batchNo"),
		"status":           c.Query("status"),
		"productCode":      c.Query("productCode"),
		"productName":      c.Query("productName"),
		"workshopLocation": c.Query("workshopLocation"),
		"storageState":     c.Query("storageState"),
		"dispatchNo":       c.Query("dispatchNo"),
	}
	dashboard, err := wipInventoryService.ListDashboard(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": dashboard})
}

func GetWipOrderBoard(c *gin.Context) {
	list, total, err := wipInventoryService.ListOrderBoard(
		c.Query("dispatchNo"),
		c.Query("productionOrderNo"),
		c.Query("productName"),
		c.Query("processName"),
		c.Query("page"),
		c.Query("pageSize"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func ListWipInbounds(c *gin.Context) {
	filters := map[string]string{
		"inboundNo":      c.Query("inboundNo"),
		"batchNo":        c.Query("batchNo"),
		"specification":  c.Query("specification"),
		"currentProcess": c.Query("currentProcess"),
		"inboundType":    c.Query("inboundType"),
		"productName":    c.Query("productName"),
		"page":           c.Query("page"),
		"pageSize":       c.Query("pageSize"),
	}
	list, total, err := wipInventoryService.ListInbounds(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func CreateWipInbound(c *gin.Context) {
	var input service.WipInboundInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := wipInventoryService.CreateInbound(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "WIP inbound created", "data": item})
}

func ListWipOutbounds(c *gin.Context) {
	filters := map[string]string{
		"outboundNo":     c.Query("outboundNo"),
		"batchNo":        c.Query("batchNo"),
		"specification":  c.Query("specification"),
		"currentProcess": c.Query("currentProcess"),
		"outboundType":   c.Query("outboundType"),
		"productName":    c.Query("productName"),
		"page":           c.Query("page"),
		"pageSize":       c.Query("pageSize"),
	}
	list, total, err := wipInventoryService.ListOutbounds(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func CreateWipOutbound(c *gin.Context) {
	var input service.WipOutboundInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := wipInventoryService.CreateOutbound(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "WIP outbound created", "data": item})
}

func ListWipBoard(c *gin.Context) {
	filters := map[string]string{
		"specification": c.Query("specification"),
	}
	list, err := wipInventoryService.ListBoard(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ListWipStocktakes(c *gin.Context) {
	filters := map[string]string{
		"batchNo":       c.Query("batchNo"),
		"specification": c.Query("specification"),
		"page":          c.Query("page"),
		"pageSize":      c.Query("pageSize"),
	}
	list, total, err := wipInventoryService.ListStocktakes(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func CreateWipStocktake(c *gin.Context) {
	var input service.WipStocktakeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := wipInventoryService.CreateStocktake(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "WIP stocktake created", "data": item})
}

func ListWipTrace(c *gin.Context) {
	list, err := wipInventoryService.ListTrace(c.Query("batchNo"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}
