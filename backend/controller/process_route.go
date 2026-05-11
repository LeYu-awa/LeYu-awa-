package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var processRouteService *service.ProcessRouteService

func InitProcessRouteService(repo *repository.ProcessRouteRepository, paramRepo ...*repository.ProcessParamRepository) {
	processRouteService = service.NewProcessRouteService(repo, paramRepo...)
}

func ListProcessRoute(c *gin.Context) {
	code := c.Query("process_code")
	list, err := processRouteService.List(code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ReplaceProcessRoute(c *gin.Context) {
	var input service.ProcessRouteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processRouteService.Replace(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK"})
}

func BatchReplaceProcessRoute(c *gin.Context) {
	var input service.BatchProcessRouteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	processCount, routeCount, err := processRouteService.BatchReplace(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK", "data": gin.H{"process_count": processCount, "route_count": routeCount}})
}

func CopyProcessRoute(c *gin.Context) {
	var input service.CopyProcessRouteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processRouteService.Copy(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "OK"})
}

// 暂不提供单行删除，统一使用 Replace 覆盖式保存

// 兼容路径：GET /api/process/{code}/steps
func ListProcessRouteByCode(c *gin.Context) {
	code := c.Param("code")
	list, err := processRouteService.List(code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}
