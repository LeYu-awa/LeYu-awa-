package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

var processService *service.ProcessService

func InitProcessService(repo *repository.ProcessRepository, routeRepo *repository.ProcessRouteRepository, paramRepo *repository.ProcessParamRepository, catalogRepo ...*repository.ProcessCatalogRepository) {
	processService = service.NewProcessService(repo, routeRepo)
	processService.SetParamRepo(paramRepo)
	if len(catalogRepo) > 0 && catalogRepo[0] != nil {
		processService.SetCatalogRepo(catalogRepo[0])
	}
}

// @Summary 获取工艺列表
// @Description 按产品名称和产品类型查询工艺
// @Tags process
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name query string false "产品名称"
// @Param product_type query string false "产品类型"
// @Success 200 {object} map[string]interface{}
// @Router /process [get]
func ListProcess(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	query := repository.ProcessQuery{
		Name:          c.Query("name"),
		ProcessCode:   c.Query("process_code"),
		MaterialCode:  c.Query("material_code"),
		ProductType:   c.Query("product_type"),
		Customer:      c.Query("customer"),
		Specification: c.Query("specification"),
		Page:          page,
		PageSize:      pageSize,
		WithRelated:   strings.EqualFold(c.Query("with_related"), "true"),
	}
	result, err := processService.ListProcess(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result.List, "total": result.Total, "page": result.Page, "page_size": result.PageSize})
}

// @Summary 获取工艺详情
// @Description 根据ID获取工艺详情
// @Tags process
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "工艺ID"
// @Success 200 {object} map[string]interface{}
// @Router /process/{id} [get]
func GetProcessByID(c *gin.Context) {
	id := c.Param("id")
	process, err := processService.GetProcessByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": process})
}

func GetProcessByCode(c *gin.Context) {
	code := c.Param("code")
	process, err := processService.GetProcessByCode(code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": process})
}

// @Summary 新增工艺
// @Description 创建工艺及参数
// @Tags process
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body service.ProcessInput true "工艺参数"
// @Success 200 {object} map[string]interface{}
// @Router /process [post]
func CreateProcess(c *gin.Context) {
	var input service.ProcessInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	process, err := processService.CreateProcess(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Process created", "data": process})
}

// @Summary 更新工艺
// @Description 更新指定工艺及参数
// @Tags process
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "工艺ID"
// @Param request body service.ProcessInput true "工艺参数"
// @Success 200 {object} map[string]interface{}
// @Router /process/{id} [put]
func UpdateProcess(c *gin.Context) {
	id := c.Param("id")
	var input service.ProcessInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	process, err := processService.UpdateProcess(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Process updated", "data": process})
}

// @Summary 删除工艺
// @Description 根据ID删除工艺
// @Tags process
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "工艺ID"
// @Success 200 {object} map[string]interface{}
// @Router /process/{id} [delete]
func DeleteProcess(c *gin.Context) {
	id := c.Param("id")
	if err := processService.DeleteProcess(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Process deleted"})
}
