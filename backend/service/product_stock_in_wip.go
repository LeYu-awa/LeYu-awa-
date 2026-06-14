package service

import (
	"fmt"
	"time"

	"erp-new/backend/global"
	"erp-new/backend/models"
	"erp-new/backend/repository"
)

func (s *ProductStockInService) syncStockInToWip(input CreateProductStockInInput, task *models.ProcessTask) error {
	if task == nil {
		return nil
	}
	wipSvc := NewWipInventoryService(repository.NewWipInventoryRepository(global.DB))
	batchNo := wipSvc.BuildBatchNo(task.ProductionOrderNo, "成品待入库", input.Specification, "")
	_, err := wipSvc.CreateOutbound(WipOutboundInput{
		BatchNo:           batchNo,
		ProductionOrderNo: task.ProductionOrderNo,
		DispatchNo:        input.DispatchNo,
		OutboundType:      "complete",
		TargetProcess:     "成品已入库",
		TargetType:        "product_stock_in",
		TargetNo:          input.DispatchNo,
		TargetLocation:    input.WarehouseLocation,
		Status:            "completed",
		OutboundDate:      time.Now().Format("2006-01-02"),
		Quantity:          float64(input.StockInQuantity),
		OperatorName:      input.OperatorName,
		Remark:            fmt.Sprintf("成品入库扣减WIP %s", input.Remark),
	})
	return err
}
