package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var customerPriceRepo *repository.CustomerPriceRepository

func InitCustomerPriceService(repo *repository.CustomerPriceRepository) {
	customerPriceRepo = repo
}

func CreateCustomerPrice(c *gin.Context) {
	var price models.CustomerPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := customerPriceRepo.Create(&price); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "created", "data": price})
}

func ListCustomerPrices(c *gin.Context) {
	customerName := c.Query("customer_name")
	productName := c.Query("product_name")
	list, err := customerPriceRepo.List(customerName, productName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": len(list)})
}

func UpdateCustomerPrice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var raw map[string]interface{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	allowedFields := map[string]struct{}{
		"customer_id":   {},
		"customer_name": {},
		"customer_code": {},
		"product_name":  {},
		"specification": {},
		"unit_price":    {},
		"remark":        {},
	}
	updates := make(map[string]interface{})
	for key, value := range raw {
		if _, ok := allowedFields[key]; ok {
			updates[key] = value
		}
	}
	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "no valid fields to update"})
		return
	}

	if err := customerPriceRepo.Update(id, updates); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "updated"})
}

func DeleteCustomerPrice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}
	if err := customerPriceRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "deleted"})
}
