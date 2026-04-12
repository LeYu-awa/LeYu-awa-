package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var equipmentService *service.EquipmentService

func InitEquipmentService(repo *repository.EquipmentRepository) {
	equipmentService = service.NewEquipmentService(repo)
}

func ListEquipment(c *gin.Context) {
	name := c.Query("name")
	category := c.Query("category")
	status := c.Query("status")
	list, err := equipmentService.ListEquipments(name, category, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func GetEquipmentByID(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	item, err := equipmentService.GetEquipmentByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Equipment not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": item})
}

func CreateEquipment(c *gin.Context) {
	var item models.Equipment
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := equipmentService.CreateEquipment(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Equipment created", "data": item})
}

func UpdateEquipment(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	var item models.Equipment
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item.ID = uint(id)
	if err := equipmentService.UpdateEquipment(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Equipment updated", "data": item})
}

func DeleteEquipment(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	if err := equipmentService.DeleteEquipment(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Equipment deleted"})
}
