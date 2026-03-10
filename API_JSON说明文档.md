# 后端 API JSON 格式说明文档

## 目录
- [认证相关](#认证相关)
- [基础信息管理](#基础信息管理)
- [生产订单管理](#生产订单管理)
- [生产派工管理](#生产派工管理)
- [产品入库管理](#产品入库管理)
- [产品出库管理](#产品出库管理)
- [采购申请管理](#采购申请管理)
- [统计报表](#统计报表)
- [库存管理](#库存管理)

---

## 认证相关

### 1. 用户登录
**接口**: `POST /login`  
**描述**: 用户登录获取token

**请求JSON**:
```json
{
  "username": "admin",
  "password": "123456"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "data": {
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "phone": "13800138000",
      "role_id": 1,
      "status": 1
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

## 基础信息管理

### 2. 客户管理

#### 2.1 获取客户列表
**接口**: `GET /customer`  
**描述**: 获取所有客户列表

**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "customer_id": 1,
      "customer_name": "某某电子有限公司",
      "customer_code": "KH001",
      "contact_person": "张三",
      "contact_phone": "13800138000",
      "created_at": "2025-01-01T10:00:00+08:00",
      "updated_at": "2025-01-01T10:00:00+08:00"
    }
  ]
}
```

#### 2.2 创建客户
**接口**: `POST /customer`  
**描述**: 创建新客户，自动生成客户编号

**请求JSON**:
```json
{
  "customer_name": "某某电子有限公司",
  "customer_code": "KH001",
  "contact_person": "张三",
  "contact_phone": "13800138000"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Customer created",
  "data": {
    "customer_id": 1,
    "customer_name": "某某电子有限公司",
    "customer_code": "KH001",
    "contact_person": "张三",
    "contact_phone": "13800138000"
  }
}
```

#### 2.3 更新客户
**接口**: `PUT /customer/{id}`  
**描述**: 更新指定客户信息

**请求JSON**:
```json
{
  "customer_name": "某某电子有限公司",
  "contact_person": "李四",
  "contact_phone": "13900139000"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Customer updated",
  "data": {
    "customer_id": 1,
    "customer_name": "某某电子有限公司",
    "customer_code": "KH001",
    "contact_person": "李四",
    "contact_phone": "13900139000"
  }
}
```

#### 2.4 获取客户详情
**接口**: `GET /customer/{id}`  
**响应JSON**:
```json
{
  "code": 200,
  "data": {
    "customer_id": 1,
    "customer_name": "某某电子有限公司",
    "customer_code": "KH001",
    "contact_person": "张三",
    "contact_phone": "13800138000"
  }
}
```

---

### 3. 班组管理

#### 3.1 获取班组列表
**接口**: `GET /team`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "team_id": 1,
      "team_name": "生产一组",
      "team_leader_id": 1,
      "team_leader": {
        "employee_id": 1,
        "employee_name": "王五",
        "employee_no": "EMP001"
      }
    }
  ]
}
```

#### 3.2 创建班组
**接口**: `POST /team`  
**请求JSON**:
```json
{
  "team_name": "生产一组"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Team created",
  "data": {
    "team_id": 1,
    "team_name": "生产一组"
  }
}
```

---

### 4. 员工管理

#### 4.1 获取班组成员列表
**接口**: `GET /team/{id}/members`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "id": 1,
      "name": "王五",
      "employeeId": "EMP001",
      "teamId": 1,
      "teamName": "生产一组",
      "position": "班组长"
    },
    {
      "id": 2,
      "name": "赵六",
      "employeeId": "EMP002",
      "teamId": 1,
      "teamName": "生产一组",
      "position": "操作员"
    }
  ]
}
```

#### 4.2 新增人员
**接口**: `POST /employee`  
**请求JSON**:
```json
{
  "employee_name": "张三",
  "employee_no": "EMP003",
  "team_id": 1,
  "position": "操作员"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Employee created",
  "data": {
    "employee_id": 3,
    "employee_name": "张三",
    "employee_no": "EMP003",
    "team_id": 1,
    "position": "操作员"
  }
}
```

#### 4.3 批量新增人员
**接口**: `POST /employee/batch`  
**请求JSON**:
```json
{
  "team_id": 1,
  "names": ["张三", "李四", "王五"]
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Employees created",
  "data": {
    "count": 3
  }
}
```

---

### 5. 工艺流程管理

#### 5.1 获取工艺列表
**接口**: `GET /process`  
**查询参数**: `name` (产品名称), `product_type` (产品类型)  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "process_id": 1,
      "process_code": "GP001",
      "material_code": "MAT001",
      "product_name": "LED芯片",
      "customer": "客户A",
      "product_type": "LED",
      "specification": "10x10mm",
      "supplier": "供应商A",
      "incoming_size": "100x100mm",
      "cutting": "切割工艺",
      "cutting_tolerance": "±0.1mm",
      "shaping": "成型工艺",
      "shaping_tolerance": "±0.2mm",
      "rounding": "倒角工艺",
      "rounding_tolerance": "±0.1mm",
      "engraving": "雕刻工艺",
      "engraving_tolerance": "±0.05mm",
      "wire_cut_spec": "线切割规格",
      "grinding_spec": "研磨规格",
      "grinding_center_thickness": "中心厚度0.5mm",
      "grinding_tolerance": "±0.05mm",
      "rough_polish_spec": "粗抛规格",
      "polishing_center_thickness": "中心厚度0.3mm",
      "rough_polish_tolerance": "±0.03mm",
      "fine_polish_spec": "精抛规格",
      "fine_polish_center_thickness": "中心厚度0.2mm",
      "fine_polish_tolerance": "±0.02mm",
      "remark": "备注信息"
    }
  ]
}
```

#### 5.2 创建工艺
**接口**: `POST /process`  
**请求JSON**:
```json
{
  "process_code": "GP001",
  "material_code": "MAT001",
  "product_name": "LED芯片",
  "customer": "客户A",
  "product_type": "LED",
  "specification": "10x10mm",
  "supplier": "供应商A",
  "incoming_size": "100x100mm",
  "cutting": "切割工艺",
  "cutting_tolerance": "±0.1mm",
  "shaping": "成型工艺",
  "shaping_tolerance": "±0.2mm",
  "rounding": "倒角工艺",
  "rounding_tolerance": "±0.1mm",
  "engraving": "雕刻工艺",
  "engraving_tolerance": "±0.05mm",
  "wire_cut_spec": "线切割规格",
  "grinding_spec": "研磨规格",
  "grinding_center_thickness": "中心厚度0.5mm",
  "grinding_tolerance": "±0.05mm",
  "rough_polish_spec": "粗抛规格",
  "polishing_center_thickness": "中心厚度0.3mm",
  "rough_polish_tolerance": "±0.03mm",
  "fine_polish_spec": "精抛规格",
  "fine_polish_center_thickness": "中心厚度0.2mm",
  "fine_polish_tolerance": "±0.02mm",
  "remark": "备注信息"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Process created",
  "data": {
    "process_id": 1,
    "process_code": "GP001",
    "material_code": "MAT001",
    "product_name": "LED芯片",
    "customer": "客户A",
    "product_type": "LED",
    "specification": "10x10mm",
    "supplier": "供应商A",
    "incoming_size": "100x100mm",
    "cutting": "切割工艺",
    "cutting_tolerance": "±0.1mm",
    "shaping": "成型工艺",
    "shaping_tolerance": "±0.2mm",
    "rounding": "倒角工艺",
    "rounding_tolerance": "±0.1mm",
    "engraving": "雕刻工艺",
    "engraving_tolerance": "±0.05mm",
    "wire_cut_spec": "线切割规格",
    "grinding_spec": "研磨规格",
    "grinding_center_thickness": "中心厚度0.5mm",
    "grinding_tolerance": "±0.05mm",
    "rough_polish_spec": "粗抛规格",
    "polishing_center_thickness": "中心厚度0.3mm",
    "rough_polish_tolerance": "±0.03mm",
    "fine_polish_spec": "精抛规格",
    "fine_polish_center_thickness": "中心厚度0.2mm",
    "fine_polish_tolerance": "±0.02mm",
    "remark": "备注信息"
  }
}
```

#### 5.3 更新工艺
**接口**: `PUT /process/{id}`  
**请求JSON**: 同创建工艺

---

## 生产订单管理

### 6. 生产订单管理

#### 6.1 获取生产订单列表
**接口**: `GET /api/production_order`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "order_id": 1,
      "order_no": "SO202501001",
      "production_no": "PO202501001",
      "customer_id": 1,
      "product_id": 1,
      "product_name": "LED芯片",
      "specification": "10x10mm",
      "quantity": 1000,
      "delivery_date": "2025-02-01T00:00:00+08:00",
      "product_type": "LED",
      "process_id": 1,
      "order_status": "pending",
      "completed_quantity": 0,
      "batch_dates": [
        {
          "batch_id": 1,
          "batch_no": 1,
          "batch_date": "2025-01-15T00:00:00+08:00",
          "quantity": 500
        },
        {
          "batch_id": 2,
          "batch_no": 2,
          "batch_date": "2025-01-20T00:00:00+08:00",
          "quantity": 500
        }
      ]
    }
  ]
}
```

#### 6.2 创建生产订单
**接口**: `POST /api/production_order`  
**请求JSON**:
```json
{
  "order_no": "SO202501001",
  "production_no": "PO202501001",
  "customer_id": 1,
  "product_id": 1,
  "product_name": "LED芯片",
  "specification": "10x10mm",
  "quantity": 1000,
  "delivery_date": "2025-02-01",
  "product_type": "LED",
  "process_id": 1,
  "remark": "加急订单",
  "batch_dates": [
    {
      "batch_no": 1,
      "batch_date": "2025-01-15",
      "quantity": 500
    },
    {
      "batch_no": 2,
      "batch_date": "2025-01-20",
      "quantity": 500
    }
  ]
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Production order created",
  "data": {
    "order_id": 1,
    "order_no": "SO202501001",
    "production_no": "PO202501001",
    "customer_id": 1,
    "product_id": 1,
    "product_name": "LED芯片",
    "specification": "10x10mm",
    "quantity": 1000,
    "delivery_date": "2025-02-01T00:00:00+08:00",
    "product_type": "LED",
    "process_id": 1,
    "order_status": "pending",
    "completed_quantity": 0
  }
}
```

#### 6.3 更新生产订单
**接口**: `PUT /api/production_order/{id}`  
**请求JSON**: 同创建生产订单

#### 6.4 获取未完成订单
**接口**: `GET /api/production_order/uncompleted`  
**响应JSON**: 同获取生产订单列表

#### 6.5 查询生产订单
**接口**: `GET /api/production_order/query`  
**查询参数**: 
- `start_date`: 开始日期
- `end_date`: 结束日期
- `customer_name`: 客户名称
- `production_no`: 生产单号

#### 6.6 完成生产订单
**接口**: `POST /api/production_order/{id}/complete`  
**响应JSON**:
```json
{
  "code": 200,
  "message": "Production order completed"
}
```

#### 6.7 更新已完成数量
**接口**: `PUT /api/production_order/{id}/completed_quantity`  
**请求JSON**:
```json
{
  "quantity": 500
}
```

---

## 生产派工管理

### 7. 生产派工管理

#### 7.1 获取生产单号选项
**接口**: `GET /work_order/options`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "work_order_id": 1,
      "work_order_no": "WO202501001"
    },
    {
      "work_order_id": 2,
      "work_order_no": "WO202501002"
    }
  ]
}
```

#### 7.2 获取默认派工信息
**接口**: `GET /dispatch/reference`  
**响应JSON**:
```json
{
  "code": 200,
  "data": {
    "dispatch_no": "PG202501-001",
    "dispatch_date": "2025-01-15"
  }
}
```

#### 7.3 创建派工
**接口**: `POST /dispatch`  
**请求JSON**:
```json
{
  "dispatch_no": "PG202501-001",
  "work_order_id": 1,
  "team_id": 1,
  "operator_id": 1,
  "dispatch_date": "2025-01-15",
  "quantity": 100,
  "remark": "正常派工"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "dispatch created",
  "data": {
    "dispatch_id": 1,
    "dispatch_no": "PG202501-001",
    "work_order_id": 1,
    "team_id": 1,
    "operator_id": 1,
    "dispatch_date": "2025-01-15T00:00:00+08:00",
    "quantity": 100,
    "remark": "正常派工"
  }
}
```

---

## 产品入库管理

### 8. 产品入库管理

#### 8.1 获取产品入库列表
**接口**: `GET /api/product_stock_in`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "stock_in_id": 1,
      "stock_in_no": "RKZ202501150001",
      "production_no": "PO202501001",
      "purchase_order_no": "CG202501001",
      "customer_code": "KH001",
      "material_name": "LED芯片",
      "product_type": "LED",
      "specification": "10x10mm",
      "unit": "PCS",
      "stock_in_quantity": 1000,
      "total_quantity": 1000,
      "warehouse_location": "A-001",
      "remark": "入库备注",
      "operator_id": 1
    }
  ]
}
```

#### 8.2 创建产品入库
**接口**: `POST /api/product_stock_in`  
**请求JSON**:
```json
{
  "stock_in_date": "2025-01-15",
  "production_no": "PO202501001",
  "purchase_order_no": "CG202501001",
  "customer_code": "KH001",
  "material_name": "LED芯片",
  "product_type": "LED",
  "specification": "10x10mm",
  "unit": "PCS",
  "stock_in_quantity": 1000,
  "total_quantity": 1000,
  "warehouse_location": "A-001",
  "remark": "入库备注",
  "operator_id": 1
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Product stock in created",
  "data": {
    "stock_in_id": 1,
    "stock_in_no": "RKZ202501150001",
    "production_no": "PO202501001",
    "purchase_order_no": "CG202501001",
    "customer_code": "KH001",
    "material_name": "LED芯片",
    "product_type": "LED",
    "specification": "10x10mm",
    "unit": "PCS",
    "stock_in_quantity": 1000,
    "total_quantity": 1000,
    "warehouse_location": "A-001",
    "remark": "入库备注",
    "operator_id": 1
  }
}
```

#### 8.3 更新产品入库
**接口**: `PUT /api/product_stock_in/{id}`  
**请求JSON**:
```json
{
  "production_no": "PO202501001",
  "purchase_order_no": "CG202501001",
  "customer_code": "KH001",
  "material_name": "LED芯片",
  "product_type": "LED",
  "specification": "10x10mm",
  "unit": "PCS",
  "stock_in_quantity": 1000,
  "total_quantity": 1000,
  "warehouse_location": "A-002",
  "remark": "更新备注"
}
```

#### 8.4 查询产品入库
**接口**: `GET /api/product_stock_in/query`  
**查询参数**:
- `production_no`: 生产单号
- `purchase_no`: 采购单号
- `customer_code`: 客户编码
- `material_name`: 材料名称
- `product_type`: 产品类型
- `specification`: 规格
- `start_date`: 开始日期
- `end_date`: 结束日期

#### 8.5 获取入库汇总
**接口**: `GET /api/product_stock_in/summary`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "material_name": "LED芯片",
      "product_type": "LED",
      "specification": "10x10mm",
      "total_quantity": 5000
    }
  ]
}
```

---

## 产品出库管理

### 9. 产品出库管理

#### 9.1 获取产品出库列表
**接口**: `GET /api/product_stock_out`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "stock_out_id": 1,
      "stock_out_no": "XS202501150001",
      "work_order_id": 1,
      "work_order_no": "WO202501001",
      "order_item_id": 1,
      "customer_purchase_order": "CGD202501001",
      "customer_material_code": "MAT001",
      "unit": "PCS",
      "quantity": 100,
      "remark": "出库备注",
      "stock_out_date": "2025-01-15T00:00:00+08:00",
      "out_status": "pending",
      "stock_quantity": 1000,
      "out_quantity": 100
    }
  ]
}
```

#### 9.2 创建产品出库
**接口**: `POST /api/product_stock_out`  
**请求JSON**:
```json
{
  "stock_in_id": 1,
  "production_no": "PO202501001",
  "stock_in_no": "RKZ202501150001",
  "purchase_order_no": "CG202501001",
  "customer_code": "KH001",
  "material_code": "MAT001",
  "material_name": "LED芯片",
  "product_type": "LED",
  "specification": "10x10mm",
  "unit": "PCS",
  "stock_quantity": 1000,
  "out_quantity": 100,
  "customer": "客户A",
  "price": 10.5,
  "recipient_id": 1,
  "out_person_id": 1,
  "out_date": "2025-01-15",
  "remark": "出库备注"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Product stock out created",
  "data": {
    "stock_out_id": 1,
    "stock_out_no": "XS202501150001",
    "production_no": "PO202501001",
    "stock_in_no": "RKZ202501150001",
    "purchase_order_no": "CG202501001",
    "customer_code": "KH001",
    "material_code": "MAT001",
    "material_name": "LED芯片",
    "product_type": "LED",
    "specification": "10x10mm",
    "unit": "PCS",
    "stock_quantity": 1000,
    "out_quantity": 100,
    "customer": "客户A",
    "price": 10.5,
    "recipient_id": 1,
    "out_person_id": 1,
    "out_date": "2025-01-15T00:00:00+08:00",
    "out_status": "pending",
    "remark": "出库备注"
  }
}
```

#### 9.3 审批出库单
**接口**: `POST /api/product_stock_out/{id}/approve`  
**请求JSON**:
```json
{
  "approver_id": 1,
  "approved": true,
  "remark": "审批通过"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Stock out approved",
  "data": {
    "stock_out_id": 1,
    "out_status": "approved",
    "approver_id": 1
  }
}
```

#### 9.4 完成出库
**接口**: `POST /api/product_stock_out/{id}/complete`  
**响应JSON**:
```json
{
  "code": 200,
  "message": "Stock out completed",
  "data": {
    "stock_out_id": 1,
    "out_status": "completed"
  }
}
```

#### 9.5 创建产品退库
**接口**: `POST /api/product_stock_out/return`  
**请求JSON**:
```json
{
  "stock_out_id": 1,
  "return_quantity": 10,
  "return_person_id": 1,
  "return_date": "2025-01-16",
  "remark": "退库备注"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Product stock return created",
  "data": {
    "return_id": 1,
    "stock_out_id": 1,
    "return_quantity": 10,
    "return_person_id": 1,
    "return_date": "2025-01-16T00:00:00+08:00",
    "remark": "退库备注"
  }
}
```

#### 9.6 查询产品出库
**接口**: `GET /api/product_stock_out/query`  
**查询参数**:
- `specification`: 规格
- `material_name`: 材料名称
- `product_type`: 产品类型
- `production_no`: 生产单号

#### 9.7 获取可用库存
**接口**: `GET /api/product_stock_out/available_stock`  
**查询参数**:
- `specification`: 规格
- `material_name`: 材料名称
- `product_type`: 产品类型

**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "stock_in_id": 1,
      "material_name": "LED芯片",
      "specification": "10x10mm",
      "product_type": "LED",
      "available_quantity": 900
    }
  ]
}
```

---

## 采购申请管理

### 10. 采购申请管理

#### 10.1 获取采购申请列表
**接口**: `GET /api/purchase_request`  
**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "request_id": 1,
      "request_no": "PR202501150001",
      "department": "生产部",
      "request_date": "2025-01-15T00:00:00+08:00",
      "request_status": "pending",
      "remark": "采购原材料",
      "applicant_id": 1,
      "total_items": 2,
      "items": [
        {
          "item_id": 1,
          "material_name": "LED芯片",
          "specification": "10x10mm",
          "quantity": 1000,
          "unit": "PCS",
          "delivery_date": "2025-02-01T00:00:00+08:00",
          "usage": "生产使用"
        }
      ]
    }
  ]
}
```

#### 10.2 创建采购申请
**接口**: `POST /api/purchase_request`  
**请求JSON**:
```json
{
  "department": "生产部",
  "request_date": "2025-01-15",
  "items": [
    {
      "material_name": "LED芯片",
      "specification": "10x10mm",
      "quantity": 1000,
      "unit": "PCS",
      "delivery_date": "2025-02-01",
      "usage": "生产使用"
    }
  ],
  "remark": "采购原材料",
  "applicant_id": 1
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "Purchase request created",
  "data": {
    "request_id": 1,
    "request_no": "PR202501150001",
    "department": "生产部",
    "request_date": "2025-01-15T00:00:00+08:00",
    "request_status": "pending",
    "remark": "采购原材料",
    "applicant_id": 1,
    "total_items": 1
  }
}
```

#### 10.3 更新采购申请
**接口**: `PUT /api/purchase_request/{id}`  
**请求JSON**: 同创建采购申请

#### 10.4 审批采购申请
**接口**: `POST /api/purchase_request/{id}/approve`  
**响应JSON**:
```json
{
  "code": 200,
  "message": "Purchase request approved"
}
```

#### 10.5 拒绝采购申请
**接口**: `POST /api/purchase_request/{id}/reject`  
**响应JSON**:
```json
{
  "code": 200,
  "message": "Purchase request rejected"
}
```

#### 10.6 获取待审批采购申请
**接口**: `GET /api/purchase_request/pending`  
**响应JSON**: 同获取采购申请列表

---

## 统计报表

### 11. 统计报表

#### 11.1 首页概览数据
**接口**: `GET /api/statistic/home/overview`  
**响应JSON**:
```json
{
  "code": 200,
  "data": {
    "sales_amount": 50000.00,
    "sales_count": 10,
    "purchase_count": 5,
    "stock_in_task_count": 3,
    "stock_out_task_count": 2,
    "inventory_warning_count": 1,
    "arrears_receivable_amount": 10000.00,
    "arrears_payable_amount": 5000.00
  }
}
```

#### 11.2 销售趋势
**接口**: `GET /api/statistic/sales_trend`  
**查询参数**:
- `start_date`: 开始日期
- `end_date`: 结束日期

**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "date": "2025-01-01",
      "sales_amount": 5000.00,
      "sales_count": 2
    },
    {
      "date": "2025-01-02",
      "sales_amount": 8000.00,
      "sales_count": 3
    }
  ]
}
```

#### 11.3 销售Top10
**接口**: `GET /api/statistic/sales_top_ten`  
**查询参数**:
- `start_date`: 开始日期
- `end_date`: 结束日期

**响应JSON**:
```json
{
  "code": 200,
  "data": [
    {
      "product_name": "LED芯片",
      "total_quantity": 5000,
      "total_amount": 50000.00
    }
  ]
}
```

---

## 库存管理

### 12. 库存管理

#### 12.1 获取出库引用信息
**接口**: `GET /stock/out/reference`  
**查询参数**: `work_order_no` (生产单号)  
**响应JSON**:
```json
{
  "code": 200,
  "data": {
    "work_order_id": 1,
    "work_order_no": "WO202501001",
    "customer_name": "客户A",
    "product_id": 1,
    "product_name": "LED芯片",
    "specification": "10x10mm",
    "unit": "PCS",
    "stock_quantity": 900,
    "out_quantity": 100,
    "customer_purchase_order": "",
    "customer_material_code": "",
    "stock_out_no": "OUT20250115001",
    "stock_in_no": "RKZ202501150001"
  }
}
```

#### 12.2 产品出库
**接口**: `POST /stock/out`  
**请求JSON**:
```json
{
  "work_order_no": "WO202501001",
  "stock_out_date": "2025-01-15",
  "quantity": 100,
  "customer_purchase_order": "CGD202501001",
  "customer_material_code": "MAT001",
  "remark": "出库备注"
}
```

**响应JSON**:
```json
{
  "code": 200,
  "message": "stock out created",
  "data": {
    "stock_out_id": 1,
    "stock_out_no": "OUT20250115001",
    "work_order_no": "WO202501001",
    "quantity": 100,
    "customer_purchase_order": "CGD202501001",
    "customer_material_code": "MAT001",
    "stock_out_date": "2025-01-15T00:00:00+08:00"
  }
}
```

---

## 通用响应说明

### 成功响应格式
```json
{
  "code": 200,
  "message": "操作成功",
  "data": { ... }
}
```

### 错误响应格式
```json
{
  "code": 400,
  "message": "错误描述信息"
}
```

### 状态码说明
- `200`: 请求成功
- `400`: 请求参数错误
- `401`: 未授权
- `404`: 资源不存在
- `500`: 服务器内部错误

---

## 注意事项

1. 所有需要认证的接口需要在请求头中添加: `Authorization: Bearer {token}`
2. 日期格式统一使用: `YYYY-MM-DD` (如: `2025-01-15`)
3. 创建和更新操作返回的`data`字段包含完整的记录信息
4. 列表查询返回的`data`字段为数组类型
5. 所有必填字段在请求JSON中标注了 `binding:"required"`
