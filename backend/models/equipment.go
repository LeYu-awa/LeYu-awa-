package models

type Equipment struct {
	BaseModel
	ID            uint   `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	EquipmentCode string `gorm:"size:50;not null;uniqueIndex;column:equipment_code;comment:设备编码" json:"equipment_code"`
	EquipmentName string `gorm:"size:120;not null;index;column:equipment_name;comment:设备名称" json:"equipment_name"`
	Category      string `gorm:"size:50;index;column:category;comment:设备类别" json:"category"`
	Status        string `gorm:"size:20;not null;default:'idle';column:status;comment:状态(idle/running/maintenance/fault)" json:"status"`
	Location      string `gorm:"size:100;column:location;comment:存放位置" json:"location"`
	Remark        string `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (Equipment) TableName() string {
	return "equipments"
}
