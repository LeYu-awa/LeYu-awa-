package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// @Summary 首页概览数据
// @Description 获取首页统计卡片数据（今日销售、待办事项等）
// @Tags statistic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /statistic/home/overview [get]
func HomeOverview(c *gin.Context) {
	// TODO: 实现真实业务逻辑，统计今日销售额、订单数、库存预警等
	// 目前返回 Mock 数据以支持前端展示
	data := gin.H{
		"sales_amount":              12800.50, // 今日销售额
		"sales_count":               15,       // 今日销售笔数
		"purchase_count":            3,        // 今日采购笔数
		"stock_in_task_count":       5,        // 待入库
		"stock_out_task_count":      8,        // 待出库
		"inventory_warning_count":   2,        // 库存预警
		"arrears_receivable_amount": 5000.00,  // 应收欠款
		"arrears_payable_amount":    2000.00,  // 应付欠款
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
// @Router /statistic/sales_trend [get]
func SalesTrend(c *gin.Context) {
	// TODO: 根据日期范围查询数据库
	// Mock 数据：模拟最近7天的销售趋势
	// 前端需要字段：date, warehouse_name, total_sales_amount
	data := []gin.H{
		{"date": "2023-10-01", "warehouse_name": "总仓", "total_sales_amount": 3000},
		{"date": "2023-10-02", "warehouse_name": "总仓", "total_sales_amount": 4500},
		{"date": "2023-10-03", "warehouse_name": "总仓", "total_sales_amount": 2800},
		{"date": "2023-10-04", "warehouse_name": "总仓", "total_sales_amount": 5600},
		{"date": "2023-10-05", "warehouse_name": "总仓", "total_sales_amount": 3200},
		{"date": "2023-10-06", "warehouse_name": "总仓", "total_sales_amount": 6000},
		{"date": "2023-10-07", "warehouse_name": "总仓", "total_sales_amount": 4200},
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
// @Router /statistic/sales_top_ten [get]
func SalesTopTen(c *gin.Context) {
	// TODO: 查询数据库获取销量排行
	// Mock 数据
	// 前端需要字段：goods_name, total_sales_quantity
	data := []gin.H{
		{"goods_name": "产品A", "total_sales_quantity": 120},
		{"goods_name": "产品B", "total_sales_quantity": 98},
		{"goods_name": "产品C", "total_sales_quantity": 85},
		{"goods_name": "产品D", "total_sales_quantity": 72},
		{"goods_name": "产品E", "total_sales_quantity": 60},
		{"goods_name": "产品F", "total_sales_quantity": 45},
		{"goods_name": "产品G", "total_sales_quantity": 30},
		{"goods_name": "产品H", "total_sales_quantity": 25},
		{"goods_name": "产品I", "total_sales_quantity": 15},
		{"goods_name": "产品J", "total_sales_quantity": 10},
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": data})
}
