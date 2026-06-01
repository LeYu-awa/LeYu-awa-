package service

import (
	"encoding/json"
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type InspectionEntryService struct {
	repo         *repository.InspectionEntryRepository
	taskRepo     *repository.ProcessTaskRepository
	orderRepo    *repository.ProductionOrderRepository
	stockInRepo  *repository.ProductStockInRepository
	dispatchRepo *repository.DispatchRepository
	employeeRepo *repository.EmployeeRepository
}

func NewInspectionEntryService(
	repo *repository.InspectionEntryRepository,
	taskRepo *repository.ProcessTaskRepository,
	orderRepo *repository.ProductionOrderRepository,
	stockInRepo *repository.ProductStockInRepository,
	dispatchRepo *repository.DispatchRepository,
	employeeRepo *repository.EmployeeRepository,
) *InspectionEntryService {
	return &InspectionEntryService{
		repo:         repo,
		taskRepo:     taskRepo,
		orderRepo:    orderRepo,
		stockInRepo:  stockInRepo,
		dispatchRepo: dispatchRepo,
		employeeRepo: employeeRepo,
	}
}

type InspectionEntryInput struct {
	DispatchNo       string `json:"dispatchNo" binding:"required"`
	OrderNo          string `json:"orderNo"`
	ProductName      string `json:"productName"`
	Specification    string `json:"specification"`
	DispatchQuantity int    `json:"dispatchQuantity"`
	TeamName         string `json:"teamName"`
	OperatorName     string `json:"operatorName"`
	Result           string `json:"result"`
	QualifiedQty     int    `json:"qualifiedQty"`
	UnqualifiedQty   int    `json:"unqualifiedQty"`
	ProcessParams    string `json:"processParams"`
	DefectReasons    string `json:"defectReasons"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

type InspectionEntryVO struct {
	InspectionID     int    `json:"inspectionId"`
	DispatchNo       string `json:"dispatch_no"`
	OrderNo          string `json:"order_no"`
	ProductName      string `json:"product_name"`
	Specification    string `json:"specification"`
	DispatchQuantity int    `json:"dispatch_quantity"`
	ProcessName      string `json:"process_name"`
	StepName         string `json:"step_name"`
	OperatorName     string `json:"operator_name"`
	Operator         string `json:"operator"`
	DispatchDate     string `json:"dispatch_date"`
	DispatchTime     string `json:"dispatch_time"`
	ProcessParams    string `json:"process_params"`
	Result           string `json:"result"`
	QualifiedQty     int    `json:"qualified_qty"`
	UnqualifiedQty   int    `json:"unqualified_qty"`
	DefectReasons    string `json:"defect_reasons"`
	Remark           string `json:"remark"`
	InspectionDate   string `json:"inspectionDate"`
}

type InspectionDispatchListItem struct {
	DispatchNo       string `json:"dispatch_no"`
	OrderNo          string `json:"order_no"`
	ProductName      string `json:"product_name"`
	DispatchQuantity int    `json:"dispatch_quantity"`
	OperatorName     string `json:"operator_name"`
	StepName         string `json:"step_name"`
	DispatchDate     string `json:"dispatch_date"`
	DispatchTime     string `json:"dispatch_time"`
}

func (s *InspectionEntryService) GetDispatchInfo(dispatchNo string) (*InspectionEntryVO, error) {
	dispatchNo = strings.TrimSpace(dispatchNo)
	if dispatchNo == "" {
		return nil, errors.New("dispatch not found")
	}

	if s.taskRepo != nil {
		if task, err := s.taskRepo.FindByDispatchNo(dispatchNo); err == nil && task.ProcessTask != nil {
			remainingQty := task.DispatchQuantity - task.ReportedQuantity
			if remainingQty < 0 {
				remainingQty = 0
			}
			dispatchTime := ""
			if task.DispatchTime != nil {
				dispatchTime = task.DispatchTime.Format("2006-01-02 15:04:05")
			}
			if dispatchTime == "" && !task.ProcessTask.TaskDate.IsZero() {
				dispatchTime = task.ProcessTask.TaskDate.Format("2006-01-02")
			}
			vo := InspectionEntryVO{
				DispatchNo:       task.DispatchNo,
				OrderNo:          task.ProcessTask.ProductionOrderNo,
				DispatchQuantity: remainingQty,
				ProcessName:      task.ProcessTask.StepName,
				StepName:         task.ProcessTask.StepName,
				OperatorName:     task.OperatorName,
				Operator:         task.OperatorName,
				DispatchDate:     dispatchTime,
				DispatchTime:     dispatchTime,
				ProcessParams:    normalizeInspectionProcessParams(task.ProcessTask.ProcessParams),
			}

			if s.orderRepo != nil && strings.TrimSpace(task.ProcessTask.ProductionOrderNo) != "" {
				if order, err := s.orderRepo.FindByProductionNo(task.ProcessTask.ProductionOrderNo); err == nil {
					vo.ProductName = order.ProductName
					vo.Specification = order.Specification
				}
			}
			return &vo, nil
		}
	}

	return nil, errors.New("dispatch not found")
}

func (s *InspectionEntryService) List(dispatchNo, orderNo string) ([]InspectionEntryVO, error) {
	list, err := s.repo.FindAll(strings.TrimSpace(dispatchNo), strings.TrimSpace(orderNo))
	if err != nil {
		return nil, err
	}
	dispatchNos := make([]string, 0, len(list))
	seen := make(map[string]struct{})
	for _, item := range list {
		no := strings.TrimSpace(item.DispatchNo)
		if no == "" {
			continue
		}
		if _, ok := seen[no]; ok {
			continue
		}
		seen[no] = struct{}{}
		dispatchNos = append(dispatchNos, no)
	}
	dispatchTimes, _ := s.repo.DispatchTimes(dispatchNos)
	out := make([]InspectionEntryVO, 0, len(list))
	for _, item := range list {
		vo := toInspectionVO(item)
		if dispatchTime := strings.TrimSpace(dispatchTimes[item.DispatchNo]); dispatchTime != "" {
			vo.DispatchTime = dispatchTime
			vo.DispatchDate = dispatchTime
		}
		out = append(out, vo)
	}
	return out, nil
}

func (s *InspectionEntryService) ListDispatches(keyword string, page, pageSize int) ([]InspectionDispatchListItem, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 30
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rows, total, err := s.repo.ListDispatches(strings.TrimSpace(keyword), page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	out := make([]InspectionDispatchListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, InspectionDispatchListItem{
			DispatchNo:       row.DispatchNo,
			OrderNo:          row.OrderNo,
			ProductName:      row.ProductName,
			DispatchQuantity: row.DispatchQuantity,
			OperatorName:     row.OperatorName,
			StepName:         row.StepName,
			DispatchDate:     row.DispatchDate,
			DispatchTime:     row.DispatchDate,
		})
	}
	return out, total, nil
}

func (s *InspectionEntryService) Create(input InspectionEntryInput) (*InspectionEntryVO, error) {
	if strings.TrimSpace(input.DispatchNo) == "" {
		return nil, errors.New("dispatchNo is required")
	}
	var created *models.InspectionEntry

	// use gorm transaction
	err := s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repo := repository.NewInspectionEntryRepository(tx)
		taskRepo := repository.NewProcessTaskRepository(tx)
		orderRepo := repository.NewProductionOrderRepository(tx)
		stockInRepo := repository.NewProductStockInRepository(tx)
		dispatchRepo := repository.NewDispatchRepository(tx)
		employeeRepo := repository.NewEmployeeRepository(tx)

		task, taskErr := taskRepo.FindByDispatchNo(strings.TrimSpace(input.DispatchNo))
		hasTask := taskErr == nil && task != nil

		if hasTask {
			if err := applyDispatchDefaultsWithTask(&input, task, orderRepo); err != nil {
				return err
			}
			input.ProcessParams = normalizeInspectionProcessParams(dispatchRecordProcessParams(task))
		} else {
			// 手动录入兜底：允许无派工任务录入，但必须携带基本字段。
			if input.DispatchQuantity <= 0 {
				return errors.New("dispatch not found, and dispatchQuantity is required")
			}
			if strings.TrimSpace(input.OrderNo) == "" {
				return errors.New("orderNo is required when dispatch not found")
			}
			if strings.TrimSpace(input.OperatorName) == "" {
				return errors.New("operatorName is required when dispatch not found")
			}
			if orderRepo != nil && strings.TrimSpace(input.OrderNo) != "" {
				if order, err := orderRepo.FindByProductionNo(input.OrderNo); err == nil {
					if strings.TrimSpace(input.ProductName) == "" {
						input.ProductName = order.ProductName
					}
					if strings.TrimSpace(input.Specification) == "" {
						input.Specification = order.Specification
					}
				}
			}
		}
		if strings.TrimSpace(input.TeamName) == "" {
			input.TeamName = "检验"
		}
		if err := validateInspectionQty(input.DispatchQuantity, input.QualifiedQty, input.UnqualifiedQty); err != nil {
			return err
		}

		inspectionDate, err := parseInspectionDate(input.InspectionDate)
		if err != nil {
			return err
		}

		item := &models.InspectionEntry{
			DispatchNo:       strings.TrimSpace(input.DispatchNo),
			OrderNo:          strings.TrimSpace(input.OrderNo),
			ProductName:      strings.TrimSpace(input.ProductName),
			Specification:    strings.TrimSpace(input.Specification),
			DispatchQuantity: input.DispatchQuantity,
			TeamName:         strings.TrimSpace(input.TeamName),
			OperatorName:     strings.TrimSpace(input.OperatorName),
			Result:           strings.TrimSpace(input.Result),
			QualifiedQty:     input.QualifiedQty,
			UnqualifiedQty:   input.UnqualifiedQty,
			ProcessParams:    strings.TrimSpace(input.ProcessParams),
			DefectReasons:    strings.TrimSpace(input.DefectReasons),
			Remark:           strings.TrimSpace(input.Remark),
			InspectionDate:   inspectionDate,
		}

		if err := repo.Create(item); err != nil {
			return err
		}

		if hasTask {
			_ = syncDispatchInspectionQuantities(repo, tx, task, item.DispatchNo)
		}

		_ = syncOrderCompletedQuantity(repo, orderRepo, item.OrderNo)
		_ = upsertStockInForInspection(stockInRepo, orderRepo, item)
		_ = syncQualityInspection(dispatchRepo, employeeRepo, tx, item)

		created = item
		return nil
	})
	if err != nil {
		return nil, err
	}

	vo := toInspectionVO(*created)
	return &vo, nil
}

func (s *InspectionEntryService) Update(idStr string, input InspectionEntryInput) (*InspectionEntryVO, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid id")
	}
	var updated *models.InspectionEntry

	err = s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repo := repository.NewInspectionEntryRepository(tx)
		taskRepo := repository.NewProcessTaskRepository(tx)
		orderRepo := repository.NewProductionOrderRepository(tx)
		stockInRepo := repository.NewProductStockInRepository(tx)
		dispatchRepo := repository.NewDispatchRepository(tx)
		employeeRepo := repository.NewEmployeeRepository(tx)

		item, err := repo.FindByID(uint(id))
		if err != nil {
			return err
		}

		if strings.TrimSpace(input.DispatchNo) != "" {
			item.DispatchNo = strings.TrimSpace(input.DispatchNo)
		}

		task, taskErr := taskRepo.FindByDispatchNo(strings.TrimSpace(item.DispatchNo))
		hasTask := taskErr == nil && task != nil

		item.OrderNo = strings.TrimSpace(input.OrderNo)
		item.ProductName = strings.TrimSpace(input.ProductName)
		item.Specification = strings.TrimSpace(input.Specification)
		item.DispatchQuantity = input.DispatchQuantity
		item.TeamName = strings.TrimSpace(input.TeamName)
		item.OperatorName = strings.TrimSpace(input.OperatorName)
		item.Result = strings.TrimSpace(input.Result)
		item.QualifiedQty = input.QualifiedQty
		item.UnqualifiedQty = input.UnqualifiedQty
		item.ProcessParams = strings.TrimSpace(input.ProcessParams)
		item.DefectReasons = strings.TrimSpace(input.DefectReasons)
		item.Remark = strings.TrimSpace(input.Remark)

		if hasTask {
			if err := applyDispatchDefaultsToExistingWithTask(item, input, task, orderRepo); err != nil {
				return err
			}
			item.ProcessParams = normalizeInspectionProcessParams(dispatchRecordProcessParams(task))
		} else {
			if item.DispatchQuantity <= 0 {
				return errors.New("dispatchQuantity is required when dispatch not found")
			}
			if strings.TrimSpace(item.OrderNo) == "" {
				return errors.New("orderNo is required when dispatch not found")
			}
			if strings.TrimSpace(item.OperatorName) == "" {
				return errors.New("operatorName is required when dispatch not found")
			}
			if orderRepo != nil && strings.TrimSpace(item.OrderNo) != "" {
				if order, err := orderRepo.FindByProductionNo(item.OrderNo); err == nil {
					if strings.TrimSpace(item.ProductName) == "" {
						item.ProductName = order.ProductName
					}
					if strings.TrimSpace(item.Specification) == "" {
						item.Specification = order.Specification
					}
				}
			}
		}
		if strings.TrimSpace(item.TeamName) == "" {
			item.TeamName = "检验"
		}

		if strings.TrimSpace(input.InspectionDate) != "" {
			parsed, parseErr := parseInspectionDate(input.InspectionDate)
			if parseErr != nil {
				return parseErr
			}
			item.InspectionDate = parsed
		}

		if err := validateInspectionQty(item.DispatchQuantity, item.QualifiedQty, item.UnqualifiedQty); err != nil {
			return err
		}

		if err := repo.Update(item); err != nil {
			return err
		}

		if hasTask {
			_ = syncDispatchInspectionQuantities(repo, tx, task, item.DispatchNo)
		}

		_ = syncOrderCompletedQuantity(repo, orderRepo, item.OrderNo)
		_ = upsertStockInForInspection(stockInRepo, orderRepo, item)
		_ = syncQualityInspection(dispatchRepo, employeeRepo, tx, item)

		updated = item
		return nil
	})
	if err != nil {
		return nil, err
	}

	vo := toInspectionVO(*updated)
	return &vo, nil
}

func (s *InspectionEntryService) Delete(idStr string) error {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return errors.New("invalid id")
	}
	return s.repo.DB.Transaction(func(tx *gorm.DB) error {
		repo := repository.NewInspectionEntryRepository(tx)
		orderRepo := repository.NewProductionOrderRepository(tx)
		stockInRepo := repository.NewProductStockInRepository(tx)

		item, err := repo.FindByID(uint(id))
		if err != nil {
			return err
		}

		if err := repo.Delete(uint(id)); err != nil {
			return err
		}

		if strings.TrimSpace(item.DispatchNo) != "" {
			var record models.DispatchRecord
			if err := tx.Preload("ProcessTask").Where("dispatch_no = ?", item.DispatchNo).First(&record).Error; err == nil {
				if err := syncDispatchInspectionQuantities(repo, tx, &record, item.DispatchNo); err != nil {
					return err
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}

		if strings.TrimSpace(item.OrderNo) != "" {
			if err := syncOrderCompletedQuantity(repo, orderRepo, item.OrderNo); err != nil {
				return err
			}
		}

		if err := stockInRepo.DeleteByInspectionID(uint(item.InspectionID)); err != nil {
			return err
		}

		// best-effort delete linked quality inspection
		_ = tx.Delete(&models.QualityInspection{}, "inspection_entry_id = ?", item.InspectionID).Error

		return nil
	})
}

func toInspectionVO(item models.InspectionEntry) InspectionEntryVO {
	return InspectionEntryVO{
		InspectionID:     item.InspectionID,
		DispatchNo:       item.DispatchNo,
		OrderNo:          item.OrderNo,
		ProductName:      item.ProductName,
		Specification:    item.Specification,
		DispatchQuantity: item.DispatchQuantity,
		OperatorName:     item.OperatorName,
		Operator:         item.OperatorName,
		Result:           item.Result,
		QualifiedQty:     item.QualifiedQty,
		UnqualifiedQty:   item.UnqualifiedQty,
		ProcessParams:    normalizeInspectionProcessParams(item.ProcessParams),
		DefectReasons:    item.DefectReasons,
		Remark:           item.Remark,
		InspectionDate:   item.InspectionDate.Format("2006-01-02 15:04:05"),
	}
}

func dispatchRecordProcessParams(record *models.DispatchRecord) string {
	if record == nil || record.ProcessTask == nil {
		return ""
	}
	return record.ProcessTask.ProcessParams
}

func normalizeInspectionProcessParams(params string) string {
	params = strings.TrimSpace(params)
	if params == "" {
		return ""
	}

	values := map[string]string{}
	if err := json.Unmarshal([]byte(params), &values); err != nil {
		return params
	}

	thickness := pickProcessParam(values, []string{"厚度", "center_thickness", "thickness"})
	tolerance := pickProcessParam(values, []string{"公差", "tolerance"})
	if strings.TrimSpace(thickness) != "" {
		values["厚度"] = thickness
	}
	if strings.TrimSpace(tolerance) != "" {
		values["公差"] = tolerance
	}

	buf, err := json.Marshal(values)
	if err != nil {
		return params
	}
	return string(buf)
}

func pickProcessParam(values map[string]string, keys []string) string {
	for _, key := range keys {
		for name, value := range values {
			if strings.TrimSpace(value) == "" {
				continue
			}
			if strings.Contains(strings.ToLower(name), strings.ToLower(key)) {
				return value
			}
		}
	}
	return ""
}

func applyDispatchDefaultsWithTask(input *InspectionEntryInput, record *models.DispatchRecord, orderRepo *repository.ProductionOrderRepository) error {
	task := record.ProcessTask
	if task == nil {
		task = &models.ProcessTask{}
	}

	if strings.TrimSpace(input.OrderNo) == "" {
		input.OrderNo = task.ProductionOrderNo
	}
	if input.DispatchQuantity == 0 {
		input.DispatchQuantity = record.DispatchQuantity
	}
	if strings.TrimSpace(input.OperatorName) == "" {
		input.OperatorName = record.OperatorName
	}
	if strings.TrimSpace(input.ProcessParams) == "" {
		input.ProcessParams = task.ProcessParams
	}
	if strings.TrimSpace(input.TeamName) == "" {
		input.TeamName = task.StepName
	}

	if orderRepo != nil && strings.TrimSpace(input.OrderNo) != "" {
		if order, err := orderRepo.FindByProductionNo(input.OrderNo); err == nil {
			if strings.TrimSpace(input.ProductName) == "" {
				input.ProductName = order.ProductName
			}
			if strings.TrimSpace(input.Specification) == "" {
				input.Specification = order.Specification
			}
		}
	}
	return nil
}

func applyDispatchDefaultsToExistingWithTask(item *models.InspectionEntry, input InspectionEntryInput, record *models.DispatchRecord, orderRepo *repository.ProductionOrderRepository) error {
	task := record.ProcessTask
	if task == nil {
		task = &models.ProcessTask{}
	}

	if strings.TrimSpace(item.OrderNo) == "" && strings.TrimSpace(input.OrderNo) == "" {
		item.OrderNo = task.ProductionOrderNo
	}
	if item.DispatchQuantity == 0 && input.DispatchQuantity == 0 {
		item.DispatchQuantity = record.DispatchQuantity
	}
	if strings.TrimSpace(item.OperatorName) == "" && strings.TrimSpace(input.OperatorName) == "" {
		item.OperatorName = record.OperatorName
	}
	if strings.TrimSpace(item.ProcessParams) == "" && strings.TrimSpace(input.ProcessParams) == "" {
		item.ProcessParams = task.ProcessParams
	}
	if strings.TrimSpace(item.TeamName) == "" && strings.TrimSpace(input.TeamName) == "" {
		item.TeamName = task.StepName
	}

	if orderRepo != nil && strings.TrimSpace(item.OrderNo) != "" {
		if order, err := orderRepo.FindByProductionNo(item.OrderNo); err == nil {
			if strings.TrimSpace(item.ProductName) == "" && strings.TrimSpace(input.ProductName) == "" {
				item.ProductName = order.ProductName
			}
			if strings.TrimSpace(item.Specification) == "" && strings.TrimSpace(input.Specification) == "" {
				item.Specification = order.Specification
			}
		}
	}
	return nil
}

func syncOrderCompletedQuantity(repo *repository.InspectionEntryRepository, orderRepo *repository.ProductionOrderRepository, orderNo string) error {
	orderNo = strings.TrimSpace(orderNo)
	if orderNo == "" || orderRepo == nil {
		return nil
	}

	total, err := repo.SumQualifiedByOrderNo(orderNo)
	if err != nil {
		return err
	}

	order, err := orderRepo.FindByProductionNo(orderNo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	completed := total
	if order.Quantity > 0 && completed > order.Quantity {
		completed = order.Quantity
	}

	return orderRepo.UpdateCompletedQuantity(uint(order.OrderID), completed)
}

func upsertStockInForInspection(stockInRepo *repository.ProductStockInRepository, orderRepo *repository.ProductionOrderRepository, item *models.InspectionEntry) error {
	if stockInRepo == nil || item == nil {
		return nil
	}
	if item.QualifiedQty <= 0 {
		return nil
	}

	var order *models.ProductionOrder
	if orderRepo != nil && strings.TrimSpace(item.OrderNo) != "" {
		if o, err := orderRepo.FindByProductionNo(item.OrderNo); err == nil {
			order = o
		}
	}

	materialName := strings.TrimSpace(item.ProductName)
	spec := strings.TrimSpace(item.Specification)
	productionNo := strings.TrimSpace(item.OrderNo)
	purchaseOrderNo := ""
	customerCode := ""
	productType := ""
	if order != nil {
		if materialName == "" {
			materialName = order.ProductName
		}
		if spec == "" {
			spec = order.Specification
		}
		productionNo = order.ProductionNo
		purchaseOrderNo = order.OrderNo
		if order.Customer != nil {
			customerCode = strings.TrimSpace(order.Customer.CustomerCode)
		}
		productType = order.ProductType
	}
	if materialName == "" {
		materialName = "Product"
	}

	existing, err := stockInRepo.FindByInspectionID(uint(item.InspectionID))
	if err == nil && existing != nil {
		if strings.TrimSpace(existing.StockInNo) == "" {
			existing.StockInNo = generateStockInNo()
		}
		existing.ProductionNo = productionNo
		existing.PurchaseOrderNo = purchaseOrderNo
		existing.CustomerCode = customerCode
		existing.MaterialName = materialName
		existing.ProductType = productType
		existing.Specification = spec
		existing.Unit = "pcs"
		existing.StockInQuantity = item.QualifiedQty
		existing.TotalQuantity = item.QualifiedQty
		existing.Remark = "from inspection"
		return stockInRepo.Update(existing)
	}

	stockIn := &models.ProductStockIn{
		StockInNo:         generateStockInNo(),
		InspectionID:      item.InspectionID,
		StockInDate:       item.InspectionDate,
		ProductionNo:      productionNo,
		PurchaseOrderNo:   purchaseOrderNo,
		CustomerCode:      customerCode,
		MaterialName:      materialName,
		ProductType:       productType,
		Specification:     spec,
		Unit:              "pcs",
		StockInQuantity:   item.QualifiedQty,
		TotalQuantity:     item.QualifiedQty,
		WarehouseLocation: "",
		Remark:            "from inspection",
	}
	return stockInRepo.Create(stockIn)
}

func generateStockInNo() string {
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("RKZ%s%04d", timestamp, time.Now().UnixNano()%10000)
}

func syncDispatchInspectionQuantities(repo *repository.InspectionEntryRepository, tx *gorm.DB, record *models.DispatchRecord, dispatchNo string) error {
	if repo == nil || tx == nil || record == nil {
		return nil
	}
	dispatchNo = strings.TrimSpace(dispatchNo)
	if dispatchNo == "" {
		return nil
	}
	qualifiedQty, unqualifiedQty, err := repo.SumByDispatchNo(dispatchNo)
	if err != nil {
		return err
	}
	reportedQty := qualifiedQty + unqualifiedQty
	recordStatus := "pending"
	if reportedQty >= record.DispatchQuantity {
		recordStatus = "reported"
	} else if reportedQty > 0 {
		recordStatus = "partial_reported"
	}
	if err := tx.Model(&models.DispatchRecord{}).
		Where("dispatch_no = ?", dispatchNo).
		Updates(map[string]interface{}{
			"reported_quantity": reportedQty,
			"good_quantity":     qualifiedQty,
			"defect_quantity":   unqualifiedQty,
			"status":            recordStatus,
		}).Error; err != nil {
		return err
	}
	var totals struct {
		ReportedQty int
		GoodQty     int
		DefectQty   int
	}
	if err := tx.Model(&models.DispatchRecord{}).
		Where("task_id = ?", record.TaskID).
		Select("COALESCE(SUM(reported_quantity), 0) AS reported_qty, COALESCE(SUM(good_quantity), 0) AS good_qty, COALESCE(SUM(defect_quantity), 0) AS defect_qty").
		Scan(&totals).Error; err != nil {
		return err
	}
	dispatchStatus := "in_progress"
	reportStatus := "none"
	if totals.ReportedQty > 0 {
		reportStatus = "reported"
		dispatchStatus = "partial"
	}
	if record.ProcessTask != nil && record.ProcessTask.TargetQuantity > 0 && totals.ReportedQty >= record.ProcessTask.TargetQuantity {
		dispatchStatus = "done"
	}
	return tx.Model(&models.ProcessTask{}).
		Where("task_id = ?", record.TaskID).
		Updates(map[string]interface{}{
			"reported_quantity": totals.ReportedQty,
			"good_quantity":     totals.GoodQty,
			"defect_quantity":   totals.DefectQty,
			"dispatch_status":   dispatchStatus,
			"report_status":     reportStatus,
		}).Error
}

func syncQualityInspection(dispatchRepo *repository.DispatchRepository, employeeRepo *repository.EmployeeRepository, tx *gorm.DB, item *models.InspectionEntry) error {
	if dispatchRepo == nil || employeeRepo == nil || tx == nil || item == nil {
		return nil
	}

	dispatch, err := dispatchRepo.FindByDispatchNo(strings.TrimSpace(item.DispatchNo))
	if err != nil {
		return nil
	}

	emp, err := employeeRepo.FindByName(strings.TrimSpace(item.OperatorName))
	if err != nil {
		return nil
	}

	result := "qualified"
	if item.UnqualifiedQty > 0 || strings.Contains(item.Result, "不合格") {
		result = "unqualified"
	}

	var qi models.QualityInspection
	err = tx.Where("inspection_entry_id = ?", item.InspectionID).First(&qi).Error
	if err == nil {
		qi.WorkOrderID = dispatch.WorkOrderID
		qi.InspectorID = emp.EmployeeID
		qi.SampleQuantity = item.DispatchQuantity
		qi.QualifiedQuantity = item.QualifiedQty
		qi.InspectionResult = result
		qi.InspectionDate = item.InspectionDate
		return tx.Save(&qi).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	qi = models.QualityInspection{
		InspectionEntryID: item.InspectionID,
		WorkOrderID:       dispatch.WorkOrderID,
		InspectorID:       emp.EmployeeID,
		SampleQuantity:    item.DispatchQuantity,
		QualifiedQuantity: item.QualifiedQty,
		InspectionResult:  result,
		InspectionDate:    item.InspectionDate,
	}
	return tx.Create(&qi).Error
}

func parseInspectionDate(dateText string) (time.Time, error) {
	text := strings.TrimSpace(dateText)
	if text == "" {
		return time.Now(), nil
	}

	localLayouts := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
	}
	for _, layout := range localLayouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return parsed, nil
		}
	}
	if parsed, err := time.Parse(time.RFC3339, text); err == nil {
		return parsed, nil
	}
	return time.Time{}, errors.New("invalid inspectionDate")
}

func validateInspectionQty(dispatchQty, qualifiedQty, unqualifiedQty int) error {
	if dispatchQty < 0 || qualifiedQty < 0 || unqualifiedQty < 0 {
		return errors.New("quantity must be >= 0")
	}
	if dispatchQty > 0 && qualifiedQty+unqualifiedQty != dispatchQty {
		return errors.New("检验数量必须等于合格数与不合格数之和")
	}
	return nil
}
