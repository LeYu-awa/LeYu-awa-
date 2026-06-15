package controller

import (
	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/service"
	"erp-new/backend/utils"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var productionOrderService *service.ProductionOrderService

func InitProductionOrderService(svc *service.ProductionOrderService) {
	productionOrderService = svc
}

type CreateProductionOrderInput struct {
	OrderNo            string                       `json:"order_no" binding:"required"`
	ProductionNo       string                       `json:"production_no" binding:"required"`
	CustomerID         int                          `json:"customer_id"`
	CustomerName       string                       `json:"customer_name"`
	CustomerOrderNo    string                       `json:"customer_order_no"`
	CustomerMaterialNo string                       `json:"customer_material_no"`
	ProductID          int                          `json:"product_id"`
	ProductName        string                       `json:"product_name" binding:"required"`
	Specification      string                       `json:"specification"`
	QualityRequirement string                       `json:"quality_requirement"`
	Quantity           int                          `json:"quantity" binding:"required,min=1"`
	PlanQuantity       int                          `json:"plan_quantity"`
	Price              float64                      `json:"price"`
	YieldRate          float64                      `json:"yield_rate"`
	StartDate          string                       `json:"start_date"`
	DeliveryDate       string                       `json:"delivery_date" binding:"required"`
	ProductionPlanDate string                       `json:"production_plan_date"`
	BatchDates         []CreateProductionBatchInput `json:"batch_dates"`
	ProductType        string                       `json:"product_type" binding:"required"`
	ProcessID          int                          `json:"process_id"`
	Remark             string                       `json:"remark"`
}

type CreateProductionBatchInput struct {
	BatchNo   int    `json:"batch_no" binding:"required"`
	BatchDate string `json:"batch_date"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type UpdateProductionOrderInput struct {
	OrderNo            string                       `json:"order_no"`
	ProductionNo       string                       `json:"production_no"`
	CustomerID         int                          `json:"customer_id"`
	CustomerName       string                       `json:"customer_name"`
	CustomerOrderNo    string                       `json:"customer_order_no"`
	CustomerMaterialNo string                       `json:"customer_material_no"`
	ProductID          int                          `json:"product_id"`
	ProductName        string                       `json:"product_name"`
	Specification      string                       `json:"specification"`
	QualityRequirement string                       `json:"quality_requirement"`
	Quantity           int                          `json:"quantity"`
	PlanQuantity       int                          `json:"plan_quantity"`
	Price              float64                      `json:"price"`
	YieldRate          float64                      `json:"yield_rate"`
	StartDate          string                       `json:"start_date"`
	DeliveryDate       string                       `json:"delivery_date"`
	ProductionPlanDate string                       `json:"production_plan_date"`
	BatchDates         []CreateProductionBatchInput `json:"batch_dates"`
	ProductType        string                       `json:"product_type"`
	ProcessID          int                          `json:"process_id"`
	ProcessCode        string                       `json:"process_code"`
	OrderStatus        string                       `json:"order_status"`
	Remark             string                       `json:"remark"`
}

// ListProductionOrders ��ȡ���������б�
// @Summary ��ȡ���������б�
// @Description ��ȡ�������������б�
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order [get]
func ListProductionOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSizeText := strings.TrimSpace(c.Query("page_size"))
	if pageSizeText == "" {
		pageSizeText = strings.TrimSpace(c.Query("pageSize"))
	}
	pageSize, _ := strconv.Atoi(pageSizeText)

	orderNo := strings.TrimSpace(c.Query("order_no"))
	if orderNo == "" {
		orderNo = strings.TrimSpace(c.Query("orderNo"))
	}
	productionNo := strings.TrimSpace(c.Query("production_no"))
	if productionNo == "" {
		productionNo = strings.TrimSpace(c.Query("productionNo"))
	}
	customerName := strings.TrimSpace(c.Query("customer_name"))
	if customerName == "" {
		customerName = strings.TrimSpace(c.Query("customerName"))
	}
	productName := strings.TrimSpace(c.Query("product_name"))
	if productName == "" {
		productName = strings.TrimSpace(c.Query("productName"))
	}
	status := strings.TrimSpace(c.Query("status"))
	excludeScheduled := false
	switch strings.ToLower(strings.TrimSpace(c.Query("exclude_scheduled"))) {
	case "1", "true", "yes":
		excludeScheduled = true
	}
	startDate := strings.TrimSpace(c.Query("start_date"))
	if startDate == "" {
		startDate = strings.TrimSpace(c.Query("startDate"))
	}
	endDate := strings.TrimSpace(c.Query("end_date"))
	if endDate == "" {
		endDate = strings.TrimSpace(c.Query("endDate"))
	}

	orders, total, err := productionOrderService.ListOrders(service.OrderListQuery{
		Page:             page,
		PageSize:         pageSize,
		OrderNo:          orderNo,
		ProductionNo:     productionNo,
		CustomerName:     customerName,
		ProductName:      productName,
		Status:           status,
		ExcludeScheduled: excludeScheduled,
		StartDate:        startDate,
		EndDate:          endDate,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":      200,
		"data":      orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetScheduleDetail 获取排产计划明细(已排产的订单)
func GetScheduleDetail(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 查询已排产及已完结订单，作为排产明细的基础
	orders, total, err := productionOrderService.ListOrders(service.OrderListQuery{
		Page:     page,
		PageSize: pageSize,
		Statuses: []string{"in_production", "completed"},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      200,
		"data":      orders,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetProductionOrderByID  ID ȡ��������
// @Summary ���� ID ��ȡ��������
// @Description ���� ID ��ȡ������������
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�������� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/{id} [get]
func GetProductionOrderByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	order, err := productionOrderService.GetOrderByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": order})
}

// CreateProductionOrder ������������
// @Summary ������������
// @Description �����µ���������
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProductionOrderInput true "����������Ϣ"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order [post]
func CreateProductionOrder(c *gin.Context) {
	var input CreateProductionOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	deliveryDate, err := utils.ParseTime(input.DeliveryDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid delivery date format"})
		return
	}

	startDate, err := utils.ParseTime(input.StartDate)
	if input.StartDate != "" && err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid start date format"})
		return
	}

	productionPlanDate := deliveryDate
	if input.ProductionPlanDate != "" {
		parsedPlanDate, err := utils.ParseTime(input.ProductionPlanDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid production plan date format"})
			return
		}
		productionPlanDate = parsedPlanDate
	}

	serviceInput := service.CreateProductionOrderInput{
		OrderNo:            input.OrderNo,
		ProductionNo:       input.ProductionNo,
		CustomerID:         input.CustomerID,
		CustomerName:       input.CustomerName,
		CustomerOrderNo:    input.CustomerOrderNo,
		CustomerMaterialNo: input.CustomerMaterialNo,
		ProductID:          input.ProductID,
		ProductName:        input.ProductName,
		Specification:      input.Specification,
		QualityRequirement: input.QualityRequirement,
		Quantity:           input.Quantity,
		PlanQuantity:       input.PlanQuantity,
		Price:              input.Price,
		YieldRate:          input.YieldRate,
		StartDate:          startDate,
		DeliveryDate:       deliveryDate,
		ProductionPlanDate: productionPlanDate,
		ProductType:        input.ProductType,
		ProcessID:          input.ProcessID,
		Remark:             input.Remark,
		BatchDates:         make([]service.CreateProductionBatchInput, len(input.BatchDates)),
	}
	if serviceInput.PlanQuantity <= 0 {
		serviceInput.PlanQuantity = serviceInput.Quantity
	}

	for i, batch := range input.BatchDates {
		serviceInput.BatchDates[i] = service.CreateProductionBatchInput{
			BatchNo:  batch.BatchNo,
			Quantity: batch.Quantity,
		}
		if batch.BatchDate != "" {
			if t, err := utils.ParseTime(batch.BatchDate); err == nil {
				serviceInput.BatchDates[i].BatchDate = t
			}
		}
	}

	order, err := productionOrderService.CreateOrder(serviceInput)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	resp := gin.H{"code": 200, "message": "Production order created", "data": order}
	c.JSON(http.StatusOK, resp)
}

func resolveProcessCodeByCatalogID(processID int) string {
	if processID <= 0 || global.DB == nil {
		return ""
	}

	var catalog models.ProcessCatalog
	if err := global.DB.Select("process_code").Where("catalog_id = ?", processID).First(&catalog).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(catalog.ProcessCode)
}

func resolveAutoPlanDate(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}

	target := order.DeliveryDate
	if order.ProductionPlanDate != nil && !order.ProductionPlanDate.IsZero() {
		target = *order.ProductionPlanDate
	}
	for i := range order.BatchDates {
		d := order.BatchDates[i].BatchDate
		if d.IsZero() {
			continue
		}
		if target.IsZero() || d.Before(target) {
			target = d
		}
	}

	if target.IsZero() {
		target = time.Now()
	}
	return target.Format("2006-01-02")
}

// UpdateProductionOrder ������������
// @Summary ������������
// @Description ����ָ������������Ϣ
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�������� ID"
// @Param request body UpdateProductionOrderInput true "����������Ϣ"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/{id} [put]
func UpdateProductionOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input UpdateProductionOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serviceInput := service.UpdateProductionOrderInput{
		OrderNo:            input.OrderNo,
		ProductionNo:       input.ProductionNo,
		CustomerID:         input.CustomerID,
		CustomerName:       input.CustomerName,
		CustomerOrderNo:    input.CustomerOrderNo,
		CustomerMaterialNo: input.CustomerMaterialNo,
		ProductID:          input.ProductID,
		ProductName:        input.ProductName,
		Specification:      input.Specification,
		QualityRequirement: input.QualityRequirement,
		Quantity:           input.Quantity,
		Price:              input.Price,
		YieldRate:          input.YieldRate,
		ProductType:        input.ProductType,
		ProcessID:          input.ProcessID,
		ProcessCode:        input.ProcessCode,
		OrderStatus:        input.OrderStatus,
		Remark:             input.Remark,
	}

	if input.StartDate != "" {
		if t, err := utils.ParseTime(input.StartDate); err == nil {
			serviceInput.StartDate = t
		}
	}

	if input.DeliveryDate != "" {
		if t, err := utils.ParseTime(input.DeliveryDate); err == nil {
			serviceInput.DeliveryDate = t
		}
	}

	if input.ProductionPlanDate != "" {
		if t, err := utils.ParseTime(input.ProductionPlanDate); err == nil {
			serviceInput.ProductionPlanDate = t
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid production plan date format"})
			return
		}
	}

	if len(input.BatchDates) > 0 {
		serviceInput.BatchDates = make([]service.CreateProductionBatchInput, len(input.BatchDates))
		for i, batch := range input.BatchDates {
			serviceInput.BatchDates[i] = service.CreateProductionBatchInput{
				BatchNo:  batch.BatchNo,
				Quantity: batch.Quantity,
			}
			if batch.BatchDate != "" {
				if t, err := utils.ParseTime(batch.BatchDate); err == nil {
					serviceInput.BatchDates[i].BatchDate = t
				}
			}
		}
	}

	order, err := productionOrderService.UpdateOrder(uint(id), serviceInput)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Production order updated", "data": order})
}

func UpdateProductionPlanDate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input struct {
		ProductionPlanDate string `json:"production_plan_date" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	planDate, err := utils.ParseTime(input.ProductionPlanDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid production plan date format"})
		return
	}

	order, err := productionOrderService.UpdateProductionPlanDate(uint(id), planDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Production plan date updated", "data": order})
}

// DeleteProductionOrder ɾ����������
// @Summary ɾ����������
// @Description ɾ��ָ����������
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�������� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/{id} [delete]
func DeleteProductionOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	err = productionOrderService.DeleteOrder(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Production order deleted"})
}

// GetUncompletedOrders ��ȡδ��ɶ���
// @Summary ��ȡδ��ɶ����б�
// @Description ��ȡ����δ��ɵ����������б�
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/uncompleted [get]
func GetUncompletedOrders(c *gin.Context) {
	orders, err := productionOrderService.GetUncompletedOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": orders})
}

// QueryProductionOrders ��ѯ��������
// @Summary ��ѯ��������
// @Description ����������ѯ��������
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "��ʼ����"
// @Param end_date query string false "��������"
// @Param customer_name query string false "�ͻ�����"
// @Param production_no query string false "��������"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/query [get]
func QueryProductionOrders(c *gin.Context) {
	query := service.OrderQuery{
		StartDate:    c.Query("start_date"),
		EndDate:      c.Query("end_date"),
		CustomerName: c.Query("customer_name"),
		ProductionNo: c.Query("production_no"),
	}

	orders, err := productionOrderService.QueryOrders(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": orders})
}

// CompleteProductionOrder �����������
// @Summary �����������
// @Description ��ָ�������������Ϊ���
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�������� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/{id}/complete [post]
func CompleteProductionOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	err = productionOrderService.CompleteOrder(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Production order completed"})
}

func ForceCompleteProductionOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	order, err := productionOrderService.ForceCompleteOrder(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Production order force completed", "data": order})
}

func TraceProductionOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	trace, err := productionOrderService.GetOrderTrace(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": trace})
}

// UpdateCompletedQuantity �������������
// @Summary �������������
// @Description �����������������������
// @Tags production_order
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�������� ID"
// @Param request body object true "���������"
// @Success 200 {object} map[string]interface{}
// @Router /api/production_order/{id}/completed_quantity [put]
func UpdateCompletedQuantity(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err = productionOrderService.UpdateCompletedQuantity(uint(id), input.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Completed quantity updated"})
}

func PendingShipment(c *gin.Context) {
	date := c.Query("date")
	result, err := productionOrderService.GetPendingShipment(date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}

func MarkShipment(c *gin.Context) {
	var input struct {
		ProductionOrderNo string `json:"productionOrderNo" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := productionOrderService.MarkShipped(input.ProductionOrderNo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Shipment marked"})
}

func ProductionDashboardQuery(c *gin.Context) {
	query := service.ProductionDashboardQuery{
		SalesStartDate:  c.Query("salesStartDate"),
		SalesEndDate:    c.Query("salesEndDate"),
		PurchaseOrderNo: c.Query("purchaseOrderNo"),
		ProductSpec:     c.Query("productSpec"),
		PendingQty:      c.Query("pendingQty"),
		ProdStartDate:   c.Query("prodStartDate"),
		ProdEndDate:     c.Query("prodEndDate"),
		Process:         c.Query("process"),
		ProcessTypes:    c.Query("processTypes"),
	}

	result, err := productionOrderService.GetDashboard(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}

func ProgressBoard(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	orderNo := c.Query("order_no")
	processName := c.Query("process_name")

	items, total, summary, err := productionOrderService.GetProgressBoard(page, pageSize, orderNo, processName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"data":    items,
		"total":   total,
		"summary": summary,
	})
}

func DispatchPlan(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	productionNo := c.Query("production_no")
	processName := c.Query("process_name")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	result, total, err := productionOrderService.GetDispatchPlan(startDate, endDate, productionNo, processName, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"data":  result,
		"total": total,
	})
}
