package controller

import (
	"encoding/json"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var dispatchOrderService *service.DispatchOrderService

func InitDispatchOrderService(repo *repository.DispatchOrderRepository, orderRepo *repository.ProductionOrderRepository, stockInService *service.ProductStockInService) {
	dispatchOrderService = service.NewDispatchOrderService(repo, orderRepo, stockInService)
}

func ListDispatchOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	dispatchNo := c.Query("dispatch_no")
	printStatus := c.Query("print_status")
	productionOrderNo := c.Query("production_order_no")
	reportStatus := c.Query("report_status")

	res, err := dispatchOrderService.ListDispatchOrders(page, pageSize, dispatchNo, printStatus, productionOrderNo, reportStatus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res["data"], "total": res["total"]})
}

func PrintDispatchOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := dispatchOrderService.MarkPrinted(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "printed"})
}

func ListDispatchInbounds(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	dispatchNo := c.Query("dispatch_no")
	status := c.Query("status")

	res, err := dispatchOrderService.ListDispatchInbounds(page, pageSize, dispatchNo, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res["data"], "total": res["total"]})
}

func ConfirmDispatchInbound(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var req struct {
		InboundQty int    `json:"inbound_qty"`
		Remark     string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	operator := c.GetString("username")

	if err := dispatchOrderService.ConfirmInbound(id, req.InboundQty, operator); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "confirmed"})
}

func GetWorkReportByDispatch(c *gin.Context) {
	dispatchNo := c.Param("dispatchNo")
	res, err := dispatchOrderService.GetWorkReportByDispatch(dispatchNo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": res})
}

func SubmitWorkReport(c *gin.Context) {
	var req struct {
		models.WorkReport
		DefectDetails map[string]int `json:"defect_details"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	report := req.WorkReport
	if len(req.DefectDetails) > 0 {
		report.CrackQty = req.DefectDetails["crack_qty"]
		report.ScratchQty = req.DefectDetails["scratch_qty"]
		report.MissingCornerQty = req.DefectDetails["missing_corner_qty"]
		report.DirtyQty = req.DefectDetails["dirty_qty"]
		report.OtherDefectQty = req.DefectDetails["other_defect_qty"]
		if detailBytes, err := json.Marshal(req.DefectDetails); err == nil {
			report.DefectDetails = string(detailBytes)
		}
	}

	if err := dispatchOrderService.SubmitWorkReport(report); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "submitted"})
}
