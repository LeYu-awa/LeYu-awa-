package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// ============================================
// 一、基础信息类（4个）
// ============================================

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
	ProductID        int      `gorm:"primaryKey;autoIncrement;column:product_id;comment:产品ID" json:"product_id"`
	ProductName      string   `gorm:"size:100;not null;column:product_name;comment:产品名称" json:"product_name"`
	ProductCode      string   `gorm:"size:50;uniqueIndex;column:product_code;comment:产品编码" json:"product_code"`
	Specification    string   `gorm:"size:100;column:specification;comment:规格" json:"specification"`
	ProductType      string   `gorm:"size:50;column:product_type;comment:产品类型" json:"product_type"`
	DefaultProcessID *int     `gorm:"column:default_process_id;comment:默认工艺流程ID" json:"default_process_id"`
	DefaultProcess   *Process `gorm:"foreignKey:DefaultProcessID" json:"default_process,omitempty"`
}

// Team 班组表
type Team struct {
	BaseModel
	TeamID       int       `gorm:"primaryKey;autoIncrement;column:team_id;comment:班组ID" json:"team_id"`
	TeamName     string    `gorm:"size:50;uniqueIndex;not null;column:team_name;comment:班组名称" json:"team_name"`
	TeamLeaderID *int      `gorm:"column:team_leader_id;comment:班组长ID" json:"team_leader_id"`
	TeamLeader   *Employee `gorm:"foreignKey:TeamLeaderID" json:"team_leader,omitempty"`
}

// Employee 员工表
type Employee struct {
	BaseModel
	EmployeeID   int    `gorm:"primaryKey;autoIncrement;column:employee_id;comment:员工ID" json:"employee_id"`
	EmployeeNo   string `gorm:"size:20;uniqueIndex;not null;column:employee_no;comment:工号" json:"employee_no"`
	EmployeeName string `gorm:"size:50;not null;column:employee_name;comment:员工姓名" json:"employee_name"`
	TeamID       *int   `gorm:"column:team_id;comment:班组ID" json:"team_id"`
	Team         *Team  `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Position     string `gorm:"size:50;column:position;comment:职位" json:"position"`
}

// ============================================
// 二、生产流程类（4个）
// ============================================

// Process 工艺流程表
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
	ProcessStep string  `gorm:"size:50;not null;column:process_step;comment:工序步骤" json:"process_step"`
	ParamName   string  `gorm:"size:100;not null;column:param_name;comment:参数名称" json:"param_name"`
	ParamValue  string  `gorm:"size:100;not null;column:param_value;comment:参数值" json:"param_value"`
	Process     Process `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
}

// WorkOrder 生产工单表
type WorkOrder struct {
	BaseModel
	WorkOrderID     int                 `gorm:"primaryKey;autoIncrement;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrderNo     string              `gorm:"size:50;uniqueIndex;column:work_order_no;comment:工单编号" json:"work_order_no"`
	OrderItemID     int                 `gorm:"not null;index;column:order_item_id;comment:订单项ID" json:"order_item_id"`
	OrderItem       *OrderItem          `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProcessID       int                 `gorm:"not null;column:process_id;comment:工艺ID" json:"process_id"`
	Process         *Process            `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	TeamID          *int                `gorm:"column:team_id;comment:班组ID" json:"team_id"`
	Team            *Team               `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	PlannedQuantity int                 `gorm:"not null;column:planned_quantity;comment:计划数量" json:"planned_quantity"`
	ActualQuantity  int                 `gorm:"not null;default:0;column:actual_quantity;comment:实际数量" json:"actual_quantity"`
	WorkStatus      string              `gorm:"size:20;not null;default:pending;column:work_status;comment:工单状态" json:"work_status"`
	Executions      []WorkOrderExec     `gorm:"foreignKey:WorkOrderID" json:"executions,omitempty"`
	Inspections     []QualityInspection `gorm:"foreignKey:WorkOrderID" json:"inspections,omitempty"`
	StockIns        []StockIn           `gorm:"foreignKey:WorkOrderID" json:"stock_ins,omitempty"`
}

// WorkOrderExec 生产执行记录表
type WorkOrderExec struct {
	BaseModel
	ExecID         int        `gorm:"primaryKey;autoIncrement;column:exec_id;comment:执行ID" json:"exec_id"`
	WorkOrderID    int        `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder      *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	EmployeeID     int        `gorm:"not null;column:employee_id;comment:员工ID" json:"employee_id"`
	Employee       *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	ExecDate       time.Time  `gorm:"not null;column:exec_date;comment:执行日期" json:"exec_date"`
	ActualQuantity int        `gorm:"not null;column:actual_quantity;comment:实际数量" json:"actual_quantity"`
}

// Dispatch 派工单表
type Dispatch struct {
	BaseModel
	DispatchID   int        `gorm:"primaryKey;autoIncrement;column:dispatch_id;comment:派工ID" json:"dispatch_id"`
	DispatchNo   string     `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:派工单号" json:"dispatch_no"`
	WorkOrderID  int        `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder    *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	TeamID       int        `gorm:"not null;index;column:team_id;comment:班组ID" json:"team_id"`
	Team         *Team      `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	OperatorID   int        `gorm:"not null;index;column:operator_id;comment:操作人员ID" json:"operator_id"`
	Operator     *Employee  `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
	DispatchDate time.Time  `gorm:"not null;column:dispatch_date;comment:派工日期" json:"dispatch_date"`
	Quantity     int        `gorm:"not null;column:quantity;comment:派工数量" json:"quantity"`
	Remark       string     `gorm:"size:255;column:remark;comment:备注" json:"remark"`
}

// ============================================
// 三、质量管理类（4个）
// ============================================

// QualityStandard 质量标准表
type QualityStandard struct {
	BaseModel
	StandardID          int      `gorm:"primaryKey;autoIncrement;column:standard_id;comment:标准ID" json:"standard_id"`
	ProductID           int      `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product             *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	InspectionItem      string   `gorm:"size:100;not null;column:inspection_item;comment:检验项目" json:"inspection_item"`
	StandardRequirement string   `gorm:"size:255;not null;column:standard_requirement;comment:标准要求" json:"standard_requirement"`
}

// QualityInspection 质量检验表
type QualityInspection struct {
	BaseModel
	InspectionID       int                 `gorm:"primaryKey;autoIncrement;column:inspection_id;comment:检验ID" json:"inspection_id"`
	WorkOrderID        int                 `gorm:"not null;index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrder          *WorkOrder          `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	InspectorID        int                 `gorm:"not null;column:inspector_id;comment:检验员ID" json:"inspector_id"`
	Inspector          *Employee           `gorm:"foreignKey:InspectorID" json:"inspector,omitempty"`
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
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	InspectionItem string             `gorm:"size:100;not null;column:inspection_item;comment:检验项目" json:"inspection_item"`
	ActualResult   string             `gorm:"size:255;not null;column:actual_result;comment:实际结果" json:"actual_result"`
	IsQualified    int                `gorm:"tinyint(1);not null;default:1;column:is_qualified;comment:是否合格" json:"is_qualified"`
}

// UnqualifiedHandle 不合格处理表
type UnqualifiedHandle struct {
	BaseModel
	HandleID       int                `gorm:"primaryKey;autoIncrement;column:handle_id;comment:处理ID" json:"handle_id"`
	InspectionID   int                `gorm:"not null;index;column:inspection_id;comment:检验ID" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	HandleType     string             `gorm:"size:20;not null;column:handle_type;comment:处理类型" json:"handle_type"`
	HandleQuantity int                `gorm:"not null;column:handle_quantity;comment:处理数量" json:"handle_quantity"`
	HandlerID      int                `gorm:"not null;column:handler_id;comment:处理人ID" json:"handler_id"`
	Handler        *Employee          `gorm:"foreignKey:HandlerID" json:"handler,omitempty"`
	HandleDate     time.Time          `gorm:"autoCreateTime;column:handle_date;comment:处理日期" json:"handle_date"`
}

// ============================================
// 四、库存与订单类（5个）
// ============================================

// Order 订单表
type Order struct {
	BaseModel
	OrderID      int         `gorm:"primaryKey;autoIncrement;column:order_id;comment:订单ID" json:"order_id"`
	OrderNo      string      `gorm:"size:50;uniqueIndex;column:order_no;comment:订单编号" json:"order_no"`
	CustomerID   int         `gorm:"not null;index;column:customer_id;comment:客户ID" json:"customer_id"`
	Customer     *Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	OrderDate    time.Time   `gorm:"not null;column:order_date;comment:订单日期" json:"order_date"`
	DeliveryDate time.Time   `gorm:"not null;column:delivery_date;comment:交货日期" json:"delivery_date"`
	OrderStatus  string      `gorm:"size:20;not null;default:pending;column:order_status;comment:订单状态" json:"order_status"`
	Items        []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// OrderItem 订单明细表
type OrderItem struct {
	BaseModel
	ItemID            int         `gorm:"primaryKey;autoIncrement;column:item_id;comment:明细ID" json:"item_id"`
	OrderID           int         `gorm:"not null;index;column:order_id;comment:订单ID" json:"order_id"`
	Order             *Order      `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	ProductID         int         `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product           *Product    `gorm:"foreignKey:ProductID" json:"product,omitempty"`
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
	Product           *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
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
	WorkOrder   *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	ProductID   int        `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product     *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity    int        `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	StockInDate time.Time  `gorm:"not null;column:stock_in_date;comment:入库日期" json:"stock_in_date"`
}

// StockOut 出库表
type StockOut struct {
	BaseModel
	StockOutID            int        `gorm:"primaryKey;autoIncrement;column:stock_out_id;comment:出库ID" json:"stock_out_id"`
	StockOutNo            string     `gorm:"size:50;uniqueIndex;column:stock_out_no;comment:出库单号" json:"stock_out_no"`
	WorkOrderID           *int       `gorm:"index;column:work_order_id;comment:工单ID" json:"work_order_id"`
	WorkOrderNo           string     `gorm:"size:50;index;column:work_order_no;comment:生产单号" json:"work_order_no"`
	OrderItemID           int        `gorm:"not null;column:order_item_id;comment:订单项ID" json:"order_item_id"`
	OrderItem             *OrderItem `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProductID             int        `gorm:"not null;index;column:product_id;comment:产品ID" json:"product_id"`
	Product               *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	CustomerPurchaseOrder string     `gorm:"size:100;column:customer_purchase_order;comment:客户采购单号" json:"customer_purchase_order"`
	CustomerMaterialCode  string     `gorm:"size:100;column:customer_material_code;comment:客户物料编码" json:"customer_material_code"`
	Unit                  string     `gorm:"size:20;column:unit;comment:单位" json:"unit"`
	Quantity              int        `gorm:"not null;column:quantity;comment:数量" json:"quantity"`
	Remark                string     `gorm:"size:255;column:remark;comment:备注" json:"remark"`
	StockOutDate          time.Time  `gorm:"not null;column:stock_out_date;comment:出库日期" json:"stock_out_date"`
}

// ============================================
// 五、权限控制类（4个）
// ============================================

// Role 角色表
type Role struct {
	BaseModel
	RoleID      int          `gorm:"primaryKey;autoIncrement;column:role_id;comment:角色ID" json:"role_id"`
	RoleName    string       `gorm:"size:50;uniqueIndex;not null;column:role_name;comment:角色名称" json:"role_name"`
	Description string       `gorm:"size:255;column:description;comment:描述" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	UserRoles   []UserRole   `gorm:"foreignKey:RoleID" json:"user_roles,omitempty"`
}

// Permission 权限表
type Permission struct {
	BaseModel
	PermissionID   int    `gorm:"primaryKey;autoIncrement;column:permission_id;comment:权限ID" json:"permission_id"`
	PermissionName string `gorm:"size:100;not null;column:permission_name;comment:权限名称" json:"permission_name"`
	PermissionCode string `gorm:"size:100;uniqueIndex;column:permission_code;comment:权限编码" json:"permission_code"`
	Description    string `gorm:"size:255;column:description;comment:描述" json:"description"`
	Roles          []Role `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
}

// RolePermission 角色权限关联表
type RolePermission struct {
	BaseModel
	ID           int         `gorm:"primaryKey;autoIncrement;column:id;comment:ID" json:"id"`
	RoleID       int         `gorm:"not null;index;column:role_id;comment:角色ID" json:"role_id"`
	Role         *Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	PermissionID int         `gorm:"not null;index;column:permission_id;comment:权限ID" json:"permission_id"`
	Permission   *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
}

// UserRole 用户角色关联表
type UserRole struct {
	BaseModel
	ID         int       `gorm:"primaryKey;autoIncrement;column:id;comment:ID" json:"id"`
	EmployeeID int       `gorm:"not null;index;column:employee_id;comment:员工ID" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	RoleID     int       `gorm:"not null;index;column:role_id;comment:角色ID" json:"role_id"`
	Role       *Role     `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// ============================================
// 用户模型（用于登录认证）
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
	Role     Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Status   int    `gorm:"default:1;column:status;comment:状态" json:"status"`
}
