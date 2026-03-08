package controller

import (
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var productStockOutService *service.ProductStockOutService

func InitProductStockOutService(svc *service.ProductStockOutService) {
	productStockOutService = svc
}

type CreateProductStockOutInput struct {
	StockInID       int     `json:"stock_in_id" binding:"required"`
	ProductionNo    string  `json:"production_no"`
	StockInNo       string  `json:"stock_in_no"`
	PurchaseOrderNo string  `json:"purchase_order_no"`
	CustomerCode    string  `json:"customer_code"`
	MaterialCode    string  `json:"material_code"`
	MaterialName    string  `json:"material_name" binding:"required"`
	ProductType     string  `json:"product_type"`
	Specification   string  `json:"specification"`
	Unit            string  `json:"unit"`
	StockQuantity   int     `json:"stock_quantity"`
	OutQuantity     int     `json:"out_quantity" binding:"required,min=1"`
	Customer        string  `json:"customer"`
	Price           float64 `json:"price"`
	RecipientID     int     `json:"recipient_id"`
	OutPersonID     int     `json:"out_person_id"`
	OutDate         string  `json:"out_date"`
	Remark          string  `json:"remark"`
}

type ApproveStockOutInput struct {
	ApproverID int    `json:"approver_id" binding:"required"`
	Approved   bool   `json:"approved" binding:"required"`
	Remark     string `json:"remark"`
}

type CreateProductStockReturnInput struct {
	StockOutID     int    `json:"stock_out_id" binding:"required"`
	ReturnQuantity int    `json:"return_quantity" binding:"required,min=1"`
	ReturnPersonID int    `json:"return_person_id"`
	ReturnDate     string `json:"return_date"`
	Remark         string `json:"remark"`
}

// ListProductStockOuts 获取产品出库列表
// @Summary 获取产品出库列表
// @Description 获取所有产品出库记录
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out [get]
func ListProductStockOuts(c *gin.Context) {
	stockOuts, err := productStockOutService.GetAllStockOuts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockOuts})
}

// GetProductStockOutByID 根据 ID 获取产品出库记录
// @Summary 根据 ID 获取产品出库记录
// @Description 根据 ID 获取产品出库详情
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "出库 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/{id} [get]
func GetProductStockOutByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}
	
	stockOut, err := productStockOutService.GetStockOutByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Stock out record not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockOut})
}

// CreateProductStockOut 创建产品出库记录
// @Summary 创建产品出库记录
// @Description 创建新的产品出库记录
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductStockOutInput true "产品出库信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out [post]
func CreateProductStockOut(c *gin.Context) {
	var input CreateProductStockOutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	
	serviceInput := service.CreateProductStockOutInput{
		StockInID:       input.StockInID,
		ProductionNo:    input.ProductionNo,
		StockInNo:       input.StockInNo,
		PurchaseOrderNo: input.PurchaseOrderNo,
		CustomerCode:    input.CustomerCode,
		MaterialCode:    input.MaterialCode,
		MaterialName:    input.MaterialName,
		ProductType:     input.ProductType,
		Specification:   input.Specification,
		Unit:            input.Unit,
		StockQuantity:   input.StockQuantity,
		OutQuantity:     input.OutQuantity,
		Customer:        input.Customer,
		Price:           input.Price,
		RecipientID:     input.RecipientID,
		OutPersonID:     input.OutPersonID,
		OutDate:         input.OutDate,
		Remark:          input.Remark,
	}
	
	stockOut, err := productStockOutService.CreateStockOut(serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock out created", "data": stockOut})
}

// ApproveStockOut 审批出库单
// @Summary 审批出库单
// @Description 管理员审批出库单
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "出库 ID"
// @Param request body ApproveStockOutInput true "审批信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/:id/approve [post]
func ApproveStockOut(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}
	
	var input ApproveStockOutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	
	serviceInput := service.ApproveStockOutInput{
		ApproverID: input.ApproverID,
		Approved:   input.Approved,
		Remark:     input.Remark,
	}
	
	stockOut, err := productStockOutService.ApproveStockOut(uint(id), serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Stock out approved", "data": stockOut})
}

// CompleteStockOut 完成出库
// @Summary 完成出库
// @Description 确认出库完成
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "出库 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/:id/complete [post]
func CompleteStockOut(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}
	
	stockOut, err := productStockOutService.CompleteStockOut(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Stock out completed", "data": stockOut})
}

// CreateProductStockReturn 创建产品退库记录
// @Summary 创建产品退库记录
// @Description 创建新的产品退库记录
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductStockReturnInput true "产品退库信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/return [post]
func CreateProductStockReturn(c *gin.Context) {
	var input CreateProductStockReturnInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	
	serviceInput := service.CreateProductStockReturnInput{
		StockOutID:     input.StockOutID,
		ReturnQuantity: input.ReturnQuantity,
		ReturnPersonID: input.ReturnPersonID,
		ReturnDate:     input.ReturnDate,
		Remark:         input.Remark,
	}
	
	stockReturn, err := productStockOutService.CreateStockReturn(serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Product stock return created", "data": stockReturn})
}

// QueryProductStockOuts 查询产品出库记录
// @Summary 查询产品出库记录
// @Description 根据条件查询产品出库记录
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param specification query string false "规格"
// @Param material_name query string false "材料名称"
// @Param product_type query string false "产品类型"
// @Param production_no query string false "生产单号"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/query [get]
func QueryProductStockOuts(c *gin.Context) {
	query := service.StockOutQuery{
		Specification: c.Query("specification"),
		MaterialName:  c.Query("material_name"),
		ProductType:   c.Query("product_type"),
		ProductionNo:  c.Query("production_no"),
	}
	
	stockOuts, err := productStockOutService.QueryStockOuts(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockOuts})
}

// GetAvailableStock 获取可用库存
// @Summary 获取可用库存
// @Description 根据规格、材料名称、产品类型获取可用库存
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param specification query string false "规格"
// @Param material_name query string false "材料名称"
// @Param product_type query string false "产品类型"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/available_stock [get]
func GetAvailableStock(c *gin.Context) {
	specification := c.Query("specification")
	materialName := c.Query("material_name")
	productType := c.Query("product_type")
	
	stockIns, err := productStockOutService.GetAvailableStock(specification, materialName, productType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIns})
}

// GetStockOutReturns 获取出库退库记录
// @Summary 获取出库退库记录
// @Description 根据出库 ID 获取退库记录
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param stock_out_id path int true "出库 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/stock_out_id/:stock_out_id/returns [get]
func GetStockOutReturns(c *gin.Context) {
	stockOutID, err := strconv.ParseUint(c.Param("stock_out_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid stock_out_id"})
		return
	}
	
	returns, err := productStockOutService.GetStockOutReturns(uint(stockOutID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": returns})
}
