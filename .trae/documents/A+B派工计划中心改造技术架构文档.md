## 1.Architecture design

```mermaid
graph TD
  A[用户浏览器] --> B[Vue 3 前端应用]
  B --> C[Axios 请求封装]
  C --> D[Gin REST API]
  D --> E[JWT 鉴权中间件]
  D --> F[Schedule Service]
  D --> G[Dispatch Task Service]
  D --> H[Dispatch Order Service]
  D --> I[Work Report Service]
  F --> J[(MySQL: production_schedules)]
  G --> K[(MySQL: process_tasks 大派工任务)]
  H --> L[(MySQL: dispatch_orders 小派工单)]
  I --> M[(MySQL: work_reports)]

  subgraph "Frontend Layer"
    B
    C
  end

  subgraph "Backend Layer"
    D
    E
    F
    G
    H
    I
  end

  subgraph "Data Layer"
    J
    K
    L
    M
  end
```

## 2.Technology Description
- Frontend: Vue@3.5 + TypeScript + Vite@7 + Element Plus@2 + Axios
- Backend: Go + Gin + GORM + JWT Middleware
- Database: MySQL

## 3.Route definitions
| Route | Purpose |
|-------|---------|
| /production/scheduling-center | 排产计划中心，展示待排产计划和排产计划明细，确认排产后生成工序大派工任务 |
| /production/dispatch-center | 派工计划中心，按待料、待派工、进行中、部分完成、已完成管理大派工任务并创建小派工单 |
| /production/work-report | 派工报工页面，按小派工单号回填任务信息并提交报工 |
| /production/schedule-dispatch-board | 排产派工看板，查看订单/工序进度、剩余数量和异常状态 |

## 4.API definitions

### 4.1 排产确认并生成大派工任务
```
POST /api/production/schedules/:id/confirm
```
Response:
| Param Name | Param Type | Description |
|------------|------------|-------------|
| schedule_id | number | 排产记录ID |
| process_task_ids | number[] | 生成的大派工任务ID列表 |
| status | string | 排产确认后的状态 |

规则：确认排产后按订单明细、产品、工序、计划日期和计划数量生成或更新大派工任务；订单状态更新为生产中。

### 4.2 派工计划中心大任务列表
```
GET /api/production/process-tasks
```
Request:
| Param Name | Param Type | isRequired | Description |
|------------|------------|------------|-------------|
| status | string | false | 待料、待派工、进行中、部分完成、已完成 |
| plan_date | string | false | 计划日期 |
| order_no | string | false | 订单号 |
| process_id | number | false | 工序ID |

Response:
| Param Name | Param Type | Description |
|------------|------------|-------------|
| items | ProcessTask[] | 大派工任务列表 |
| total | number | 总数 |

### 4.3 待料与物料齐套
```
POST /api/production/process-tasks/:id/material-missing
POST /api/production/process-tasks/:id/material-ready
```
Request:
| Param Name | Param Type | isRequired | Description |
|------------|------------|------------|-------------|
| reason | string | false | 待料或齐套备注 |

规则：待料状态禁止创建小派工单；物料齐套后根据累计合格数和执行中小单恢复到待派工或部分完成。

### 4.4 创建小派工单
```
POST /api/production/process-tasks/:id/dispatch-orders
```
Request:
| Param Name | Param Type | isRequired | Description |
|------------|------------|------------|-------------|
| dispatch_qty | number | true | 本次派工数量，不得超过剩余未完成数量 |
| worker_id | number | false | 员工ID |
| team_id | number | false | 班组ID |
| shift | string | true | 班次 |
| machine_id | number | false | 机台ID |
| plan_start_at | string | true | 计划开工时间 |
| plan_end_at | string | true | 计划完工时间 |

Response:
| Param Name | Param Type | Description |
|------------|------------|-------------|
| dispatch_order | DispatchOrder | 新生成的小派工单 |
| process_task | ProcessTask | 状态重算后的大任务 |

### 4.5 小派工单查询与报工
```
GET /api/production/dispatch-orders/:dispatch_no
POST /api/production/dispatch-orders/:id/work-report
```
Request（work-report）:
| Param Name | Param Type | isRequired | Description |
|------------|------------|------------|-------------|
| report_qty | number | true | 本次报工数量 |
| qualified_qty | number | true | 合格数量 |
| defective_qty | number | false | 不良数量 |
| finish_dispatch | boolean | true | 是否结束当前小派工单，默认 true |
| remark | string | false | 备注 |

规则：提交报工后累计到大派工任务；若累计合格数达到目标，任务为已完成；若未达到且无执行中小单，任务为部分完成。

### 4.6 看板统计
```
GET /api/production/schedule-dispatch-board
```
Request:
| Param Name | Param Type | isRequired | Description |
|------------|------------|------------|-------------|
| date_range | string | false | 日期范围 |
| order_no | string | false | 订单号 |
| status | string | false | 任务状态 |

### 4.7 TypeScript core types
```ts
export interface ProcessTask { task_id: number; schedule_id: number; order_id?: number; order_no: string; product_name: string; process_id: number; process_name: string; target_qty: number; dispatched_qty: number; reported_qty: number; qualified_qty: number; remaining_qty: number; active_dispatch_count: number; status: 'material_missing' | 'pending' | 'in_progress' | 'partial_completed' | 'completed'; plan_date?: string; material_remark?: string }
export interface DispatchOrder { dispatch_id: number; dispatch_no: string; task_id: number; dispatch_qty: number; worker_id?: number; team_id?: number; shift: string; machine_id?: number; plan_start_at: string; plan_end_at: string; status: 'created' | 'in_progress' | 'reported' | 'closed'; created_by?: number; created_at: string }
export interface WorkReport { report_id: number; dispatch_id: number; task_id: number; report_qty: number; qualified_qty: number; defective_qty: number; finish_dispatch: boolean; report_at: string; operator_id?: number; remark?: string }
export interface DispatchBoardItem { order_no: string; process_name: string; target_qty: number; dispatched_qty: number; qualified_qty: number; remaining_qty: number; completion_rate: number; status: ProcessTask['status']; exception_tags: string[] }
```

## 5.Server architecture diagram

```mermaid
graph TD
  A[Vue 前端页面] --> B[Axios API Client]
  B --> C[JWTAuth Middleware]
  C --> D[Schedule Controller]
  C --> E[ProcessTask Controller]
  C --> F[DispatchOrder Controller]
  C --> G[WorkReport Controller]
  C --> H[Board Controller]
  D --> I[Schedule Service]
  E --> J[ProcessTask Service]
  F --> K[DispatchOrder Service]
  G --> L[WorkReport Service]
  H --> M[Board Query Service]
  I --> N[(production_schedules)]
  J --> O[(process_tasks)]
  K --> P[(dispatch_orders)]
  L --> Q[(work_reports)]
  J --> R[TaskStatusCalculator]
  K --> R
  L --> R
```

## 6.Data model(if applicable)

### 6.1 Data model definition
```mermaid
erDiagram
  PRODUCTION_SCHEDULES ||--o{ PROCESS_TASKS : generates
  PROCESS_TASKS ||--o{ DISPATCH_ORDERS : splits_into
  DISPATCH_ORDERS ||--o{ WORK_REPORTS : reports

  PROCESS_TASKS {
    bigint task_id PK
    bigint schedule_id
    string order_no
    string product_name
    bigint process_id
    string process_name
    decimal target_qty
    decimal dispatched_qty
    decimal reported_qty
    decimal qualified_qty
    decimal remaining_qty
    int active_dispatch_count
    string status
    date plan_date
  }
  DISPATCH_ORDERS {
    bigint dispatch_id PK
    string dispatch_no
    bigint task_id
    decimal dispatch_qty
    bigint worker_id
    bigint team_id
    string shift
    bigint machine_id
    datetime plan_start_at
    datetime plan_end_at
    string status
  }
  WORK_REPORTS {
    bigint report_id PK
    bigint dispatch_id
    bigint task_id
    decimal report_qty
    decimal qualified_qty
    decimal defective_qty
    bool finish_dispatch
    datetime report_at
  }
```

### 6.2 Data Definition Language
```sql
CREATE TABLE process_tasks (
  task_id BIGINT PRIMARY KEY AUTO_INCREMENT,
  schedule_id BIGINT NOT NULL,
  order_id BIGINT NULL,
  order_no VARCHAR(64) NOT NULL,
  product_name VARCHAR(255) NOT NULL,
  process_id BIGINT NOT NULL,
  process_name VARCHAR(100) NOT NULL,
  target_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  dispatched_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  reported_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  qualified_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  remaining_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  active_dispatch_count INT NOT NULL DEFAULT 0,
  status VARCHAR(32) NOT NULL DEFAULT 'pending',
  plan_date DATE NULL,
  material_remark VARCHAR(255) NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_process_tasks_status (status),
  INDEX idx_process_tasks_order_no (order_no),
  INDEX idx_process_tasks_schedule_id (schedule_id)
);

CREATE TABLE dispatch_orders (
  dispatch_id BIGINT PRIMARY KEY AUTO_INCREMENT,
  dispatch_no VARCHAR(64) NOT NULL UNIQUE,
  task_id BIGINT NOT NULL,
  dispatch_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  worker_id BIGINT NULL,
  team_id BIGINT NULL,
  shift VARCHAR(32) NOT NULL,
  machine_id BIGINT NULL,
  plan_start_at DATETIME NOT NULL,
  plan_end_at DATETIME NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'created',
  created_by BIGINT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_dispatch_orders_task_id (task_id),
  INDEX idx_dispatch_orders_status (status)
);

CREATE TABLE work_reports (
  report_id BIGINT PRIMARY KEY AUTO_INCREMENT,
  dispatch_id BIGINT NOT NULL,
  task_id BIGINT NOT NULL,
  report_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  qualified_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  defective_qty DECIMAL(18,3) NOT NULL DEFAULT 0,
  finish_dispatch TINYINT(1) NOT NULL DEFAULT 1,
  operator_id BIGINT NULL,
  remark VARCHAR(255) NULL,
  report_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_work_reports_dispatch_id (dispatch_id),
  INDEX idx_work_reports_task_id (task_id)
);
```