package models

type ProductionCostRate struct {
	BaseModel
	ID                   uint    `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ProductType          string  `gorm:"size:80;not null;uniqueIndex;column:product_type;comment:产品类型" json:"product_type"`
	LaborCostPerUnit     float64 `gorm:"type:decimal(18,4);not null;default:0;column:labor_cost_per_unit;comment:单件人工费" json:"labor_cost_per_unit"`
	EquipmentCostPerUnit float64 `gorm:"type:decimal(18,4);not null;default:0;column:equipment_cost_per_unit;comment:单件设备费" json:"equipment_cost_per_unit"`
	OverheadCostPerUnit  float64 `gorm:"type:decimal(18,4);not null;default:0;column:overhead_cost_per_unit;comment:单件制造费用" json:"overhead_cost_per_unit"`
	Remark               string  `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (ProductionCostRate) TableName() string {
	return "production_cost_rates"
}
