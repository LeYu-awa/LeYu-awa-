package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"erp-new/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MaterialInventoryRepository struct {
	DB *gorm.DB
}

func NewMaterialInventoryRepository(db *gorm.DB) *MaterialInventoryRepository {
	return &MaterialInventoryRepository{DB: db}
}

func (r *MaterialInventoryRepository) WithTx(tx *gorm.DB) *MaterialInventoryRepository {
	return &MaterialInventoryRepository{DB: tx}
}

func (r *MaterialInventoryRepository) FindSupplierByCode(code string) (*models.Supplier, error) {
	var supplier models.Supplier
	err := r.DB.Where("supplier_code = ?", code).First(&supplier).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

func (r *MaterialInventoryRepository) FindSupplierByName(name string) (*models.Supplier, error) {
	var supplier models.Supplier
	err := r.DB.Where("supplier_name = ?", name).First(&supplier).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

func (r *MaterialInventoryRepository) SaveSupplier(supplier *models.Supplier) error {
	return r.DB.Save(supplier).Error
}

func (r *MaterialInventoryRepository) CreateSupplier(supplier *models.Supplier) error {
	return r.DB.Create(supplier).Error
}

func (r *MaterialInventoryRepository) FindMaterialByID(id uint) (*models.Material, error) {
	var material models.Material
	err := r.DB.First(&material, id).Error
	if err != nil {
		return nil, err
	}
	return &material, nil
}

func (r *MaterialInventoryRepository) FindMaterialByIDForUpdate(id uint) (*models.Material, error) {
	var material models.Material
	err := r.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(&material, id).Error
	if err != nil {
		return nil, err
	}
	return &material, nil
}

func (r *MaterialInventoryRepository) FindMaterialByCode(code string) (*models.Material, error) {
	var material models.Material
	err := r.DB.Where("material_code = ?", code).First(&material).Error
	if err != nil {
		return nil, err
	}
	return &material, nil
}

func (r *MaterialInventoryRepository) CreateMaterial(material *models.Material) error {
	return r.DB.Create(material).Error
}

func (r *MaterialInventoryRepository) SaveMaterial(material *models.Material) error {
	return r.DB.Save(material).Error
}

func (r *MaterialInventoryRepository) DeleteMaterial(id uint) error {
	return r.DB.Delete(&models.Material{}, id).Error
}

func (r *MaterialInventoryRepository) ListMaterials(filters map[string]string) ([]models.Material, error) {
	var materials []models.Material
	tx := r.DB.Model(&models.Material{}).Order("material_code asc")
	tx = applyMaterialFilters(tx, filters)
	err := tx.Find(&materials).Error
	return materials, err
}

func (r *MaterialInventoryRepository) ListMaterialsByIDs(ids []uint) ([]models.Material, error) {
	if len(ids) == 0 {
		return []models.Material{}, nil
	}
	var materials []models.Material
	err := r.DB.Where("id IN ?", ids).Find(&materials).Error
	return materials, err
}

func (r *MaterialInventoryRepository) FindInboundByID(id uint) (*models.MaterialInbound, error) {
	var inbound models.MaterialInbound
	err := r.DB.First(&inbound, id).Error
	if err != nil {
		return nil, err
	}
	return &inbound, nil
}

func (r *MaterialInventoryRepository) FindInboundByIDForUpdate(id uint) (*models.MaterialInbound, error) {
	var inbound models.MaterialInbound
	err := r.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inbound, id).Error
	if err != nil {
		return nil, err
	}
	return &inbound, nil
}

func (r *MaterialInventoryRepository) FindLatestInboundByMaterialID(materialID uint) (*models.MaterialInbound, error) {
	var inbound models.MaterialInbound
	err := r.DB.Where("material_id = ?", materialID).
		Order("inbound_date desc, id desc").
		First(&inbound).Error
	if err != nil {
		return nil, err
	}
	return &inbound, nil
}

func (r *MaterialInventoryRepository) CountInboundLines(inboundNo string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialInbound{}).Where("inbound_no = ?", inboundNo).Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) CountInboundsByNoPrefix(prefix string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialInbound{}).
		Where("inbound_no LIKE ?", prefix+"%").
		Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) ListInbounds(filters map[string]string) ([]models.MaterialInbound, error) {
	var inbounds []models.MaterialInbound
	tx := r.DB.Model(&models.MaterialInbound{}).Order("inbound_date desc, inbound_no desc, line_no asc")
	if v := strings.TrimSpace(filters["materialCode"]); v != "" {
		tx = tx.Where("material_code LIKE ?", "%"+v+"%")
	}
	tx = applyMaterialKeywordSearch(tx, filters["materialName"], "material_name", "material_code", "specification", "product_type")
	if v := strings.TrimSpace(filters["supplierName"]); v != "" {
		tx = tx.Where("supplier_name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["supplierCode"]); v != "" {
		tx = tx.Where("supplier_code LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["materialCategory"]); v != "" {
		tx = tx.Where("material_category = ?", v)
	}
	if v := strings.TrimSpace(filters["productType"]); v != "" {
		tx = tx.Where("product_type LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["spec"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	tx = applyDateRange(tx, "inbound_date", filters["startDate"], filters["endDate"])
	err := tx.Find(&inbounds).Error
	return inbounds, err
}

func (r *MaterialInventoryRepository) CreateInbound(inbound *models.MaterialInbound) error {
	return r.DB.Create(inbound).Error
}

func (r *MaterialInventoryRepository) SaveInbound(inbound *models.MaterialInbound) error {
	return r.DB.Save(inbound).Error
}

func (r *MaterialInventoryRepository) DeleteInbound(id uint) error {
	return r.DB.Delete(&models.MaterialInbound{}, id).Error
}

func (r *MaterialInventoryRepository) DeleteInboundsByMaterialID(materialID uint) error {
	return r.DB.Where("material_id = ?", materialID).Delete(&models.MaterialInbound{}).Error
}

func (r *MaterialInventoryRepository) CountOutboundsBySourceInboundID(inboundID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialOutbound{}).
		Where("source_inbound_id = ?", inboundID).
		Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) CountOutboundsByMaterialID(materialID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialOutbound{}).
		Where("material_id = ?", materialID).
		Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) CountProcessMaterialRulesByMaterialID(materialID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.ProcessMaterialRule{}).
		Where("material_id = ?", materialID).
		Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) FindOutboundByID(id uint) (*models.MaterialOutbound, error) {
	var outbound models.MaterialOutbound
	err := r.DB.First(&outbound, id).Error
	if err != nil {
		return nil, err
	}
	return &outbound, nil
}

func (r *MaterialInventoryRepository) FindOutboundByIDForUpdate(id uint) (*models.MaterialOutbound, error) {
	var outbound models.MaterialOutbound
	err := r.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(&outbound, id).Error
	if err != nil {
		return nil, err
	}
	return &outbound, nil
}

func (r *MaterialInventoryRepository) CreateOutboundReturnRecord(record *models.MaterialReturnRecord) error {
	return r.DB.Create(record).Error
}

func (r *MaterialInventoryRepository) ListOutboundReturnRecords(outboundID uint) ([]models.MaterialReturnRecord, error) {
	var records []models.MaterialReturnRecord
	err := r.DB.
		Where("outbound_id = ?", outboundID).
		Order("return_date desc, id desc").
		Find(&records).Error
	return records, err
}

func (r *MaterialInventoryRepository) CountOutboundReturnRecords(outboundID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialReturnRecord{}).
		Where("outbound_id = ?", outboundID).
		Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) CountOutboundLines(outboundNo string) (int64, error) {
	var count int64
	err := r.DB.Model(&models.MaterialOutbound{}).Where("outbound_no = ?", outboundNo).Count(&count).Error
	return count, err
}

func (r *MaterialInventoryRepository) ListOutbounds(filters map[string]string) ([]models.MaterialOutbound, error) {
	var outbounds []models.MaterialOutbound
	tx := r.DB.Model(&models.MaterialOutbound{}).Order("outbound_date desc, outbound_no desc, line_no asc")
	if v := strings.TrimSpace(filters["materialCode"]); v != "" {
		tx = tx.Where("material_code LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["outboundNo"]); v != "" {
		tx = tx.Where("outbound_no = ?", v)
	}
	if v := strings.TrimSpace(filters["outboundType"]); v != "" {
		tx = tx.Where("outbound_type = ?", v)
	}
	if v := strings.TrimSpace(filters["productionOrderNo"]); v != "" {
		tx = tx.Where("production_order_no LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["taskId"]); v != "" {
		tx = tx.Where("task_id = ?", v)
	}
	tx = applyMaterialKeywordSearch(tx, filters["materialName"], "material_name", "material_code", "specification", "product_type")
	if v := strings.TrimSpace(filters["materialCategory"]); v != "" {
		tx = tx.Where("material_category = ?", v)
	}
	if v := strings.TrimSpace(filters["productType"]); v != "" {
		tx = tx.Where("product_type LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["spec"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	tx = applyDateRange(tx, "outbound_date", filters["startDate"], filters["endDate"])
	err := tx.Find(&outbounds).Error
	return outbounds, err
}

func (r *MaterialInventoryRepository) CreateOutbound(outbound *models.MaterialOutbound) error {
	return r.DB.Create(outbound).Error
}

func (r *MaterialInventoryRepository) SaveOutbound(outbound *models.MaterialOutbound) error {
	return r.DB.Save(outbound).Error
}

func (r *MaterialInventoryRepository) GenerateInboundNo(date time.Time) (string, error) {
	prefix := fmt.Sprintf("MI%s", date.Format("20060102"))
	count, err := r.CountInboundsByNoPrefix(prefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1), nil
}

func (r *MaterialInventoryRepository) NextInboundLineNo(inboundNo string) (int, error) {
	count, err := r.CountInboundLines(inboundNo)
	if err != nil {
		return 0, err
	}
	return int(count) + 1, nil
}

func (r *MaterialInventoryRepository) GenerateOutboundNo(date time.Time) (string, error) {
	prefix := fmt.Sprintf("MO%s", date.Format("20060102"))
	var count int64
	err := r.DB.Model(&models.MaterialOutbound{}).
		Where("outbound_no LIKE ?", prefix+"%").
		Count(&count).Error
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1), nil
}

func (r *MaterialInventoryRepository) NextOutboundLineNo(outboundNo string) (int, error) {
	count, err := r.CountOutboundLines(outboundNo)
	if err != nil {
		return 0, err
	}
	return int(count) + 1, nil
}

func applyMaterialFilters(tx *gorm.DB, filters map[string]string) *gorm.DB {
	if v := strings.TrimSpace(filters["materialCode"]); v != "" {
		tx = tx.Where("material_code LIKE ?", "%"+v+"%")
	}
	tx = applyMaterialKeywordSearch(tx, filters["materialName"], "material_name", "material_code", "specification", "product_type")
	if v := strings.TrimSpace(filters["supplierName"]); v != "" {
		tx = tx.Where("supplier_name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["supplierCode"]); v != "" {
		tx = tx.Where("supplier_code LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["materialCategory"]); v != "" {
		tx = tx.Where("material_category = ?", v)
	}
	if v := strings.TrimSpace(filters["productType"]); v != "" {
		tx = tx.Where("product_type LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["spec"]); v != "" {
		tx = tx.Where("specification LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filters["warningStatus"]); v != "" {
		tx = tx.Where("warning_status = ?", v)
	}
	return tx
}

func applyDateRange(tx *gorm.DB, column, start, end string) *gorm.DB {
	startTime, startErr := parseDate(start)
	endTime, endErr := parseDate(end)
	if startErr == nil && startTime != nil {
		tx = tx.Where(column+" >= ?", startTime)
	}
	if endErr == nil && endTime != nil {
		endOfDay := endTime.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		tx = tx.Where(column+" <= ?", endOfDay)
	}
	return tx
}

func parseDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	layouts := []string{"2006-01-02", "2006/01/02", time.RFC3339}
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return &t, nil
		}
	}
	return nil, errors.New("invalid date")
}

func applyMaterialKeywordSearch(tx *gorm.DB, keyword string, columns ...string) *gorm.DB {
	terms := splitMaterialSearchTerms(keyword)
	if len(terms) == 0 || len(columns) == 0 {
		return tx
	}

	for _, term := range terms {
		likeValue := "%" + term + "%"
		var clauseParts []string
		var args []interface{}
		for _, column := range columns {
			clauseParts = append(clauseParts, column+" LIKE ?")
			args = append(args, likeValue)
		}
		tx = tx.Where("("+strings.Join(clauseParts, " OR ")+")", args...)
	}

	return tx
}

func splitMaterialSearchTerms(keyword string) []string {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil
	}

	var terms []string
	var current []rune
	var currentKind int

	flush := func() {
		if len(current) == 0 {
			return
		}
		term := strings.TrimSpace(string(current))
		if term != "" {
			terms = append(terms, term)
		}
		current = current[:0]
		currentKind = 0
	}

	for _, r := range keyword {
		kind := materialSearchRuneKind(r)
		if kind == 0 {
			flush()
			continue
		}
		if currentKind != 0 && kind != currentKind {
			flush()
		}
		current = append(current, r)
		currentKind = kind
	}
	flush()

	if len(terms) == 0 {
		return []string{keyword}
	}
	return terms
}

func materialSearchRuneKind(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return 0
	case unicode.Is(unicode.Han, r):
		return 1
	case unicode.IsLetter(r) || unicode.IsDigit(r):
		return 2
	default:
		return 0
	}
}
