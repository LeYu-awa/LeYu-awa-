package repository

import (
	"erp-new/backend/models"
	"time"

	"gorm.io/gorm"
)

type StatisticRepository struct {
	DB *gorm.DB
}

type ProductPeriodAggregateRow struct {
	ProductCode   string  `json:"product_code" gorm:"column:product_code"`
	MaterialName  string  `json:"material_name" gorm:"column:material_name"`
	ProductType   string  `json:"product_type" gorm:"column:product_type"`
	Specification string  `json:"specification" gorm:"column:specification"`
	Unit          string  `json:"unit" gorm:"column:unit"`
	CustomerCode  string  `json:"customer_code" gorm:"column:customer_code"`
	Customer      string  `json:"customer" gorm:"column:customer"`
	Quantity      float64 `json:"quantity" gorm:"column:quantity"`
	Amount        float64 `json:"amount" gorm:"column:amount"`
}

type MaterialPeriodAggregateRow struct {
	MaterialCode     string  `json:"material_code" gorm:"column:material_code"`
	MaterialName     string  `json:"material_name" gorm:"column:material_name"`
	MaterialCategory string  `json:"material_category" gorm:"column:material_category"`
	ProductType      string  `json:"product_type" gorm:"column:product_type"`
	Specification    string  `json:"specification" gorm:"column:specification"`
	Unit             string  `json:"unit" gorm:"column:unit"`
	Quantity         float64 `json:"quantity" gorm:"column:quantity"`
	Amount           float64 `json:"amount" gorm:"column:amount"`
}

type ProductionOrderCostOverviewRow struct {
	OrderNo              string     `json:"order_no" gorm:"column:order_no"`
	ProductionNo         string     `json:"production_no" gorm:"column:production_no"`
	CustomerName         string     `json:"customer_name" gorm:"column:customer_name"`
	CustomerOrderNo      string     `json:"customer_order_no" gorm:"column:customer_order_no"`
	CustomerMaterialNo   string     `json:"customer_material_no" gorm:"column:customer_material_no"`
	ProductName          string     `json:"product_name" gorm:"column:product_name"`
	Specification        string     `json:"specification" gorm:"column:specification"`
	ProductType          string     `json:"product_type" gorm:"column:product_type"`
	OrderQuantity        int        `json:"order_quantity" gorm:"column:order_quantity"`
	PlanQuantity         int        `json:"plan_quantity" gorm:"column:plan_quantity"`
	Price                float64    `json:"price" gorm:"column:price"`
	YieldRate            float64    `json:"yield_rate" gorm:"column:yield_rate"`
	OrderStatus          string     `json:"order_status" gorm:"column:order_status"`
	DeliveryDate         *time.Time `json:"delivery_date" gorm:"column:delivery_date"`
	ProductionPlanDate   *time.Time `json:"production_plan_date" gorm:"column:production_plan_date"`
	DispatchedQty        int        `json:"dispatched_qty" gorm:"column:dispatched_qty"`
	ReportedQty          int        `json:"reported_qty" gorm:"column:reported_qty"`
	QualifiedQty         int        `json:"qualified_qty" gorm:"column:qualified_qty"`
	StockInQty           int        `json:"stock_in_qty" gorm:"column:stock_in_qty"`
	ReportedStockInQty   int        `json:"reported_stock_in_qty" gorm:"column:reported_stock_in_qty"`
	ShippedQty           int        `json:"shipped_qty" gorm:"column:shipped_qty"`
	MaterialOutboundQty  float64    `json:"material_outbound_qty" gorm:"column:material_outbound_qty"`
	MaterialReturnQty    float64    `json:"material_return_qty" gorm:"column:material_return_qty"`
	MaterialNetQty       float64    `json:"material_net_qty" gorm:"column:material_net_qty"`
	MaterialOutboundCost float64    `json:"material_outbound_cost" gorm:"column:material_outbound_cost"`
	MaterialReturnCost   float64    `json:"material_return_cost" gorm:"column:material_return_cost"`
	MaterialNetCost      float64    `json:"material_net_cost" gorm:"column:material_net_cost"`
}

type ProductionOrderProcessSummaryRow struct {
	StepName      string `json:"step_name" gorm:"column:step_name"`
	Sequence      int    `json:"sequence" gorm:"column:sequence"`
	PlanQuantity  int    `json:"plan_quantity" gorm:"column:plan_quantity"`
	DispatchedQty int    `json:"dispatched_qty" gorm:"column:dispatched_qty"`
	ReportedQty   int    `json:"reported_qty" gorm:"column:reported_qty"`
	QualifiedQty  int    `json:"qualified_qty" gorm:"column:qualified_qty"`
	ReportedInQty int    `json:"reported_in_qty" gorm:"column:reported_in_qty"`
	ProcessInQty  int    `json:"process_in_qty" gorm:"column:process_in_qty"`
}

func NewStatisticRepository(db *gorm.DB) *StatisticRepository {
	return &StatisticRepository{DB: db}
}

func (r *StatisticRepository) GetProductionOrderCostOverview(productionOrderNo string) (*ProductionOrderCostOverviewRow, error) {
	var row ProductionOrderCostOverviewRow
	err := r.DB.Table("production_orders po").
		Select(`
			po.order_no,
			po.production_no,
			po.customer_name,
			po.customer_order_no,
			po.customer_material_no,
			po.product_name,
			po.specification,
			po.product_type,
			po.quantity AS order_quantity,
			CASE WHEN po.plan_quantity > 0 THEN po.plan_quantity ELSE po.quantity END AS plan_quantity,
			po.price,
			po.yield_rate,
			po.order_status,
			po.delivery_date,
			po.production_plan_date,
			COALESCE(dispatch_summary.dispatched_qty, 0) AS dispatched_qty,
			COALESCE(report_summary.reported_qty, 0) AS reported_qty,
			COALESCE(report_summary.qualified_qty, 0) AS qualified_qty,
			COALESCE(stock_in_summary.stock_in_qty, 0) AS stock_in_qty,
			COALESCE(report_summary.reported_stock_in_qty, 0) AS reported_stock_in_qty,
			COALESCE(stock_out_summary.shipped_qty, 0) AS shipped_qty,
			COALESCE(material_summary.outbound_qty, 0) AS material_outbound_qty,
			COALESCE(material_summary.return_qty, 0) AS material_return_qty,
			COALESCE(material_summary.outbound_qty, 0) - COALESCE(material_summary.return_qty, 0) AS material_net_qty,
			COALESCE(material_summary.outbound_cost, 0) AS material_outbound_cost,
			COALESCE(material_summary.return_cost, 0) AS material_return_cost,
			COALESCE(material_summary.outbound_cost, 0) - COALESCE(material_summary.return_cost, 0) AS material_net_cost
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					mo.production_order_no,
					COALESCE(SUM(mo.outbound_qty), 0) AS outbound_qty,
					COALESCE(SUM(mo.return_qty), 0) AS return_qty,
					COALESCE(SUM(mo.outbound_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS outbound_cost,
					COALESCE(SUM(mo.return_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS return_cost
				FROM material_outbounds mo
				LEFT JOIN material_inbounds mi ON mi.id = mo.source_inbound_id
				LEFT JOIN materials m ON m.id = mo.material_id
				WHERE mo.outbound_type IN ('receive_use', 'production')
				  AND mo.deleted_at IS NULL
				GROUP BY mo.production_order_no
			) material_summary ON material_summary.production_order_no = po.production_no
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					pt.production_order_no,
					COALESCE(SUM(dr.dispatch_quantity), 0) AS dispatched_qty
				FROM process_tasks pt
				LEFT JOIN dispatch_records dr ON dr.task_id = pt.task_id AND dr.deleted_at IS NULL
				WHERE pt.deleted_at IS NULL
				GROUP BY pt.production_order_no
			) dispatch_summary ON dispatch_summary.production_order_no = po.production_no
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					pt.production_order_no,
					COALESCE(SUM(wr.report_qty), 0) AS reported_qty,
					COALESCE(SUM(wr.qualified_qty), 0) AS qualified_qty,
					COALESCE(SUM(wr.stock_in_qty), 0) AS reported_stock_in_qty
				FROM process_tasks pt
				JOIN dispatch_records dr ON dr.task_id = pt.task_id AND dr.deleted_at IS NULL
				JOIN work_reports wr ON wr.dispatch_no = dr.dispatch_no AND wr.deleted_at IS NULL
				WHERE pt.deleted_at IS NULL
				GROUP BY pt.production_order_no
			) report_summary ON report_summary.production_order_no = po.production_no
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					production_no,
					COALESCE(SUM(stock_in_quantity), 0) AS stock_in_qty
				FROM product_stock_ins
				WHERE deleted_at IS NULL
				GROUP BY production_no
			) stock_in_summary ON stock_in_summary.production_no = po.production_no
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					production_no,
					COALESCE(SUM(out_quantity), 0) AS shipped_qty
				FROM product_stock_outs
				WHERE deleted_at IS NULL
				  AND out_status = 'completed'
				GROUP BY production_no
			) stock_out_summary ON stock_out_summary.production_no = po.production_no
		`).
		Where("po.deleted_at IS NULL").
		Where("po.production_no = ?", productionOrderNo).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ProductionNo == "" {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func (r *StatisticRepository) ListProductionOrderMaterialOutboundSummary(productionOrderNo string) ([]MaterialPeriodAggregateRow, error) {
	var rows []MaterialPeriodAggregateRow
	err := r.DB.Table("material_outbounds mo").
		Joins("LEFT JOIN material_inbounds mi ON mi.id = mo.source_inbound_id").
		Joins("LEFT JOIN materials m ON m.id = mo.material_id").
		Select(`
			mo.material_code,
			mo.material_name,
			mo.material_category,
			mo.product_type,
			mo.specification,
			mo.unit,
			COALESCE(SUM(mo.outbound_qty), 0) AS quantity,
			COALESCE(SUM(mo.outbound_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS amount
		`).
		Where("mo.deleted_at IS NULL").
		Where("mo.outbound_type IN ?", []string{"receive_use", "production"}).
		Where("mo.production_order_no = ?", productionOrderNo).
		Group("mo.material_code, mo.material_name, mo.material_category, mo.product_type, mo.specification, mo.unit").
		Order("amount DESC").
		Order("quantity DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListProductionOrderMaterialReturnSummary(productionOrderNo string) ([]MaterialPeriodAggregateRow, error) {
	var rows []MaterialPeriodAggregateRow
	err := r.DB.Table("material_outbounds mo").
		Joins("LEFT JOIN material_inbounds mi ON mi.id = mo.source_inbound_id").
		Joins("LEFT JOIN materials m ON m.id = mo.material_id").
		Select(`
			mo.material_code,
			mo.material_name,
			mo.material_category,
			mo.product_type,
			mo.specification,
			mo.unit,
			COALESCE(SUM(mo.return_qty), 0) AS quantity,
			COALESCE(SUM(mo.return_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS amount
		`).
		Where("mo.deleted_at IS NULL").
		Where("mo.outbound_type IN ?", []string{"receive_use", "production"}).
		Where("mo.return_qty > 0").
		Where("mo.production_order_no = ?", productionOrderNo).
		Group("mo.material_code, mo.material_name, mo.material_category, mo.product_type, mo.specification, mo.unit").
		Order("amount DESC").
		Order("quantity DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListProductionOrderProcessSummary(productionOrderNo string) ([]ProductionOrderProcessSummaryRow, error) {
	var rows []ProductionOrderProcessSummaryRow
	err := r.DB.Table("process_tasks pt").
		Select(`
			pt.step_name,
			MIN(pt.sequence) AS sequence,
			MAX(CASE WHEN pt.target_quantity > 0 THEN pt.target_quantity ELSE COALESCE(po.plan_quantity, po.quantity, 0) END) AS plan_quantity,
			COALESCE(SUM(COALESCE(dispatch_summary.dispatched_qty, 0)), 0) AS dispatched_qty,
			COALESCE(SUM(COALESCE(report_summary.reported_qty, pt.reported_quantity, 0)), 0) AS reported_qty,
			COALESCE(SUM(COALESCE(report_summary.qualified_qty, pt.good_quantity, 0)), 0) AS qualified_qty,
			COALESCE(SUM(COALESCE(report_summary.reported_in_qty, 0)), 0) AS reported_in_qty,
			MAX(COALESCE(pt.inbound_qty, 0)) AS process_in_qty
		`).
		Joins("LEFT JOIN production_orders po ON po.production_no = pt.production_order_no AND po.deleted_at IS NULL").
		Joins(`
			LEFT JOIN (
				SELECT
					task_id,
					COALESCE(SUM(dispatch_quantity), 0) AS dispatched_qty
				FROM dispatch_records
				WHERE deleted_at IS NULL
				GROUP BY task_id
			) dispatch_summary ON dispatch_summary.task_id = pt.task_id
		`).
		Joins(`
			LEFT JOIN (
				SELECT
					dr.task_id,
					COALESCE(SUM(wr.report_qty), 0) AS reported_qty,
					COALESCE(SUM(wr.qualified_qty), 0) AS qualified_qty,
					COALESCE(SUM(wr.stock_in_qty), 0) AS reported_in_qty
				FROM dispatch_records dr
				JOIN work_reports wr ON wr.dispatch_no = dr.dispatch_no AND wr.deleted_at IS NULL
				WHERE dr.deleted_at IS NULL
				GROUP BY dr.task_id
			) report_summary ON report_summary.task_id = pt.task_id
		`).
		Where("pt.deleted_at IS NULL").
		Where("pt.production_order_no = ?", productionOrderNo).
		Group("pt.step_name").
		Order("sequence ASC").
		Order("pt.step_name ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListProductOutboundSummary(start time.Time, endExclusive time.Time, customerCode string, productKeyword string) ([]ProductPeriodAggregateRow, error) {
	var rows []ProductPeriodAggregateRow
	query := r.DB.Table("product_stock_outs").
		Select(`
			product_code,
			material_name,
			product_type,
			specification,
			unit,
			customer_code,
			customer,
			COALESCE(SUM(out_quantity), 0) AS quantity,
			COALESCE(SUM(out_quantity * price), 0) AS amount
		`).
		Where("out_status = ?", "completed").
		Where("out_date >= ? AND out_date < ?", start, endExclusive)

	if customerCode != "" {
		likeValue := "%" + customerCode + "%"
		query = query.Where("(customer_code LIKE ? OR customer LIKE ?)", likeValue, likeValue)
	}
	if productKeyword != "" {
		likeValue := "%" + productKeyword + "%"
		query = query.Where("(product_code LIKE ? OR material_name LIKE ? OR specification LIKE ? OR product_type LIKE ?)", likeValue, likeValue, likeValue, likeValue)
	}

	err := query.
		Group("product_code, material_name, product_type, specification, unit, customer_code, customer").
		Order("quantity DESC").
		Order("amount DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListProductReturnSummary(start time.Time, endExclusive time.Time, customerCode string, productKeyword string) ([]ProductPeriodAggregateRow, error) {
	var rows []ProductPeriodAggregateRow
	query := r.DB.Table("product_stock_returns pr").
		Joins("JOIN product_stock_outs po ON po.stock_out_id = pr.stock_out_id").
		Select(`
			po.product_code AS product_code,
			po.material_name AS material_name,
			po.product_type AS product_type,
			po.specification AS specification,
			po.unit AS unit,
			po.customer_code AS customer_code,
			po.customer AS customer,
			COALESCE(SUM(pr.return_quantity), 0) AS quantity,
			COALESCE(SUM(pr.return_quantity * po.price), 0) AS amount
		`).
		Where("po.out_status = ?", "completed").
		Where("pr.return_date >= ? AND pr.return_date < ?", start, endExclusive)

	if customerCode != "" {
		likeValue := "%" + customerCode + "%"
		query = query.Where("(po.customer_code LIKE ? OR po.customer LIKE ?)", likeValue, likeValue)
	}
	if productKeyword != "" {
		likeValue := "%" + productKeyword + "%"
		query = query.Where("(po.product_code LIKE ? OR po.material_name LIKE ? OR po.specification LIKE ? OR po.product_type LIKE ?)", likeValue, likeValue, likeValue, likeValue)
	}

	err := query.
		Group("po.product_code, po.material_name, po.product_type, po.specification, po.unit, po.customer_code, po.customer").
		Order("quantity DESC").
		Order("amount DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListMaterialOutboundSummary(start time.Time, endExclusive time.Time, materialKeyword string, productionOrderNo string) ([]MaterialPeriodAggregateRow, error) {
	var rows []MaterialPeriodAggregateRow
	query := r.DB.Table("material_outbounds mo").
		Joins("LEFT JOIN material_inbounds mi ON mi.id = mo.source_inbound_id").
		Joins("LEFT JOIN materials m ON m.id = mo.material_id").
		Select(`
			mo.material_code,
			mo.material_name,
			mo.material_category,
			mo.product_type,
			mo.specification,
			mo.unit,
			COALESCE(SUM(mo.outbound_qty), 0) AS quantity,
			COALESCE(SUM(mo.outbound_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS amount
		`).
		Where("mo.outbound_type IN ?", []string{"receive_use", "production"}).
		Where("mo.outbound_date >= ? AND mo.outbound_date < ?", start, endExclusive)

	if materialKeyword != "" {
		likeValue := "%" + materialKeyword + "%"
		query = query.Where("(mo.material_code LIKE ? OR mo.material_name LIKE ? OR mo.specification LIKE ? OR mo.product_type LIKE ?)", likeValue, likeValue, likeValue, likeValue)
	}
	if productionOrderNo != "" {
		query = query.Where("mo.production_order_no LIKE ?", "%"+productionOrderNo+"%")
	}

	err := query.
		Group("mo.material_code, mo.material_name, mo.material_category, mo.product_type, mo.specification, mo.unit").
		Order("quantity DESC").
		Order("amount DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) ListMaterialReturnSummary(start time.Time, endExclusive time.Time, materialKeyword string, productionOrderNo string) ([]MaterialPeriodAggregateRow, error) {
	var rows []MaterialPeriodAggregateRow
	query := r.DB.Table("material_outbounds mo").
		Joins("LEFT JOIN material_inbounds mi ON mi.id = mo.source_inbound_id").
		Joins("LEFT JOIN materials m ON m.id = mo.material_id").
		Select(`
			mo.material_code,
			mo.material_name,
			mo.material_category,
			mo.product_type,
			mo.specification,
			mo.unit,
			COALESCE(SUM(mo.return_qty), 0) AS quantity,
			COALESCE(SUM(mo.return_qty * COALESCE(NULLIF(mi.unit_price, 0), NULLIF(m.unit_price, 0), 0)), 0) AS amount
		`).
		Where("mo.outbound_type IN ?", []string{"receive_use", "production"}).
		Where("mo.return_qty > 0").
		Where("mo.return_date >= ? AND mo.return_date < ?", start, endExclusive)

	if materialKeyword != "" {
		likeValue := "%" + materialKeyword + "%"
		query = query.Where("(mo.material_code LIKE ? OR mo.material_name LIKE ? OR mo.specification LIKE ? OR mo.product_type LIKE ?)", likeValue, likeValue, likeValue, likeValue)
	}
	if productionOrderNo != "" {
		query = query.Where("mo.production_order_no LIKE ?", "%"+productionOrderNo+"%")
	}

	err := query.
		Group("mo.material_code, mo.material_name, mo.material_category, mo.product_type, mo.specification, mo.unit").
		Order("quantity DESC").
		Order("amount DESC").
		Scan(&rows).Error
	return rows, err
}

func (r *StatisticRepository) SumSalesAmount(start time.Time, endExclusive time.Time) (float64, error) {
	type row struct {
		Total float64 `gorm:"column:total"`
	}
	var out row
	err := r.DB.
		Table("orders o").
		Select("COALESCE(SUM(oi.quantity * oi.unit_price), 0) AS total").
		Joins("JOIN order_items oi ON oi.order_id = o.order_id").
		Where("o.order_date >= ? AND o.order_date < ?", start, endExclusive).
		Scan(&out).Error
	return out.Total, err
}

func (r *StatisticRepository) CountOrders(start time.Time, endExclusive time.Time) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Order{}).
		Where("order_date >= ? AND order_date < ?", start, endExclusive).
		Count(&count).Error
	return count, err
}

func (r *StatisticRepository) CountStockOutTasks() (int64, error) {
	var count int64
	err := r.DB.Model(&models.OrderItem{}).
		Where("delivered_quantity < quantity").
		Count(&count).Error
	return count, err
}

func (r *StatisticRepository) CountStockInTasksByWorkOrderStatus(statuses []string) (int64, error) {
	type row struct {
		Count int64 `gorm:"column:cnt"`
	}
	var out row
	err := r.DB.
		Raw(`
SELECT COUNT(*) AS cnt
FROM work_orders w
LEFT JOIN (
  SELECT work_order_id, COALESCE(SUM(quantity), 0) AS in_qty
  FROM stock_ins
  GROUP BY work_order_id
) si ON si.work_order_id = w.work_order_id
WHERE w.work_status IN ?
  AND w.planned_quantity > COALESCE(si.in_qty, 0)
`, statuses).
		Scan(&out).Error
	return out.Count, err
}

func (r *StatisticRepository) CountInventoryWarning(threshold int) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Inventory{}).
		Where("available_quantity <= ?", threshold).
		Count(&count).Error
	return count, err
}

type SalesTrendRow struct {
	Date             string  `json:"date" gorm:"column:date"`
	WarehouseName    string  `json:"warehouse_name" gorm:"column:warehouse_name"`
	TotalSalesAmount float64 `json:"total_sales_amount" gorm:"column:total_sales_amount"`
}

func (r *StatisticRepository) SalesTrend(start time.Time, endExclusive time.Time) ([]SalesTrendRow, error) {
	var rows []SalesTrendRow
	err := r.DB.
		Raw(`
SELECT DATE(o.order_date) AS date,
       '总仓' AS warehouse_name,
       COALESCE(SUM(oi.quantity * oi.unit_price), 0) AS total_sales_amount
FROM orders o
JOIN order_items oi ON oi.order_id = o.order_id
WHERE o.order_date >= ? AND o.order_date < ?
GROUP BY DATE(o.order_date)
ORDER BY DATE(o.order_date) ASC
`, start, endExclusive).
		Scan(&rows).Error
	return rows, err
}

type SalesTopTenRow struct {
	GoodsName          string `json:"goods_name" gorm:"column:goods_name"`
	TotalSalesQuantity int64  `json:"total_sales_quantity" gorm:"column:total_sales_quantity"`
}

func (r *StatisticRepository) SalesTopTen(start time.Time, endExclusive time.Time, limit int) ([]SalesTopTenRow, error) {
	if limit <= 0 {
		limit = 10
	}
	var rows []SalesTopTenRow
	err := r.DB.
		Raw(`
SELECT p.product_name AS goods_name,
       COALESCE(SUM(oi.quantity), 0) AS total_sales_quantity
FROM orders o
JOIN order_items oi ON oi.order_id = o.order_id
JOIN products p ON p.product_id = oi.product_id
WHERE o.order_date >= ? AND o.order_date < ?
GROUP BY p.product_name
ORDER BY total_sales_quantity DESC
LIMIT ?
`, start, endExclusive, limit).
		Scan(&rows).Error
	return rows, err
}
