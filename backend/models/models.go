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
// һ��������Ϣ�ࣨ4����
// ============================================

// Customer �ͻ���
type Customer struct {
	BaseModel
	CustomerID    int    `gorm:"primaryKey;autoIncrement;column:customer_id;comment:�ͻ�ID" json:"customer_id"`
	CustomerName  string `gorm:"size:100;not null;column:customer_name;comment:�ͻ�����" json:"customer_name"`
	CustomerCode  string `gorm:"size:50;uniqueIndex;column:customer_code;comment:�ͻ�����" json:"customer_code"`
	ContactPerson string `gorm:"size:50;column:contact_person;comment:��ϵ��" json:"contact_person"`
	ContactPhone  string `gorm:"size:20;column:contact_phone;comment:��ϵ�绰" json:"contact_phone"`
}

// Product ��Ʒ��
type Product struct {
	BaseModel
	ProductID        int      `gorm:"primaryKey;autoIncrement;column:product_id;comment:��ƷID" json:"product_id"`
	ProductName      string   `gorm:"size:100;not null;column:product_name;comment:��Ʒ����" json:"product_name"`
	ProductCode      string   `gorm:"size:50;uniqueIndex;column:product_code;comment:��Ʒ����" json:"product_code"`
	Specification    string   `gorm:"size:100;column:specification;comment:���" json:"specification"`
	ProductType      string   `gorm:"size:50;column:product_type;comment:��Ʒ����" json:"product_type"`
	DefaultProcessID *int     `gorm:"column:default_process_id;comment:Ĭ�Ϲ�������ID" json:"default_process_id"`
	DefaultProcess   *Process `gorm:"foreignKey:DefaultProcessID" json:"default_process,omitempty"`
}

// Team �����
type Team struct {
	BaseModel
	TeamID       int       `gorm:"primaryKey;autoIncrement;column:team_id;comment:����ID" json:"team_id"`
	TeamName     string    `gorm:"size:50;uniqueIndex;not null;column:team_name;comment:��������" json:"team_name"`
	TeamLeaderID *int      `gorm:"column:team_leader_id;comment:���鳤ID" json:"team_leader_id"`
	TeamLeader   *Employee `gorm:"foreignKey:TeamLeaderID" json:"team_leader,omitempty"`
}

// Employee Ա����
type Employee struct {
	BaseModel
	EmployeeID   int    `gorm:"primaryKey;autoIncrement;column:employee_id;comment:Ա��ID" json:"employee_id"`
	EmployeeNo   string `gorm:"size:20;uniqueIndex;not null;column:employee_no;comment:����" json:"employee_no"`
	EmployeeName string `gorm:"size:50;not null;column:employee_name;comment:Ա������" json:"employee_name"`
	TeamID       *int   `gorm:"column:team_id;comment:����ID" json:"team_id"`
	Team         *Team  `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Position     string `gorm:"size:50;column:position;comment:ְλ" json:"position"`
}

// ============================================
// �������������ࣨ4����
// ============================================

// Process �������̱�
type Process struct {
	BaseModel
	ProcessID   int                `gorm:"primaryKey;autoIncrement;column:process_id;comment:����ID" json:"process_id"`
	ProcessCode string             `gorm:"size:50;uniqueIndex;column:process_code;comment:���ձ���" json:"process_code"`
	ProcessName string             `gorm:"size:100;not null;column:process_name;comment:��������" json:"process_name"`
	ProductType string             `gorm:"size:50;column:product_type;comment:���ò�Ʒ����" json:"product_type"`
	Parameters  []ProcessParameter `gorm:"foreignKey:ProcessID" json:"parameters,omitempty"`
}

// ProcessParameter ���ղ�����
type ProcessParameter struct {
	BaseModel
	ParamID     int     `gorm:"primaryKey;autoIncrement;column:param_id;comment:����ID" json:"param_id"`
	ProcessID   int     `gorm:"not null;index;column:process_id;comment:����ID" json:"process_id"`
	ProcessStep string  `gorm:"size:50;not null;column:process_step;comment:������" json:"process_step"`
	ParamName   string  `gorm:"size:100;not null;column:param_name;comment:��������" json:"param_name"`
	ParamValue  string  `gorm:"size:100;not null;column:param_value;comment:����ֵ" json:"param_value"`
	Process     Process `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
}

// WorkOrder ����������
type WorkOrder struct {
	BaseModel
	WorkOrderID     int                 `gorm:"primaryKey;autoIncrement;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrderNo     string              `gorm:"size:50;uniqueIndex;column:work_order_no;comment:�������" json:"work_order_no"`
	OrderItemID     int                 `gorm:"not null;index;column:order_item_id;comment:������ID" json:"order_item_id"`
	OrderItem       *OrderItem          `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProcessID       int                 `gorm:"not null;column:process_id;comment:����ID" json:"process_id"`
	Process         *Process            `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	TeamID          *int                `gorm:"column:team_id;comment:����ID" json:"team_id"`
	Team            *Team               `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	PlannedQuantity int                 `gorm:"not null;column:planned_quantity;comment:�ƻ�����" json:"planned_quantity"`
	ActualQuantity  int                 `gorm:"not null;default:0;column:actual_quantity;comment:ʵ������" json:"actual_quantity"`
	WorkStatus      string              `gorm:"size:20;not null;default:pending;column:work_status;comment:����״̬" json:"work_status"`
	Executions      []WorkOrderExec     `gorm:"foreignKey:WorkOrderID" json:"executions,omitempty"`
	Inspections     []QualityInspection `gorm:"foreignKey:WorkOrderID" json:"inspections,omitempty"`
	StockIns        []StockIn           `gorm:"foreignKey:WorkOrderID" json:"stock_ins,omitempty"`
}

// WorkOrderExec ����ִ�м�¼��
type WorkOrderExec struct {
	BaseModel
	ExecID         int        `gorm:"primaryKey;autoIncrement;column:exec_id;comment:ִ��ID" json:"exec_id"`
	WorkOrderID    int        `gorm:"not null;index;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrder      *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	EmployeeID     int        `gorm:"not null;column:employee_id;comment:Ա��ID" json:"employee_id"`
	Employee       *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	ExecDate       time.Time  `gorm:"not null;column:exec_date;comment:ִ������" json:"exec_date"`
	ActualQuantity int        `gorm:"not null;column:actual_quantity;comment:ʵ������" json:"actual_quantity"`
}

// Dispatch �ɹ�����
type Dispatch struct {
	BaseModel
	DispatchID   int        `gorm:"primaryKey;autoIncrement;column:dispatch_id;comment:�ɹ�ID" json:"dispatch_id"`
	DispatchNo   string     `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:�ɹ�����" json:"dispatch_no"`
	WorkOrderID  int        `gorm:"not null;index;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrder    *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	TeamID       int        `gorm:"not null;index;column:team_id;comment:����ID" json:"team_id"`
	Team         *Team      `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	OperatorID   int        `gorm:"not null;index;column:operator_id;comment:������ԱID" json:"operator_id"`
	Operator     *Employee  `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
	DispatchDate time.Time  `gorm:"not null;column:dispatch_date;comment:�ɹ�����" json:"dispatch_date"`
	Quantity     int        `gorm:"not null;column:quantity;comment:�ɹ�����" json:"quantity"`
	Remark       string     `gorm:"size:255;column:remark;comment:��ע" json:"remark"`
}

// ============================================
// �������������ࣨ4����
// ============================================

// QualityStandard ������׼��
type QualityStandard struct {
	BaseModel
	StandardID          int      `gorm:"primaryKey;autoIncrement;column:standard_id;comment:��׼ID" json:"standard_id"`
	ProductID           int      `gorm:"not null;index;column:product_id;comment:��ƷID" json:"product_id"`
	Product             *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	InspectionItem      string   `gorm:"size:100;not null;column:inspection_item;comment:������Ŀ" json:"inspection_item"`
	StandardRequirement string   `gorm:"size:255;not null;column:standard_requirement;comment:��׼Ҫ��" json:"standard_requirement"`
}

// QualityInspection ���������
type QualityInspection struct {
	BaseModel
	InspectionID       int                 `gorm:"primaryKey;autoIncrement;column:inspection_id;comment:����ID" json:"inspection_id"`
	WorkOrderID        int                 `gorm:"not null;index;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrder          *WorkOrder          `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	InspectorID        int                 `gorm:"not null;column:inspector_id;comment:����ԱID" json:"inspector_id"`
	Inspector          *Employee           `gorm:"foreignKey:InspectorID" json:"inspector,omitempty"`
	SampleQuantity     int                 `gorm:"not null;column:sample_quantity;comment:��������" json:"sample_quantity"`
	QualifiedQuantity  int                 `gorm:"not null;column:qualified_quantity;comment:�ϸ�����" json:"qualified_quantity"`
	InspectionResult   string              `gorm:"size:20;not null;column:inspection_result;comment:������" json:"inspection_result"`
	InspectionDate     time.Time           `gorm:"autoCreateTime;column:inspection_date;comment:��������" json:"inspection_date"`
	Results            []QualityResult     `gorm:"foreignKey:InspectionID" json:"results,omitempty"`
	UnqualifiedHandles []UnqualifiedHandle `gorm:"foreignKey:InspectionID" json:"unqualified_handles,omitempty"`
}

// QualityResult ���������
type QualityResult struct {
	BaseModel
	ResultID       int                `gorm:"primaryKey;autoIncrement;column:result_id;comment:���ID" json:"result_id"`
	InspectionID   int                `gorm:"not null;index;column:inspection_id;comment:����ID" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	InspectionItem string             `gorm:"size:100;not null;column:inspection_item;comment:������Ŀ" json:"inspection_item"`
	ActualResult   string             `gorm:"size:255;not null;column:actual_result;comment:ʵ�ʽ��" json:"actual_result"`
	IsQualified    int                `gorm:"tinyint(1);not null;default:1;column:is_qualified;comment:�Ƿ�ϸ�" json:"is_qualified"`
}

// UnqualifiedHandle ���ϸ�����
type UnqualifiedHandle struct {
	BaseModel
	HandleID       int                `gorm:"primaryKey;autoIncrement;column:handle_id;comment:����ID" json:"handle_id"`
	InspectionID   int                `gorm:"not null;index;column:inspection_id;comment:����ID" json:"inspection_id"`
	Inspection     *QualityInspection `gorm:"foreignKey:InspectionID" json:"inspection,omitempty"`
	HandleType     string             `gorm:"size:20;not null;column:handle_type;comment:��������" json:"handle_type"`
	HandleQuantity int                `gorm:"not null;column:handle_quantity;comment:��������" json:"handle_quantity"`
	HandlerID      int                `gorm:"not null;column:handler_id;comment:������ID" json:"handler_id"`
	Handler        *Employee          `gorm:"foreignKey:HandlerID" json:"handler,omitempty"`
	HandleDate     time.Time          `gorm:"autoCreateTime;column:handle_date;comment:��������" json:"handle_date"`
}

// ============================================
// �ġ�����붩���ࣨ5����
// ============================================

// Order ������
type Order struct {
	BaseModel
	OrderID      int         `gorm:"primaryKey;autoIncrement;column:order_id;comment:����ID" json:"order_id"`
	OrderNo      string      `gorm:"size:50;uniqueIndex;column:order_no;comment:�������" json:"order_no"`
	CustomerID   int         `gorm:"not null;index;column:customer_id;comment:�ͻ�ID" json:"customer_id"`
	Customer     *Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	OrderDate    time.Time   `gorm:"not null;column:order_date;comment:��������" json:"order_date"`
	DeliveryDate time.Time   `gorm:"not null;column:delivery_date;comment:��������" json:"delivery_date"`
	OrderStatus  string      `gorm:"size:20;not null;default:pending;column:order_status;comment:����״̬" json:"order_status"`
	Items        []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// OrderItem ������ϸ��
type OrderItem struct {
	BaseModel
	ItemID            int         `gorm:"primaryKey;autoIncrement;column:item_id;comment:��ϸID" json:"item_id"`
	OrderID           int         `gorm:"not null;index;column:order_id;comment:����ID" json:"order_id"`
	Order             *Order      `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	ProductID         int         `gorm:"not null;index;column:product_id;comment:��ƷID" json:"product_id"`
	Product           *Product    `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity          int         `gorm:"not null;column:quantity;comment:����" json:"quantity"`
	DeliveredQuantity int         `gorm:"not null;default:0;column:delivered_quantity;comment:�ѽ�������" json:"delivered_quantity"`
	UnitPrice         float64     `gorm:"type:decimal(18,2);not null;column:unit_price;comment:����" json:"unit_price"`
	WorkOrders        []WorkOrder `gorm:"foreignKey:OrderItemID" json:"work_orders,omitempty"`
	StockOuts         []StockOut  `gorm:"foreignKey:OrderItemID" json:"stock_outs,omitempty"`
}

// Inventory ����
type Inventory struct {
	BaseModel
	InventoryID       int      `gorm:"primaryKey;autoIncrement;column:inventory_id;comment:���ID" json:"inventory_id"`
	ProductID         int      `gorm:"uniqueIndex;not null;column:product_id;comment:��ƷID" json:"product_id"`
	Product           *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	CurrentQuantity   int      `gorm:"not null;default:0;column:current_quantity;comment:��ǰ���" json:"current_quantity"`
	LockedQuantity    int      `gorm:"not null;default:0;column:locked_quantity;comment:��������" json:"locked_quantity"`
	AvailableQuantity int      `gorm:"not null;default:0;column:available_quantity;comment:��������" json:"available_quantity"`
}

// StockIn ����
type StockIn struct {
	BaseModel
	StockInID   int        `gorm:"primaryKey;autoIncrement;column:stock_in_id;comment:���ID" json:"stock_in_id"`
	StockInNo   string     `gorm:"size:50;uniqueIndex;column:stock_in_no;comment:��ⵥ��" json:"stock_in_no"`
	WorkOrderID int        `gorm:"not null;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrder   *WorkOrder `gorm:"foreignKey:WorkOrderID" json:"work_order,omitempty"`
	ProductID   int        `gorm:"not null;index;column:product_id;comment:��ƷID" json:"product_id"`
	Product     *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity    int        `gorm:"not null;column:quantity;comment:����" json:"quantity"`
	StockInDate time.Time  `gorm:"not null;column:stock_in_date;comment:�������" json:"stock_in_date"`
}

// StockOut �����
type StockOut struct {
	BaseModel
	StockOutID            int        `gorm:"primaryKey;autoIncrement;column:stock_out_id;comment:����ID" json:"stock_out_id"`
	StockOutNo            string     `gorm:"size:50;uniqueIndex;column:stock_out_no;comment:���ⵥ��" json:"stock_out_no"`
	WorkOrderID           *int       `gorm:"index;column:work_order_id;comment:����ID" json:"work_order_id"`
	WorkOrderNo           string     `gorm:"size:50;index;column:work_order_no;comment:��������" json:"work_order_no"`
	OrderItemID           int        `gorm:"not null;column:order_item_id;comment:������ID" json:"order_item_id"`
	OrderItem             *OrderItem `gorm:"foreignKey:OrderItemID" json:"order_item,omitempty"`
	ProductID             int        `gorm:"not null;index;column:product_id;comment:��ƷID" json:"product_id"`
	Product               *Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	CustomerPurchaseOrder string     `gorm:"size:100;column:customer_purchase_order;comment:�ͻ��ɹ�����" json:"customer_purchase_order"`
	CustomerMaterialCode  string     `gorm:"size:100;column:customer_material_code;comment:�ͻ����ϱ���" json:"customer_material_code"`
	Unit                  string     `gorm:"size:20;column:unit;comment:��λ" json:"unit"`
	Quantity              int        `gorm:"not null;column:quantity;comment:����" json:"quantity"`
	Remark                string     `gorm:"size:255;column:remark;comment:��ע" json:"remark"`
	StockOutDate          time.Time  `gorm:"not null;column:stock_out_date;comment:��������" json:"stock_out_date"`
}

// ============================================
// �塢Ȩ�޿����ࣨ4����
// ============================================

// Role ��ɫ��
type Role struct {
	BaseModel
	RoleID      int          `gorm:"primaryKey;autoIncrement;column:role_id;comment:��ɫID" json:"role_id"`
	RoleName    string       `gorm:"size:50;uniqueIndex;not null;column:role_name;comment:��ɫ����" json:"role_name"`
	Description string       `gorm:"size:255;column:description;comment:����" json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	UserRoles   []UserRole   `gorm:"foreignKey:RoleID" json:"user_roles,omitempty"`
}

// Permission Ȩ�ޱ�
type Permission struct {
	BaseModel
	PermissionID   int    `gorm:"primaryKey;autoIncrement;column:permission_id;comment:Ȩ��ID" json:"permission_id"`
	PermissionName string `gorm:"size:100;not null;column:permission_name;comment:Ȩ������" json:"permission_name"`
	PermissionCode string `gorm:"size:100;uniqueIndex;column:permission_code;comment:Ȩ�ޱ���" json:"permission_code"`
	Description    string `gorm:"size:255;column:description;comment:����" json:"description"`
	Roles          []Role `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
}

// RolePermission ��ɫȨ�޹�����
type RolePermission struct {
	BaseModel
	ID           int         `gorm:"primaryKey;autoIncrement;column:id;comment:ID" json:"id"`
	RoleID       int         `gorm:"not null;index;column:role_id;comment:��ɫID" json:"role_id"`
	Role         *Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	PermissionID int         `gorm:"not null;index;column:permission_id;comment:Ȩ��ID" json:"permission_id"`
	Permission   *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
}

// UserRole �û���ɫ������
type UserRole struct {
	BaseModel
	ID         int       `gorm:"primaryKey;autoIncrement;column:id;comment:ID" json:"id"`
	EmployeeID int       `gorm:"not null;index;column:employee_id;comment:Ա��ID" json:"employee_id"`
	Employee   *Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	RoleID     int       `gorm:"not null;index;column:role_id;comment:��ɫID" json:"role_id"`
	Role       *Role     `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// ============================================
// �û�ģ�ͣ����ڵ�¼��֤��
// ============================================

// User �û���
type User struct {
	BaseModel
	ID       uint   `gorm:"primaryKey;autoIncrement;column:id;comment:�û� ID" json:"id"`
	Username string `gorm:"unique;size:50;not null;column:username;comment:�û���" json:"username"`
	Password string `gorm:"size:255;not null;column:password;comment:����" json:"-"`
	Email    string `gorm:"size:100;column:email;comment:����" json:"email"`
	Phone    string `gorm:"size:20;column:phone;comment:�ֻ���" json:"phone"`
	RoleID   uint   `gorm:"not null;default:1;column:role_id;comment:��ɫ ID" json:"role_id"`
	Role     Role   `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Status   int    `gorm:"default:1;column:status;comment:״̬" json:"status"`
}

// ============================================
// �����ɹ������ࣨ2 ����
// ============================================

// PurchaseRequest �ɹ������
type PurchaseRequest struct {
	BaseModel
	RequestID      int                 `gorm:"primaryKey;autoIncrement;column:request_id;comment:�ɹ����� ID" json:"request_id"`
	RequestNo      string              `gorm:"size:50;uniqueIndex;column:request_no;comment:���뵥��" json:"request_no"`
	Department     string              `gorm:"size:100;not null;column:department;comment:���벿��" json:"department"`
	RequestDate    time.Time           `gorm:"not null;column:request_date;comment:��������" json:"request_date"`
	TotalItems     int                 `gorm:"not null;default:0;column:total_items;comment:������" json:"total_items"`
	RequestStatus  string              `gorm:"size:20;not null;default:pending;column:request_status;comment:����״̬" json:"request_status"`
	ApplicantID    int                 `gorm:"column:applicant_id;comment:������ ID" json:"applicant_id"`
	Applicant      *Employee           `gorm:"foreignKey:ApplicantID" json:"applicant,omitempty"`
	Items          []PurchaseRequestItem `gorm:"foreignKey:RequestID" json:"items,omitempty"`
	Remark         string              `gorm:"size:500;column:remark;comment:��ע" json:"remark"`
}

// PurchaseRequestItem �ɹ�������ϸ��
type PurchaseRequestItem struct {
	BaseModel
	ItemID        int     `gorm:"primaryKey;autoIncrement;column:item_id;comment:��ϸ ID" json:"item_id"`
	RequestID     int     `gorm:"not null;index;column:request_id;comment:���� ID" json:"request_id"`
	Request       *PurchaseRequest `gorm:"foreignKey:RequestID" json:"request,omitempty"`
	MaterialName  string  `gorm:"size:200;not null;column:material_name;comment:��������" json:"material_name"`
	Specification string  `gorm:"size:200;column:specification;comment:����ͺ�" json:"specification"`
	Quantity      int     `gorm:"not null;column:quantity;comment:����" json:"quantity"`
	Unit          string  `gorm:"size:20;not null;column:unit;comment:��λ" json:"unit"`
	DeliveryDate  time.Time `gorm:"column:delivery_date;comment:��������" json:"delivery_date"`
	Usage         string  `gorm:"size:500;column:usage;comment:��;" json:"usage"`
}

// ============================================
// �ߡ��������������ࣨ3 ����
// ============================================

// ProductionOrder ����������
type ProductionOrder struct {
	BaseModel
	OrderID          int                 `gorm:"primaryKey;autoIncrement;column:order_id;comment:���� ID" json:"order_id"`
	OrderNo          string              `gorm:"size:50;uniqueIndex;column:order_no;comment:������" json:"order_no"`
	ProductionNo     string              `gorm:"size:50;uniqueIndex;column:production_no;comment:��������" json:"production_no"`
	CustomerID       int                 `gorm:"not null;index;column:customer_id;comment:�ͻ� ID" json:"customer_id"`
	Customer         *Customer           `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	ProductID        int                 `gorm:"not null;index;column:product_id;comment:��Ʒ ID" json:"product_id"`
	Product          *Product            `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	ProductName      string              `gorm:"size:100;not null;column:product_name;comment:��Ʒ����" json:"product_name"`
	Specification    string              `gorm:"size:100;column:specification;comment:���" json:"specification"`
	Quantity         int                 `gorm:"not null;column:quantity;comment:����" json:"quantity"`
	DeliveryDate     time.Time           `gorm:"not null;column:delivery_date;comment:��������" json:"delivery_date"`
	BatchDates       []ProductionBatch   `gorm:"foreignKey:OrderID" json:"batch_dates,omitempty"`
	ProductType      string              `gorm:"size:20;not null;column:product_type;comment:��Ʒ����" json:"product_type"`
	ProcessID        int                 `gorm:"column:process_id;comment:�������� ID" json:"process_id"`
	Process          *Process            `gorm:"foreignKey:ProcessID" json:"process,omitempty"`
	OrderStatus      string              `gorm:"size:20;not null;default:pending;column:order_status;comment:����״̬" json:"order_status"`
	CompletedQuantity int                `gorm:"not null;default:0;column:completed_quantity;comment:���������" json:"completed_quantity"`
	Remark           string              `gorm:"size:500;column:remark;comment:��ע" json:"remark"`
}

// ProductionBatch �������α�
type ProductionBatch struct {
	BaseModel
	BatchID   int              `gorm:"primaryKey;autoIncrement;column:batch_id;comment:���� ID" json:"batch_id"`
	OrderID   int              `gorm:"not null;index;column:order_id;comment:���� ID" json:"order_id"`
	Order     *ProductionOrder `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	BatchNo   int              `gorm:"not null;column:batch_no;comment:�������" json:"batch_no"`
	BatchDate time.Time        `gorm:"column:batch_date;comment:��������" json:"batch_date"`
	Quantity  int              `gorm:"not null;column:quantity;comment:��������" json:"quantity"`
}

// ProductionDispatch �����ɹ���
type ProductionDispatch struct {
	BaseModel
	DispatchID     int              `gorm:"primaryKey;autoIncrement;column:dispatch_id;comment:�ɹ� ID" json:"dispatch_id"`
	DispatchNo     string           `gorm:"size:50;uniqueIndex;column:dispatch_no;comment:�ɹ�����" json:"dispatch_no"`
	OrderID        int              `gorm:"not null;index;column:order_id;comment:���� ID" json:"order_id"`
	Order          *ProductionOrder `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	TeamID         int              `gorm:"not null;index;column:team_id;comment:���� ID" json:"team_id"`
	Team           *Team            `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	OperatorID     int              `gorm:"not null;index;column:operator_id;comment:������Ա ID" json:"operator_id"`
	Operator       *Employee        `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
	DispatchDate   time.Time        `gorm:"not null;column:dispatch_date;comment:�ɹ�����" json:"dispatch_date"`
	Quantity       int              `gorm:"not null;column:quantity;comment:�ɹ�����" json:"quantity"`
	DispatchStatus string           `gorm:"size:20;not null;default:pending;column:dispatch_status;comment:�ɹ�״̬" json:"dispatch_status"`
	Remark         string           `gorm:"size:255;column:remark;comment:��ע" json:"remark"`
}

// ============================================
// �ˡ���Ʒ��������1 ����
// ============================================

// ProductStockIn ��Ʒ����
type ProductStockIn struct {
	BaseModel
	StockInID         int       `gorm:"primaryKey;autoIncrement;column:stock_in_id;comment:��� ID" json:"stock_in_id"`
	StockInDate       time.Time `gorm:"not null;column:stock_in_date;comment:�������" json:"stock_in_date"`
	StockInNo         string    `gorm:"size:50;uniqueIndex;column:stock_in_no;comment:��ⵥ��" json:"stock_in_no"`
	ProductionNo      string    `gorm:"size:50;index;column:production_no;comment:��������" json:"production_no"`
	PurchaseOrderNo   string    `gorm:"size:50;index;column:purchase_order_no;comment:�ɹ�����" json:"purchase_order_no"`
	CustomerCode      string    `gorm:"size:50;index;column:customer_code;comment:�ͻ�����" json:"customer_code"`
	MaterialName      string    `gorm:"size:200;not null;column:material_name;comment:��������" json:"material_name"`
	ProductType       string    `gorm:"size:20;column:product_type;comment:��Ʒ����" json:"product_type"`
	Specification     string    `gorm:"size:100;column:specification;comment:���" json:"specification"`
	Unit              string    `gorm:"size:20;not null;column:unit;comment:��λ" json:"unit"`
	StockInQuantity   int       `gorm:"not null;column:stock_in_quantity;comment:�������" json:"stock_in_quantity"`
	TotalQuantity     int       `gorm:"not null;default:0;column:total_quantity;comment:������/���������" json:"total_quantity"`
	WarehouseLocation string    `gorm:"size:50;column:warehouse_location;comment:�ֿ�λ��" json:"warehouse_location"`
	Remark            string    `gorm:"size:500;column:remark;comment:˵��" json:"remark"`
	OperatorID        int       `gorm:"column:operator_id;comment:����� ID" json:"operator_id"`
	Operator          *Employee `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
}

// ============================================
// �š���Ʒ���������2 ����
// ============================================

// ProductStockOut ��Ʒ�����
type ProductStockOut struct {
	BaseModel
	StockOutID        int         `gorm:"primaryKey;autoIncrement;column:stock_out_id;comment:���� ID" json:"stock_out_id"`
	StockOutNo        string      `gorm:"size:50;uniqueIndex;column:stock_out_no;comment:��������" json:"stock_out_no"`
	StockInID         int         `gorm:"not null;index;column:stock_in_id;comment:��� ID" json:"stock_in_id"`
	StockIn           *ProductStockIn `gorm:"foreignKey:StockInID" json:"stock_in,omitempty"`
	ProductionNo      string      `gorm:"size:50;index;column:production_no;comment:��������" json:"production_no"`
	StockInNo         string      `gorm:"size:50;column:stock_in_no;comment:��ⵥ��" json:"stock_in_no"`
	PurchaseOrderNo   string      `gorm:"size:50;column:purchase_order_no;comment:�ɹ�����" json:"purchase_order_no"`
	CustomerCode      string      `gorm:"size:50;column:customer_code;comment:�ͻ����ϱ���" json:"customer_code"`
	MaterialCode      string      `gorm:"size:50;column:material_code;comment:��˾���ϱ���" json:"material_code"`
	MaterialName      string      `gorm:"size:200;not null;column:material_name;comment:��������" json:"material_name"`
	ProductType       string      `gorm:"size:20;column:product_type;comment:��Ʒ����" json:"product_type"`
	Specification     string      `gorm:"size:100;column:specification;comment:���" json:"specification"`
	Unit              string      `gorm:"size:20;column:unit;comment:��λ" json:"unit"`
	StockQuantity     int         `gorm:"not null;default:0;column:stock_quantity;comment:�������" json:"stock_quantity"`
	OutQuantity       int         `gorm:"not null;column:out_quantity;comment:��������" json:"out_quantity"`
	Customer          string      `gorm:"size:100;column:customer;comment:�ͻ�" json:"customer"`
	Price             float64     `gorm:"type:decimal(18,2);column:price;comment:�۸�" json:"price"`
	RecipientID       int         `gorm:"column:recipient_id;comment:������ ID" json:"recipient_id"`
	Recipient         *Employee   `gorm:"foreignKey:RecipientID" json:"recipient,omitempty"`
	OutPersonID       int         `gorm:"column:out_person_id;comment:������ ID" json:"out_person_id"`
	OutPerson         *Employee   `gorm:"foreignKey:OutPersonID" json:"out_person,omitempty"`
	OutDate           time.Time   `gorm:"not null;column:out_date;comment:��������" json:"out_date"`
	OutStatus         string      `gorm:"size:20;not null;default:pending;column:out_status;comment:����״̬" json:"out_status"`
	ApproverID        int         `gorm:"column:approver_id;comment:������ ID" json:"approver_id"`
	Approver          *Employee   `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
	ApproveTime       time.Time   `gorm:"column:approve_time;comment:����ʱ��" json:"approve_time"`
	Remark            string      `gorm:"size:500;column:remark;comment:��ע" json:"remark"`
}

// ProductStockReturn ��Ʒ�˿��
type ProductStockReturn struct {
	BaseModel
	ReturnID        int              `gorm:"primaryKey;autoIncrement;column:return_id;comment:�˿� ID" json:"return_id"`
	StockOutID      int              `gorm:"not null;index;column:stock_out_id;comment:���� ID" json:"stock_out_id"`
	StockOut        *ProductStockOut `gorm:"foreignKey:StockOutID" json:"stock_out,omitempty"`
	ReturnQuantity  int              `gorm:"not null;column:return_quantity;comment:�˿�����" json:"return_quantity"`
	ReturnPersonID  int              `gorm:"column:return_person_id;comment:�˿��� ID" json:"return_person_id"`
	ReturnPerson    *Employee        `gorm:"foreignKey:ReturnPersonID" json:"return_person,omitempty"`
	ReturnDate      time.Time        `gorm:"not null;column:return_date;comment:�˿�����" json:"return_date"`
	Remark          string           `gorm:"size:500;column:remark;comment:��ע" json:"remark"`
}
