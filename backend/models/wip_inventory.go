package models

import "time"

type WipInventory struct {
	BaseModel
	ID                uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	BatchNo           string    `gorm:"size:80;not null;uniqueIndex;column:batch_no;comment:批次号" json:"batch_no"`
	ProductionOrderNo string    `gorm:"size:80;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	DispatchNo        string    `gorm:"size:80;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	SourceType        string    `gorm:"size:40;index;column:source_type;comment:来源类型" json:"source_type"`
	SourceNo          string    `gorm:"size:60;index;column:source_no;comment:来源单号" json:"source_no"`
	ProductID         *int      `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	ProductCode       string    `gorm:"size:60;index;column:product_code;comment:产品编码" json:"product_code"`
	ProductName       string    `gorm:"size:120;index;column:product_name;comment:半成品名称" json:"product_name"`
	ProductType       string    `gorm:"size:50;index;column:product_type;comment:产品类型" json:"product_type"`
	Specification     string    `gorm:"size:160;index;column:specification;comment:规格" json:"specification"`
	WidthSpec         string    `gorm:"size:80;index;column:width_spec;comment:宽度规格" json:"width_spec"`
	ThicknessSpec     string    `gorm:"size:80;index;column:thickness_spec;comment:厚度规格" json:"thickness_spec"`
	Unit              string    `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	ProcessRoute      string    `gorm:"size:255;column:process_route;comment:工序路线" json:"process_route"`
	CurrentProcess    string    `gorm:"size:100;index;column:current_process;comment:当前工序" json:"current_process"`
	NextProcess       string    `gorm:"size:100;index;column:next_process;comment:下一工序" json:"next_process"`
	Status            string    `gorm:"size:30;not null;default:'pending';index;column:status;comment:状态" json:"status"`
	Quantity          float64   `gorm:"type:decimal(18,4);not null;default:0;column:quantity;comment:当前数量" json:"quantity"`
	CompletedQty      float64   `gorm:"type:decimal(18,4);not null;default:0;column:completed_qty;comment:已完成数量" json:"completed_qty"`
	ScrappedQty       float64   `gorm:"type:decimal(18,4);not null;default:0;column:scrapped_qty;comment:累计报废数量" json:"scrapped_qty"`
	WorkshopLocation  string    `gorm:"size:120;index;column:workshop_location;comment:工序库位" json:"workshop_location"`
	LocationDetail    string    `gorm:"size:120;column:location_detail;comment:位置明细" json:"location_detail"`
	StorageState      string    `gorm:"size:40;index;column:storage_state;comment:存放状态" json:"storage_state"`
	MaterialReturned  bool      `gorm:"not null;default:false;column:material_returned;comment:是否生产退库" json:"material_returned"`
	OperatorName      string    `gorm:"size:80;column:operator_name;comment:最近操作人" json:"operator_name"`
	LastOperateAt     time.Time `gorm:"index;column:last_operate_at;comment:最近操作时间" json:"last_operate_at"`
	Remark            string    `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (WipInventory) TableName() string {
	return "wip_inventories"
}

type WipLocationStock struct {
	BaseModel
	ID               uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	StockKey         string    `gorm:"size:64;not null;uniqueIndex;column:stock_key;comment:库存维度键" json:"stock_key"`
	ProductID        *int      `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	ProductCode      string    `gorm:"size:60;index;column:product_code;comment:产品编码" json:"product_code"`
	ProductName      string    `gorm:"size:120;index;column:product_name;comment:产品名称" json:"product_name"`
	ProductType      string    `gorm:"size:50;index;column:product_type;comment:产品类型" json:"product_type"`
	Specification    string    `gorm:"size:160;index;column:specification;comment:规格" json:"specification"`
	WidthSpec        string    `gorm:"size:80;index;column:width_spec;comment:宽度规格" json:"width_spec"`
	ThicknessSpec    string    `gorm:"size:80;index;column:thickness_spec;comment:厚度规格" json:"thickness_spec"`
	Unit             string    `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	CurrentProcess   string    `gorm:"size:100;index;column:current_process;comment:当前工序" json:"current_process"`
	WorkshopLocation string    `gorm:"size:120;index;column:workshop_location;comment:库位" json:"workshop_location"`
	StorageState     string    `gorm:"size:40;index;column:storage_state;comment:存放状态" json:"storage_state"`
	TotalQuantity    float64   `gorm:"type:decimal(18,4);not null;default:0;column:total_quantity;comment:库存数量" json:"total_quantity"`
	BatchCount       int       `gorm:"not null;default:0;column:batch_count;comment:批次数" json:"batch_count"`
	LastOperateAt    time.Time `gorm:"index;column:last_operate_at;comment:最近操作时间" json:"last_operate_at"`
}

func (WipLocationStock) TableName() string {
	return "wip_location_stocks"
}

type WipInbound struct {
	BaseModel
	ID                uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	InboundNo         string     `gorm:"size:60;not null;index:idx_wip_inbound_no_line,priority:1;column:inbound_no;comment:入库单号" json:"inbound_no"`
	LineNo            int        `gorm:"not null;default:1;index:idx_wip_inbound_no_line,priority:2,unique;column:line_no;comment:行号" json:"line_no"`
	BatchNo           string     `gorm:"size:80;not null;index;column:batch_no;comment:批次号" json:"batch_no"`
	ProductionOrderNo string     `gorm:"size:80;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	DispatchNo        string     `gorm:"size:80;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	InboundType       string     `gorm:"size:40;not null;index;column:inbound_type;comment:入库类型" json:"inbound_type"`
	SourceType        string     `gorm:"size:40;index;column:source_type;comment:来源类型" json:"source_type"`
	SourceNo          string     `gorm:"size:60;index;column:source_no;comment:来源单号" json:"source_no"`
	ProductID         *int       `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	ProductCode       string     `gorm:"size:60;index;column:product_code;comment:产品编码" json:"product_code"`
	ProductName       string     `gorm:"size:120;index;column:product_name;comment:半成品名称" json:"product_name"`
	ProductType       string     `gorm:"size:50;index;column:product_type;comment:产品类型" json:"product_type"`
	Specification     string     `gorm:"size:160;index;column:specification;comment:规格" json:"specification"`
	WidthSpec         string     `gorm:"size:80;index;column:width_spec;comment:宽度规格" json:"width_spec"`
	ThicknessSpec     string     `gorm:"size:80;index;column:thickness_spec;comment:厚度规格" json:"thickness_spec"`
	Unit              string     `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	CurrentProcess    string     `gorm:"size:100;index;column:current_process;comment:当前工序" json:"current_process"`
	NextProcess       string     `gorm:"size:100;index;column:next_process;comment:下一工序" json:"next_process"`
	Status            string     `gorm:"size:30;not null;default:'pending';index;column:status;comment:状态" json:"status"`
	WorkshopLocation  string     `gorm:"size:120;index;column:workshop_location;comment:工序库位" json:"workshop_location"`
	LocationDetail    string     `gorm:"size:120;column:location_detail;comment:位置明细" json:"location_detail"`
	StorageState      string     `gorm:"size:40;index;column:storage_state;comment:存放状态" json:"storage_state"`
	InboundDate       *time.Time `gorm:"index;column:inbound_date;comment:入库日期" json:"inbound_date"`
	Quantity          float64    `gorm:"type:decimal(18,4);not null;default:0;column:quantity;comment:入库数量" json:"quantity"`
	OperatorName      string     `gorm:"size:80;column:operator_name;comment:操作人" json:"operator_name"`
	Remark            string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (WipInbound) TableName() string {
	return "wip_inbounds"
}

type WipOutbound struct {
	BaseModel
	ID                uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	OutboundNo        string     `gorm:"size:60;not null;index:idx_wip_outbound_no_line,priority:1;column:outbound_no;comment:出库单号" json:"outbound_no"`
	LineNo            int        `gorm:"not null;default:1;index:idx_wip_outbound_no_line,priority:2,unique;column:line_no;comment:行号" json:"line_no"`
	BatchNo           string     `gorm:"size:80;not null;index;column:batch_no;comment:批次号" json:"batch_no"`
	ProductionOrderNo string     `gorm:"size:80;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	DispatchNo        string     `gorm:"size:80;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	OutboundType      string     `gorm:"size:40;not null;index;column:outbound_type;comment:出库类型" json:"outbound_type"`
	TargetProcess     string     `gorm:"size:100;index;column:target_process;comment:目标工序" json:"target_process"`
	TargetType        string     `gorm:"size:40;index;column:target_type;comment:去向类型" json:"target_type"`
	TargetNo          string     `gorm:"size:60;index;column:target_no;comment:去向单号" json:"target_no"`
	ProductCode       string     `gorm:"size:60;index;column:product_code;comment:产品编码" json:"product_code"`
	ProductName       string     `gorm:"size:120;index;column:product_name;comment:半成品名称" json:"product_name"`
	ProductType       string     `gorm:"size:50;index;column:product_type;comment:产品类型" json:"product_type"`
	Specification     string     `gorm:"size:160;index;column:specification;comment:规格" json:"specification"`
	WidthSpec         string     `gorm:"size:80;index;column:width_spec;comment:宽度规格" json:"width_spec"`
	ThicknessSpec     string     `gorm:"size:80;index;column:thickness_spec;comment:厚度规格" json:"thickness_spec"`
	Unit              string     `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	CurrentProcess    string     `gorm:"size:100;index;column:current_process;comment:当前工序" json:"current_process"`
	TargetLocation    string     `gorm:"size:120;index;column:target_location;comment:目标库位" json:"target_location"`
	Status            string     `gorm:"size:30;not null;default:'pending';index;column:status;comment:状态" json:"status"`
	OutboundDate      *time.Time `gorm:"index;column:outbound_date;comment:出库日期" json:"outbound_date"`
	Quantity          float64    `gorm:"type:decimal(18,4);not null;default:0;column:quantity;comment:出库数量" json:"quantity"`
	OperatorName      string     `gorm:"size:80;column:operator_name;comment:操作人" json:"operator_name"`
	Remark            string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (WipOutbound) TableName() string {
	return "wip_outbounds"
}

type WipStocktake struct {
	BaseModel
	ID               uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	StocktakeNo      string     `gorm:"size:60;not null;uniqueIndex;column:stocktake_no;comment:盘点单号" json:"stocktake_no"`
	AdjustNo         string     `gorm:"size:60;index;column:adjust_no;comment:调整单号" json:"adjust_no"`
	BatchNo          string     `gorm:"size:80;not null;index;column:batch_no;comment:批次号" json:"batch_no"`
	Specification    string     `gorm:"size:160;index;column:specification;comment:规格" json:"specification"`
	CurrentProcess   string     `gorm:"size:100;index;column:current_process;comment:当前工序" json:"current_process"`
	WorkshopLocation string     `gorm:"size:120;index;column:workshop_location;comment:工序库位" json:"workshop_location"`
	BookQuantity     float64    `gorm:"type:decimal(18,4);not null;default:0;column:book_quantity;comment:账面数量" json:"book_quantity"`
	ActualQuantity   float64    `gorm:"type:decimal(18,4);not null;default:0;column:actual_quantity;comment:实际数量" json:"actual_quantity"`
	DiffQuantity     float64    `gorm:"type:decimal(18,4);not null;default:0;column:diff_quantity;comment:差异数量" json:"diff_quantity"`
	StocktakeDate    *time.Time `gorm:"index;column:stocktake_date;comment:盘点日期" json:"stocktake_date"`
	OperatorName     string     `gorm:"size:80;column:operator_name;comment:操作人" json:"operator_name"`
	Remark           string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (WipStocktake) TableName() string {
	return "wip_stocktakes"
}

type WipTrace struct {
	BaseModel
	ID                uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	BatchNo           string     `gorm:"size:80;not null;index;column:batch_no;comment:批次号" json:"batch_no"`
	ProductionOrderNo string     `gorm:"size:80;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	DispatchNo        string     `gorm:"size:80;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	TraceType         string     `gorm:"size:40;not null;index;column:trace_type;comment:轨迹类型" json:"trace_type"`
	BizNo             string     `gorm:"size:60;index;column:biz_no;comment:业务单号" json:"biz_no"`
	FromProcess       string     `gorm:"size:100;index;column:from_process;comment:来源工序" json:"from_process"`
	ToProcess         string     `gorm:"size:100;index;column:to_process;comment:目标工序" json:"to_process"`
	FromLocation      string     `gorm:"size:120;column:from_location;comment:来源库位" json:"from_location"`
	ToLocation        string     `gorm:"size:120;column:to_location;comment:目标库位" json:"to_location"`
	Status            string     `gorm:"size:30;index;column:status;comment:状态" json:"status"`
	ChangeQty         float64    `gorm:"type:decimal(18,4);not null;default:0;column:change_qty;comment:数量变化" json:"change_qty"`
	BalanceQty        float64    `gorm:"type:decimal(18,4);not null;default:0;column:balance_qty;comment:结存数量" json:"balance_qty"`
	OperatorName      string     `gorm:"size:80;column:operator_name;comment:操作人" json:"operator_name"`
	OperateAt         *time.Time `gorm:"index;column:operate_at;comment:操作时间" json:"operate_at"`
	Remark            string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

func (WipTrace) TableName() string {
	return "wip_traces"
}
