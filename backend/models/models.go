package models

import (
	"time"

	"gorm.io/gorm"
)

// ============================================
// 一、基础信息类（4个）
// ============================================

type Customer struct {
	CustomerID    int       `gorm:"primaryKey;autoIncrement" json:"customer_id"`
	CustomerName  string    `gorm:"size:100;not null" json:"customer_name"`
	CustomerCode  string    `gorm:"size:50;uniqueIndex" json:"customer_code"`
	ContactPerson string    `gorm:"size:50" json:"contact_person"`
	ContactPhone  string    `gorm:"size:20" json:"contact_phone"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Product struct {
	ProductID        int       `gorm:"primaryKey;autoIncrement" json:"product_id"`
	ProductName      string    `gorm:"size:100;not null" json:"product_name"`
	ProductCode      string    `gorm:"size:50;uniqueIndex" json:"product_code"`
	Specification    string    `gorm:"size:100" json:"specification"`
	ProductType      string    `gorm:"size:50" json:"product_type"`
	DefaultProcessID *int      `json:"default_process_id"`
	DefaultProcess   *Process  `gorm:"foreignKey:DefaultProcessID" json:"default_process,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Team struct {
	TeamID       int       `gorm:"primaryKey;autoIncrement" json:"team_id"`
	TeamName     string    `gorm:"size:50;uniqueIndex;not null" json:"team_name"`
	TeamLeaderID *int      `json:"team_leader_id"`
	TeamLeader   *Employee `gorm:"foreignKey:TeamLeaderID" json:"team_leader,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Employee struct {
	EmployeeID   int       `gorm:"primaryKey;autoIncrement" json:"employee_id"`
	EmployeeNo   string    `gorm:"size:20;uniqueIndex;not null" json:"employee_no"`
	EmployeeName string    `gorm:"size:50;not null" json:"employee_name"`
	TeamID       *int      `json:"team_id"`
	Team         *Team     `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Position     string    `gorm:"size:50" json:"position"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ============================================
// 二、生产流程类（4个）
// ============================================

type Process struct {
	ProcessID   int                `gorm:"primaryKey;autoIncrement" json:"process_id"`
	ProcessCode string             `gorm:"size:50;uniqueIndex" json:"process_code"`
	ProcessName string             `gorm:"size:100;not null" json:"process_name"`
	ProductType string             `gorm:"size:50" json:"product_type"`
	Parameters  []ProcessParameter `gorm:"foreignKey:ProcessID" json:"parameters,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type ProcessParameter struct {
	ParamID     int       `gorm:"primaryKey;autoIncrement" json:"param_id"`
	ProcessID   int       `gorm:"not null;index" json:"process_id"`
	ProcessStep string    `gorm:"size:50;not null" json:"process_step"`
	ParamName   string    `gorm:"size:100;not null" json:"param_name"`
	ParamValue  string    `gorm:"size:100;not null" json:"param_value"`
	Process     Process   `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WorkOrder struct {
	WorkOrderID     int                 `gorm:"primaryKey;autoIncrement" json:"work_order_id"`
	WorkOrderNo     string              `gorm:"size:50;uniqueIndex" json:"work_order_no"`
	OrderItemID     int                 `gorm:"not null;index" json:"order_item_id"`
	OrderItem       *OrderItem          `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProcessID       int                 `gorm:"not null" json:"process_id"`
	Process         *Process            `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	TeamID          *int                `json:"team_id"`
	Team            *Team               `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	PlannedQuantity int                 `gorm:"not null" json:"planned_quantity"`
	ActualQuantity  int                 `gorm:"not null;default:0" json:"actual_quantity"`
	WorkStatus      string              `gorm:"size:20;not null;default:pending" json:"work_status"`
	Executions      []WorkOrderExec     `gorm:"foreignKey:WorkOrderID" json:"executions,omitempty"`
	Inspections     []QualityInspection `gorm:"foreignKey:WorkOrderID" json:"inspections,omitempty"`
	StockIns        []StockIn           `gorm:"foreignKey:WorkOrderID" json:"stock_ins,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type WorkOrderExec struct {
	ExecID         int        `gorm:"primaryKey;autoIncrement" json:"exec_id"`
	WorkOrderID    int        `gorm:"not null;index" json:"work_order_id"`
	WorkOrder      *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	EmployeeID     int        `gorm:"not null" json:"employee_id"`
	Employee       *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	ExecDate       time.Time  `gorm:"not null" json:"exec_date"`
	ActualQuantity int        `gorm:"not null" json:"actual_quantity"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ============================================
// 三、质量管理类（4个）
// ============================================

type QualityStandard struct {
	StandardID          int       `gorm:"primaryKey;autoIncrement" json:"standard_id"`
	ProductID           int       `gorm:"not null;index" json:"product_id"`
	Product             *Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	InspectionItem      string    `gorm:"size:100;not null" json:"inspection_item"`
	StandardRequirement string    `gorm:"size:255;not null" json:"standard_requirement"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type QualityInspection struct {
	InspectionID       int                 `gorm:"primaryKey;autoIncrement" json:"inspection_id"`
	WorkOrderID        int                 `gorm:"not null;index" json:"work_order_id"`
	WorkOrder          *WorkOrder          `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	InspectorID        int                 `gorm:"not null" json:"inspector_id"`
	Inspector          *Employee           `gorm:"foreignKey:InspectorID" json:"inspector,omitempty"`
	SampleQuantity     int                 `gorm:"not null" json:"sample_quantity"`
	QualifiedQuantity  int                 `gorm:"not null" json:"qualified_quantity"`
	InspectionResult   string              `gorm:"size:20;not null" json:"inspection_result"`
	InspectionDate     time.Time           `gorm:"autoCreateTime" json:"inspection_date"`
	Results            []QualityResult     `gorm:"foreignKey:InspectionID" json:"results,omitempty"`
	UnqualifiedHandles []UnqualifiedHandle `gorm:"foreignKey:InspectionID" json:"unqualified_handles,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

type QualityResult struct {
	ResultID       int                `gorm:"primaryKey;autoIncrement" json:"result_id"`
	InspectionID   int                `gorm:"not null;index" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	InspectionItem string             `gorm:"size:100;not null" json:"inspection_item"`
	ActualResult   string             `gorm:"size:255;not null" json:"actual_result"`
	IsQualified    int                `gorm:"tinyint(1);not null;default:1" json:"is_qualified"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

type UnqualifiedHandle struct {
	HandleID       int                `gorm:"primaryKey;autoIncrement" json:"handle_id"`
	InspectionID   int                `gorm:"not null;index" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	HandleType     string             `gorm:"size:20;not null" json:"handle_type"`
	HandleQuantity int                `gorm:"not null" json:"handle_quantity"`
	HandlerID      int                `gorm:"not null" json:"handler_id"`
	Handler        *Employee          `gorm:"foreignKey:HandlerID" json:"handler,omitempty"`
	HandleDate     time.Time          `gorm:"autoCreateTime" json:"handle_date"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// ============================================
// 四、库存与订单类（5个）
// ============================================

type Order struct {
	OrderID      int         `gorm:"primaryKey;autoIncrement" json:"order_id"`
	OrderNo      string      `gorm:"size:50;uniqueIndex" json:"order_no"`
	CustomerID   int         `gorm:"not null;index" json:"customer_id"`
	Customer     *Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	OrderDate    time.Time   `gorm:"not null" json:"order_date"`
	DeliveryDate time.Time   `gorm:"not null" json:"delivery_date"`
	OrderStatus  string      `gorm:"size:20;not null;default:pending" json:"order_status"`
	Items        []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ItemID            int         `gorm:"primaryKey;autoIncrement" json:"item_id"`
	OrderID           int         `gorm:"not null;index" json:"order_id"`
	Order             *Order      `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	ProductID         int         `gorm:"not null;index" json:"product_id"`
	Product           *Product    `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity          int         `gorm:"not null" json:"quantity"`
	DeliveredQuantity int         `gorm:"not null;default:0" json:"delivered_quantity"`
	UnitPrice         float64     `gorm:"type:decimal(18,2);not null" json:"unit_price"`
	WorkOrders        []WorkOrder `gorm:"foreignKey:OrderItemID" json:"work_orders,omitempty"`
	StockOuts         []StockOut  `gorm:"foreignKey:OrderItemID" json:"stock_outs,omitempty"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

type Inventory struct {
	InventoryID       int       `gorm:"primaryKey;autoIncrement" json:"inventory_id"`
	ProductID         int       `gorm:"uniqueIndex;not null" json:"product_id"`
	Product           *Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	CurrentQuantity   int       `gorm:"not null;default:0" json:"current_quantity"`
	LockedQuantity    int       `gorm:"not null;default:0" json:"locked_quantity"`
	AvailableQuantity int       `gorm:"not null;default:0" json:"available_quantity"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type StockIn struct {
	StockInID   int        `gorm:"primaryKey;autoIncrement" json:"stock_in_id"`
	StockInNo   string     `gorm:"size:50;uniqueIndex" json:"stock_in_no"`
	WorkOrderID int        `gorm:"not null" json:"work_order_id"`
	WorkOrder   *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	ProductID   int        `gorm:"not null;index" json:"product_id"`
	Product     *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity    int        `gorm:"not null" json:"quantity"`
	StockInDate time.Time  `gorm:"not null" json:"stock_in_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type StockOut struct {
	StockOutID   int        `gorm:"primaryKey;autoIncrement" json:"stock_out_id"`
	StockOutNo   string     `gorm:"size:50;uniqueIndex" json:"stock_out_no"`
	OrderItemID  int        `gorm:"not null" json:"order_item_id"`
	OrderItem    *OrderItem `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProductID    int        `gorm:"not null;index" json:"product_id"`
	Product      *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity     int        `gorm:"not null" json:"quantity"`
	StockOutDate time.Time  `gorm:"not null" json:"stock_out_date"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ============================================
// 五、权限控制类（4个）
// ============================================

type Role struct {
	RoleID      int          `gorm:"primaryKey;autoIncrement" json:"role_id"`
	RoleName    string       `gorm:"size:50;uniqueIndex;not null" json:"role_name"`
	Description string       `gorm:"size:255" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	UserRoles   []UserRole   `gorm:"foreignKey:RoleID" json:"user_roles,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Permission struct {
	PermissionID   int       `gorm:"primaryKey;autoIncrement" json:"permission_id"`
	PermissionName string    `gorm:"size:100;not null" json:"permission_name"`
	PermissionCode string    `gorm:"size:100;uniqueIndex" json:"permission_code"`
	Description    string    `gorm:"size:255" json:"description"`
	Roles          []Role    `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type RolePermission struct {
	ID           int         `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID       int         `gorm:"not null;index" json:"role_id"`
	Role         *Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	PermissionID int         `gorm:"not null;index" json:"permission_id"`
	Permission   *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

type UserRole struct {
	ID         int       `gorm:"primaryKey;autoIncrement" json:"id"`
	EmployeeID int       `gorm:"not null;index" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	RoleID     int       `gorm:"not null;index" json:"role_id"`
	Role       *Role     `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// ============================================
// 旧版User模型（保留用于登录认证）
// ============================================

type User struct {
	gorm.Model
	Username string `gorm:"unique;size:50;not null" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"`
	Email    string `gorm:"size:100" json:"email"`
	Phone    string `gorm:"size:20" json:"phone"`
	RoleID   uint   `gorm:"not null;default:1" json:"role_id"`
	Role     Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Status   int    `gorm:"default:1" json:"status"`
}
