package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"net/http"
	"strconv"
	"strings"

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
	if err := normalizeCustomerPricePayload(&price); err != nil {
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
		"product_id":    {},
		"product_code":  {},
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
	if err := normalizeCustomerPriceUpdates(updates); err != nil {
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

func normalizeCustomerPricePayload(price *models.CustomerPrice) error {
	if price == nil {
		return nil
	}

	price.CustomerName = strings.TrimSpace(price.CustomerName)
	price.CustomerCode = strings.TrimSpace(price.CustomerCode)
	price.ProductCode = strings.TrimSpace(price.ProductCode)
	price.ProductName = strings.TrimSpace(price.ProductName)
	price.Specification = strings.TrimSpace(price.Specification)
	price.Remark = strings.TrimSpace(price.Remark)

	if price.CustomerID > 0 && customerService != nil {
		customer, err := customerService.GetCustomerByID(uint(price.CustomerID))
		if err != nil {
			return err
		}
		price.CustomerName = strings.TrimSpace(customer.CustomerName)
		price.CustomerCode = strings.TrimSpace(customer.CustomerCode)
	}

	if price.ProductID > 0 && productService != nil {
		product, err := productService.GetProductByID(uint(price.ProductID))
		if err != nil {
			return err
		}
		price.ProductCode = strings.TrimSpace(product.ProductCode)
		price.ProductName = strings.TrimSpace(product.ProductName)
		price.Specification = strings.TrimSpace(product.Specification)
	}

	if price.CustomerID <= 0 {
		return errors.New("customer_id is required")
	}
	if price.CustomerName == "" {
		return errors.New("customer_name is required")
	}
	if price.ProductName == "" {
		return errors.New("product_name is required")
	}

	return nil
}

func normalizeCustomerPriceUpdates(updates map[string]interface{}) error {
	trimmedKeys := []string{"customer_name", "customer_code", "product_code", "product_name", "specification", "remark"}
	for _, key := range trimmedKeys {
		if value, ok := updates[key].(string); ok {
			updates[key] = strings.TrimSpace(value)
		}
	}

	if customerID, ok := parseFlexibleInt(updates["customer_id"]); ok && customerID > 0 && customerService != nil {
		customer, err := customerService.GetCustomerByID(uint(customerID))
		if err != nil {
			return err
		}
		updates["customer_name"] = strings.TrimSpace(customer.CustomerName)
		updates["customer_code"] = strings.TrimSpace(customer.CustomerCode)
	}

	if productID, ok := parseFlexibleInt(updates["product_id"]); ok && productID > 0 && productService != nil {
		product, err := productService.GetProductByID(uint(productID))
		if err != nil {
			return err
		}
		updates["product_code"] = strings.TrimSpace(product.ProductCode)
		updates["product_name"] = strings.TrimSpace(product.ProductName)
		updates["specification"] = strings.TrimSpace(product.Specification)
	}

	return nil
}

func parseFlexibleInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	case float32:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}
