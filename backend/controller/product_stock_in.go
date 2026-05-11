package controller

import (
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var productStockInService *service.ProductStockInService

func InitProductStockInService(svc *service.ProductStockInService) {
	productStockInService = svc
}

type CreateProductStockInInput struct {
	StockInDate       string  `json:"stock_in_date"`
	ProductionNo      string  `json:"production_no"`
	PurchaseOrderNo   string  `json:"purchase_order_no"`
	CustomerCode      string  `json:"customer_code"`
	ProductID         int     `json:"product_id"`
	ProductCode       string  `json:"product_code"`
	MaterialName      string  `json:"material_name" binding:"required"`
	ProductType       string  `json:"product_type"`
	Specification     string  `json:"specification"`
	Unit              string  `json:"unit" binding:"required"`
	StockInQuantity   int     `json:"stock_in_quantity" binding:"required,min=1"`
	TotalQuantity     int     `json:"total_quantity"`
	WarehouseLocation string  `json:"warehouse_location"`
	Remark            string  `json:"remark"`
	OperatorID        int     `json:"operator_id"`
	OperatorName      string  `json:"operator_name"`
	MinStock          int     `json:"min_stock"`
	Price             float64 `json:"price"`
}

type BatchCreateProductStockInInput struct {
	Items []CreateProductStockInInput `json:"items" binding:"required,min=1"`
}

type UpdateProductStockInInput struct {
	ProductionNo      string `json:"production_no"`
	PurchaseOrderNo   string `json:"purchase_order_no"`
	CustomerCode      string `json:"customer_code"`
	ProductID         int    `json:"product_id"`
	ProductCode       string `json:"product_code"`
	MaterialName      string `json:"material_name"`
	ProductType       string `json:"product_type"`
	Specification     string `json:"specification"`
	Unit              string `json:"unit"`
	StockInQuantity   int    `json:"stock_in_quantity"`
	TotalQuantity     int    `json:"total_quantity"`
	WarehouseLocation string `json:"warehouse_location"`
	Remark            string `json:"remark"`
	OperatorName      string `json:"operator_name"`
}

// ListProductStockIns 获取产品入库列表
// @Summary 获取产品入库列表
// @Description 获取所有产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in [get]
func ListProductStockIns(c *gin.Context) {
	stockIns, err := productStockInService.GetAllStockIns()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIns})
}

// GetProductStockInByID 根据 ID 获取产品入库记录
// @Summary 根据 ID 获取产品入库记录
// @Description 根据 ID 获取产品入库详情
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "记录 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/{id} [get]
func GetProductStockInByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	stockIn, err := productStockInService.GetStockInByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Stock in record not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIn})
}

// CreateProductStockIn 创建产品入库记录
// @Summary 创建产品入库记录
// @Description 创建新的产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductStockInInput true "产品入库信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in [post]
func CreateProductStockIn(c *gin.Context) {
	var input CreateProductStockInInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serviceInput := service.CreateProductStockInInput{
		StockInDate:       input.StockInDate,
		ProductionNo:      input.ProductionNo,
		PurchaseOrderNo:   input.PurchaseOrderNo,
		CustomerCode:      input.CustomerCode,
		ProductID:         input.ProductID,
		ProductCode:       input.ProductCode,
		MaterialName:      input.MaterialName,
		ProductType:       input.ProductType,
		Specification:     input.Specification,
		Unit:              input.Unit,
		StockInQuantity:   input.StockInQuantity,
		TotalQuantity:     input.TotalQuantity,
		WarehouseLocation: input.WarehouseLocation,
		Remark:            input.Remark,
		OperatorID:        input.OperatorID,
		OperatorName:      input.OperatorName,
		MinStock:          input.MinStock,
		Price:             input.Price,
	}
	if err := normalizeProductStockInCreateInput(&serviceInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	stockIn, err := productStockInService.CreateStockIn(serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in created", "data": stockIn})
}

// BatchCreateProductStockIn 批量创建产品入库记录
// @Summary 批量创建产品入库记录
// @Description 通过 Excel 导入批量创建产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body BatchCreateProductStockInInput true "批量产品入库信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/batch [post]
func BatchCreateProductStockIn(c *gin.Context) {
	var input BatchCreateProductStockInInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serviceInputs := make([]service.CreateProductStockInInput, 0, len(input.Items))
	for _, item := range input.Items {
		serviceInput := service.CreateProductStockInInput{
			StockInDate:       item.StockInDate,
			ProductionNo:      item.ProductionNo,
			PurchaseOrderNo:   item.PurchaseOrderNo,
			CustomerCode:      item.CustomerCode,
			ProductID:         item.ProductID,
			ProductCode:       item.ProductCode,
			MaterialName:      item.MaterialName,
			ProductType:       item.ProductType,
			Specification:     item.Specification,
			Unit:              item.Unit,
			StockInQuantity:   item.StockInQuantity,
			TotalQuantity:     item.TotalQuantity,
			WarehouseLocation: item.WarehouseLocation,
			Remark:            item.Remark,
			OperatorID:        item.OperatorID,
			OperatorName:      item.OperatorName,
			MinStock:          item.MinStock,
			Price:             item.Price,
		}
		if err := normalizeProductStockInCreateInput(&serviceInput); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		serviceInputs = append(serviceInputs, serviceInput)
	}

	stockIns, err := productStockInService.BatchCreateStockIn(serviceInputs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in batch created", "data": gin.H{"count": len(stockIns), "items": stockIns}})
}

// UpdateProductStockIn ���²�Ʒ����¼
// @Summary ���²�Ʒ����¼
// @Description ����ָ����Ʒ����¼
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "��� ID"
// @Param request body UpdateProductStockInInput true "��Ʒ�����Ϣ"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/{id} [put]
func UpdateProductStockIn(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input UpdateProductStockInInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serviceInput := service.UpdateProductStockInInput{
		ProductionNo:      input.ProductionNo,
		PurchaseOrderNo:   input.PurchaseOrderNo,
		CustomerCode:      input.CustomerCode,
		ProductID:         input.ProductID,
		ProductCode:       input.ProductCode,
		MaterialName:      input.MaterialName,
		ProductType:       input.ProductType,
		Specification:     input.Specification,
		Unit:              input.Unit,
		StockInQuantity:   input.StockInQuantity,
		TotalQuantity:     input.TotalQuantity,
		WarehouseLocation: input.WarehouseLocation,
		Remark:            input.Remark,
		OperatorName:      input.OperatorName,
	}
	if err := normalizeProductStockInUpdateInput(&serviceInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	stockIn, err := productStockInService.UpdateStockIn(uint(id), serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in updated", "data": stockIn})
}

// DeleteProductStockIn ɾ����Ʒ����¼
// @Summary ɾ����Ʒ����¼
// @Description ɾ��ָ����Ʒ����¼
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "��� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/{id} [delete]
func DeleteProductStockIn(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	err = productStockInService.DeleteStockIn(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in deleted"})
}

// QueryProductStockIns ��ѯ��Ʒ����¼
// @Summary ��ѯ��Ʒ����¼
// @Description ����������ѯ��Ʒ����¼
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param production_no query string false "��������"
// @Param purchase_no query string false "�ɹ�����"
// @Param customer_code query string false "�ͻ�����"
// @Param material_name query string false "��������"
// @Param product_type query string false "��Ʒ����"
// @Param specification query string false "���"
// @Param start_date query string false "��ʼ����"
// @Param end_date query string false "��������"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/query [get]
func QueryProductStockIns(c *gin.Context) {
	query := service.StockInQuery{
		ProductionNo:  c.Query("production_no"),
		PurchaseNo:    c.Query("purchase_no"),
		CustomerCode:  c.Query("customer_code"),
		MaterialName:  c.Query("material_name"),
		ProductType:   c.Query("product_type"),
		Specification: c.Query("specification"),
		StartDate:     c.Query("start_date"),
		EndDate:       c.Query("end_date"),
	}

	stockIns, err := productStockInService.QueryStockIns(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIns})
}

// GetProductStockInSummary ��ȡ������
// @Summary ��ȡ������
// @Description ���������ơ���Ʒ���͡��������������
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/summary [get]
func GetProductStockInSummary(c *gin.Context) {
	summary, err := productStockInService.GetStockInSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": summary})
}

// GetStockInByProductionNo �����������Ż�ȡ����¼
// @Summary �����������Ż�ȡ����¼
// @Description �����������Ų�ѯ����¼
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param production_no path string true "��������"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_in/production/:production_no [get]
func GetStockInByProductionNo(c *gin.Context) {
	productionNo := c.Param("production_no")

	stockIns, err := productStockInService.GetStockInByProductionNo(productionNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIns})
}
