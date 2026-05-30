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

var processTaskService *service.ProcessTaskService

func InitProcessTaskService(taskRepo *repository.ProcessTaskRepository, routeRepo *repository.ProcessRouteRepository, paramRepo *repository.ProcessParamRepository) {
	processTaskService = service.NewProcessTaskService(taskRepo, routeRepo, paramRepo)
}

// 兼容路径：GET /api/tasks/unscheduled
func ListUnscheduledTasks(c *gin.Context) {
	list, err := processTaskService.List(service.ProcessTaskQuery{Status: "unplanned"})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

// 兼容路径：GET /api/tasks/awaiting-dispatch
func ListAwaitingDispatch(c *gin.Context) {
	dateStr := c.Query("date")
	status := c.Query("status")
	list, err := processTaskService.List(service.ProcessTaskQuery{
		Date:   dateStr,
		Status: status,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

// 兼容路径：POST /api/tasks/dispatch
func DispatchTasks(c *gin.Context) {
	var body struct {
		TaskID           int    `json:"task_id"`
		DispatchNo       string `json:"dispatch_no"`
		DispatchQuantity int    `json:"dispatch_quantity"`
		Shift            string `json:"shift"`
		Machine          string `json:"machine"`
		Operator         string `json:"operator"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if body.TaskID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "task_id required"})
		return
	}
	if body.DispatchQuantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "dispatch_quantity required and must be greater than 0"})
		return
	}
	execOperator := "系统操作"
	if username, exists := c.Get("username"); exists {
		execOperator = username.(string)
	}

	dispatchNo, err := processTaskService.Dispatch(body.TaskID, body.DispatchNo, body.DispatchQuantity, body.Shift, body.Machine, body.Operator, execOperator)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "dispatched", "data": gin.H{"dispatch_no": dispatchNo}})
}
func GenerateProcessTasks(c *gin.Context) {
	var input service.GenerateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processTaskService.Generate(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "generated"})
}

func ListProcessTasks(c *gin.Context) {
	list, err := processTaskService.List(service.ProcessTaskQuery{
		Date:              c.Query("date"),
		StartDate:         c.Query("start_date"),
		EndDate:           c.Query("end_date"),
		Status:            c.Query("status"),
		ProductionOrderNo: c.Query("production_order_no"),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func DispatchProcessTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}
	var body struct {
		DispatchNo       string `json:"dispatch_no"`
		DispatchQuantity int    `json:"dispatch_quantity"`
		Shift            string `json:"shift"`
		Machine          string `json:"machine"`
		Operator         string `json:"operator"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if body.DispatchQuantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "dispatch_quantity required and must be greater than 0"})
		return
	}
	execOperator := "系统操作"
	if username, exists := c.Get("username"); exists {
		execOperator = username.(string)
	}

	dispatchNo, err := processTaskService.Dispatch(id, body.DispatchNo, body.DispatchQuantity, body.Shift, body.Machine, body.Operator, execOperator)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "dispatched", "data": gin.H{"dispatch_no": dispatchNo}})
}

func UpdateProcessTaskStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var body struct {
		DispatchStatus string `json:"dispatch_status"`
		Reason         string `json:"reason"`
		MaterialInfo   string `json:"material_info"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if body.DispatchStatus != "pending" && body.DispatchStatus != "material_missing" && body.DispatchStatus != "unplanned" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid dispatch_status"})
		return
	}
	if body.DispatchStatus == "material_missing" && body.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "待料原因不能为空"})
		return
	}

	operator := "系统操作"
	if username, exists := c.Get("username"); exists {
		operator = username.(string)
	}

	if body.DispatchStatus == "material_missing" {
		if err := processTaskService.UpdateStatusWithMaterialWait(id, body.DispatchStatus, operator, body.Reason, body.MaterialInfo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
	} else {
		if err := processTaskService.UpdateStatus(id, body.DispatchStatus, operator); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "status updated"})
}

func CheckProcessTaskMaterial(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}
	operator := "系统操作"
	if username, exists := c.Get("username"); exists {
		operator = username.(string)
	}
	autoUpdate := c.Query("auto_update") != "false"
	result, err := processTaskService.CheckMaterial(id, operator, autoUpdate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}

func GetProcessTaskLogs(c *gin.Context) {
	taskId := c.Param("id")
	if taskId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "task id is required"})
		return
	}

	var logs []models.TaskLog
	if err := global.DB.Where("task_id = ?", taskId).Order("timestamp asc").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to fetch task logs"})
		return
	}

	// 转换为前端需要的格式
	var result []map[string]interface{}
	for _, l := range logs {
		item := map[string]interface{}{
			"timestamp": l.Timestamp.Format("2006-01-02 15:04:05"),
			"content":   l.Content,
			"operator":  l.Operator,
		}
		if l.Type != "" {
			item["type"] = l.Type
		}
		if l.Color != "" {
			item["color"] = l.Color
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": result})
}
