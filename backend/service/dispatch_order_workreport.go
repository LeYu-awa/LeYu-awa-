package service

import (
	"erp-new/backend/repository"
)

func (s *DispatchOrderService) ListWorkReports(startDate, endDate, dispatchNo string, page, pageSize int) ([]repository.WorkReportQueryResult, int64, error) {
	return s.repo.ListWorkReports(startDate, endDate, dispatchNo, page, pageSize)
}