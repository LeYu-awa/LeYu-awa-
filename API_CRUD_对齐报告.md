# 前后端 CRUD 对齐报告

基于以下内容盘点：
- 前端路由与页面：`src/router/index.ts`、`src/views/**/*.vue`
- 后端已实现路由：`backend/routes/routes.go`

口径说明：
- 仅统计 CRUD（增/删/查/改）
- `导入/导出/打印/审批` 不纳入本次对齐
- 不新增假接口，只标注“已对齐/缺失/部分对齐”

## 1) 已对齐（后端已具备对应 CRUD 能力）

| 页面路由 | 页面 CRUD 意图 | 后端路由现状 | 结论 |
|---|---|---|---|
| `/basic/process` | 增/删/查/改 | `/api/process` + `/api/process/:id`（GET/POST/PUT/DELETE） | 已对齐 |
| `/production/process-flow-entry` | 增/删/查/改 | 复用 `/api/process` 全量 CRUD | 已对齐 |
| `/basic/customer` | 增/删/查/改 | `/api/customer` + `/api/customer/:id`（GET/POST/PUT/DELETE） | 已对齐 |
| `/basic/team` | 增/删/查 | `/api/team`（GET/POST）、`/api/team/:id/members`（GET）、`/api/employee`（POST/DELETE）、`/api/employee/batch`（POST） | 已对齐 |
| `/order/entry` | 增 | `/api/production_order`（POST） | 已对齐 |
| `/order/query` | 查/改/删 | `/api/production_order`（GET/PUT/DELETE）、`/api/production_order/query`（GET） | 已对齐 |
| `/basic/contract-review` | 增/改/查 | `/api/contract_review` + `/api/contract_review/:id`（GET/POST/PUT/DELETE） | 已对齐 |
| `/basic/contract-review-list` | 查/改 | `/api/contract_review`（GET）、`/api/contract_review/:id/issue`（PATCH） | 已对齐 |
| `/stock/in` | 增/查/改/删 | `/api/product_stock_in` + `/api/product_stock_in/:id`（GET/POST/PUT/DELETE），含 `/query` | 已对齐 |
| `/stock/out` | 增/查/改（状态） | `/api/stock/out/reference`、`/api/stock/out`、`/api/product_stock_out`（GET/POST）、`/api/product_stock_out/query`、`/api/product_stock_out/:id/approve`、`/api/product_stock_out/:id/complete`、`/api/product_stock_out/return` | 已对齐 |
| `/stock/query` | 查 | `/api/product_stock_in/query`、`/api/product_stock_out/query`、`/api/product_stock_out/available_stock` | 已对齐 |
| `/production/dispatch` | 增/查 | `/api/dispatch`（POST）、`/api/dispatch/reference`（GET）、`/api/work_order/options`（GET） | 已对齐 |
| `/production/pending-shipment` | 查/改（标记发货） | `/api/production/pending_shipment`（GET）、`/api/production/pending_shipment/ship`（POST） | 已对齐 |
| `/production/query` | 查 | `/api/production/query/dashboard`（GET） | 已对齐 |
| `/inspection/entry` | 查/增/改 | `/api/inspection`（GET/POST/PUT/DELETE）+ `/api/inspection/dispatch/:dispatchNo` | 已对齐 |
| `/material/in` | 增/查/改/删 | `/api/material/in`（GET/POST/PUT/DELETE） | 已对齐 |
| `/material/out` | 增/查/改/删 | `/api/material/out`（GET）、`/api/material/out/use`（POST）、`/api/material/out/return`（POST） | 已对齐 |
| `/material/stock` | 查/改 | `/api/material/stock`（GET）+ 通过 `/api/material/in/:id`（PUT）维护字段 | 已对齐 |
| `/material/query` | 查 | `/api/material/query`（GET） | 已对齐 |
| `/material/alarm` | 查/改 | `/api/material/alarm`（GET）+ 通过 `/api/material/in/:id`（PUT）维护最低库存/订购量 | 已对齐 |
| `/sales/statement` | 查 | `/api/sales/statement`（GET） | 已对齐 |

## 2) 部分对齐（后端有部分能力，但页面目标 CRUD 未完全覆盖）

| 页面路由 | 页面 CRUD 意图 | 后端现状 | 差距 |
|---|---|---|---|
| 暂无 | - | - | - |

## 3) 未对齐（页面存在 CRUD 诉求，但后端缺少对应模块路由）

| 页面路由 | 页面 CRUD 意图 | 后端现状 | 结论 |
|---|---|---|---|
| 暂无 | - | - | - |

## 4) 当前已完成并稳定可用的前端已接接口

以下接口已在前端 `src/api/*.ts` 调用并在后端实现：

- `POST /api/login`
- `POST /api/user/set_password`
- `GET /api/statistic/home/overview`
- `GET /api/statistic/sales_trend`
- `GET /api/statistic/sales_top_ten`
- `GET /api/process`
- `GET /api/process/:id`
- `POST /api/process`
- `PUT /api/process/:id`
- `DELETE /api/process/:id`
- `GET /api/work_order/options`
- `GET /api/dispatch/reference`
- `POST /api/dispatch`
- `GET /api/team`
- `GET /api/team/:id/members`
- `GET /api/stock/out/reference`
- `POST /api/stock/out`

新增（已落地后端，待前端接入调用）：

- `GET /api/contract_review`
- `GET /api/contract_review/:id`
- `POST /api/contract_review`
- `PUT /api/contract_review/:id`
- `DELETE /api/contract_review/:id`
- `PATCH /api/contract_review/:id/issue`
- `GET /api/inspection`
- `GET /api/inspection/dispatch/:dispatchNo`
- `POST /api/inspection`
- `PUT /api/inspection/:id`
- `DELETE /api/inspection/:id`
- `GET /api/production/pending_shipment`
- `POST /api/production/pending_shipment/ship`
- `GET /api/production/query/dashboard`
- `GET /api/material/in`
- `POST /api/material/in`
- `PUT /api/material/in/:id`
- `DELETE /api/material/in/:id`
- `GET /api/material/out`
- `POST /api/material/out/use`
- `POST /api/material/out/return`
- `GET /api/material/stock`
- `GET /api/material/query`
- `GET /api/material/alarm`
- `GET /api/sales/statement`

## 5) 下一步对齐顺序（仅 CRUD）

建议优先级：
1. 前端页面接入新增 API（inspection/material/sales）
2. 按页面反馈补充字段校验与默认值策略
3. 增加接口级联调用例（登录后全链路 CRUD）
