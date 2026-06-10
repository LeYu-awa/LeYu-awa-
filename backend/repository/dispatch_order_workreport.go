package repository

import (
	"time"
)

type WorkReportQueryResult struct {
	ReportID          int       `json:"report_id"`
	DispatchNo        string    `json:"dispatch_no"`
	ProductionOrderNo string    `json:"production_order_no"`
	ProductName       string    `json:"product_name"`
	ProductSpec       string    `json:"product_spec"`
	ProcessName       string    `json:"process_name"`
	OperatorName      string    `json:"operator_name"`
	ReportQty         int       `json:"report_qty"`
	QualifiedQty      int       `json:"qualified_qty"`
	DefectiveQty      int       `json:"defective_qty"`
	QualifiedRate     float64   `json:"qualified_rate"`
	ReportTime        time.Time `json:"report_time"`
	DefectiveReasons  string    `json:"defective_reasons"`
	Remark            string    `json:"remark"`
}

func (r *DispatchOrderRepository) ListWorkReports(startDate, endDate, dispatchNo string, page, pageSize int) ([]WorkReportQueryResult, int64, error) {
	var results []WorkReportQueryResult
	var total int64

	query := r.DB.Table("work_reports wr").
		Select(`wr.report_id, wr.dispatch_no, wr.report_qty, wr.qualified_qty, wr.defective_qty, wr.qualified_rate, wr.created_at as report_time, wr.defective_reasons, wr.remark, wr.operator_name,
			COALESCE(pt.production_order_no, '') as production_order_no, COALESCE(pt.step_name, '') as process_name,
			COALESCE(po.product_name, '') as product_name, COALESCE(po.specification, '') as product_spec`).
		Joins("LEFT JOIN dispatch_records dr ON wr.dispatch_no = dr.dispatch_no").
		Joins("LEFT JOIN process_tasks pt ON dr.task_id = pt.task_id").
		Joins("LEFT JOIN production_orders po ON pt.production_order_no = po.production_no")

	if startDate != "" {
		query = query.Where("wr.created_at >= ?", startDate+" 00:00:00")
	}
	if endDate != "" {
		query = query.Where("wr.created_at <= ?", endDate+" 23:59:59")
	}
	if dispatchNo != "" {
		query = query.Where("wr.dispatch_no LIKE ?", "%"+dispatchNo+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("wr.created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&results).Error

	return results, total, err
}