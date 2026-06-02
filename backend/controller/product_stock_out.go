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
	ProductID       int     `json:"product_id"`
	ProductCode     string  `json:"product_code"`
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
// @Param id path int true "记录 ID"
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
// @Param request body CreateProductStockOutInput true "��Ʒ������Ϣ"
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
		ProductID:       input.ProductID,
		ProductCode:     input.ProductCode,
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

// ApproveStockOut �������ⵥ
// @Summary �������ⵥ
// @Description ����Ա�������ⵥ
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "���� ID"
// @Param request body ApproveStockOutInput true "������Ϣ"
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

// CompleteStockOut ��ɳ���
// @Summary ��ɳ���
// @Description ȷ�ϳ������
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "���� ID"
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

// CreateProductStockReturn ������Ʒ�˿��¼
// @Summary ������Ʒ�˿��¼
// @Description �����µĲ�Ʒ�˿��¼
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductStockReturnInput true "��Ʒ�˿���Ϣ"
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

// QueryProductStockOuts ��ѯ��Ʒ�����¼
// @Summary ��ѯ��Ʒ�����¼
// @Description ����������ѯ��Ʒ�����¼
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param specification query string false "���"
// @Param material_name query string false "��������"
// @Param product_type query string false "��Ʒ����"
// @Param production_no query string false "��������"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/query [get]
func QueryProductStockOuts(c *gin.Context) {
	query := service.StockOutQuery{
		Specification: c.Query("specification"),
		MaterialName:  c.Query("material_name"),
		ProductType:   c.Query("product_type"),
		ProductionNo:  c.Query("production_no"),
		CustomerCode:  c.Query("customer_code"),
		StartDate:     c.Query("start_date"),
		EndDate:       c.Query("end_date"),
	}

	stockOuts, err := productStockOutService.QueryStockOuts(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockOuts})
}

// GetAvailableStock ��ȡ���ÿ��
// @Summary ��ȡ���ÿ��
// @Description ���ݹ�񡢲������ơ���Ʒ���ͻ�ȡ���ÿ��
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param specification query string false "���"
// @Param material_name query string false "��������"
// @Param product_type query string false "��Ʒ����"
// @Success 200 {object} map[string]interface{}
// @Router /api/product_stock_out/available_stock [get]
func GetAvailableStock(c *gin.Context) {
	specification := c.Query("specification")
	materialName := c.Query("material_name")
	productType := c.Query("product_type")
	customerCode := c.Query("customer_code")
	productionNo := c.Query("production_no")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	stockIns, err := productStockOutService.GetAvailableStock(specification, materialName, productType, customerCode, productionNo, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": stockIns})
}

// GetStockOutReturns ��ȡ�����˿��¼
// @Summary ��ȡ�����˿��¼
// @Description ���ݳ��� ID ��ȡ�˿��¼
// @Tags product_stock_out
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param stock_out_id path int true "���� ID"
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

func GetStockReport(c *gin.Context) {
	query := service.StockReportQuery{
		StartDate:     c.Query("start_date"),
		EndDate:       c.Query("end_date"),
		CustomerCode:  c.Query("customer_code"),
		ProductType:   c.Query("product_type"),
		Specification: c.Query("specification"),
		MaterialName:  c.Query("material_name"),
	}

	report, err := productStockOutService.GetStockReport(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": report})
}
