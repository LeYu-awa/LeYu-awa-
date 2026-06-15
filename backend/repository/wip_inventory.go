package repository

import (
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
