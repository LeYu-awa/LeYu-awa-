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

type customerPriceImportRow struct {
	ProductCode   string  `json:"product_code"`
	ProductName   string  `json:"product_name"`
	Specification string  `json:"specification"`
	UnitPrice     float64 `json:"unit_price"`
	Remark        string  `json:"remark"`
}

type customerPriceImportRequest struct {
	CustomerID int                      `json:"customer_id"`
	SheetID    int                      `json:"sheet_id"`
	ImportMode string                   `json:"import_mode"`
	Rows       []customerPriceImportRow `json:"rows"`
}

type customerPriceImportFailure struct {
	Row         int    `json:"row"`
	ProductCode string `json:"product_code"`
	Message     string `json:"message"`
}

type customerPriceBatchUpdateRequest struct {
	Rows []struct {
		PriceID   int     `json:"price_id"`
		UnitPrice float64 `json:"unit_price"`
		Remark    string  `json:"remark"`
	} `json:"rows"`
}

type customerPriceBatchDeleteRequest struct {
	IDs []int `json:"ids"`
}

type customerPriceSheetRequest struct {
	CustomerID int    `json:"customer_id"`
	SheetName  string `json:"sheet_name"`
	SheetCode  string `json:"sheet_code"`
	Remark     string `json:"remark"`
	IsDefault  bool   `json:"is_default"`
}

func ListCustomerPrices(c *gin.Context) {
	customerName := strings.TrimSpace(c.Query("customer_name"))
	productName := strings.TrimSpace(c.Query("product_name"))
	customerID, _ := strconv.Atoi(strings.TrimSpace(c.Query("customer_id")))
	sheetID, _ := strconv.Atoi(strings.TrimSpace(c.Query("sheet_id")))
	list, err := customerPriceRepo.ListByFilter(customerID, sheetID, customerName, productName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": len(list)})
}

func ListCustomerPriceSheets(c *gin.Context) {
	customerID, _ := strconv.Atoi(strings.TrimSpace(c.Query("customer_id")))
	if customerID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "customer_id is required"})
		return
	}
	customerName := strings.TrimSpace(c.Query("customer_name"))
	customerCode := strings.TrimSpace(c.Query("customer_code"))
	if customerPriceRepo == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "repository not initialized"})
		return
	}
	sheets, err := customerPriceRepo.ListSheets(customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if len(sheets) == 0 {
		sheet, err := customerPriceRepo.CreateOrGetDefaultSheet(customerID, customerName, customerCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		sheets = []models.CustomerPriceSheet{*sheet}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": sheets, "total": len(sheets)})
}

func CreateCustomerPriceSheet(c *gin.Context) {
	var req customerPriceSheetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if req.CustomerID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "customer_id is required"})
		return
	}
	req.SheetName = strings.TrimSpace(req.SheetName)
	req.SheetCode = strings.ToUpper(strings.TrimSpace(req.SheetCode))
	req.Remark = strings.TrimSpace(req.Remark)
	if req.SheetName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "sheet_name is required"})
		return
	}
	if req.SheetCode == "" {
		req.SheetCode = strings.ReplaceAll(req.SheetName, " ", "-")
	}
	sheet := &models.CustomerPriceSheet{
		CustomerID: req.CustomerID,
		SheetName:  req.SheetName,
		SheetCode:  req.SheetCode,
		Remark:     req.Remark,
		IsDefault:  req.IsDefault,
	}
	if err := customerPriceRepo.CreateSheet(sheet); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "created", "data": sheet})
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
	if customerPriceRepo != nil {
		if price.SheetID <= 0 {
			sheet, err := customerPriceRepo.CreateOrGetDefaultSheet(price.CustomerID, price.CustomerName, price.CustomerCode)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
				return
			}
			price.SheetID = sheet.SheetID
		}
	}
	if err := customerPriceRepo.Create(&price); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if price.SheetID > 0 {
		_ = customerPriceRepo.SyncSheetPriceCount(price.SheetID)
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "created", "data": price})
}

func ImportCustomerPrices(c *gin.Context) {
	var req customerPriceImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if req.CustomerID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "customer_id is required"})
		return
	}
	if len(req.Rows) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "rows is required"})
		return
	}
	if customerService == nil || productService == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "service not initialized"})
		return
	}

	customer, err := customerService.GetCustomerByID(uint(req.CustomerID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "客户不存在"})
		return
	}

	sheetID := req.SheetID
	if sheetID <= 0 {
		sheet, err := customerPriceRepo.CreateOrGetDefaultSheet(customer.CustomerID, customer.CustomerName, customer.CustomerCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		sheetID = sheet.SheetID
	}

	created := 0
	updated := 0
	failures := make([]customerPriceImportFailure, 0)
	for index, row := range req.Rows {
		productCode := strings.TrimSpace(row.ProductCode)
		productName := strings.TrimSpace(row.ProductName)
		specification := strings.TrimSpace(row.Specification)
		if productCode == "" && productName == "" {
			failures = append(failures, customerPriceImportFailure{Row: index + 2, ProductCode: productCode, Message: "产品编码或产品名称不能为空"})
			continue
		}
		if row.UnitPrice < 0 {
			failures = append(failures, customerPriceImportFailure{Row: index + 2, ProductCode: productCode, Message: "单价不能小于0"})
			continue
		}

		var product *models.Product
		if productCode != "" {
			product, err = productService.GetProductByCode(productCode)
			if err != nil {
				failures = append(failures, customerPriceImportFailure{Row: index + 2, ProductCode: productCode, Message: "产品编码不存在"})
				continue
			}
		} else {
			product, err = productService.ResolveProductReference(0, productName, specification, "")
			if err != nil {
				failures = append(failures, customerPriceImportFailure{Row: index + 2, ProductCode: productCode, Message: err.Error()})
				continue
			}
		}

		price := models.CustomerPrice{
			SheetID:       sheetID,
			CustomerID:    customer.CustomerID,
			CustomerName:  strings.TrimSpace(customer.CustomerName),
			CustomerCode:  strings.TrimSpace(customer.CustomerCode),
			ProductID:     product.ProductID,
			ProductCode:   strings.TrimSpace(product.ProductCode),
			ProductName:   strings.TrimSpace(product.ProductName),
			Specification: strings.TrimSpace(product.Specification),
			UnitPrice:     row.UnitPrice,
			Remark:        strings.TrimSpace(row.Remark),
		}
		isCreated, err := customerPriceRepo.UpsertByCustomerProduct(&price)
		if err != nil {
			failures = append(failures, customerPriceImportFailure{Row: index + 2, ProductCode: productCode, Message: err.Error()})
			continue
		}
		if isCreated {
			created++
		} else {
			updated++
		}
	}

	_ = customerPriceRepo.SyncSheetPriceCount(sheetID)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "imported", "data": gin.H{"created": created, "updated": updated, "failed": len(failures), "failures": failures}})
}

func BatchUpdateCustomerPrices(c *gin.Context) {
	var req customerPriceBatchUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if len(req.Rows) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "rows is required"})
		return
	}

	items := make([]models.CustomerPrice, 0, len(req.Rows))
	for _, row := range req.Rows {
		if row.PriceID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "price_id is required"})
			return
		}
		if row.UnitPrice < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "unit_price cannot be less than 0"})
			return
		}
		items = append(items, models.CustomerPrice{PriceID: row.PriceID, UnitPrice: row.UnitPrice, Remark: strings.TrimSpace(row.Remark)})
	}

	if err := customerPriceRepo.BatchUpdate(items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "updated", "data": gin.H{"updated": len(items)}})
}

func BatchDeleteCustomerPrices(c *gin.Context) {
	var req customerPriceBatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	ids := make([]int, 0, len(req.IDs))
	seen := make(map[int]struct{})
	for _, id := range req.IDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "ids is required"})
		return
	}
	sheetIDs, _ := customerPriceRepo.GetSheetIDsByPriceIDs(ids)
	if err := customerPriceRepo.BatchDelete(ids); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	for _, sheetID := range sheetIDs {
		if sheetID > 0 {
			_ = customerPriceRepo.SyncSheetPriceCount(sheetID)
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "deleted", "data": gin.H{"deleted": len(ids)}})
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
		"sheet_id":      {},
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
	sheetID, _ := customerPriceRepo.GetSheetIDByPriceID(id)
	if err := customerPriceRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if sheetID > 0 {
		_ = customerPriceRepo.SyncSheetPriceCount(sheetID)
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
