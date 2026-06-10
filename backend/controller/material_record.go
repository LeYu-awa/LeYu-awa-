package controller

import (
	"net/http"
	"strconv"

	"erp-new/backend/service"

	"github.com/gin-gonic/gin"
)

var materialInventoryService *service.MaterialInventoryService

func InitMaterialInventoryService(svc *service.MaterialInventoryService) {
	materialInventoryService = svc
}

func ListMaterialIn(c *gin.Context) {
	filters := map[string]string{
		"materialCode": c.Query("materialCode"),
		"materialName": c.Query("materialName"),
		"materialType": c.Query("materialType"),
		"spec":         c.Query("spec"),
		"supplierName": c.Query("manufacturer"),
	}
	list, err := materialInventoryService.ListInbound(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func CreateMaterialIn(c *gin.Context) {
	var input service.MaterialInboundInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialInventoryService.CreateInbound(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in created", "data": item})
}

func UpdateMaterialIn(c *gin.Context) {
	id := c.Param("id")
	var input service.MaterialInboundInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialInventoryService.UpdateInbound(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in updated", "data": item})
}

func DeleteMaterialIn(c *gin.Context) {
	id := c.Param("id")
	if err := materialInventoryService.DeleteInbound(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in deleted"})
}

func ListMaterialOut(c *gin.Context) {
	filters := map[string]string{
		"materialName":      c.Query("materialName"),
		"materialType":      c.Query("materialType"),
		"spec":              c.Query("spec"),
		"outboundType":      c.Query("outboundType"),
		"productionOrderNo": c.Query("productionOrderNo"),
		"taskId":            c.Query("taskId"),
		"outboundNo":        c.Query("outboundNo"),
	}
	list, err := materialInventoryService.ListOutbound(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func MaterialUse(c *gin.Context) {
	var input service.MaterialUseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialInventoryService.UseMaterial(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material used", "data": item})
}

func MaterialReturn(c *gin.Context) {
	var input service.MaterialReturnInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialInventoryService.ReturnMaterial(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material returned", "data": item})
}

func GetMaterialOutReturns(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid outbound id"})
		return
	}
	list, err := materialInventoryService.ListOutboundReturnRecords(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ListMaterialStock(c *gin.Context) {
	filters := map[string]string{
		"materialCode": c.Query("materialCode"),
		"materialName": c.Query("materialName"),
		"productType":  c.Query("productType"),
		"spec":         c.Query("spec"),
		"supplierName": c.Query("manufacturer"),
	}
	list, err := materialInventoryService.ListStockWithFilters(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func UpdateMaterialStock(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		MinStock float64 `json:"minStock"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialInventoryService.UpdateStockConfig(id, input.MinStock)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material stock config updated", "data": item})
}

func DeleteMaterialStock(c *gin.Context) {
	id := c.Param("id")
	if err := materialInventoryService.DeleteStock(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material stock deleted"})
}

func ListMaterialQuery(c *gin.Context) {
	filters := map[string]string{
		"materialCode": c.Query("materialCode"),
		"materialName": c.Query("materialName"),
		"manufacturer": c.Query("manufacturer"),
		"spec":         c.Query("spec"),
		"queryItem":    c.Query("queryItem"),
		"startDate":    c.Query("startDate"),
		"endDate":      c.Query("endDate"),
	}
	queryMode := c.Query("queryMode")
	list, totalInbound, totalOutbound, err := materialInventoryService.ListQuery(filters, queryMode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "totalInboundQty": totalInbound, "totalOutboundQty": totalOutbound})
}

func ListMaterialAlarm(c *gin.Context) {
	list, err := materialInventoryService.ListAlarm()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}
