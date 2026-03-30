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
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func UpdateCustomerPrice(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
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
	id, _ := strconv.Atoi(idStr)
	if err := customerPriceRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "deleted"})
}
