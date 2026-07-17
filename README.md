# ChipFlow — 半导体封测生产管理平台

> 一套面向半导体封装测试行业的轻量级生产管理平台，覆盖从订单录入、采购申请、生产排程、派工报工、质量检验、库存管理到财务对账的全业务闭环。

[![Vue 3](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vue.js)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?logo=typescript)](https://www.typescriptlang.org/)
[![Element Plus](https://img.shields.io/badge/Element%20Plus-2.x-409EFF?logo=element)](https://element-plus.org/)
[![Vite](https://img.shields.io/badge/Vite-7.x-646CFF?logo=vite)](https://vitejs.dev/)
[![License](https://img.shields.io/badge/License-Commercial-red)](#许可证)

---

## 目录

- [项目概述](#项目概述)
- [功能特性](#功能特性)
- [技术栈](#技术栈)
- [环境依赖](#环境依赖)
- [快速开始](#快速开始)
- [部署指南](#部署指南)
- [项目结构](#项目结构)
- [使用说明](#使用说明)
- [贡献指南](#贡献指南)
- [许可证](#许可证)

---

## 项目概述

**ChipFlow** 是针对半导体封装测试（封测）行业量身定制的生产管理平台，旨在解决传统 ERP 系统在半导体制造场景下适配性差、操作繁琐的问题。

核心目标：
- 建立从 **销售订单 → 生产排程 → 物料采购 → 派工报工 → 质量检验 → 产品入库/出库 → 财务对账** 的完整数据链路
- 提供生产进度看板、半成品追踪、库存预警等生产可视化能力
- 支持多角色权限体系（管理员、计划员、车间、质检、仓库）

> 本项目非传统 ERP，更偏向 **行业 MES（制造执行系统）+ WMS（仓库管理系统）** 的轻量化融合方案。

---

## 功能特性

### 订单管理
- 销售订单录入与查询
- 订单状态跟踪

### 销售财务
- 客户对账单管理（支持 Excel 精确导出）
- 客户单价表维护

### 采购管理
- 采购申请流程

### 生产管理（核心模块）
- **排产计划中心** — 集中制定生产计划
- **生产排程计划** — 可视化排程看板
- **派工计划中心** — 派工单生成与派发
- **今日任务** — 车间人员查看当日任务
- **报工与异常登记** — 生产退库、异常上报
- **半成品去向看板** — WIP 流转追踪
- **半成品明细** — WIP 库存详情
- **生产进度看板** — 实时进度可视化
- **派工单打印** — 支持南天打印机直连打印
- **工艺流程录入** — 生产工艺路线配置
- **工序用料维护** — BOM 工序物料定额

### 质量检验
- 检验报工录入
- 质检结果追溯

### 库存管理
- 产品入库 / 出库 / 退库
- 半成品库存管理
- 库存查询

### 材料管理
- 材料库存、入库、领料、退库
- 库存报警（低库存预警）
- 原辅材料查询

### 综合查询与报表
- 多维度综合查询
- 库存业务报表
- 生产单成本核算

### 基础信息
- 客户管理、产品资料
- 设备机台管理
- 班组人员管理
- 成本费率配置
- 合同评审管理

### 系统管理
- 用户管理、角色管理、菜单权限配置
- 多角色细粒度权限控制

---

## 技术栈

| 类别 | 技术 |
|------|------|
| **核心框架** | Vue 3 (Composition API + Script Setup) |
| **开发语言** | TypeScript |
| **构建工具** | Vite 7 |
| **UI 组件库** | Element Plus 2 |
| **状态管理** | Pinia 3 |
| **路由管理** | Vue Router 5 |
| **HTTP 请求** | Axios |
| **图表** | ECharts 6 |
| **国际化** | vue-i18n |
| **Excel 处理** | ExcelJS, SheetJS (xlsx) |
| **打印** | print-js, html2pdf.js |
| **CSS 预处理器** | Sass |
| **代码规范** | ESLint, vue-tsc |

---

## 环境依赖

### 前端
- **Node.js** >= 18.x
- **npm** >= 9.x（或 pnpm / yarn）

### 后端（配套服务）
- **Go** >= 1.21
- **MySQL** >= 8.0（推荐 Docker 容器化部署）
- **Redis**（可选，用于会话缓存）

---

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/LeYu-awa/ChipFlow.git
cd ChipFlow
```

### 2. 安装依赖

```bash
npm install
```

### 3. 配置环境变量

```bash
cp .env.local.example .env.local
```

编辑 `.env.local`，按实际环境配置后端 API 地址等参数。

### 4. 启动开发服务器

```bash
npm run dev
```

前端默认运行在 `http://localhost:5173`。

### 5. 构建生产版本

```bash
npm run build
```

构建产物输出至 `dist/` 目录。

### 6. 类型检查

```bash
npm run build:check   # TypeScript 类型检查 + 构建
```

---

## 部署指南

### 一键脚本部署（推荐）

项目提供 `scripts/erpctl.sh` 管理脚本，支持 Ubuntu/Debian 环境：

```bash
# 检测依赖
bash scripts/erpctl.sh doctor

# 安装缺失依赖
bash scripts/erpctl.sh install-env

# 配置环境变量
bash scripts/erpctl.sh setup-env

# 一键启动（MySQL容器 + 后端 + 前端）
bash scripts/erpctl.sh up
```

更多脚本用法见 [部署脚本说明](#) 或直接运行 `bash scripts/erpctl.sh --help`。

### Docker 部署

项目保留 `Dockerfile` 和 `Dockerfile.frontend`，支持容器化部署。

### Nginx + Systemd 部署

参考 `deploy/nginx/erp.conf.example` 和 `deploy/systemd/` 下的 service 模板文件。

---

## 项目结构

```
ChipFlow/
├── public/                    # 公共静态资源
│   └── nantian-print-proxy.exe
├── scripts/                   # 部署与运维脚本
│   ├── erpctl.sh              # 一键管理脚本
│   ├── seed_*.sql             # 测试数据脚本
│   └── fix_*.sql              # 数据修复脚本
├── deploy/                    # 部署配置
│   ├── nginx/
│   │   └── erp.conf.example
│   └── systemd/
│       ├── erp-backend.service
│       └── erp-frontend.service
├── backend/                   # 后端代码（Go）
│   ├── cmd/
│   └── ...
├── src/                       # 前端源代码
│   ├── api/                   # API 接口层
│   ├── assets/                # 静态资源（样式、图片等）
│   ├── components/            # 公共业务组件
│   ├── layout/                # 布局组件（侧边栏、顶栏等）
│   ├── locales/               # 国际化语言包
│   ├── router/                # 路由配置与权限守卫
│   ├── stores/                # Pinia 状态管理
│   ├── utils/                 # 工具函数
│   ├── views/                 # 页面视图
│   │   ├── basic/             # 基础信息管理
│   │   ├── home/              # 首页仪表盘
│   │   ├── inspection/        # 质量检验
│   │   ├── login/             # 登录页
│   │   ├── material/          # 材料管理
│   │   ├── order/             # 订单管理
│   │   ├── production/        # 生产管理（核心）
│   │   ├── purchase/          # 采购管理
│   │   ├── query/             # 综合查询与报表
│   │   ├── sales/             # 销售财务
│   │   ├── stock/             # 库存管理
│   │   ├── system/            # 系统管理
│   │   └── user/              # 用户设置
│   ├── App.vue                # 根组件
│   └── main.ts                # 应用入口
├── docs/                      # 项目文档
├── .env.local.example         # 环境变量模板
├── Dockerfile                 # 容器构建文件
├── LICENSE                    # 商业授权协议
├── package.json
└── README.md
```

---

## 使用说明

### 角色与权限

系统预设 5 种角色，登录后根据角色权限展示对应菜单：

| 角色 | 职责 |
|------|------|
| `ROLE_ADMIN` | 系统管理员，全部权限 |
| `ROLE_PLANNER` | 计划员，排产与生产计划 |
| `ROLE_WORKSHOP` | 车间，报工与任务执行 |
| `ROLE_QUALITY` | 质检，质量检验录入 |
| `ROLE_WAREHOUSE` | 仓库，库存管理 |

### 核心流程

```
销售订单录入
    ↓
生产排程计划
    ↓
采购申请 → 材料入库
    ↓
派工计划 → 车间报工
    ↓
质量检验
    ↓
产品入库 → 出库发货
    ↓
财务对账
```

### 数据导出

- **对账单**：支持 ExcelJS 精确模板导出，含完整边框与中文字段映射
- **报表**：库存报表、成本核算报表等支持 Excel 导出
- **打印**：派工单支持直连南天热敏打印机

---

## 贡献指南

感谢您对 ChipFlow 的关注。目前项目采用商业授权模式，贡献前请知悉：

1. **Fork 仓库** — 从 `main` 分支创建你的特性分支
2. **提交改动** — 确保代码通过 TypeScript 类型检查
3. **发起 Pull Request** — 描述改动的背景和内容
4. **代码审查** — 维护者会审查并给出反馈

### 开发规范

- 使用 Composition API + `<script setup>` 语法
- TypeScript 类型标注应尽量完整
- 组件命名采用 PascalCase
- 提交信息遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范

---

## 许可证

本项目采用 **商业授权许可协议**。

- **版权所有** © 2026 LeYu-awa
- **保留所有权利**

未经版权所有者的明确书面许可，任何个人或组织不得以任何形式复制、分发、修改或商业使用本软件。

如需获取授权，请联系：**1601528666@qq.com**

详细条款见 [LICENSE](./LICENSE) 文件。

---

> **ChipFlow** — 让半导体生产管理更简单。
