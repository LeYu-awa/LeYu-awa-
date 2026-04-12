package repository

import (
	"erp-new/backend/models"
	"strings"

	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) List(keyword, productType string, enabled *bool) ([]models.Product, error) {
	var list []models.Product
	tx := r.DB.Model(&models.Product{}).Preload("DefaultProcess").Order("product_id desc")
	keyword = strings.TrimSpace(keyword)
	productType = strings.TrimSpace(productType)
	if keyword != "" {
		tx = tx.Where(
			"product_name LIKE ? OR product_code LIKE ? OR specification LIKE ? OR default_process_code LIKE ?",
			"%"+keyword+"%",
			"%"+keyword+"%",
			"%"+keyword+"%",
			"%"+keyword+"%",
		)
	}
	if productType != "" {
		tx = tx.Where("product_type = ?", productType)
	}
	if enabled != nil {
		tx = tx.Where("is_enabled = ?", *enabled)
	}
	err := tx.Find(&list).Error
	return list, err
}

func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var item models.Product
	err := r.DB.Preload("DefaultProcess").First(&item, "product_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) FindByCode(code string) (*models.Product, error) {
	var item models.Product
	err := r.DB.Preload("DefaultProcess").Where("product_code = ?", strings.TrimSpace(code)).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) FindByIdentity(productName, specification, productType string) (*models.Product, error) {
	var item models.Product
	err := r.DB.Preload("DefaultProcess").
		Where("product_name = ? AND specification = ? AND product_type = ?",
			strings.TrimSpace(productName),
			strings.TrimSpace(specification),
			strings.TrimSpace(productType),
		).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProductRepository) Create(item *models.Product) error {
	return r.DB.Create(item).Error
}

func (r *ProductRepository) Update(item *models.Product) error {
	return r.DB.Save(item).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Product{}, "product_id = ?", id).Error
}

func (r *ProductRepository) ExistsByCode(code string, excludeID int) (bool, error) {
	var count int64
	tx := r.DB.Unscoped().Model(&models.Product{}).Where("product_code = ?", strings.TrimSpace(code))
	if excludeID > 0 {
		tx = tx.Where("product_id <> ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

func (r *ProductRepository) ListAllCodes() ([]string, error) {
	var rows []struct {
		ProductCode string `gorm:"column:product_code"`
	}
	if err := r.DB.Unscoped().Model(&models.Product{}).Select("product_code").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for i := range rows {
		if strings.TrimSpace(rows[i].ProductCode) != "" {
			out = append(out, rows[i].ProductCode)
		}
	}
	return out, nil
}
