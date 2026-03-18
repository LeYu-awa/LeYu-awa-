package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var materialRecordService *service.MaterialRecordService

func InitMaterialRecordService(repo *repository.MaterialRecordRepository) {
	materialRecordService = service.NewMaterialRecordService(repo)
}

func ListMaterialIn(c *gin.Context) {
	filters := map[string]string{
		"materialCode": c.Query("materialCode"),
		"manufacturer": c.Query("manufacturer"),
	}
	list, err := materialRecordService.List(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func CreateMaterialIn(c *gin.Context) {
	var input service.MaterialRecordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialRecordService.Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in created", "data": item})
}

func UpdateMaterialIn(c *gin.Context) {
	id := c.Param("id")
	var input service.MaterialRecordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := materialRecordService.Update(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in updated", "data": item})
}

func DeleteMaterialIn(c *gin.Context) {
	id := c.Param("id")
	if err := materialRecordService.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material in deleted"})
}

func ListMaterialOut(c *gin.Context) {
	filters := map[string]string{
		"materialName": c.Query("materialName"),
		"materialType": c.Query("materialType"),
		"spec":         c.Query("spec"),
	}
	list, err := materialRecordService.List(filters)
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
	item, err := materialRecordService.Use(input)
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
	item, err := materialRecordService.Return(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Material returned", "data": item})
}

func ListMaterialStock(c *gin.Context) {
	list, err := materialRecordService.List(map[string]string{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ListMaterialQuery(c *gin.Context) {
	filters := map[string]string{
		"materialCode": c.Query("materialCode"),
		"materialName": c.Query("materialName"),
		"manufacturer": c.Query("manufacturer"),
		"spec":         c.Query("spec"),
	}
	if q := strings.TrimSpace(c.Query("queryItem")); q != "" && q != "所有" {
		filters["materialType"] = q
	}
	list, err := materialRecordService.List(filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ListMaterialAlarm(c *gin.Context) {
	list, err := materialRecordService.List(map[string]string{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	alarm := make([]service.MaterialRecordVO, 0)
	for _, item := range list {
		if item.Alarm != "" || item.OrderedQty > 0 {
			alarm = append(alarm, item)
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": alarm})
}
