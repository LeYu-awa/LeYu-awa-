package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var dispatchService *service.DispatchService

func InitDispatchService(repo *repository.DispatchRepository) {
	dispatchService = service.NewDispatchService(repo)
}

// @Summary 生产单号选项
// @Description 获取生产派工可选的生产单号列表
// @Tags dispatch
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /work_order/options [get]
func ListWorkOrderOptions(c *gin.Context) {
	list, err := dispatchService.ListWorkOrderOptions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

// @Summary 派工单引用信息
// @Description 获取默认派工单号与默认日期
// @Tags dispatch
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /dispatch/reference [get]
func GetDispatchReference(c *gin.Context) {
	ref := dispatchService.GetDispatchReference()
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": ref})
}

type CreateDispatchInput struct {
	DispatchNo   string `json:"dispatch_no"`
	WorkOrderID  int    `json:"work_order_id" binding:"required"`
	TeamID       int    `json:"team_id" binding:"required"`
	OperatorID   int    `json:"operator_id" binding:"required"`
	DispatchDate string `json:"dispatch_date" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required"`
	Remark       string `json:"remark"`
}

// @Summary 创建派工
// @Description 创建派工单并记录派工执行
// @Tags dispatch
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateDispatchInput true "派工信息"
// @Success 200 {object} map[string]interface{}
// @Router /dispatch [post]
func CreateDispatch(c *gin.Context) {
	var input CreateDispatchInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	created, err := dispatchService.CreateDispatch(service.CreateDispatchInput{
		DispatchNo:   input.DispatchNo,
		WorkOrderID:  input.WorkOrderID,
		TeamID:       input.TeamID,
		OperatorID:   input.OperatorID,
		DispatchDate: input.DispatchDate,
		Quantity:     input.Quantity,
		Remark:       input.Remark,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "dispatch created", "data": created})
}
