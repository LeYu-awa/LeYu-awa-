package models

import "time"

type Supplier struct {
	BaseModel
	ID            uint   `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	SupplierCode  string `gorm:"size:50;not null;uniqueIndex;column:supplier_code;comment:供应商编码" json:"supplier_code"`
	SupplierName  string `gorm:"size:120;not null;index;column:supplier_name;comment:供应商名称" json:"supplier_name"`
	ContactPerson string `gorm:"size:60;column:contact_person;comment:联系人" json:"contact_person"`
	ContactPhone  string `gorm:"size:60;column:contact_phone;comment:联系电话" json:"contact_phone"`
	Remark        string `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	IsEnabled     bool   `gorm:"not null;default:true;index;column:is_enabled;comment:是否启用" json:"is_enabled"`
}

func (Supplier) TableName() string {
	return "suppliers"
}

type Material struct {
	BaseModel
	ID               uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	MaterialCode     string    `gorm:"size:120;not null;uniqueIndex;column:material_code;comment:物料编码" json:"material_code"`
	MaterialCategory string    `gorm:"size:40;not null;index;column:material_category;comment:材料大类" json:"material_category"`
	ProductType      string    `gorm:"size:80;index;column:product_type;comment:产品类型" json:"product_type"`
	MaterialName     string    `gorm:"size:120;not null;index;column:material_name;comment:材料名称" json:"material_name"`
	Specification    string    `gorm:"size:120;column:specification;comment:规格型号" json:"specification"`
	Unit             string    `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	SupplierID       *uint     `gorm:"index;column:supplier_id;comment:供应商ID" json:"supplier_id"`
	SupplierCode     string    `gorm:"size:50;index;column:supplier_code;comment:供应商编码冗余" json:"supplier_code"`
	SupplierName     string    `gorm:"size:120;index;column:supplier_name;comment:供应商名称冗余" json:"supplier_name"`
	UnitPrice        float64   `gorm:"type:decimal(18,4);column:unit_price;comment:默认单价" json:"unit_price"`
	MinStock         float64   `gorm:"type:decimal(18,4);column:min_stock;comment:最低库存" json:"min_stock"`
	CurrentStock     float64   `gorm:"type:decimal(18,4);column:current_stock;comment:当前库存" json:"current_stock"`
	WarningStatus    string    `gorm:"size:40;not null;default:'normal';index;column:warning_status;comment:预警状态" json:"warning_status"`
	Remark           string    `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	IsEnabled        bool      `gorm:"not null;default:true;index;column:is_enabled;comment:是否启用" json:"is_enabled"`
	Supplier         *Supplier `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
}

func (Material) TableName() string {
	return "materials"
}

type MaterialInbound struct {
	BaseModel
	ID                uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	InboundNo         string     `gorm:"size:50;not null;index:idx_material_inbound_no_line,priority:1;index;column:inbound_no;comment:入库单号" json:"inbound_no"`
	LineNo            int        `gorm:"not null;default:1;index:idx_material_inbound_no_line,priority:2,unique;column:line_no;comment:行号" json:"line_no"`
	InboundType       string     `gorm:"size:40;not null;column:inbound_type;comment:入库类型" json:"inbound_type"`
	InboundDate       *time.Time `gorm:"index;column:inbound_date;comment:入库日期" json:"inbound_date"`
	InboundBy         string     `gorm:"size:80;column:inbound_by;comment:入库人" json:"inbound_by"`
	SupplierID        *uint      `gorm:"index;column:supplier_id;comment:供应商ID" json:"supplier_id"`
	SupplierCode      string     `gorm:"size:50;index;column:supplier_code;comment:供应商编码快照" json:"supplier_code"`
	SupplierName      string     `gorm:"size:120;index;column:supplier_name;comment:供应商名称快照" json:"supplier_name"`
	MaterialID        uint       `gorm:"not null;index;column:material_id;comment:材料ID" json:"material_id"`
	MaterialCode      string     `gorm:"size:120;not null;index;column:material_code;comment:材料编码快照" json:"material_code"`
	MaterialCategory  string     `gorm:"size:40;index;column:material_category;comment:材料大类快照" json:"material_category"`
	ProductType       string     `gorm:"size:80;index;column:product_type;comment:产品类型快照" json:"product_type"`
	MaterialName      string     `gorm:"size:120;index;column:material_name;comment:材料名称快照" json:"material_name"`
	Specification     string     `gorm:"size:120;column:specification;comment:规格型号快照" json:"specification"`
	Unit              string     `gorm:"size:30;column:unit;comment:单位快照" json:"unit"`
	ReceivedQty       float64    `gorm:"type:decimal(18,4);column:received_qty;comment:来料数量" json:"received_qty"`
	InboundQty        float64    `gorm:"type:decimal(18,4);column:inbound_qty;comment:入库数量" json:"inbound_qty"`
	UnitPrice         float64    `gorm:"type:decimal(18,4);column:unit_price;comment:单价" json:"unit_price"`
	Amount            float64    `gorm:"type:decimal(18,2);column:amount;comment:金额" json:"amount"`
	WarehouseLocation string     `gorm:"size:80;column:warehouse_location;comment:仓库位置" json:"warehouse_location"`
	ReturnQty         float64    `gorm:"type:decimal(18,4);column:return_qty;comment:退库数量" json:"return_qty"`
	ReturnDate        *time.Time `gorm:"column:return_date;comment:退库日期" json:"return_date"`
	Description       string     `gorm:"size:500;column:description;comment:说明" json:"description"`
	Remark            string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (MaterialInbound) TableName() string {
	return "material_inbounds"
}

type MaterialOutbound struct {
	BaseModel
	ID                 uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	OutboundNo         string     `gorm:"size:50;not null;index:idx_material_outbound_no_line,priority:1;index;column:outbound_no;comment:出库单号" json:"outbound_no"`
	LineNo             int        `gorm:"not null;default:1;index:idx_material_outbound_no_line,priority:2,unique;column:line_no;comment:行号" json:"line_no"`
	OutboundType       string     `gorm:"size:40;not null;column:outbound_type;comment:出库类型" json:"outbound_type"`
	ProductionOrderNo  string     `gorm:"size:80;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	TaskID             *uint      `gorm:"index;column:task_id;comment:关联工序任务ID" json:"task_id"`
	OutboundDate       *time.Time `gorm:"index;column:outbound_date;comment:出库日期" json:"outbound_date"`
	SourceInboundID    *uint      `gorm:"index;column:source_inbound_id;comment:来源入库ID" json:"source_inbound_id"`
	SourceInboundNo    string     `gorm:"size:50;index;column:source_inbound_no;comment:来源入库单号" json:"source_inbound_no"`
	SourceInboundDate  *time.Time `gorm:"column:source_inbound_date;comment:来源入库日期" json:"source_inbound_date"`
	MaterialID         uint       `gorm:"not null;index;column:material_id;comment:材料ID" json:"material_id"`
	MaterialCode       string     `gorm:"size:120;not null;index;column:material_code;comment:材料编码快照" json:"material_code"`
	MaterialCategory   string     `gorm:"size:40;index;column:material_category;comment:材料大类快照" json:"material_category"`
	ProductType        string     `gorm:"size:80;index;column:product_type;comment:产品类型快照" json:"product_type"`
	MaterialName       string     `gorm:"size:120;index;column:material_name;comment:材料名称快照" json:"material_name"`
	Specification      string     `gorm:"size:120;column:specification;comment:规格型号快照" json:"specification"`
	Unit               string     `gorm:"size:30;column:unit;comment:单位快照" json:"unit"`
	BeforeStockQty     float64    `gorm:"type:decimal(18,4);column:before_stock_qty;comment:出库前库存" json:"before_stock_qty"`
	OutboundQty        float64    `gorm:"type:decimal(18,4);column:outbound_qty;comment:出库数量" json:"outbound_qty"`
	AfterStockQty      float64    `gorm:"type:decimal(18,4);column:after_stock_qty;comment:出库后库存" json:"after_stock_qty"`
	ReceiverName       string     `gorm:"size:80;column:receiver_name;comment:领用人" json:"receiver_name"`
	ReceiverDepartment string     `gorm:"size:80;column:receiver_department;comment:领用部门" json:"receiver_department"`
	OutboundBy         string     `gorm:"size:80;column:outbound_by;comment:出库人" json:"outbound_by"`
	ReturnQty          float64    `gorm:"type:decimal(18,4);column:return_qty;comment:退库数量" json:"return_qty"`
	LineSideQty        float64    `gorm:"type:decimal(18,4);column:line_side_qty;comment:留线数量" json:"line_side_qty"`
	ReturnBy           string     `gorm:"size:80;column:return_by;comment:退库人" json:"return_by"`
	ReturnDate         *time.Time `gorm:"column:return_date;comment:退库日期" json:"return_date"`
	Remark             string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (MaterialOutbound) TableName() string {
	return "material_outbounds"
}

type MaterialReturnRecord struct {
	BaseModel
	ID                   uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	OutboundID           uint       `gorm:"not null;index;column:outbound_id;comment:material outbound id" json:"outbound_id"`
	TaskID               *uint      `gorm:"index;column:task_id;comment:process task id" json:"task_id"`
	ReturnQty            float64    `gorm:"type:decimal(18,4);column:return_qty;comment:return quantity" json:"return_qty"`
	LineSideQty          float64    `gorm:"type:decimal(18,4);column:line_side_qty;comment:line-side quantity" json:"line_side_qty"`
	ReturnedTotalAfter   float64    `gorm:"type:decimal(18,4);column:returned_total_after;comment:returned total after action" json:"returned_total_after"`
	LineSideBalanceAfter float64    `gorm:"type:decimal(18,4);column:line_side_balance_after;comment:line-side balance after action" json:"line_side_balance_after"`
	ReturnableQtyAfter   float64    `gorm:"type:decimal(18,4);column:returnable_qty_after;comment:returnable quantity after action" json:"returnable_qty_after"`
	ReturnBy             string     `gorm:"size:80;column:return_by;comment:return operator" json:"return_by"`
	ReturnDate           *time.Time `gorm:"index;column:return_date;comment:return date" json:"return_date"`
	Remark               string     `gorm:"size:500;column:remark;comment:remark" json:"remark"`
}

func (MaterialReturnRecord) TableName() string {
	return "material_return_records"
}
