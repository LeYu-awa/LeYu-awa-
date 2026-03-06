package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var stockService *service.StockService

func InitStockService(repo *repository.StockRepository) {
	stockService = service.NewStockService(repo)
}

// @Summary 出库引用信息
// @Description 根据生产单号查询出库所需的引用信息与库存数量
// @Tags stock
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param work_order_no query string true "生产单号"
// @Success 200 {object} map[string]interface{}
// @Router /stock/out/reference [get]
func GetStockOutReference(c *gin.Context) {
	workOrderNo := c.Query("work_order_no")
	ref, err := stockService.GetStockOutReference(workOrderNo)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": ref})
}

type CreateStockOutInput struct {
	WorkOrderNo           string `json:"work_order_no" binding:"required"`
	StockOutDate          string `json:"stock_out_date" binding:"required"`
	Quantity              int    `json:"quantity" binding:"required"`
	CustomerPurchaseOrder string `json:"customer_purchase_order"`
	CustomerMaterialCode  string `json:"customer_material_code"`
	Remark                string `json:"remark"`
}

// @Summary 产品出库
// @Description 创建出库记录并扣减库存
// @Tags stock
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateStockOutInput true "出库信息"
// @Success 200 {object} map[string]interface{}
// @Router /stock/out [post]
func CreateStockOut(c *gin.Context) {
	var input CreateStockOutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	created, err := stockService.CreateStockOut(service.CreateStockOutInput{
		WorkOrderNo:           input.WorkOrderNo,
		StockOutDate:          input.StockOutDate,
		Quantity:              input.Quantity,
		CustomerPurchaseOrder: input.CustomerPurchaseOrder,
		CustomerMaterialCode:  input.CustomerMaterialCode,
		Remark:                input.Remark,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "stock out created", "data": created})
}
