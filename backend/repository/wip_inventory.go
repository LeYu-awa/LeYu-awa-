package repository

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"erp-new/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WipInventoryRepository struct {
	DB *gorm.DB
}

func NewWipInventoryRepository(db *gorm.DB) *WipInventoryRepository {
	return &WipInventoryRepository{DB: db}
}

func (r *WipInventoryRepository) FindInventoryByBatch(batchNo string) (*models.WipInventory, error) {
	var item models.WipInventory
	err := r.DB.Where("batch_no = ?", batchNo).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WipInventoryRepository) FindInventoryByBatchForUpdate(batchNo string) (*models.WipInventory, error) {
	var item models.WipInventory
	err := r.DB.Clauses(clause.Locking{Strength: "UPDATE"}).Where("batch_no = ?", batchNo).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WipInventoryRepository) CreateInventory(item *models.WipInventory) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) SaveInventory(item *models.WipInventory) error {
	return r.DB.Save(item).Error
}

func (r *WipInventoryRepository) ListInventories(filters map[string]string) ([]models.WipInventory, int64, error) {
	var list []models.WipInventory
	var total int64
	tx := r.DB.Model(&models.WipInventory{}).Order("last_operate_at desc, id desc")
	if v := strings.TrimSpace(filters["specification"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["currentProcess"]); v != "" {
		tx = tx.Where("current_process LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["batchNo"]); v != "" {
		tx = tx.Where("batch_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["status"]); v != "" {
		tx = tx.Where("status = ?", v)
	}
	if v := strings.TrimSpace(filters["productCode"]); v != "" {
		tx = tx.Where("product_code LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["productName"]); v != "" {
		tx = tx.Where("product_name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["workshopLocation"]); v != "" {
		tx = tx.Where("workshop_location LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["storageState"]); v != "" {
		tx = tx.Where("storage_state = ?", v)
	}
	if v := strings.TrimSpace(filters["dispatchNo"]); v != "" {
		tx = tx.Where("dispatch_no LIKE ?", "%"+v+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := parsePagination(filters)
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	err := tx.Find(&list).Error
	return list, total, err
}

func parsePagination(filters map[string]string) (int, int) {
	page := 1
	pageSize := 0
	if v, err := strconv.Atoi(filters["page"]); err == nil && v > 0 {
		page = v
	}
	if v, err := strconv.Atoi(filters["pageSize"]); err == nil && v > 0 {
		pageSize = v
	}
	return page, pageSize
}

func (r *WipInventoryRepository) ListInbounds(filters map[string]string) ([]models.WipInbound, int64, error) {
	var list []models.WipInbound
	var total int64
	tx := r.DB.Model(&models.WipInbound{}).Order("inbound_date desc, inbound_no desc, line_no asc")
	if v := strings.TrimSpace(filters["inboundNo"]); v != "" {
		tx = tx.Where("inbound_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["batchNo"]); v != "" {
		tx = tx.Where("batch_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["specification"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["currentProcess"]); v != "" {
		tx = tx.Where("current_process LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["inboundType"]); v != "" {
		tx = tx.Where("inbound_type = ?", v)
	}
	if v := strings.TrimSpace(filters["productName"]); v != "" {
		tx = tx.Where("product_name LIKE ?", "%"+v+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := parsePagination(filters)
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	err := tx.Find(&list).Error
	return list, total, err
}

func (r *WipInventoryRepository) ListOutbounds(filters map[string]string) ([]models.WipOutbound, int64, error) {
	var list []models.WipOutbound
	var total int64
	tx := r.DB.Model(&models.WipOutbound{}).Order("outbound_date desc, outbound_no desc, line_no asc")
	if v := strings.TrimSpace(filters["outboundNo"]); v != "" {
		tx = tx.Where("outbound_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["batchNo"]); v != "" {
		tx = tx.Where("batch_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["specification"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["currentProcess"]); v != "" {
		tx = tx.Where("current_process LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["outboundType"]); v != "" {
		tx = tx.Where("outbound_type = ?", v)
	}
	if v := strings.TrimSpace(filters["productName"]); v != "" {
		tx = tx.Where("product_name LIKE ?", "%"+v+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := parsePagination(filters)
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	err := tx.Find(&list).Error
	return list, total, err
}

func (r *WipInventoryRepository) ListStocktakes(filters map[string]string) ([]models.WipStocktake, int64, error) {
	var list []models.WipStocktake
	var total int64
	tx := r.DB.Model(&models.WipStocktake{}).Order("stocktake_date desc, stocktake_no desc")
	if v := strings.TrimSpace(filters["batchNo"]); v != "" {
		tx = tx.Where("batch_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["specification"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := parsePagination(filters)
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	err := tx.Find(&list).Error
	return list, total, err
}

func (r *WipInventoryRepository) ListTraces(batchNo string) ([]models.WipTrace, error) {
	var list []models.WipTrace
	err := r.DB.Where("batch_no = ?", batchNo).Order("operate_at asc, id asc").Find(&list).Error
	return list, err
}

func (r *WipInventoryRepository) CreateInbound(item *models.WipInbound) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) CreateOutbound(item *models.WipOutbound) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) CreateStocktake(item *models.WipStocktake) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) CreateTrace(item *models.WipTrace) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) CountInboundsByPrefix(prefix string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.WipInbound{}).Where("inbound_no LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}

func (r *WipInventoryRepository) CountOutboundsByPrefix(prefix string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.WipOutbound{}).Where("outbound_no LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}

func (r *WipInventoryRepository) CountStocktakesByPrefix(prefix string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.WipStocktake{}).Where("stocktake_no LIKE ?", prefix+"%").Count(&count).Error
	return count, err
}

func (r *WipInventoryRepository) NextInboundLineNo(inboundNo string) (int, error) {
	var count int64
	err := r.DB.Model(&models.WipInbound{}).Where("inbound_no = ?", inboundNo).Count(&count).Error
	return int(count) + 1, err
}

func (r *WipInventoryRepository) NextOutboundLineNo(outboundNo string) (int, error) {
	var count int64
	err := r.DB.Model(&models.WipOutbound{}).Where("outbound_no = ?", outboundNo).Count(&count).Error
	return int(count) + 1, err
}

func (r *WipInventoryRepository) GenerateInboundNo(date time.Time) (string, error) {
	prefix := fmt.Sprintf("WIPI%s", date.Format("20060102"))
	count, err := r.CountInboundsByPrefix(prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1), nil
}

func (r *WipInventoryRepository) GenerateOutboundNo(date time.Time) (string, error) {
	prefix := fmt.Sprintf("WIPO%s", date.Format("20060102"))
	count, err := r.CountOutboundsByPrefix(prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1), nil
}

func (r *WipInventoryRepository) GenerateStocktakeNo(date time.Time) (string, error) {
	prefix := fmt.Sprintf("WIPC%s", date.Format("20060102"))
	count, err := r.CountStocktakesByPrefix(prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1), nil
}

func (r *WipInventoryRepository) InventoryStockKey(productCode, productName, productType, specification, widthSpec, thicknessSpec, currentProcess, workshopLocation, storageState string, productID *int) string {
	productIDText := ""
	if productID != nil && *productID > 0 {
		productIDText = strconv.Itoa(*productID)
	}
	parts := []string{
		strings.TrimSpace(productCode),
		strings.TrimSpace(productName),
		strings.TrimSpace(productType),
		strings.TrimSpace(specification),
		strings.TrimSpace(widthSpec),
		strings.TrimSpace(thicknessSpec),
		strings.TrimSpace(currentProcess),
		strings.TrimSpace(workshopLocation),
		strings.TrimSpace(storageState),
		productIDText,
	}
	hash := sha1.Sum([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(hash[:])[:32]
}

func (r *WipInventoryRepository) FindLocationStockByKey(stockKey string) (*models.WipLocationStock, error) {
	var item models.WipLocationStock
	if err := r.DB.Where("stock_key = ?", stockKey).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WipInventoryRepository) FindLocationStockByKeyForUpdate(stockKey string) (*models.WipLocationStock, error) {
	var item models.WipLocationStock
	if err := r.DB.Clauses(clause.Locking{Strength: "UPDATE"}).Where("stock_key = ?", stockKey).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *WipInventoryRepository) CreateLocationStock(item *models.WipLocationStock) error {
	return r.DB.Create(item).Error
}

func (r *WipInventoryRepository) SaveLocationStock(item *models.WipLocationStock) error {
	return r.DB.Save(item).Error
}

func (r *WipInventoryRepository) ListLocationStocks(filters map[string]string) ([]models.WipLocationStock, int64, error) {
	var list []models.WipLocationStock
	var total int64

	buildQuery := func() *gorm.DB {
		tx := r.DB.Model(&models.WipInventory{}).Where("quantity > 0")
		if v := strings.TrimSpace(filters["productName"]); v != "" {
			tx = tx.Where("product_name LIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filters["productType"]); v != "" {
			tx = tx.Where("product_type LIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filters["specification"]); v != "" {
			tx = tx.Where("specification LIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filters["currentProcess"]); v != "" {
			tx = tx.Where("current_process LIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filters["workshopLocation"]); v != "" {
			tx = tx.Where("workshop_location LIKE ?", "%"+v+"%")
		}
		if v := strings.TrimSpace(filters["storageState"]); v != "" {
			tx = tx.Where("storage_state = ?", v)
		}
		return tx.Group("product_id, product_code, product_name, product_type, specification, width_spec, thickness_spec, unit, current_process, workshop_location, storage_state").Having("SUM(quantity) > 0")
	}

	countQuery := buildQuery().Select("1")
	if err := r.DB.Table("(?) AS location_stocks", countQuery).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	tx := buildQuery().Select(`
		MIN(id) AS id,
		product_id,
		product_code,
		product_name,
		product_type,
		specification,
		width_spec,
		thickness_spec,
		unit,
		current_process,
		workshop_location,
		storage_state,
		SUM(quantity) AS total_quantity,
		COUNT(*) AS batch_count,
		MAX(last_operate_at) AS last_operate_at
	`).Order("last_operate_at desc, id desc")
	page, pageSize := parsePagination(filters)
	if pageSize > 0 {
		tx = tx.Offset((page - 1) * pageSize).Limit(pageSize)
	}
	if err := tx.Scan(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *WipInventoryRepository) SumLocationStockByDimension(item *models.WipInventory) (float64, int64, error) {
	var totalQty float64
	var batchCount int64
	baseQuery := func() *gorm.DB {
		tx := r.DB.Model(&models.WipInventory{}).
			Where("product_code = ?", strings.TrimSpace(item.ProductCode)).
			Where("product_name = ?", strings.TrimSpace(item.ProductName)).
			Where("product_type = ?", strings.TrimSpace(item.ProductType)).
			Where("specification = ?", strings.TrimSpace(item.Specification)).
			Where("width_spec = ?", strings.TrimSpace(item.WidthSpec)).
			Where("thickness_spec = ?", strings.TrimSpace(item.ThicknessSpec)).
			Where("current_process = ?", strings.TrimSpace(item.CurrentProcess)).
			Where("workshop_location = ?", strings.TrimSpace(item.WorkshopLocation)).
			Where("storage_state = ?", strings.TrimSpace(item.StorageState))
		if item.ProductID != nil && *item.ProductID > 0 {
			return tx.Where("product_id = ?", *item.ProductID)
		}
		return tx.Where("product_id IS NULL OR product_id = 0")
	}
	if err := baseQuery().Select("COALESCE(SUM(quantity), 0)").Scan(&totalQty).Error; err != nil {
		return 0, 0, err
	}
	if err := baseQuery().Count(&batchCount).Error; err != nil {
		return 0, 0, err
	}
	return totalQty, batchCount, nil
}
