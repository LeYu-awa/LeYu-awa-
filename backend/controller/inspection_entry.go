package controller

import (
	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var inspectionEntryService *service.InspectionEntryService

func InitInspectionEntryService(
	repo *repository.InspectionEntryRepository,
	taskRepo *repository.ProcessTaskRepository,
	orderRepo *repository.ProductionOrderRepository,
	stockInRepo *repository.ProductStockInRepository,
	dispatchRepo *repository.DispatchRepository,
	employeeRepo *repository.EmployeeRepository,
) {
	inspectionEntryService = service.NewInspectionEntryService(repo, taskRepo, orderRepo, stockInRepo, dispatchRepo, employeeRepo)
}

func GetInspectionDispatch(c *gin.Context) {
	dispatchNo := c.Param("dispatchNo")
	item, err := inspectionEntryService.GetDispatchInfo(dispatchNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": item})
}

func ListInspectionEntries(c *gin.Context) {
	dispatchNo := c.Query("dispatchNo")
	orderNo := c.Query("orderNo")
	list, err := inspectionEntryService.List(dispatchNo, orderNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func ListInspectionDispatches(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "30"))
	list, total, err := inspectionEntryService.ListDispatches(c.Query("keyword"), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list, "total": total})
}

func CreateInspectionEntry(c *gin.Context) {
	var input service.InspectionEntryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := inspectionEntryService.Create(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Inspection created", "data": item})
}

func UpdateInspectionEntry(c *gin.Context) {
	id := c.Param("id")
	var input service.InspectionEntryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item, err := inspectionEntryService.Update(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Inspection updated", "data": item})
}

func DeleteInspectionEntry(c *gin.Context) {
	id := c.Param("id")
	if err := inspectionEntryService.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Inspection deleted"})
}

func GetDefectReasons(c *gin.Context) {
	var dicts []models.SystemDict
	if err := global.DB.Where("dict_type = ? AND is_enabled = ?", "defect_reason", true).Order("sort_order asc").Find(&dicts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取不良原因失败"})
		return
	}

	var reasons []string
	for _, d := range dicts {
		reasons = append(reasons, d.DictValue)
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": reasons})
}
