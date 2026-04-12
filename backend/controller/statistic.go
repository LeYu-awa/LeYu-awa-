package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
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
