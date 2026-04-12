package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var productService *service.ProductService

func InitProductService(repo *repository.ProductRepository) {
	productService = service.NewProductService(repo)
}

type ProductResponse struct {
	ID                 int    `json:"id"`
	ProductID          int    `json:"product_id"`
	ProductName        string `json:"product_name"`
	ProductCode        string `json:"product_code"`
	Specification      string `json:"specification"`
	ProductType        string `json:"product_type"`
	Unit               string `json:"unit"`
	DefaultProcessID   *int   `json:"default_process_id"`
	DefaultProcessCode string `json:"default_process_code"`
	Remark             string `json:"remark"`
	IsEnabled          bool   `json:"is_enabled"`
}

func ListProduct(c *gin.Context) {
	keyword := c.Query("keyword")
	productType := c.Query("product_type")
	enabled := c.Query("is_enabled")

	list, err := productService.ListProducts(keyword, productType, enabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	result := make([]ProductResponse, 0, len(list))
	for i := range list {
		result = append(result, toProductResponse(&list[i]))
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result, "total": len(result)})
}

func ListProductOptions(c *gin.Context) {
	list, err := productService.ListProducts(c.Query("keyword"), c.Query("product_type"), "true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	result := make([]ProductResponse, 0, len(list))
	for i := range list {
		result = append(result, toProductResponse(&list[i]))
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}

func GetProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	item, err := productService.GetProductByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Product not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": toProductResponse(item)})
}

func CreateProduct(c *gin.Context) {
	var input service.CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	item, err := productService.CreateProduct(input)
	if err != nil {
		if err == service.ErrProductNameRequired || err == service.ErrProductCodeExists {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product created", "data": toProductResponse(item)})
}

func UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var input service.UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	item, err := productService.UpdateProduct(uint(id), input)
	if err != nil {
		if err == service.ErrProductNameRequired || err == service.ErrProductCodeExists {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product updated", "data": toProductResponse(item)})
}

func DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := productService.DeleteProduct(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product deleted"})
}

func toProductResponse(item *models.Product) ProductResponse {
	if item == nil {
		return ProductResponse{}
	}
	return ProductResponse{
		ID:                 item.ProductID,
		ProductID:          item.ProductID,
		ProductName:        strings.TrimSpace(item.ProductName),
		ProductCode:        strings.TrimSpace(item.ProductCode),
		Specification:      strings.TrimSpace(item.Specification),
		ProductType:        strings.TrimSpace(item.ProductType),
		Unit:               firstNonEmptyProductValue(item.Unit, "PCS"),
		DefaultProcessID:   item.DefaultProcessID,
		DefaultProcessCode: strings.TrimSpace(item.DefaultProcessCode),
		Remark:             strings.TrimSpace(item.Remark),
		IsEnabled:          item.IsEnabled,
	}
}

func firstNonEmptyProductValue(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}
