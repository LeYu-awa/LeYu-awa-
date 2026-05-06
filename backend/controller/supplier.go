package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var supplierService *service.SupplierService

func InitSupplierService(repo *repository.SupplierRepository) {
	supplierService = service.NewSupplierService(repo)
}

func ListSupplier(c *gin.Context) {
	name := c.Query("name")
	code := c.Query("code")
	list, err := supplierService.ListSuppliers(name, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func GetSupplierByID(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	item, err := supplierService.GetSupplierByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Supplier not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": item})
}

func CreateSupplier(c *gin.Context) {
	var item models.Supplier
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := supplierService.CreateSupplier(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Supplier created", "data": item})
}

func UpdateSupplier(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	var item models.Supplier
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item.ID = uint(id)
	if err := supplierService.UpdateSupplier(&item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Supplier updated", "data": item})
}

func DeleteSupplier(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.ParseUint(idStr, 10, 32)
	if err := supplierService.DeleteSupplier(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Supplier deleted"})
}
