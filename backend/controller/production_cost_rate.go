package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var productionCostRateService *service.ProductionCostRateService

func InitProductionCostRateService(svc *service.ProductionCostRateService) {
	productionCostRateService = svc
}

func ListProductionCostRates(c *gin.Context) {
	productType := strings.TrimSpace(c.Query("product_type"))
	list, err := productionCostRateService.List(productType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func GetProductionCostRateByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	item, err := productionCostRateService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "未找到成本费率配置"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": item})
}

func CreateProductionCostRate(c *gin.Context) {
	var item models.ProductionCostRate
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := productionCostRateService.Create(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "成本费率配置已创建", "data": item})
}

func UpdateProductionCostRate(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var item models.ProductionCostRate
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item.ID = uint(id)
	if err := productionCostRateService.Update(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "成本费率配置已更新", "data": item})
}

func DeleteProductionCostRate(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := productionCostRateService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "成本费率配置已删除"})
}
