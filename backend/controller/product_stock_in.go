package controller

import (
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var productStockInService *service.ProductStockInService

func InitProductStockInService(svc *service.ProductStockInService) {
	productStockInService = svc
}

type CreateProductStockInInput struct {
	StockInDate       string `json:"stock_in_date"`
	ProductionNo      string `json:"production_no"`
	PurchaseOrderNo   string `json:"purchase_order_no"`
	CustomerCode      string `json:"customer_code"`
	MaterialName      string `json:"material_name" binding:"required"`
	ProductType       string `json:"product_type"`
	Specification     string `json:"specification"`
	Unit              string `json:"unit" binding:"required"`
	StockInQuantity   int    `json:"stock_in_quantity" binding:"required,min=1"`
	TotalQuantity     int    `json:"total_quantity"`
	WarehouseLocation string `json:"warehouse_location"`
	Remark            string `json:"remark"`
	OperatorID        int    `json:"operator_id"`
}

type UpdateProductStockInInput struct {
	ProductionNo      string `json:"production_no"`
	PurchaseOrderNo   string `json:"purchase_order_no"`
	CustomerCode      string `json:"customer_code"`
	MaterialName      string `json:"material_name"`
	ProductType       string `json:"product_type"`
	Specification     string `json:"specification"`
	Unit              string `json:"unit"`
	StockInQuantity   int    `json:"stock_in_quantity"`
	TotalQuantity     int    `json:"total_quantity"`
	WarehouseLocation string `json:"warehouse_location"`
	Remark            string `json:"remark"`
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
// @Param id path int true "入库 ID"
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
		MaterialName:      input.MaterialName,
		ProductType:       input.ProductType,
		Specification:     input.Specification,
		Unit:              input.Unit,
		StockInQuantity:   input.StockInQuantity,
		TotalQuantity:     input.TotalQuantity,
		WarehouseLocation: input.WarehouseLocation,
		Remark:            input.Remark,
		OperatorID:        input.OperatorID,
	}
	
	stockIn, err := productStockInService.CreateStockIn(serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in created", "data": stockIn})
}

// UpdateProductStockIn 更新产品入库记录
// @Summary 更新产品入库记录
// @Description 更新指定产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "入库 ID"
// @Param request body UpdateProductStockInInput true "产品入库信息"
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
		MaterialName:      input.MaterialName,
		ProductType:       input.ProductType,
		Specification:     input.Specification,
		Unit:              input.Unit,
		StockInQuantity:   input.StockInQuantity,
		TotalQuantity:     input.TotalQuantity,
		WarehouseLocation: input.WarehouseLocation,
		Remark:            input.Remark,
	}
	
	stockIn, err := productStockInService.UpdateStockIn(uint(id), serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock in updated", "data": stockIn})
}

// DeleteProductStockIn 删除产品入库记录
// @Summary 删除产品入库记录
// @Description 删除指定产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "入库 ID"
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

// QueryProductStockIns 查询产品入库记录
// @Summary 查询产品入库记录
// @Description 根据条件查询产品入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param production_no query string false "生产单号"
// @Param purchase_no query string false "采购单号"
// @Param customer_code query string false "客户编码"
// @Param material_name query string false "材料名称"
// @Param product_type query string false "产品类型"
// @Param specification query string false "规格"
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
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

// GetProductStockInSummary 获取入库汇总
// @Summary 获取入库汇总
// @Description 按材料名称、产品类型、规格汇总入库数量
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

// GetStockInByProductionNo 根据生产单号获取入库记录
// @Summary 根据生产单号获取入库记录
// @Description 根据生产单号查询入库记录
// @Tags product_stock_in
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param production_no path string true "生产单号"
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
