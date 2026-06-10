package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	CreatedAt time.Time      `gorm:"autoCreateTime;column:created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;column:deleted_at"`
}

// ============================================
// 一、基础信息类（含系统字典）
// ============================================

// SystemDict 系统字典表
type SystemDict struct {
	BaseModel
	DictID    int    `gorm:"primaryKey;autoIncrement;column:dict_id;comment:字典ID" json:"dict_id"`
	DictType  string `gorm:"size:50;index;not null;column:dict_type;comment:字典类型" json:"dict_type"`
	DictCode  string `gorm:"size:50;not null;column:dict_code;comment:字典编码" json:"dict_code"`
	DictValue string `gorm:"size:100;not null;column:dict_value;comment:字典值" json:"dict_value"`
	SortOrder int    `gorm:"not null;default:0;column:sort_order;comment:排序号" json:"sort_order"`
	IsEnabled bool   `gorm:"not null;default:true;column:is_enabled;comment:是否启用" json:"is_enabled"`
}

// Customer 客户表
type Customer struct {
	BaseModel
	CustomerID    int    `gorm:"primaryKey;autoIncrement;column:customer_id;comment:客户ID" json:"customer_id"`
	CustomerName  string `gorm:"size:100;not null;column:customer_name;comment:客户名称" json:"customer_name"`
	CustomerCode  string `gorm:"size:50;uniqueIndex;column:customer_code;comment:客户编码" json:"customer_code"`
	ContactPerson string `gorm:"size:50;column:contact_person;comment:联系人" json:"contact_person"`
	ContactPhone  string `gorm:"size:20;column:contact_phone;comment:联系电话" json:"contact_phone"`
}

// Product 产品表
type Product struct {
	BaseModel
	ProductID          int      `gorm:"primaryKey;autoIncrement;column:product_id;comment:产品ID" json:"product_id"`
	ProductName        string   `gorm:"size:100;not null;column:product_name;comment:产品名称" json:"product_name"`
	ProductCode        string   `gorm:"size:50;uniqueIndex;column:product_code;comment:产品编码" json:"product_code"`
	Specification      string   `gorm:"size:100;column:specification;comment:规格" json:"specification"`
	ProductType        string   `gorm:"size:50;column:product_type;comment:产品类型" json:"product_type"`
	Unit               string   `gorm:"size:20;column:unit;comment:单位" json:"unit"`
	DefaultProcessID   *int     `gorm:"column:default_process_id;comment:默认工艺ID" json:"default_process_id"`
	DefaultProcess     *Process `gorm:"foreignKey:DefaultProcessID;references:ProcessID" json:"default_process,omitempty"`
	DefaultProcessCode string   `gorm:"size:50;column:default_process_code;comment:默认工艺编码" json:"default_process_code"`
	Remark             string   `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	IsEnabled          bool     `gorm:"not null;default:true;column:is_enabled;comment:是否启用" json:"is_enabled"`
}

// Team 班组表
type Team struct {
	BaseModel
	TeamID       int       `gorm:"primaryKey;autoIncrement;column:team_id;comment:班组ID" json:"team_id"`
	TeamName     string    `gorm:"size:50;uniqueIndex;not null;column:team_name;comment:班组名称" json:"team_name"`
	TeamLeaderID *int      `gorm:"column:team_leader_id;comment:班组长ID" json:"team_leader_id"`
	TeamLeader   *Employee `gorm:"foreignKey:TeamLeaderID;references:EmployeeID" json:"team_leader,omitempty"`
}

// Employee 员工表
type Employee struct {
	BaseModel
	EmployeeID   int    `gorm:"primaryKey;autoIncrement;column:employee_id;comment:员工ID" json:"employee_id"`
	EmployeeNo   string `gorm:"size:20;uniqueIndex;not null;column:employee_no;comment:工号" json:"employee_no"`
	EmployeeName string `gorm:"size:50;not null;column:employee_name;comment:员工姓名" json:"employee_name"`
	TeamID       *int   `gorm:"column:team_id;comment:班组ID" json:"team_id"`
	Team         *Team  `gorm:"foreignKey:TeamID;references:TeamID" json:"team,omitempty"`
	Position     string `gorm:"size:50;column:position;comment:职位" json:"position"`
}

// ============================================
// 二、生产管理类（4个表）
// ============================================

// Process 工艺表
type Process struct {
	BaseModel
	ProcessID   int                `gorm:"primaryKey;autoIncrement;column:process_id;comment:工艺ID" json:"process_id"`
	ProcessCode string             `gorm:"size:50;uniqueIndex;column:process_code;comment:工艺编码" json:"process_code"`
	ProcessName string             `gorm:"size:100;not null;column:process_name;comment:工艺名称" json:"process_name"`
	ProductType string             `gorm:"size:50;column:product_type;comment:适用产品类型" json:"product_type"`
	Parameters  []ProcessParameter `gorm:"foreignKey:ProcessID" json:"parameters,omitempty"`
}

// ProcessParameter 工艺参数表
type ProcessParameter struct {
	BaseModel
	ParamID     int     `gorm:"primaryKey;autoIncrement;column:param_id;comment:参数ID" json:"param_id"`
	ProcessID   int     `gorm:"not null;index;column:process_id;comment:工艺ID" json:"process_id"`
	ProcessStep string  `gorm:"size:50;not null;column:process_step;comment:工序" json:"process_step"`
	ParamName   string  `gorm:"size:100;not null;column:param_name;comment:参数名称" json:"param_name"`
	ParamValue  string  `gorm:"size:100;not null;column:param_value;comment:参数值" json:"param_value"`
	Process     Process `gorm:"foreignKey:ProcessID;references:ProcessID" json:"process,omitempty"`
}

// ProcessRoute 工艺路线表
type ProcessRoute struct {
	BaseModel
	RouteID     int    `gorm:"primaryKey;autoIncrement;column:route_id;comment:路线ID" json:"route_id"`
	ProcessCode string `gorm:"size:50;index;column:process_code;comment:工艺编码" json:"process_code"`
	Sequence    int    `gorm:"not null;column:sequence;comment:工序序号" json:"sequence"`
	StepName    string `gorm:"size:100;not null;column:step_name;comment:工序名称" json:"step_name"`
	StepGroup   string `gorm:"size:100;not null;column:step_group;comment:工序组" json:"step_group"`
}

type ProcessMaterialRule struct {
	BaseModel
	RuleID        int     `gorm:"primaryKey;autoIncrement;column:rule_id;comment:用料规则ID" json:"rule_id"`
	ProcessCode   string  `gorm:"size:50;index;column:process_code;comment:工艺编码" json:"process_code"`
	ProcessName   string  `gorm:"size:100;column:process_name;comment:工艺名称" json:"process_name"`
	StepName      string  `gorm:"size:100;index;column:step_name;comment:工序名称" json:"step_name"`
	MaterialID    uint    `gorm:"not null;index;column:material_id;comment:材料ID" json:"material_id"`
	MaterialCode  string  `gorm:"size:120;index;column:material_code;comment:材料编码" json:"material_code"`
	MaterialName  string  `gorm:"size:120;column:material_name;comment:材料名称" json:"material_name"`
	Specification string  `gorm:"size:120;column:specification;comment:规格型号" json:"specification"`
	Unit          string  `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	UnitUsage     float64 `gorm:"type:decimal(18,6);column:unit_usage;comment:单耗" json:"unit_usage"`
	Remark        string  `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	IsEnabled     bool    `gorm:"not null;default:true;column:is_enabled;comment:是否启用" json:"is_enabled"`
}

// ProcessTask 工序任务表
type ProcessTask struct {
	BaseModel
	TaskID              int        `gorm:"primaryKey;autoIncrement;column:task_id;comment:任务ID" json:"task_id"`
	ProductionOrderNo   string     `gorm:"size:50;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	ProcessCode         string     `gorm:"size:50;index;column:process_code;comment:工艺编码" json:"process_code"`
	Sequence            int        `gorm:"not null;column:sequence;comment:工序序号" json:"sequence"`
	StepName            string     `gorm:"size:100;not null;column:step_name;comment:工序名称" json:"step_name"`
	StepGroup           string     `gorm:"size:100;not null;column:step_group;comment:工序组" json:"step_group"`
	TargetQuantity      int        `gorm:"not null;default:0;column:target_quantity;comment:目标数量(大派工单)" json:"target_quantity"`
	GoodQuantity        int        `gorm:"not null;default:0;column:good_quantity;comment:合格数量" json:"good_quantity"`
	DefectQuantity      int        `gorm:"not null;default:0;column:defect_quantity;comment:不良数量" json:"defect_quantity"`
	ReportedQuantity    int        `gorm:"not null;default:0;column:reported_quantity;comment:累计报工数" json:"reported_quantity"`
	ProcessParams       string     `gorm:"type:text;column:process_params;comment:工艺参数JSON" json:"process_params"`
	TaskDate            time.Time  `gorm:"type:datetime;column:task_date;comment:任务日期" json:"task_date"`
	Shift               string     `gorm:"size:20;column:shift;comment:计划班次" json:"shift"`
	MachineName         string     `gorm:"size:50;column:machine_name;comment:计划机台" json:"machine_name"`
	DispatchStatus      string     `gorm:"size:20;not null;default:pending;column:dispatch_status;comment:派工状态" json:"dispatch_status"`
	PrintStatus         string     `gorm:"size:20;not null;default:unprinted;column:print_status;comment:打印状态" json:"print_status"`
	InboundStatus       string     `gorm:"size:20;not null;default:none;column:inbound_status;comment:入库状态" json:"inbound_status"`
	ReportStatus        string     `gorm:"size:20;not null;default:none;column:report_status;comment:报工状态" json:"report_status"`
	InboundQty          int        `gorm:"not null;default:0;column:inbound_qty;comment:已入库数量" json:"inbound_qty"`
	DispatchedQuantity  int        `gorm:"-" json:"dispatched_quantity"`
	DispatchNo          string     `gorm:"-" json:"dispatch_no"`
	OperatorName        string     `gorm:"-" json:"operator_name"`
	DispatchRecordCount int        `gorm:"-" json:"dispatch_record_count"`
	PrintedAt           *time.Time `gorm:"column:printed_at;comment:打印时间" json:"printed_at,omitempty"`
}

// DispatchRecord 小派工单表(执行单)
type DispatchRecord struct {
	BaseModel
	RecordID         int          `gorm:"primaryKey;autoIncrement;column:record_id;comment:执行单ID" json:"record_id"`
	TaskID           int          `gorm:"not null;index;column:task_id;comment:所属大派工单ID" json:"task_id"`
	ProcessTask      *ProcessTask `gorm:"foreignKey:TaskID;references:TaskID" json:"process_task,omitempty"`
	DispatchNo       string       `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:小派工单号" json:"dispatch_no"`
	DispatchQuantity int          `gorm:"not null;column:dispatch_quantity;comment:本次派发数量" json:"dispatch_quantity"`
	ReportedQuantity int          `gorm:"not null;default:0;column:reported_quantity;comment:已报工数量" json:"reported_quantity"`
	LineSideQty      int          `gorm:"not null;default:0;column:line_side_qty;comment:留线数量" json:"line_side_qty"`
	WipQty           int          `gorm:"not null;default:0;column:wip_qty;comment:半成品留车间数量" json:"wip_qty"`
	WipConsumedQty   int          `gorm:"not null;default:0;column:wip_consumed_qty;comment:半成品已续作数量" json:"wip_consumed_qty"`
	ScrappedQty      int          `gorm:"not null;default:0;column:scrapped_qty;comment:报废数量" json:"scrapped_qty"`
	ReturnedQty      int          `gorm:"not null;default:0;column:returned_qty;comment:回仓数量" json:"returned_qty"`
	GoodQuantity     int          `gorm:"not null;default:0;column:good_quantity;comment:合格数量" json:"good_quantity"`
	DefectQuantity   int          `gorm:"not null;default:0;column:defect_quantity;comment:不良数量" json:"defect_quantity"`
	DefectReason     string       `gorm:"size:255;column:defect_reason;comment:不良原因" json:"defect_reason"`
	MachineName      string       `gorm:"size:50;column:machine_name;comment:机台/设备" json:"machine_name"`
	OperatorName     string       `gorm:"size:50;column:operator_name;comment:操作工" json:"operator_name"`
	Shift            string       `gorm:"size:20;column:shift;comment:班次" json:"shift"`
	DispatchTime     *time.Time   `gorm:"column:dispatch_time;comment:派工时间" json:"dispatch_time"`
	Status           string       `gorm:"size:20;not null;default:pending;column:status;comment:状态(pending, partial_reported, reported)" json:"status"`
}

// DispatchRemainingAction 派工结余处理动作日志
type DispatchRemainingAction struct {
	BaseModel
	ActionID     int       `gorm:"primaryKey;autoIncrement;column:action_id;comment:动作ID" json:"action_id"`
	RecordID     int       `gorm:"not null;index;column:record_id;comment:小派工单ID" json:"record_id"`
	TaskID       int       `gorm:"not null;index;column:task_id;comment:任务ID" json:"task_id"`
	DispatchNo   string    `gorm:"size:50;index;column:dispatch_no;comment:小派工单号" json:"dispatch_no"`
	ActionType   string    `gorm:"size:30;not null;column:action_type;comment:动作类型" json:"action_type"`
	Quantity     int       `gorm:"not null;default:0;column:quantity;comment:数量" json:"quantity"`
	Remark       string    `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	OperatorName string    `gorm:"size:50;column:operator_name;comment:操作人" json:"operator_name"`
	ActionAt     time.Time `gorm:"not null;column:action_at;comment:操作时间" json:"action_at"`
}

// TaskLog 任务日志表

// WorkshopWipBalance stores the current workshop semi-finished balance.
type WorkshopWipBalance struct {
	BaseModel
	BalanceID            int       `gorm:"primaryKey;autoIncrement;column:balance_id" json:"balance_id"`
	ProductionOrderNo    string    `gorm:"size:50;index;column:production_order_no" json:"production_order_no"`
	ProductName          string    `gorm:"size:120;column:product_name" json:"product_name"`
	ProductSpec          string    `gorm:"size:120;column:product_spec" json:"product_spec"`
	ProcessCode          string    `gorm:"size:50;index;column:process_code" json:"process_code"`
	CompletedTaskID      int       `gorm:"index;column:completed_task_id" json:"completed_task_id"`
	CompletedSequence    int       `gorm:"index;column:completed_sequence" json:"completed_sequence"`
	CompletedProcess     string    `gorm:"size:100;column:completed_process" json:"completed_process"`
	NextTaskID           int       `gorm:"index;column:next_task_id" json:"next_task_id"`
	NextSequence         int       `gorm:"index;column:next_sequence" json:"next_sequence"`
	NextProcess          string    `gorm:"size:100;column:next_process" json:"next_process"`
	Quantity             int       `gorm:"not null;default:0;column:quantity" json:"quantity"`
	DispatchedQty        int       `gorm:"not null;default:0;column:dispatched_qty" json:"dispatched_qty"`
	LastSourceDispatchNo string    `gorm:"size:50;column:last_source_dispatch_no" json:"last_source_dispatch_no"`
	OperatorName         string    `gorm:"size:50;column:operator_name" json:"operator_name"`
	Status               string    `gorm:"size:20;not null;default:available;column:status" json:"status"`
	LastTransactionAt    time.Time `gorm:"column:last_transaction_at" json:"last_transaction_at"`
}

// WorkshopWipTransaction stores every in/out movement for workshop WIP.
type WorkshopWipTransaction struct {
	BaseModel
	TransactionID     int       `gorm:"primaryKey;autoIncrement;column:transaction_id" json:"transaction_id"`
	BalanceID         int       `gorm:"index;column:balance_id" json:"balance_id"`
	ProductionOrderNo string    `gorm:"size:50;index;column:production_order_no" json:"production_order_no"`
	ProcessCode       string    `gorm:"size:50;index;column:process_code" json:"process_code"`
	TaskID            int       `gorm:"index;column:task_id" json:"task_id"`
	DispatchNo        string    `gorm:"size:50;index;column:dispatch_no" json:"dispatch_no"`
	CompletedSequence int       `gorm:"index;column:completed_sequence" json:"completed_sequence"`
	CompletedProcess  string    `gorm:"size:100;column:completed_process" json:"completed_process"`
	NextTaskID        int       `gorm:"index;column:next_task_id" json:"next_task_id"`
	NextSequence      int       `gorm:"index;column:next_sequence" json:"next_sequence"`
	NextProcess       string    `gorm:"size:100;column:next_process" json:"next_process"`
	TransactionType   string    `gorm:"size:30;not null;column:transaction_type" json:"transaction_type"`
	Quantity          int       `gorm:"not null;default:0;column:quantity" json:"quantity"`
	BalanceAfter      int       `gorm:"not null;default:0;column:balance_after" json:"balance_after"`
	OperatorName      string    `gorm:"size:50;column:operator_name" json:"operator_name"`
	Remark            string    `gorm:"size:500;column:remark" json:"remark"`
	TransactionAt     time.Time `gorm:"not null;column:transaction_at" json:"transaction_at"`
}

type TaskLog struct {
	BaseModel
	LogID     int       `gorm:"primaryKey;autoIncrement;column:log_id;comment:日志ID" json:"log_id"`
	TaskID    int       `gorm:"not null;index;column:task_id;comment:任务ID" json:"task_id"`
	Timestamp time.Time `gorm:"not null;column:timestamp;comment:发生时间" json:"timestamp"`
	Content   string    `gorm:"size:255;not null;column:content;comment:日志内容" json:"content"`
	Type      string    `gorm:"size:50;column:type;comment:日志类型(如primary,success,danger)" json:"type"`
	Color     string    `gorm:"size:20;column:color;comment:自定义颜色" json:"color"`
	Operator  string    `gorm:"size:50;column:operator;comment:操作人" json:"operator"`
}

type TaskMaterialRequirement struct {
	BaseModel
	RequirementID     int     `gorm:"primaryKey;autoIncrement;column:requirement_id;comment:物料需求ID" json:"requirement_id"`
	TaskID            int     `gorm:"not null;index;column:task_id;comment:任务ID" json:"task_id"`
	ProductionOrderNo string  `gorm:"size:50;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	ProcessName       string  `gorm:"size:100;column:process_name;comment:工序" json:"process_name"`
	MaterialID        uint    `gorm:"not null;index;column:material_id;comment:材料ID" json:"material_id"`
	MaterialCode      string  `gorm:"size:120;index;column:material_code;comment:材料编码" json:"material_code"`
	MaterialName      string  `gorm:"size:120;column:material_name;comment:材料名称" json:"material_name"`
	Specification     string  `gorm:"size:120;column:specification;comment:规格型号" json:"specification"`
	Unit              string  `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	RequiredQty       float64 `gorm:"type:decimal(18,4);column:required_qty;comment:需求数量" json:"required_qty"`
	Remark            string  `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

type MaterialWaitRecord struct {
	BaseModel
	RecordID          int        `gorm:"primaryKey;autoIncrement;column:record_id;comment:待料记录ID" json:"record_id"`
	TaskID            int        `gorm:"not null;index;column:task_id;comment:任务ID" json:"task_id"`
	ProductionOrderNo string     `gorm:"size:50;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	ProcessName       string     `gorm:"size:100;column:process_name;comment:工序" json:"process_name"`
	Reason            string     `gorm:"size:500;column:reason;comment:待料原因" json:"reason"`
	MaterialInfo      string     `gorm:"size:500;column:material_info;comment:缺料信息" json:"material_info"`
	Status            string     `gorm:"size:20;not null;default:waiting;column:status;comment:状态(waiting,resolved)" json:"status"`
	WaitOperator      string     `gorm:"size:50;column:wait_operator;comment:转待料人" json:"wait_operator"`
	WaitAt            time.Time  `gorm:"not null;column:wait_at;comment:转待料时间" json:"wait_at"`
	ResolveOperator   string     `gorm:"size:50;column:resolve_operator;comment:恢复派工人" json:"resolve_operator"`
	ResolveAt         *time.Time `gorm:"column:resolve_at;comment:恢复派工时间" json:"resolve_at,omitempty"`
}

// WorkReport 报工记录表
type WorkReport struct {
	BaseModel
	ReportID         int     `gorm:"primaryKey;autoIncrement;column:report_id;comment:报工ID" json:"report_id"`
	DispatchID       int     `gorm:"not null;index;column:dispatch_id;comment:派工ID(对应TaskID)" json:"dispatch_id"`
	DispatchNo       string  `gorm:"size:50;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	ReportQty        int     `gorm:"not null;column:report_qty;comment:投入数量" json:"report_qty"`
	QualifiedQty     int     `gorm:"not null;column:qualified_qty;comment:合格数量" json:"qualified_qty"`
	DefectiveQty     int     `gorm:"not null;column:defective_qty;comment:不良合计" json:"defective_qty"`
	CrackQty         int     `gorm:"not null;default:0;column:crack_qty;comment:裂纹数量" json:"crack_qty"`
	ScratchQty       int     `gorm:"not null;default:0;column:scratch_qty;comment:划伤数量" json:"scratch_qty"`
	MissingCornerQty int     `gorm:"not null;default:0;column:missing_corner_qty;comment:缺角数量" json:"missing_corner_qty"`
	DirtyQty         int     `gorm:"not null;default:0;column:dirty_qty;comment:脏污数量" json:"dirty_qty"`
	OtherDefectQty   int     `gorm:"not null;default:0;column:other_defect_qty;comment:其他不良数量" json:"other_defect_qty"`
	ShortageQty      int     `gorm:"not null;default:0;column:shortage_qty;comment:少数" json:"shortage_qty"`
	StockInQty       int     `gorm:"not null;default:0;column:stock_in_qty;comment:入库数量" json:"stock_in_qty"`
	DefectiveReasons string  `gorm:"size:255;column:defective_reasons;comment:不良原因" json:"defective_reasons"`
	DefectDetails    string  `gorm:"size:500;column:defect_details;comment:不良明细" json:"defect_details"`
	OperatorName     string  `gorm:"size:50;column:operator_name;comment:操作人" json:"operator_name"`
	QualifiedRate    float64 `gorm:"type:decimal(5,2);column:qualified_rate;comment:合格率" json:"qualified_rate"`
	Remark           string  `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

type ProcessCatalog struct {
	BaseModel
	CatalogID   int    `gorm:"primaryKey;autoIncrement;column:catalog_id" json:"catalog_id"`
	ProcessCode string `gorm:"size:50;uniqueIndex;column:process_code" json:"process_code"`
	Remark      string `gorm:"size:200;column:remark" json:"remark"`
}

type ProcessParamTemplate struct {
	BaseModel
	TemplateID   int    `gorm:"primaryKey;autoIncrement;column:template_id" json:"template_id"`
	ProcessCode  string `gorm:"size:50;index;column:process_code" json:"process_code"`
	StepName     string `gorm:"size:100;index;column:step_name" json:"step_name"`
	ParamName    string `gorm:"size:100;column:param_name" json:"param_name"`
	ParamField   string `gorm:"size:100;column:param_field" json:"param_field"`
	ParamType    string `gorm:"size:20;column:param_type" json:"param_type"`
	ParamUnit    string `gorm:"size:20;column:param_unit" json:"param_unit"`
	IsRequired   bool   `gorm:"column:is_required" json:"is_required"`
	SortOrder    int    `gorm:"column:sort_order" json:"sort_order"`
	DefaultValue string `gorm:"size:200;column:default_value" json:"default_value"`
	Options      string `gorm:"type:text;column:options" json:"options"`
}

type ProcessParamValue struct {
	BaseModel
	ValueID     int    `gorm:"primaryKey;autoIncrement;column:value_id" json:"value_id"`
	ProcessCode string `gorm:"size:50;index;column:process_code" json:"process_code"`
	StepName    string `gorm:"size:100;index;column:step_name" json:"step_name"`
	ParamField  string `gorm:"size:100;index;column:param_field" json:"param_field"`
	ParamValue  string `gorm:"size:200;column:param_value" json:"param_value"`
	ParamUnit   string `gorm:"size:20;column:param_unit" json:"param_unit"`
}

// WorkOrder 工单表
type WorkOrder struct {
	BaseModel
	WorkOrderID     int                 `gorm:"primaryKey;autoIncrement;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrderNo     string              `gorm:"size:50;uniqueIndex;column:work_order_no;comment:工单号" json:"work_order_no"`
	OrderItemID     int                 `gorm:"not null;index;column:order_item_id;comment:订单项ID" json:"order_item_id"`
	OrderItem       *OrderItem          `gorm:"foreignKey:OrderItemID;references:ItemID" json:"order_item,omitempty"`
	ProcessID       int                 `gorm:"not null;column:process_id;comment:工艺ID" json:"process_id"`
	Process         *Process            `gorm:"foreignKey:ProcessID;references:ProcessID" json:"process,omitempty"`
	TeamID          *int                `gorm:"column:team_id;comment:班组ID" json:"team_id"`
	Team            *Team               `gorm:"foreignKey:TeamID;references:TeamID" json:"team,omitempty"`
	PlannedQuantity int                 `gorm:"not null;column:planned_quantity;comment:计划数量" json:"planned_quantity"`
	ActualQuantity  int                 `gorm:"not null;default:0;column:actual_quantity;comment:实际数量" json:"actual_quantity"`
	WorkStatus      string              `gorm:"size:20;not null;default:pending;column:work_status;comment:工单状态" json:"work_status"`
	Executions      []WorkOrderExec     `gorm:"foreignKey:WorkOrderID" json:"executions,omitempty"`
	Inspections     []QualityInspection `gorm:"foreignKey:WorkOrderID" json:"inspections,omitempty"`
	StockIns        []StockIn           `gorm:"foreignKey:WorkOrderID" json:"stock_ins,omitempty"`
}

// WorkOrderExec 工单执行记录表
type WorkOrderExec struct {
	BaseModel
	ExecID         int        `gorm:"primaryKey;autoIncrement;column:exec_id;comment:执行ID" json:"exec_id"`
	WorkOrderID    int        `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder      *WorkOrder `gorm:"foreignKey:WorkOrderID;references:WorkOrderID" json:"work_order,omitempty"`
	EmployeeID     int        `gorm:"not null;column:employee_id;comment:员工ID" json:"employee_id"`
	Employee       *Employee  `gorm:"foreignKey:EmployeeID;references:EmployeeID" json:"employee,omitempty"`
	ExecDate       time.Time  `gorm:"not null;column:exec_date;comment:执行日期" json:"exec_date"`
	ActualQuantity int        `gorm:"not null;column:actual_quantity;comment:实际数量" json:"actual_quantity"`
}

// Dispatch 派工单表
type Dispatch struct {
	BaseModel
	DispatchID   int        `gorm:"primaryKey;autoIncrement;column:dispatch_id;comment:派工ID" json:"dispatch_id"`
	DispatchNo   string     `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	WorkOrderID  int        `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder    *WorkOrder `gorm:"foreignKey:WorkOrderID;references:WorkOrderID" json:"work_order,omitempty"`
	TeamID       int        `gorm:"not null;index;column:team_id;comment:班组ID" json:"team_id"`
	Team         *Team      `gorm:"foreignKey:TeamID;references:TeamID" json:"team,omitempty"`
	OperatorID   int        `gorm:"not null;index;column:operator_id;comment:操作人员ID" json:"operator_id"`
	Operator     *Employee  `gorm:"foreignKey:OperatorID;references:EmployeeID" json:"operator,omitempty"`
	DispatchDate time.Time  `gorm:"not null;column:dispatch_date;comment:派工日期" json:"dispatch_date"`
	Quantity     int        `gorm:"not null;column:quantity;comment:派工数量" json:"quantity"`
	Remark       string     `gorm:"size:255;column:remark;comment:备注" json:"remark"`
}

// ============================================
// 三、质量管理类（4个表）
// ============================================

// QualityStandard 质量标准表
type QualityStandard struct {
	BaseModel
	StandardID          int      `gorm:"primaryKey;autoIncrement;column:standard_id;comment:标准ID" json:"standard_id"`
	ProductID           int      `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product             *Product `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	InspectionItem      string   `gorm:"size:100;not null;column:inspection_item;comment:检验项目" json:"inspection_item"`
	StandardRequirement string   `gorm:"size:255;not null;column:standard_requirement;comment:标准要求" json:"standard_requirement"`
}

// QualityInspection 质量检验表
type QualityInspection struct {
	BaseModel
	InspectionID int `gorm:"primaryKey;autoIncrement;column:inspection_id;comment:检验ID" json:"inspection_id"`

	InspectionEntryID  int                 `gorm:"index;column:inspection_entry_id;comment:inspection_entry_id" json:"inspection_entry_id"`
	WorkOrderID        int                 `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder          *WorkOrder          `gorm:"foreignKey:WorkOrderID;references:WorkOrderID" json:"work_order,omitempty"`
	InspectorID        int                 `gorm:"not null;column:inspector_id;comment:检验员ID" json:"inspector_id"`
	Inspector          *Employee           `gorm:"foreignKey:InspectorID;references:EmployeeID" json:"inspector,omitempty"`
	SampleQuantity     int                 `gorm:"not null;column:sample_quantity;comment:抽样数量" json:"sample_quantity"`
	QualifiedQuantity  int                 `gorm:"not null;column:qualified_quantity;comment:合格数量" json:"qualified_quantity"`
	InspectionResult   string              `gorm:"size:20;not null;column:inspection_result;comment:检验结果" json:"inspection_result"`
	InspectionDate     time.Time           `gorm:"autoCreateTime;column:inspection_date;comment:检验日期" json:"inspection_date"`
	Results            []QualityResult     `gorm:"foreignKey:InspectionID" json:"results,omitempty"`
	UnqualifiedHandles []UnqualifiedHandle `gorm:"foreignKey:InspectionID" json:"unqualified_handles,omitempty"`
}

// QualityResult 质量结果表
type QualityResult struct {
	BaseModel
	ResultID       int                `gorm:"primaryKey;autoIncrement;column:result_id;comment:结果ID" json:"result_id"`
	InspectionID   int                `gorm:"not null;index;column:inspection_id;comment:检验ID" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID;references:InspectionID" json:"inspection,omitempty"`
	InspectionItem string             `gorm:"size:100;not null;column:inspection_item;comment:检验项目" json:"inspection_item"`
	ActualResult   string             `gorm:"size:255;not null;column:actual_result;comment:实际结果" json:"actual_result"`
	IsQualified    int                `gorm:"tinyint(1);not null;default:1;column:is_qualified;comment:是否合格" json:"is_qualified"`
}

// UnqualifiedHandle 不合格处理表
type UnqualifiedHandle struct {
	BaseModel
	HandleID       int                `gorm:"primaryKey;autoIncrement;column:handle_id;comment:处理ID" json:"handle_id"`
	InspectionID   int                `gorm:"not null;index;column:inspection_id;comment:检验ID" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID;references:InspectionID" json:"inspection,omitempty"`
	HandleType     string             `gorm:"size:20;not null;column:handle_type;comment:处理类型" json:"handle_type"`
	HandleQuantity int                `gorm:"not null;column:handle_quantity;comment:处理数量" json:"handle_quantity"`
	HandlerID      int                `gorm:"not null;column:handler_id;comment:处理人ID" json:"handler_id"`
	Handler        *Employee          `gorm:"foreignKey:HandlerID;references:EmployeeID" json:"handler,omitempty"`
	HandleDate     time.Time          `gorm:"autoCreateTime;column:handle_date;comment:处理日期" json:"handle_date"`
}

// ============================================
// 四、订单与库存类（5个表）
// ============================================

// Order 订单表
type Order struct {
	BaseModel
	OrderID      int         `gorm:"primaryKey;autoIncrement;column:order_id;comment:订单ID" json:"order_id"`
	OrderNo      string      `gorm:"size:50;uniqueIndex;column:order_no;comment:订单号" json:"order_no"`
	CustomerID   int         `gorm:"not null;index;column:customer_id;comment:客户ID" json:"customer_id"`
	Customer     *Customer   `gorm:"foreignKey:CustomerID;references:CustomerID" json:"customer,omitempty"`
	OrderDate    time.Time   `gorm:"not null;column:order_date;comment:订单日期" json:"order_date"`
	DeliveryDate time.Time   `gorm:"not null;column:delivery_date;comment:交付日期" json:"delivery_date"`
	OrderStatus  string      `gorm:"size:20;not null;default:pending;column:order_status;comment:订单状态" json:"order_status"`
	Items        []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// OrderItem 订单明细表
type OrderItem struct {
	BaseModel
	ItemID            int         `gorm:"primaryKey;autoIncrement;column:item_id;comment:明细ID" json:"item_id"`
	OrderID           int         `gorm:"not null;index;column:order_id;comment:订单ID" json:"order_id"`
	Order             *Order      `gorm:"foreignKey:OrderID;references:OrderID" json:"order,omitempty"`
	ProductID         int         `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product           *Product    `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	Quantity          int         `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	DeliveredQuantity int         `gorm:"not null;default:0;column:delivered_quantity;comment:已交付数量" json:"delivered_quantity"`
	UnitPrice         float64     `gorm:"type:decimal(18,2);not null;column:unit_price;comment:单价" json:"unit_price"`
	WorkOrders        []WorkOrder `gorm:"foreignKey:OrderItemID" json:"work_orders,omitempty"`
	StockOuts         []StockOut  `gorm:"foreignKey:OrderItemID" json:"stock_outs,omitempty"`
}

// Inventory 库存表
type Inventory struct {
	BaseModel
	InventoryID       int      `gorm:"primaryKey;autoIncrement;column:inventory_id;comment:库存ID" json:"inventory_id"`
	ProductID         int      `gorm:"uniqueIndex;not null;column:product_id;comment:产品ID" json:"product_id"`
	Product           *Product `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	CurrentQuantity   int      `gorm:"not null;default:0;column:current_quantity;comment:当前库存" json:"current_quantity"`
	LockedQuantity    int      `gorm:"not null;default:0;column:locked_quantity;comment:锁定数量" json:"locked_quantity"`
	AvailableQuantity int      `gorm:"not null;default:0;column:available_quantity;comment:可用数量" json:"available_quantity"`
}

// StockIn 入库表
type StockIn struct {
	BaseModel
	StockInID   int        `gorm:"primaryKey;autoIncrement;column:stock_in_id;comment:入库ID" json:"stock_in_id"`
	StockInNo   string     `gorm:"size:50;uniqueIndex;column:stock_in_no;comment:入库单号" json:"stock_in_no"`
	WorkOrderID int        `gorm:"not null;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder   *WorkOrder `gorm:"foreignKey:WorkOrderID;references:WorkOrderID" json:"work_order,omitempty"`
	ProductID   int        `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product     *Product   `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	Quantity    int        `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	StockInDate time.Time  `gorm:"not null;column:stock_in_date;comment:入库日期" json:"stock_in_date"`
}

// StockOut 出库表
type StockOut struct {
	BaseModel
	StockOutID            int        `gorm:"primaryKey;autoIncrement;column:stock_out_id;comment:出库ID" json:"stock_out_id"`
	StockOutNo            string     `gorm:"size:50;uniqueIndex;column:stock_out_no;comment:出库单号" json:"stock_out_no"`
	WorkOrderID           *int       `gorm:"index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrderNo           string     `gorm:"size:50;index;column:work_order_no;comment:工单号" json:"work_order_no"`
	OrderItemID           int        `gorm:"not null;column:order_item_id;comment:订单项ID" json:"order_item_id"`
	OrderItem             *OrderItem `gorm:"foreignKey:OrderItemID;references:ItemID" json:"order_item,omitempty"`
	ProductID             int        `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product               *Product   `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	CustomerPurchaseOrder string     `gorm:"size:100;column:customer_purchase_order;comment:客户采购订单" json:"customer_purchase_order"`
	CustomerMaterialCode  string     `gorm:"size:100;column:customer_material_code;comment:客户物料编码" json:"customer_material_code"`
	Unit                  string     `gorm:"size:20;column:unit;comment:单位" json:"unit"`
	Quantity              int        `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	Remark                string     `gorm:"size:255;column:remark;comment:备注" json:"remark"`
	StockOutDate          time.Time  `gorm:"not null;column:stock_out_date;comment:出库日期" json:"stock_out_date"`
}

// ============================================
// 五、权限控制类（4个表）
// ============================================

// Role 角色表
type Role struct {
	BaseModel
	RoleID      int          `gorm:"primaryKey;autoIncrement;column:role_id;comment:角色ID" json:"role_id"`
	RoleName    string       `gorm:"size:50;uniqueIndex;not null;column:role_name;comment:角色名称" json:"role_name"`
	Description string       `gorm:"size:255;column:description;comment:描述" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:RoleID;joinReferences:PermissionID" json:"permissions,omitempty"`
	UserRoles   []UserRole   `gorm:"foreignKey:RoleID" json:"user_roles,omitempty"`
}

// Permission 权限表
type Permission struct {
	BaseModel
	PermissionID   int    `gorm:"primaryKey;autoIncrement;column:permission_id;comment:权限ID" json:"permission_id"`
	PermissionName string `gorm:"size:100;not null;column:permission_name;comment:权限名称" json:"permission_name"`
	PermissionCode string `gorm:"size:100;uniqueIndex;column:permission_code;comment:权限编码" json:"permission_code"`
	Description    string `gorm:"size:255;column:description;comment:描述" json:"description"`
	Roles          []Role `gorm:"many2many:role_permissions;joinForeignKey:PermissionID;joinReferences:RoleID" json:"roles,omitempty"`
}

// RolePermission 角色权限关联表
type RolePermission struct {
	BaseModel
	PermissionID int         `gorm:"primaryKey;column:permission_id;comment:权限ID" json:"permission_id"`
	RoleID       int         `gorm:"primaryKey;column:role_id;comment:角色ID" json:"role_id"`
	Role         *Role       `gorm:"foreignKey:RoleID;references:RoleID" json:"role,omitempty"`
	Permission   *Permission `gorm:"foreignKey:PermissionID;references:PermissionID" json:"permission,omitempty"`
}

// UserRole 用户角色关联表
type UserRole struct {
	BaseModel
	ID         int       `gorm:"primaryKey;autoIncrement;column:id;comment:ID" json:"id"`
	EmployeeID int       `gorm:"not null;index;column:employee_id;comment:员工ID" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID;references:EmployeeID" json:"employee,omitempty"`
	RoleID     int       `gorm:"not null;index;column:role_id;comment:角色ID" json:"role_id"`
	Role       *Role     `gorm:"foreignKey:RoleID;references:RoleID" json:"role,omitempty"`
}

// ============================================
// 六、用户模型（用于登录验证）
// ============================================

// User 用户表
type User struct {
	BaseModel
	ID       uint   `gorm:"primaryKey;autoIncrement;column:id;comment:用户ID" json:"id"`
	Username string `gorm:"unique;size:50;not null;column:username;comment:用户名" json:"username"`
	Password string `gorm:"size:255;not null;column:password;comment:密码" json:"-"`
	Email    string `gorm:"size:100;column:email;comment:邮箱" json:"email"`
	Phone    string `gorm:"size:20;column:phone;comment:手机号" json:"phone"`
	RoleID   uint   `gorm:"not null;default:1;column:role_id;comment:角色ID" json:"role_id"`
	Role     Role   `gorm:"foreignKey:RoleID;references:RoleID" json:"role,omitempty"`
	TeamID   *int   `gorm:"column:team_id;comment:班组ID" json:"team_id"`
	Team     *Team  `gorm:"foreignKey:TeamID;references:TeamID" json:"team,omitempty"`
	Status   int    `gorm:"default:1;column:status;comment:状态" json:"status"`
}

// ============================================
// 七、采购管理类（2 个表）
// ============================================

// PurchaseRequest 采购申请表
type PurchaseRequest struct {
	BaseModel
	RequestID      int                   `gorm:"primaryKey;autoIncrement;column:request_id;comment:采购申请ID" json:"request_id"`
	RequestNo      string                `gorm:"size:50;uniqueIndex;column:request_no;comment:申请单号" json:"request_no"`
	PurchaseName   string                `gorm:"size:200;column:purchase_name;comment:采购名称" json:"purchase_name"`
	PurchaseDetail string                `gorm:"type:text;column:purchase_detail;comment:采购明细" json:"purchase_detail"`
	Department     string                `gorm:"size:100;not null;column:department;comment:申请部门" json:"department"`
	RequestDate    time.Time             `gorm:"not null;column:request_date;comment:申请日期" json:"request_date"`
	TotalItems     int                   `gorm:"not null;default:0;column:total_items;comment:总项数" json:"total_items"`
	RequestStatus  string                `gorm:"size:20;not null;default:pending;column:request_status;comment:申请状态" json:"request_status"`
	ApplicantID    int                   `gorm:"column:applicant_id;comment:申请人ID" json:"applicant_id"`
	Applicant      *User                 `gorm:"foreignKey:ApplicantID;references:ID" json:"applicant,omitempty"`
	Items          []PurchaseRequestItem `gorm:"foreignKey:RequestID" json:"items,omitempty"`
	Remark         string                `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

// PurchaseRequestItem 采购申请明细表
type PurchaseRequestItem struct {
	BaseModel
	ItemID        int              `gorm:"primaryKey;autoIncrement;column:item_id;comment:明细ID" json:"item_id"`
	RequestID     int              `gorm:"not null;index;column:request_id;comment:申请ID" json:"request_id"`
	Request       *PurchaseRequest `gorm:"foreignKey:RequestID;references:RequestID" json:"request,omitempty"`
	MaterialName  string           `gorm:"size:200;not null;column:material_name;comment:物料名称" json:"material_name"`
	Specification string           `gorm:"size:200;column:specification;comment:规格型号" json:"specification"`
	Quantity      int              `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	Unit          string           `gorm:"size:20;not null;column:unit;comment:单位" json:"unit"`
	DeliveryDate  *time.Time       `gorm:"column:delivery_date;comment:交付日期" json:"delivery_date,omitempty"`
	Usage         string           `gorm:"size:500;column:usage;comment:用途" json:"usage"`
}

// ============================================
// 八、生产订单与派工类（3 个表）
// ============================================

// ProductionOrder 生产订单表
type ProductionOrder struct {
	BaseModel
	OrderID            int               `gorm:"primaryKey;autoIncrement;column:order_id;comment:订单ID" json:"order_id"`
	OrderNo            string            `gorm:"size:50;uniqueIndex;column:order_no;comment:订单号" json:"order_no"`
	ProductionNo       string            `gorm:"size:50;uniqueIndex;column:production_no;comment:生产单号" json:"production_no"`
	EntryTime          time.Time         `gorm:"column:entry_time;index;autoCreateTime;comment:生产单录入时间" json:"entry_time"`
	StartDate          *time.Time        `gorm:"column:start_date;comment:开始日期" json:"start_date"`
	CustomerID         int               `gorm:"not null;index;column:customer_id;comment:客户ID" json:"customer_id"`
	CustomerName       string            `gorm:"size:100;column:customer_name;comment:客户名称快照" json:"customer_name"`
	CustomerOrderNo    string            `gorm:"size:100;column:customer_order_no;comment:客户单号" json:"customer_order_no"`
	CustomerMaterialNo string            `gorm:"size:100;column:customer_material_no;comment:客户物料号" json:"customer_material_no"`
	Customer           *Customer         `gorm:"foreignKey:CustomerID;references:CustomerID" json:"customer,omitempty"`
	ProductID          int               `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product            *Product          `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	ProductName        string            `gorm:"size:100;not null;column:product_name;comment:产品名称" json:"product_name"`
	Specification      string            `gorm:"size:100;column:specification;comment:规格" json:"specification"`
	QualityRequirement string            `gorm:"type:text;column:quality_requirement;comment:品质要求" json:"quality_requirement"`
	Quantity           int               `gorm:"not null;column:quantity;comment:交货数量" json:"quantity"`
	YieldRate          float64           `gorm:"type:decimal(8,2);column:yield_rate;comment:良率" json:"yield_rate"`
	PlanQuantity       int               `gorm:"not null;default:0;column:plan_quantity;comment:计划投产数量" json:"plan_quantity"`
	Price              float64           `gorm:"type:decimal(18,2);column:price;comment:单价" json:"price"`
	DeliveryDate       time.Time         `gorm:"not null;column:delivery_date;comment:销售承诺日期" json:"delivery_date"`
	ProductionPlanDate *time.Time        `gorm:"column:production_plan_date;comment:生产计划日期" json:"production_plan_date,omitempty"`
	BatchDates         []ProductionBatch `gorm:"foreignKey:OrderID" json:"batch_dates,omitempty"`
	ProductType        string            `gorm:"size:20;not null;column:product_type;comment:产品类型" json:"product_type"`
	ProcessID          int               `gorm:"column:process_id;comment:工艺目录ID" json:"process_id"`
	ProcessCatalog     *ProcessCatalog   `gorm:"foreignKey:ProcessID;references:CatalogID" json:"process_catalog,omitempty"`
	OrderStatus        string            `gorm:"size:20;not null;default:pending;column:order_status;comment:订单状态" json:"order_status"`
	CompletedQuantity  int               `gorm:"not null;default:0;column:completed_quantity;comment:已完成数量" json:"completed_quantity"`
	DispatchedQuantity int               `gorm:"-" json:"dispatched_quantity"`
	Remark             string            `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

// ProductionBatch 生产批次表
type ProductionBatch struct {
	BaseModel
	BatchID   int              `gorm:"primaryKey;autoIncrement;column:batch_id;comment:批次ID" json:"batch_id"`
	OrderID   int              `gorm:"not null;index;column:order_id;comment:订单ID" json:"order_id"`
	Order     *ProductionOrder `gorm:"foreignKey:OrderID;references:OrderID" json:"order,omitempty"`
	BatchNo   int              `gorm:"not null;column:batch_no;comment:批次号" json:"batch_no"`
	BatchDate time.Time        `gorm:"column:batch_date;comment:批次日期" json:"batch_date"`
	Quantity  int              `gorm:"not null;column:quantity;comment:批次数量" json:"quantity"`
}

// ProductionDispatch 生产派工表
type ProductionDispatch struct {
	BaseModel
	DispatchID     int              `gorm:"primaryKey;autoIncrement;column:dispatch_id;comment:派工ID" json:"dispatch_id"`
	DispatchNo     string           `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	OrderID        int              `gorm:"not null;index;column:order_id;comment:订单ID" json:"order_id"`
	Order          *ProductionOrder `gorm:"foreignKey:OrderID;references:OrderID" json:"order,omitempty"`
	TeamID         int              `gorm:"not null;index;column:team_id;comment:班组ID" json:"team_id"`
	Team           *Team            `gorm:"foreignKey:TeamID;references:TeamID" json:"team,omitempty"`
	OperatorID     int              `gorm:"not null;index;column:operator_id;comment:操作人员ID" json:"operator_id"`
	Operator       *Employee        `gorm:"foreignKey:OperatorID;references:EmployeeID" json:"operator,omitempty"`
	DispatchDate   time.Time        `gorm:"not null;column:dispatch_date;comment:派工日期" json:"dispatch_date"`
	Quantity       int              `gorm:"not null;column:quantity;comment:派工数量" json:"quantity"`
	DispatchStatus string           `gorm:"size:20;not null;default:pending;column:dispatch_status;comment:派工状态" json:"dispatch_status"`
	Remark         string           `gorm:"size:255;column:remark;comment:备注" json:"remark"`
}

// ProcessScheduleMachine 生产排程机台配置表
type ProcessScheduleMachine struct {
	BaseModel
	ConfigID          int    `gorm:"primaryKey;autoIncrement;column:config_id;comment:配置ID" json:"config_id"`
	ProductionOrderNo string `gorm:"size:50;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	Sequence          int    `gorm:"column:sequence;comment:工序序号" json:"sequence"`
	MachineName       string `gorm:"size:100;column:machine_name;comment:机台名称" json:"machine_name"`
	SortOrder         int    `gorm:"column:sort_order;comment:排序" json:"sort_order"`
}

// ============================================
// 九、产品出入库管理类（1 个表）
// ============================================

// ProductStockIn 产品入库表
type ProductStockIn struct {
	BaseModel
	StockInID int `gorm:"primaryKey;autoIncrement;column:stock_in_id;comment:入库ID" json:"stock_in_id"`

	InspectionID      int       `gorm:"index;column:inspection_id;comment:inspection_id" json:"inspection_id"`
	StockInDate       time.Time `gorm:"not null;column:stock_in_date;comment:入库日期" json:"stock_in_date"`
	StockInNo         string    `gorm:"size:50;uniqueIndex;column:stock_in_no;comment:入库单号" json:"stock_in_no"`
	ProductionNo      string    `gorm:"size:50;index;column:production_no;comment:生产单号" json:"production_no"`
	PurchaseOrderNo   string    `gorm:"size:50;index;column:purchase_order_no;comment:采购单号" json:"purchase_order_no"`
	CustomerCode      string    `gorm:"size:50;index;column:customer_code;comment:客户编码" json:"customer_code"`
	ProductID         int       `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	Product           *Product  `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	ProductCode       string    `gorm:"size:50;column:product_code;comment:产品编码" json:"product_code"`
	MaterialName      string    `gorm:"size:200;not null;column:material_name;comment:物料名称" json:"material_name"`
	ProductType       string    `gorm:"size:20;column:product_type;comment:产品类型" json:"product_type"`
	Specification     string    `gorm:"size:100;column:specification;comment:规格" json:"specification"`
	Unit              string    `gorm:"size:20;not null;column:unit;comment:单位" json:"unit"`
	StockInQuantity   int       `gorm:"not null;column:stock_in_quantity;comment:入库数量" json:"stock_in_quantity"`
	TotalQuantity     int       `gorm:"not null;default:0;column:total_quantity;comment:累计入库数量" json:"total_quantity"`
	WarehouseLocation string    `gorm:"size:50;column:warehouse_location;comment:仓库位置" json:"warehouse_location"`
	Remark            string    `gorm:"size:500;column:remark;comment:说明" json:"remark"`
	OperatorID        int       `gorm:"column:operator_id;comment:操作员ID" json:"operator_id"`
	OperatorName      string    `gorm:"size:100;column:operator_name;comment:操作员名称快照" json:"operator_name"`
	Operator          *Employee `gorm:"foreignKey:OperatorID;references:EmployeeID" json:"operator,omitempty"`
	MinStock          int       `gorm:"not null;default:0;column:min_stock;comment:最低库存" json:"min_stock"`
	Price             float64   `gorm:"type:decimal(18,2);column:price;comment:单价" json:"price"`
}

// ============================================
// 十、产品出库管理类（2 个表）
// ============================================

// ProductStockOut 产品出库表
type ProductStockOut struct {
	BaseModel
	StockOutID      int             `gorm:"primaryKey;autoIncrement;column:stock_out_id;comment:出库ID" json:"stock_out_id"`
	StockOutNo      string          `gorm:"size:50;uniqueIndex;column:stock_out_no;comment:出库单号" json:"stock_out_no"`
	StockInID       int             `gorm:"not null;index;column:stock_in_id;comment:入库ID" json:"stock_in_id"`
	StockIn         *ProductStockIn `gorm:"foreignKey:StockInID;references:StockInID" json:"stock_in,omitempty"`
	ProductionNo    string          `gorm:"size:50;index;column:production_no;comment:生产单号" json:"production_no"`
	StockInNo       string          `gorm:"size:50;column:stock_in_no;comment:入库单号" json:"stock_in_no"`
	PurchaseOrderNo string          `gorm:"size:50;column:purchase_order_no;comment:采购单号" json:"purchase_order_no"`
	CustomerCode    string          `gorm:"size:50;column:customer_code;comment:客户物料编码" json:"customer_code"`
	ProductID       int             `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	Product         *Product        `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	ProductCode     string          `gorm:"size:50;column:product_code;comment:产品编码" json:"product_code"`
	MaterialCode    string          `gorm:"size:50;column:material_code;comment:公司物料编码" json:"material_code"`
	MaterialName    string          `gorm:"size:200;not null;column:material_name;comment:物料名称" json:"material_name"`
	ProductType     string          `gorm:"size:20;column:product_type;comment:产品类型" json:"product_type"`
	Specification   string          `gorm:"size:100;column:specification;comment:规格" json:"specification"`
	Unit            string          `gorm:"size:20;column:unit;comment:单位" json:"unit"`
	StockQuantity   int             `gorm:"not null;default:0;column:stock_quantity;comment:库存数量" json:"stock_quantity"`
	OutQuantity     int             `gorm:"not null;column:out_quantity;comment:出库数量" json:"out_quantity"`
	Customer        string          `gorm:"size:100;column:customer;comment:客户" json:"customer"`
	Price           float64         `gorm:"type:decimal(18,2);column:price;comment:价格" json:"price"`
	RecipientID     int             `gorm:"column:recipient_id;comment:接收人ID" json:"recipient_id"`
	Recipient       *Employee       `gorm:"foreignKey:RecipientID;references:EmployeeID" json:"recipient,omitempty"`
	OutPersonID     int             `gorm:"column:out_person_id;comment:出库人ID" json:"out_person_id"`
	OutPerson       *Employee       `gorm:"foreignKey:OutPersonID;references:EmployeeID" json:"out_person,omitempty"`
	OutDate         time.Time       `gorm:"not null;column:out_date;comment:出库日期" json:"out_date"`
	OutStatus       string          `gorm:"size:20;not null;default:pending;column:out_status;comment:出库状态" json:"out_status"`
	ApproverID      int             `gorm:"column:approver_id;comment:审批人ID" json:"approver_id"`
	Approver        *Employee       `gorm:"foreignKey:ApproverID;references:EmployeeID" json:"approver,omitempty"`
	ApproveTime     *time.Time      `gorm:"column:approve_time;comment:审批时间" json:"approve_time"`
	Remark          string          `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

// ProductStockReturn 产品退库表
type ProductStockReturn struct {
	BaseModel
	ReturnID       int              `gorm:"primaryKey;autoIncrement;column:return_id;comment:退库ID" json:"return_id"`
	StockOutID     int              `gorm:"not null;index;column:stock_out_id;comment:出库ID" json:"stock_out_id"`
	StockOut       *ProductStockOut `gorm:"foreignKey:StockOutID;references:StockOutID" json:"stock_out,omitempty"`
	ReturnQuantity int              `gorm:"not null;column:return_quantity;comment:退库数量" json:"return_quantity"`
	ReturnPersonID int              `gorm:"column:return_person_id;comment:退库人ID" json:"return_person_id"`
	ReturnPerson   *Employee        `gorm:"foreignKey:ReturnPersonID;references:EmployeeID" json:"return_person,omitempty"`
	ReturnDate     time.Time        `gorm:"not null;column:return_date;comment:退库日期" json:"return_date"`
	Remark         string           `gorm:"size:500;column:remark;comment:备注" json:"remark"`
}

// ============================================
// 十一、合同评审类（1 个表）
// ============================================

// ContractReview 合同评审表
type ContractReview struct {
	BaseModel
	ReviewID              int        `gorm:"primaryKey;autoIncrement;column:review_id;comment:评审ID" json:"review_id"`
	ReviewNo              string     `gorm:"size:50;uniqueIndex;column:review_no;comment:评审单号" json:"review_no"`
	ReviewStatus          string     `gorm:"size:30;index;default:draft;column:review_status;comment:评审状态" json:"review_status"`
	ReviewDate            *time.Time `gorm:"column:review_date;comment:评审日期" json:"review_date"`
	CreatedBy             string     `gorm:"size:100;column:created_by;comment:创建人" json:"created_by"`
	CreatedDept           string     `gorm:"size:100;column:created_dept;comment:创建部门" json:"created_dept"`
	SourceType            string     `gorm:"size:50;column:source_type;comment:来源类型" json:"source_type"`
	PurchaseOrderNo       string     `gorm:"size:100;index;column:purchase_order_no;comment:客户采购单号" json:"purchase_order_no"`
	CustomerName          string     `gorm:"size:100;index;column:customer_name;comment:客户名称/代码" json:"customer_name"`
	CustomerContact       string     `gorm:"size:100;column:customer_contact;comment:客户联系人" json:"customer_contact"`
	CustomerPhone         string     `gorm:"size:50;column:customer_phone;comment:客户电话" json:"customer_phone"`
	CustomerOrderDate     *time.Time `gorm:"column:customer_order_date;comment:客户订单日期" json:"customer_order_date"`
	Remark                string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	ProcessCode           string     `gorm:"size:100;column:process_code;comment:工艺编码" json:"process_code"`
	Quantity              int        `gorm:"column:quantity;comment:数量" json:"quantity"`
	Unit                  string     `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	CustomerMaterialNo    string     `gorm:"size:100;column:customer_material_no;comment:客户物料号" json:"customer_material_no"`
	ProductID             int        `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	Product               *Product   `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	ProductCode           string     `gorm:"size:50;column:product_code;comment:产品编码" json:"product_code"`
	ProductName           string     `gorm:"size:100;column:product_name;comment:产品名称" json:"product_name"`
	ProductSpec           string     `gorm:"size:255;column:product_spec;comment:产品规格" json:"product_spec"`
	ProductDesc           string     `gorm:"type:text;column:product_desc;comment:详细描述" json:"product_desc"`
	PackageRequirement    string     `gorm:"type:text;column:package_requirement;comment:包装要求" json:"package_requirement"`
	ProductionConclusion  string     `gorm:"size:30;column:production_conclusion;comment:生产结论" json:"production_conclusion"`
	ProductionConfirmUser string     `gorm:"size:100;column:production_confirm_user;comment:生产确认人" json:"production_confirm_user"`
	ProductionConfirmTime *time.Time `gorm:"column:production_confirm_time;comment:生产确认时间" json:"production_confirm_time"`
	ProductionComment     string     `gorm:"type:text;column:production_comment;comment:生产意见" json:"production_comment"`
	CapacitySatisfied     string     `gorm:"size:20;column:capacity_satisfied;comment:产能是否满足" json:"capacity_satisfied"`
	DeliverySatisfied     string     `gorm:"size:20;column:delivery_satisfied;comment:交期是否满足" json:"delivery_satisfied"`
	MaterialReadyStatus   string     `gorm:"size:30;column:material_ready_status;comment:物料齐套状态" json:"material_ready_status"`
	ProductionRiskLevel   string     `gorm:"size:20;column:production_risk_level;comment:生产风险等级" json:"production_risk_level"`
	ProductionRiskDesc    string     `gorm:"type:text;column:production_risk_desc;comment:生产风险说明" json:"production_risk_desc"`
	ReceiveDate           *time.Time `gorm:"column:receive_date;comment:接单时间" json:"receive_date"`
	SignBackDate          *time.Time `gorm:"column:sign_back_date;comment:回签时间" json:"sign_back_date"`
	StockStatus           string     `gorm:"size:20;column:stock_status;comment:库存状态" json:"stock_status"`
	RepurchaseDate        *time.Time `gorm:"column:repurchase_date;comment:重新采购时间" json:"repurchase_date"`
	TechConclusion        string     `gorm:"size:30;column:tech_conclusion;comment:技术结论" json:"tech_conclusion"`
	TechRequirement       string     `gorm:"type:text;column:tech_requirement;comment:工艺要求" json:"tech_requirement"`
	TechConfirmUser       string     `gorm:"size:100;column:tech_confirm_user;comment:技术确认人" json:"tech_confirm_user"`
	TechConfirmDate       *time.Time `gorm:"column:tech_confirm_date;comment:技术确认日期" json:"tech_confirm_date"`
	TechConfirmTime       *time.Time `gorm:"column:tech_confirm_time;comment:技术确认时间" json:"tech_confirm_time"`
	TechComment           string     `gorm:"type:text;column:tech_comment;comment:技术意见" json:"tech_comment"`
	ProcessMature         string     `gorm:"size:30;column:process_mature;comment:工艺是否成熟" json:"process_mature"`
	NeedSample            bool       `gorm:"not null;default:false;column:need_sample;comment:是否需要打样" json:"need_sample"`
	NeedSpecialEquipment  bool       `gorm:"not null;default:false;column:need_special_equipment;comment:是否需要特殊设备" json:"need_special_equipment"`
	TechRiskLevel         string     `gorm:"size:20;column:tech_risk_level;comment:技术风险等级" json:"tech_risk_level"`
	TechRiskDesc          string     `gorm:"type:text;column:tech_risk_desc;comment:技术风险说明" json:"tech_risk_desc"`
	QualityConclusion     string     `gorm:"size:30;column:quality_conclusion;comment:品质结论" json:"quality_conclusion"`
	QualityConfirmUser    string     `gorm:"size:100;column:quality_confirm_user;comment:品质确认人" json:"quality_confirm_user"`
	QualityConfirmDate    *time.Time `gorm:"column:quality_confirm_date;comment:品质确认日期" json:"quality_confirm_date"`
	QualityConfirmTime    *time.Time `gorm:"column:quality_confirm_time;comment:品质确认时间" json:"quality_confirm_time"`
	QualityComment        string     `gorm:"type:text;column:quality_comment;comment:品质意见" json:"quality_comment"`
	InspectionStandard    string     `gorm:"size:200;column:inspection_standard;comment:检验标准" json:"inspection_standard"`
	NeedInspectionReport  bool       `gorm:"not null;default:false;column:need_inspection_report;comment:是否需要检验报告" json:"need_inspection_report"`
	QualityRiskLevel      string     `gorm:"size:20;column:quality_risk_level;comment:品质风险等级" json:"quality_risk_level"`
	QualityRiskDesc       string     `gorm:"type:text;column:quality_risk_desc;comment:品质风险说明" json:"quality_risk_desc"`
	ApprovalStatus        string     `gorm:"size:30;index;default:pending;column:approval_status;comment:审批状态" json:"approval_status"`
	ApprovalUser          string     `gorm:"size:100;column:approval_user;comment:审批人" json:"approval_user"`
	ApprovalTime          *time.Time `gorm:"column:approval_time;comment:审批时间" json:"approval_time"`
	ApprovalComment       string     `gorm:"type:text;column:approval_comment;comment:审批意见" json:"approval_comment"`
	RejectReason          string     `gorm:"type:text;column:reject_reason;comment:驳回原因" json:"reject_reason"`
	IsApproved            bool       `gorm:"not null;default:false;column:is_approved;comment:总经理是否通过" json:"is_approved"`
	IssueStatus           string     `gorm:"size:30;index;default:not_issued;column:issue_status;comment:下达状态" json:"issue_status"`
	IsIssued              bool       `gorm:"not null;default:false;column:is_issued;comment:是否下达" json:"is_issued"`
	IssuedBy              string     `gorm:"size:100;column:issued_by;comment:下达人" json:"issued_by"`
	IssuedTime            *time.Time `gorm:"column:issued_time;comment:下达时间" json:"issued_time"`
	IssueRemark           string     `gorm:"type:text;column:issue_remark;comment:下达备注" json:"issue_remark"`
	ProductionOrderNo     string     `gorm:"size:100;column:production_order_no;comment:生产单号" json:"production_order_no"`
	QualityRequirement    string     `gorm:"type:text;column:quality_requirement;comment:品质要求" json:"quality_requirement"`
	OrderQuantity         int        `gorm:"column:order_quantity;comment:订单数量" json:"order_quantity"`
	Price                 float64    `gorm:"type:decimal(18,2);column:price;comment:单价" json:"price"`
	DeliveryDate          *time.Time `gorm:"column:delivery_date;comment:交期" json:"delivery_date"`
	Attachments           string     `gorm:"type:text;column:attachments;comment:附件JSON" json:"attachments"`
	OperationLogs         string     `gorm:"type:text;column:operation_logs;comment:操作日志JSON" json:"operation_logs"`
}

// ============================================
// 十五、客户价格管理类
// ============================================

// CustomerPriceSheet 客户价格表册
type CustomerPriceSheet struct {
	BaseModel
	SheetID    int             `gorm:"primaryKey;autoIncrement;column:sheet_id;comment:表册ID" json:"sheet_id"`
	CustomerID int             `gorm:"not null;index;column:customer_id;comment:客户ID" json:"customer_id"`
	Customer   *Customer       `gorm:"foreignKey:CustomerID;references:CustomerID" json:"customer,omitempty"`
	SheetName  string          `gorm:"size:100;not null;column:sheet_name;comment:表册名称" json:"sheet_name"`
	SheetCode  string          `gorm:"size:50;not null;index;column:sheet_code;comment:表册编码" json:"sheet_code"`
	Remark     string          `gorm:"size:255;column:remark;comment:备注" json:"remark"`
	IsDefault  bool            `gorm:"not null;default:false;column:is_default;comment:是否默认表册" json:"is_default"`
	PriceCount int             `gorm:"not null;default:0;column:price_count;comment:价格条数" json:"price_count"`
	Prices     []CustomerPrice `gorm:"foreignKey:SheetID;references:SheetID" json:"prices,omitempty"`
}

// CustomerPrice 客户价格表
type CustomerPrice struct {
	BaseModel
	PriceID       int                 `gorm:"primaryKey;autoIncrement;column:price_id;comment:价格ID" json:"price_id"`
	SheetID       int                 `gorm:"index;column:sheet_id;comment:表册ID" json:"sheet_id"`
	Sheet         *CustomerPriceSheet `gorm:"foreignKey:SheetID;references:SheetID" json:"sheet,omitempty"`
	CustomerID    int                 `gorm:"not null;index;column:customer_id;comment:客户ID" json:"customer_id"`
	Customer      *Customer           `gorm:"foreignKey:CustomerID;references:CustomerID" json:"customer,omitempty"`
	CustomerName  string              `gorm:"size:100;not null;column:customer_name;comment:客户名称" json:"customer_name"`
	CustomerCode  string              `gorm:"size:50;column:customer_code;comment:客户编码" json:"customer_code"`
	ProductID     int                 `gorm:"index;column:product_id;comment:产品ID" json:"product_id"`
	Product       *Product            `gorm:"foreignKey:ProductID;references:ProductID" json:"product,omitempty"`
	ProductCode   string              `gorm:"size:50;column:product_code;comment:产品编码" json:"product_code"`
	ProductName   string              `gorm:"size:100;not null;column:product_name;comment:产品名称" json:"product_name"`
	Specification string              `gorm:"size:100;column:specification;comment:规格型号" json:"specification"`
	UnitPrice     float64             `gorm:"type:decimal(18,2);not null;column:unit_price;comment:单价" json:"unit_price"`
	Remark        string              `gorm:"size:255;column:remark;comment:备注" json:"remark"`
}

// ============================================
// 十六、检验录入类（1 个表）
// ============================================

// InspectionEntry 检验录入表
type InspectionEntry struct {
	BaseModel
	InspectionID     int       `gorm:"primaryKey;autoIncrement;column:inspection_id;comment:检验ID" json:"inspection_id"`
	DispatchNo       string    `gorm:"size:100;index;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	OrderNo          string    `gorm:"size:100;column:order_no;comment:生产单号" json:"order_no"`
	ProductName      string    `gorm:"size:100;column:product_name;comment:产品名称" json:"product_name"`
	Specification    string    `gorm:"size:100;column:specification;comment:规格型号" json:"specification"`
	DispatchQuantity int       `gorm:"column:dispatch_quantity;comment:派工数量" json:"dispatch_quantity"`
	TeamName         string    `gorm:"size:100;column:team_name;comment:班组名称" json:"team_name"`
	OperatorName     string    `gorm:"size:100;column:operator_name;comment:操作人" json:"operator_name"`
	Result           string    `gorm:"size:30;column:result;comment:检验结果" json:"result"`
	QualifiedQty     int       `gorm:"column:qualified_qty;comment:合格数量" json:"qualified_qty"`
	UnqualifiedQty   int       `gorm:"column:unqualified_qty;comment:不合格数量" json:"unqualified_qty"`
	ProcessParams    string    `gorm:"type:text;column:process_params;comment:工艺参数" json:"process_params"`
	DefectReasons    string    `gorm:"size:500;column:defect_reasons;comment:不良项目" json:"defect_reasons"`
	Remark           string    `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	InspectionDate   time.Time `gorm:"not null;column:inspection_date;comment:检验日期" json:"inspection_date"`
}

// ============================================
// 十三、材料管理类（1 个表）
// ============================================

// MaterialRecord 材料记录表（覆盖入库/领用/库存/查询/报警字段）
type MaterialRecord struct {
	BaseModel
	RecordID         int        `gorm:"primaryKey;autoIncrement;column:record_id;comment:记录ID" json:"record_id"`
	RecordDate       *time.Time `gorm:"column:record_date;comment:记录日期" json:"record_date"`
	InboundDate      *time.Time `gorm:"column:inbound_date;comment:入库日期" json:"inbound_date"`
	InboundNo        string     `gorm:"size:100;index;column:inbound_no;comment:入库单号" json:"inbound_no"`
	RefOrderNo       string     `gorm:"size:100;column:ref_order_no;comment:引用单号" json:"ref_order_no"`
	MaterialCode     string     `gorm:"size:120;index;column:material_code;comment:物料编码" json:"material_code"`
	SupplierCode     string     `gorm:"size:80;column:supplier_code;comment:供应商编码" json:"supplier_code"`
	Manufacturer     string     `gorm:"size:120;index;column:manufacturer;comment:厂家" json:"manufacturer"`
	MaterialName     string     `gorm:"size:120;index;column:material_name;comment:材料名称" json:"material_name"`
	MaterialCategory string     `gorm:"size:60;column:material_category;comment:主辅材料分类" json:"material_category"`
	MaterialType     string     `gorm:"size:60;column:material_type;comment:材料类型" json:"material_type"`
	MaterialType1    string     `gorm:"size:60;column:material_type1;comment:材料类型1" json:"material_type1"`
	MaterialType2    string     `gorm:"size:120;column:material_type2;comment:材料类型2" json:"material_type2"`
	ProductType      string     `gorm:"size:80;column:product_type;comment:产品类型" json:"product_type"`
	ProductName      string     `gorm:"size:120;column:product_name;comment:产品名称" json:"product_name"`
	Specification    string     `gorm:"size:120;column:specification;comment:规格" json:"specification"`
	Unit             string     `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	Location         string     `gorm:"size:80;column:location;comment:仓库位置" json:"location"`
	SourceType       string     `gorm:"size:40;column:source_type;comment:自制外购外协" json:"source_type"`
	InboundQty       int        `gorm:"column:inbound_qty;comment:入库数量" json:"inbound_qty"`
	ReceivedQty      int        `gorm:"column:received_qty;comment:来料数量" json:"received_qty"`
	StockQty         int        `gorm:"column:stock_qty;comment:库存数量" json:"stock_qty"`
	MinStock         int        `gorm:"column:min_stock;comment:最低库存" json:"min_stock"`
	OutboundQty      int        `gorm:"column:outbound_qty;comment:领用数量" json:"outbound_qty"`
	ReturnQty        int        `gorm:"column:return_qty;comment:退库数量" json:"return_qty"`
	OrderedQty       int        `gorm:"column:ordered_qty;comment:已订购数量" json:"ordered_qty"`
	Price            float64    `gorm:"type:decimal(18,2);column:price;comment:单价" json:"price"`
	Description      string     `gorm:"size:500;column:description;comment:说明" json:"description"`
	Remark           string     `gorm:"size:500;column:remark;comment:备注" json:"remark"`
	Operator         string     `gorm:"size:120;column:operator;comment:操作人" json:"operator"`
	Receiver         string     `gorm:"size:120;column:receiver;comment:领用人" json:"receiver"`
	OutboundPerson   string     `gorm:"size:120;column:outbound_person;comment:领用人(查询页)" json:"outbound_person"`
	ReturnOperator   string     `gorm:"size:120;column:return_operator;comment:退库人" json:"return_operator"`
	OutboundDate     *time.Time `gorm:"column:outbound_date;comment:领用日期" json:"outbound_date"`
	ReturnDate       *time.Time `gorm:"column:return_date;comment:退库日期" json:"return_date"`
}

// ============================================
// 十四、销售对账类（1 个表）
// ============================================

// SalesStatementItem 销售对账明细表
type SalesStatementItem struct {
	BaseModel
	StatementID     int       `gorm:"primaryKey;autoIncrement;column:statement_id;comment:明细ID" json:"statement_id"`
	CustomerName    string    `gorm:"size:120;index;column:customer_name;comment:客户名称" json:"customer_name"`
	DeliveryNo      string    `gorm:"size:120;index;column:delivery_no;comment:送货单号" json:"delivery_no"`
	DeliveryDate    time.Time `gorm:"not null;index;column:delivery_date;comment:送货日期" json:"delivery_date"`
	PurchaseOrderNo string    `gorm:"size:120;index;column:purchase_order_no;comment:采购单号" json:"purchase_order_no"`
	ProductName     string    `gorm:"size:120;column:product_name;comment:产品名称" json:"product_name"`
	Specification   string    `gorm:"size:120;column:specification;comment:规格" json:"specification"`
	Unit            string    `gorm:"size:30;column:unit;comment:单位" json:"unit"`
	Quantity        int       `gorm:"column:quantity;comment:数量" json:"quantity"`
	Price           float64   `gorm:"type:decimal(18,2);column:price;comment:单价" json:"price"`
	Amount          float64   `gorm:"type:decimal(18,2);column:amount;comment:金额" json:"amount"`
}

// TaskMaterialProgress 任务物料进度表
type TaskMaterialProgress struct {
	BaseModel
	ProgressID        int       `gorm:"primaryKey;autoIncrement;column:progress_id;comment:材料处理进度ID" json:"progress_id"`
	TaskID            int       `gorm:"not null;index;column:task_id;comment:任务ID" json:"task_id"`
	ProductionOrderNo string    `gorm:"size:50;index;column:production_order_no;comment:生产单号" json:"production_order_no"`
	MaterialID        uint      `gorm:"not null;index;column:material_id;comment:材料ID" json:"material_id"`
	MaterialCode      string    `gorm:"size:120;index;column:material_code;comment:材料编码" json:"material_code"`
	MaterialName      string    `gorm:"size:120;column:material_name;comment:材料名称" json:"material_name"`
	RequiredQty       float64   `gorm:"type:decimal(18,4);column:required_qty;comment:任务需求数量" json:"required_qty"`
	ShortageQty       float64   `gorm:"type:decimal(18,4);column:shortage_qty;comment:当前缺口数量" json:"shortage_qty"`
	PickedQty         float64   `gorm:"type:decimal(18,4);column:picked_qty;comment:已领数量" json:"picked_qty"`
	ReturnedQty       float64   `gorm:"type:decimal(18,4);column:returned_qty;comment:已退回数量" json:"returned_qty"`
	LineSideQty       float64   `gorm:"type:decimal(18,4);column:line_side_qty;comment:留线数量" json:"line_side_qty"`
	ConsumedQty       float64   `gorm:"type:decimal(18,4);column:consumed_qty;comment:已消耗数量" json:"consumed_qty"`
	Status            string    `gorm:"size:20;not null;default:pending;column:status;comment:状态(pending,partial,done)" json:"status"`
	LastOutboundNo    string    `gorm:"size:50;column:last_outbound_no;comment:最近领料单号" json:"last_outbound_no"`
	LastHandledAt     time.Time `gorm:"column:last_handled_at;comment:最近处理时间" json:"last_handled_at"`
	OperatorName      string    `gorm:"size:50;column:operator_name;comment:处理人" json:"operator_name"`
}
