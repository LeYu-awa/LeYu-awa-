package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var statisticService *service.StatisticService

func InitStatisticService(repo *repository.StatisticRepository) {
	statisticService = service.NewStatisticService(repo)
}

// @Summary 首页概览数据
// @Description 获取首页统计卡片数据（今日销售、待办事项等）
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/statistic/home/overview [get]
func HomeOverview(c *gin.Context) {
	data, err := statisticService.HomeOverview()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}

// @Summary 销售趋势
// @Description 获取销售额趋势图数据
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Success 200 {object} map[string]interface{}
// @Router /api/statistic/sales_trend [get]
func SalesTrend(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	data, err := statisticService.SalesTrend(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}

// @Summary 销售Top10
// @Description 获取商品销量排行
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Success 200 {object} map[string]interface{}
// @Router /api/statistic/sales_top_ten [get]
func SalesTopTen(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	data, err := statisticService.SalesTopTen(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}

// @Summary 库存业务统计报表
// @Description 获取产品出库、物料领料及金额汇总
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param customer_code query string false "客户编码或客户名称"
// @Param product_keyword query string false "产品关键词"
// @Param material_keyword query string false "物料关键词"
// @Param production_order_no query string false "生产单号"
// @Success 200 {object} map[string]interface{}
// @Router /api/statistic/inventory_business_report [get]
func InventoryBusinessReport(c *gin.Context) {
	data, err := statisticService.InventoryBusinessReport(
		c.Query("start_date"),
		c.Query("end_date"),
		c.Query("customer_code"),
		c.Query("product_keyword"),
		c.Query("material_keyword"),
		c.Query("production_order_no"),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}

// @Summary 生产单成本核算报表
// @Description 获取指定生产单的材料成本、工序产出与毛利粗算
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param production_order_no query string true "生产单号"
// @Success 200 {object} map[string]interface{}
// @Router /api/statistic/production_order_cost_report [get]
func ProductionOrderCostReport(c *gin.Context) {
	productionOrderNo := strings.TrimSpace(c.Query("production_order_no"))
	if productionOrderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "生产单号不能为空"})
		return
	}

	data, err := statisticService.ProductionOrderCostReport(productionOrderNo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "未找到对应生产单"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}
