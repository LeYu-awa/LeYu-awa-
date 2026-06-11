package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/service"
	"strings"
)

func normalizeContractReviewInput(input *service.ContractReviewInput) error {
	if input == nil {
		return nil
	}

	input.PurchaseOrderNo = strings.TrimSpace(input.PurchaseOrderNo)
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.CustomerContact = strings.TrimSpace(input.CustomerContact)
	input.CustomerPhone = strings.TrimSpace(input.CustomerPhone)
	input.CreatedBy = strings.TrimSpace(input.CreatedBy)
	input.CreatedDept = strings.TrimSpace(input.CreatedDept)
	input.SourceType = strings.TrimSpace(input.SourceType)
	input.Remark = strings.TrimSpace(input.Remark)
	input.ProcessCode = strings.TrimSpace(input.ProcessCode)
	input.Unit = strings.TrimSpace(input.Unit)
	input.CustomerMaterialNo = strings.TrimSpace(input.CustomerMaterialNo)
	input.ProductCode = strings.TrimSpace(input.ProductCode)
	input.ProductName = strings.TrimSpace(input.ProductName)
	input.ProductSpec = strings.TrimSpace(input.ProductSpec)
	input.ProductDesc = strings.TrimSpace(input.ProductDesc)
	input.PackageRequirement = strings.TrimSpace(input.PackageRequirement)
	input.ProductionConclusion = strings.TrimSpace(input.ProductionConclusion)
	input.ProductionConfirmUser = strings.TrimSpace(input.ProductionConfirmUser)
	input.ProductionComment = strings.TrimSpace(input.ProductionComment)
	input.CapacitySatisfied = strings.TrimSpace(input.CapacitySatisfied)
	input.DeliverySatisfied = strings.TrimSpace(input.DeliverySatisfied)
	input.MaterialReadyStatus = strings.TrimSpace(input.MaterialReadyStatus)
	input.ProductionRiskLevel = strings.TrimSpace(input.ProductionRiskLevel)
	input.ProductionRiskDesc = strings.TrimSpace(input.ProductionRiskDesc)
	input.StockStatus = strings.TrimSpace(input.StockStatus)
	input.TechConclusion = strings.TrimSpace(input.TechConclusion)
	input.TechRequirement = strings.TrimSpace(input.TechRequirement)
	input.TechConfirmUser = strings.TrimSpace(input.TechConfirmUser)
	input.TechComment = strings.TrimSpace(input.TechComment)
	input.ProcessMature = strings.TrimSpace(input.ProcessMature)
	input.TechRiskLevel = strings.TrimSpace(input.TechRiskLevel)
	input.TechRiskDesc = strings.TrimSpace(input.TechRiskDesc)
	input.QualityConclusion = strings.TrimSpace(input.QualityConclusion)
	input.QualityConfirmUser = strings.TrimSpace(input.QualityConfirmUser)
	input.QualityComment = strings.TrimSpace(input.QualityComment)
	input.InspectionStandard = strings.TrimSpace(input.InspectionStandard)
	input.QualityRiskLevel = strings.TrimSpace(input.QualityRiskLevel)
	input.QualityRiskDesc = strings.TrimSpace(input.QualityRiskDesc)
	input.ApprovalUser = strings.TrimSpace(input.ApprovalUser)
	input.ApprovalComment = strings.TrimSpace(input.ApprovalComment)
	input.RejectReason = strings.TrimSpace(input.RejectReason)
	input.IssuedBy = strings.TrimSpace(input.IssuedBy)
	input.IssueRemark = strings.TrimSpace(input.IssueRemark)
	input.ProductionOrderNo = strings.TrimSpace(input.ProductionOrderNo)
	input.QualityRequirement = strings.TrimSpace(input.QualityRequirement)
	input.Attachments = strings.TrimSpace(input.Attachments)

	if order := resolveProductionOrderReference(input.ProductionOrderNo, input.PurchaseOrderNo); order != nil {
		if input.CustomerName == "" {
			input.CustomerName = safeAlignmentCustomerName(order)
		}
		if input.ProductID <= 0 {
			input.ProductID = order.ProductID
		}
		if input.ProductCode == "" && order.Product != nil {
			input.ProductCode = strings.TrimSpace(order.Product.ProductCode)
		}
		if input.ProductName == "" {
			input.ProductName = strings.TrimSpace(order.ProductName)
		}
		if input.ProductSpec == "" {
			input.ProductSpec = strings.TrimSpace(order.Specification)
		}
		if input.ProcessCode == "" && order.ProcessCatalog != nil {
			input.ProcessCode = strings.TrimSpace(order.ProcessCatalog.ProcessCode)
		}
		if input.ProductionOrderNo == "" {
			input.ProductionOrderNo = strings.TrimSpace(order.ProductionNo)
		}
		if input.Quantity <= 0 {
			input.Quantity = order.Quantity
		}
		if input.OrderQuantity <= 0 {
			input.OrderQuantity = order.Quantity
		}
		if strings.TrimSpace(input.DeliveryDate) == "" && !order.DeliveryDate.IsZero() {
			input.DeliveryDate = order.DeliveryDate.Format("2006-01-02")
		}
	}

	if input.ProductID > 0 && productService != nil {
		product, err := productService.GetProductByID(uint(input.ProductID))
		if err != nil {
			return err
		}
		input.ProductID = product.ProductID
		input.ProductCode = strings.TrimSpace(product.ProductCode)
		input.ProductName = strings.TrimSpace(product.ProductName)
		input.ProductSpec = strings.TrimSpace(product.Specification)
	}

	if input.OrderQuantity <= 0 {
		input.OrderQuantity = input.Quantity
	}
	if input.Quantity <= 0 {
		input.Quantity = input.OrderQuantity
	}

	return nil
}

func normalizeProductStockInCreateInput(input *service.CreateProductStockInInput) error {
	if input == nil {
		return nil
	}

	input.DispatchNo = strings.TrimSpace(input.DispatchNo)
	normalizeProductStockInCore(
		&input.ProductionNo,
		&input.PurchaseOrderNo,
		&input.CustomerCode,
		&input.ProductID,
		&input.ProductCode,
		&input.MaterialName,
		&input.ProductType,
		&input.Specification,
		&input.Unit,
		&input.TotalQuantity,
	)
	input.WarehouseLocation = strings.TrimSpace(input.WarehouseLocation)
	input.Remark = strings.TrimSpace(input.Remark)
	input.OperatorName = strings.TrimSpace(input.OperatorName)
	return nil
}

func normalizeProductStockInUpdateInput(input *service.UpdateProductStockInInput) error {
	if input == nil {
		return nil
	}

	totalQuantity := input.TotalQuantity
	normalizeProductStockInCore(
		&input.ProductionNo,
		&input.PurchaseOrderNo,
		&input.CustomerCode,
		&input.ProductID,
		&input.ProductCode,
		&input.MaterialName,
		&input.ProductType,
		&input.Specification,
		&input.Unit,
		&totalQuantity,
	)
	input.TotalQuantity = totalQuantity
	input.WarehouseLocation = strings.TrimSpace(input.WarehouseLocation)
	input.Remark = strings.TrimSpace(input.Remark)
	input.OperatorName = strings.TrimSpace(input.OperatorName)
	return nil
}

func normalizeProductStockInCore(
	productionNo *string,
	purchaseOrderNo *string,
	customerCode *string,
	productID *int,
	productCode *string,
	materialName *string,
	productType *string,
	specification *string,
	unit *string,
	totalQuantity *int,
) {
	*productionNo = strings.TrimSpace(*productionNo)
	*purchaseOrderNo = strings.TrimSpace(*purchaseOrderNo)
	*customerCode = strings.TrimSpace(*customerCode)
	*productCode = strings.TrimSpace(*productCode)
	*materialName = strings.TrimSpace(*materialName)
	*productType = strings.TrimSpace(*productType)
	*specification = strings.TrimSpace(*specification)
	*unit = strings.TrimSpace(*unit)

	if order := resolveProductionOrderReference(*productionNo, *purchaseOrderNo); order != nil {
		if *purchaseOrderNo == "" {
			*purchaseOrderNo = strings.TrimSpace(order.OrderNo)
		}
		if *customerCode == "" {
			*customerCode = safeAlignmentCustomerCode(order)
		}
		if *productID <= 0 {
			*productID = order.ProductID
		}
		if *productCode == "" && order.Product != nil {
			*productCode = strings.TrimSpace(order.Product.ProductCode)
		}
		if *materialName == "" {
			*materialName = strings.TrimSpace(order.ProductName)
		}
		if *productType == "" {
			*productType = strings.TrimSpace(order.ProductType)
		}
		if *specification == "" {
			*specification = strings.TrimSpace(order.Specification)
		}
		if *unit == "" && order.Product != nil {
			*unit = strings.TrimSpace(order.Product.Unit)
		}
		if totalQuantity != nil && *totalQuantity <= 0 {
			*totalQuantity = order.Quantity
		}
	}

	if *productID > 0 && productService != nil {
		if product, err := productService.GetProductByID(uint(*productID)); err == nil {
			*productID = product.ProductID
			*productCode = strings.TrimSpace(product.ProductCode)
			*materialName = strings.TrimSpace(product.ProductName)
			*productType = pickAlignmentString(strings.TrimSpace(product.ProductType), *productType)
			*specification = pickAlignmentString(strings.TrimSpace(product.Specification), *specification)
			*unit = pickAlignmentString(strings.TrimSpace(product.Unit), *unit, "PCS")
		}
	}

	*unit = pickAlignmentString(*unit, "PCS")
}

func resolveProductionOrderReference(refs ...string) *models.ProductionOrder {
	if productionOrderService == nil {
		return nil
	}

	for _, ref := range refs {
		value := strings.TrimSpace(ref)
		if value == "" {
			continue
		}
		if order, err := productionOrderService.GetOrderByProductionNo(value); err == nil && order != nil {
			return order
		}
		if order, err := productionOrderService.GetOrderByOrderNo(value); err == nil && order != nil {
			return order
		}
	}

	return nil
}

func safeAlignmentCustomerName(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}
	if strings.TrimSpace(order.CustomerName) != "" {
		return strings.TrimSpace(order.CustomerName)
	}
	if order.Customer != nil {
		return strings.TrimSpace(order.Customer.CustomerName)
	}
	return ""
}

func safeAlignmentCustomerCode(order *models.ProductionOrder) string {
	if order == nil {
		return ""
	}
	if order.Customer != nil && strings.TrimSpace(order.Customer.CustomerCode) != "" {
		return strings.TrimSpace(order.Customer.CustomerCode)
	}
	return safeAlignmentCustomerName(order)
}

func pickAlignmentString(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}
