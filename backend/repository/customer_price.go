package repository

import (
	"erp-new/backend/models"

	"gorm.io/gorm"
)

type CustomerPriceRepository struct {
	DB *gorm.DB
}

func NewCustomerPriceRepository(db *gorm.DB) *CustomerPriceRepository {
	return &CustomerPriceRepository{DB: db}
}

func (r *CustomerPriceRepository) Create(price *models.CustomerPrice) error {
	return r.DB.Create(price).Error
}

func (r *CustomerPriceRepository) List(customerName, productName string) ([]models.CustomerPrice, error) {
	return r.ListByFilter(0, 0, customerName, productName)
}

func (r *CustomerPriceRepository) ListByFilter(customerID, sheetID int, customerName, productName string) ([]models.CustomerPrice, error) {
	var prices []models.CustomerPrice
	tx := r.DB.Preload("Customer").Preload("Product").Preload("Sheet").Order("customer_id asc, sheet_id asc, product_code asc, price_id desc")
	if customerID > 0 {
		tx = tx.Where("customer_id = ?", customerID)
	}
	if sheetID > 0 {
		tx = tx.Where("sheet_id = ?", sheetID)
	}
	if customerName != "" {
		tx = tx.Where("customer_name LIKE ?", "%"+customerName+"%")
	}
	if productName != "" {
		tx = tx.Where("product_name LIKE ? OR product_code LIKE ?", "%"+productName+"%", "%"+productName+"%")
	}
	err := tx.Find(&prices).Error
	return prices, err
}

func (r *CustomerPriceRepository) FindByCustomerProduct(customerID, sheetID, productID int) (*models.CustomerPrice, error) {
	var price models.CustomerPrice
	err := r.DB.Where("customer_id = ? AND sheet_id = ? AND product_id = ?", customerID, sheetID, productID).First(&price).Error
	if err != nil {
		return nil, err
	}
	return &price, nil
}

func (r *CustomerPriceRepository) UpsertByCustomerProduct(price *models.CustomerPrice) (bool, error) {
	existing, err := r.FindByCustomerProduct(price.CustomerID, price.SheetID, price.ProductID)
	if err == nil {
		updates := map[string]interface{}{
			"sheet_id":      price.SheetID,
			"customer_name": price.CustomerName,
			"customer_code": price.CustomerCode,
			"product_code":  price.ProductCode,
			"product_name":  price.ProductName,
			"specification": price.Specification,
			"unit_price":    price.UnitPrice,
			"remark":        price.Remark,
		}
		return false, r.Update(existing.PriceID, updates)
	}
	if err != gorm.ErrRecordNotFound {
		return false, err
	}
	return true, r.Create(price)
}

func (r *CustomerPriceRepository) Update(id int, updates map[string]interface{}) error {
	return r.DB.Model(&models.CustomerPrice{}).Where("price_id = ?", id).Updates(updates).Error
}

func (r *CustomerPriceRepository) BatchUpdate(items []models.CustomerPrice) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		for i := range items {
			updates := map[string]interface{}{
				"unit_price": items[i].UnitPrice,
				"remark":     items[i].Remark,
			}
			if err := tx.Model(&models.CustomerPrice{}).Where("price_id = ?", items[i].PriceID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *CustomerPriceRepository) Delete(id int) error {
	return r.DB.Where("price_id = ?", id).Delete(&models.CustomerPrice{}).Error
}

func (r *CustomerPriceRepository) BatchDelete(ids []int) error {
	return r.DB.Where("price_id IN ?", ids).Delete(&models.CustomerPrice{}).Error
}

func (r *CustomerPriceRepository) GetSheetIDByPriceID(id int) (int, error) {
	var price models.CustomerPrice
	if err := r.DB.Unscoped().Select("sheet_id").Where("price_id = ?", id).First(&price).Error; err != nil {
		return 0, err
	}
	return price.SheetID, nil
}

func (r *CustomerPriceRepository) GetSheetIDsByPriceIDs(ids []int) ([]int, error) {
	var sheetIDs []int
	if len(ids) == 0 {
		return sheetIDs, nil
	}
	err := r.DB.Unscoped().Model(&models.CustomerPrice{}).Where("price_id IN ?", ids).Distinct().Pluck("sheet_id", &sheetIDs).Error
	return sheetIDs, err
}

func (r *CustomerPriceRepository) ListSheets(customerID int) ([]models.CustomerPriceSheet, error) {
	var sheets []models.CustomerPriceSheet
	err := r.DB.Preload("Customer").Order("is_default desc, sheet_id asc").Where("customer_id = ?", customerID).Find(&sheets).Error
	return sheets, err
}

func (r *CustomerPriceRepository) FindSheetByID(sheetID int) (*models.CustomerPriceSheet, error) {
	var sheet models.CustomerPriceSheet
	if err := r.DB.First(&sheet, sheetID).Error; err != nil {
		return nil, err
	}
	return &sheet, nil
}

func (r *CustomerPriceRepository) FindDefaultSheet(customerID int) (*models.CustomerPriceSheet, error) {
	var sheet models.CustomerPriceSheet
	if err := r.DB.Where("customer_id = ? AND is_default = ?", customerID, true).First(&sheet).Error; err != nil {
		return nil, err
	}
	return &sheet, nil
}

func (r *CustomerPriceRepository) CreateSheet(sheet *models.CustomerPriceSheet) error {
	return r.DB.Create(sheet).Error
}

func (r *CustomerPriceRepository) CountSheetPrices(sheetID int) (int64, error) {
	var count int64
	err := r.DB.Model(&models.CustomerPrice{}).Where("sheet_id = ?", sheetID).Count(&count).Error
	return count, err
}

func (r *CustomerPriceRepository) SyncSheetPriceCount(sheetID int) error {
	count, err := r.CountSheetPrices(sheetID)
	if err != nil {
		return err
	}
	return r.DB.Model(&models.CustomerPriceSheet{}).Where("sheet_id = ?", sheetID).Update("price_count", count).Error
}

func (r *CustomerPriceRepository) CreateOrGetDefaultSheet(customerID int, customerName, customerCode string) (*models.CustomerPriceSheet, error) {
	sheet, err := r.FindDefaultSheet(customerID)
	if err == nil {
		return sheet, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	defaultSheet := &models.CustomerPriceSheet{
		CustomerID: customerID,
		SheetName:  customerName + "默认价格表",
		SheetCode:  customerCode + "-DEFAULT",
		IsDefault:  true,
	}
	if defaultSheet.SheetName == "默认价格表" {
		defaultSheet.SheetName = "默认价格表"
	}
	if err := r.CreateSheet(defaultSheet); err != nil {
		return nil, err
	}
	return defaultSheet, nil
}

func (r *CustomerPriceRepository) BackfillSheetIDs() error {
	var prices []models.CustomerPrice
	if err := r.DB.Where("sheet_id = 0 OR sheet_id IS NULL").Find(&prices).Error; err != nil {
		return err
	}
	for i := range prices {
		sheet, err := r.CreateOrGetDefaultSheet(prices[i].CustomerID, prices[i].CustomerName, prices[i].CustomerCode)
		if err != nil {
			return err
		}
		if err := r.DB.Model(&models.CustomerPrice{}).Where("price_id = ?", prices[i].PriceID).Update("sheet_id", sheet.SheetID).Error; err != nil {
			return err
		}
	}
	return nil
}
