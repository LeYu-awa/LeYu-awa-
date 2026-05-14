package controller

import (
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
	if status == "" {
		status = "pending"
	}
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
		TaskID     int    `json:"task_id"`
		DispatchNo string `json:"dispatch_no"`
		Shift      string `json:"shift"`
		Machine    string `json:"machine"`
		Operator   string `json:"operator"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if body.TaskID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "task_id required"})
		return
	}
	if err := processTaskService.Dispatch(body.TaskID, body.DispatchNo, body.Shift, body.Machine, body.Operator); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "dispatched"})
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
		DispatchNo string `json:"dispatch_no"`
		Shift      string `json:"shift"`
		Machine    string `json:"machine"`
		Operator   string `json:"operator"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := processTaskService.Dispatch(id, body.DispatchNo, body.Shift, body.Machine, body.Operator); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "dispatched"})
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
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if body.DispatchStatus != "pending" && body.DispatchStatus != "material_missing" && body.DispatchStatus != "unplanned" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid dispatch_status"})
		return
	}

	if err := processTaskService.UpdateStatus(id, body.DispatchStatus); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "status updated"})
}

func GetProcessTaskLogs(c *gin.Context) {
	// 暂时写死，后续可以连接真实的任务日志表 (TaskLog)
	logs := []map[string]interface{}{
		{"timestamp": "2026-05-01 08:30:00", "content": "主管 设置排程：待派工", "type": "primary", "operator": "车间主管"},
		{"timestamp": "2026-05-01 09:15:00", "content": "标记为 待料(缺料)", "color": "#f56c6c", "operator": "仓管员"},
		{"timestamp": "2026-05-01 10:00:00", "content": "物料到齐，快速确认", "type": "success", "operator": "车间主管"},
		{"timestamp": "2026-05-01 10:05:00", "content": "正式派工", "type": "success", "operator": "系统自动"},
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": logs})
}
