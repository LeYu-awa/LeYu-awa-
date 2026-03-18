# 铜陵智芯半导体生产管理 ERP

## 1. 项目简介
本项目是为铜陵智芯半导体有限公司定制开发的生产管理 ERP 系统前端部分。
系统涵盖订单管理、生产派工、质量检验、库存管理及基础信息管理等核心业务流程。

## 2. 技术栈
- **核心框架**: Vue 3 (Script Setup)
- **构建工具**: Vite
- **UI 组件库**: Element Plus
- **路由管理**: Vue Router
- **语言**: TypeScript

## 3. 功能模块
- **系统首页**: 业务导航、待办提醒
- **订单管理**: 订单录入、订单查询
- **生产管理**: 生产派工
- **质量检验**: 检验录入
- **库存管理**: 产品入库、产品出库
- **基础信息**: 客户管理、班组人员、工艺流程
- **综合查询**: 多维度数据报表

## 4. 本机脚本部署（推荐）

> 推荐模式：**前端 + 后端本机脚本运行，仅 MySQL 使用 Docker 容器**。

> 说明：仓库保留 `Dockerfile` / `Dockerfile.frontend`，但前后端容器化运行不再是默认推荐路径。

### 4.1 一次性环境准备（Ubuntu/Debian）

```bash
bash scripts/erpctl.sh doctor
bash scripts/erpctl.sh install-env
bash scripts/erpctl.sh setup-env
```

说明：
- `erpctl.sh doctor` 用于检测依赖是否齐全（docker、compose、go、node、npm、python3、curl，mysql client 可选）
- `erpctl.sh install-env` 自动安装缺失依赖（支持 Ubuntu/Debian；`INSTALL_PM2=1` 可选安装 pm2）
- `erpctl.sh setup-env` 从 `.env.local.example` 生成/修复 `.env.local`
- `.env.local` 已存在时不会覆盖，可重复执行

### 4.2 配置 `.env.local`

先复制模板并按服务器实际信息调整：

```bash
cp .env.local.example .env.local
```

关键字段：
- 数据库：`DATABASE_HOST` `DATABASE_PORT` `DATABASE_USER` `DATABASE_PASSWORD` `DATABASE_DB`
- 默认管理员：`DEFAULT_ADMIN_USERNAME` `DEFAULT_ADMIN_PASSWORD`
- 服务端口：`BACKEND_HOST` `BACKEND_PORT` `FRONTEND_PORT`
- 前端 API：`VITE_APP_BASE_API`
- MySQL 容器名：`MYSQL_CONTAINER_NAME`

### 4.3 一键启动（推荐）

```bash
bash scripts/erpctl.sh up
```

该命令会依次执行：
1. 环境变量初始化
2. MySQL 容器启动并等待健康状态
3. 后端本机启动（后台）
4. 前端本机启动（默认生产模式静态托管，后台）
5. 健康检查

可选参数：

```bash
# erpctl.sh up [frontend_mode] [frontend_run_mode] [backend_run_mode]
# frontend_mode: prod|dev
# run_mode: bg|fg
bash scripts/erpctl.sh up prod bg bg
```

### 4.4 状态查看与日志

```bash
bash scripts/erpctl.sh status
bash scripts/erpctl.sh logs backend
bash scripts/erpctl.sh logs frontend
bash scripts/erpctl.sh logs mysql
```

### 4.5 停止服务

```bash
bash scripts/erpctl.sh down
```

### 4.6 单独控制服务

```bash
# MySQL (Docker)
bash scripts/erpctl.sh mysql up
bash scripts/erpctl.sh mysql down

# Backend (local)
bash scripts/erpctl.sh backend up bg
bash scripts/erpctl.sh backend up fg
bash scripts/erpctl.sh backend down

# Frontend (local)
bash scripts/erpctl.sh frontend up prod bg
bash scripts/erpctl.sh frontend up dev fg
bash scripts/erpctl.sh frontend down

# Health
bash scripts/erpctl.sh health
```

### 4.7 服务器 systemd + nginx 模板（可选）

- systemd：
  - `deploy/systemd/erp-backend.service`
  - `deploy/systemd/erp-frontend.service`
- nginx：`deploy/nginx/erp.conf.example`

示例流程：

```bash
sudo cp deploy/systemd/erp-backend.service /etc/systemd/system/
sudo cp deploy/systemd/erp-frontend.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now erp-backend erp-frontend
```

### 4.8 常见故障排查

- 端口冲突（8080/8081/3306）
  - 现象：`assert_port_free` 报错端口占用
  - 处理：`bash scripts/erpctl.sh status` 定位后，停止冲突进程或改 `.env.local` 端口
- 权限不足（Docker）
  - 现象：`permission denied while trying to connect to the Docker daemon socket`
  - 处理：`sudo usermod -aG docker $USER` 后重新登录；或使用 sudo 执行脚本
- Docker 未启动
  - 现象：`docker compose up` 失败
  - 处理：`sudo systemctl enable --now docker`
- Node/Go 版本不匹配
  - 现象：构建或编译报语法/依赖错误
  - 处理：先运行 `bash scripts/erpctl.sh doctor`，再运行 `bash scripts/erpctl.sh install-env`
- 后端启动失败（数据库连通）
  - 现象：`backend health check failed`
  - 处理：`bash scripts/erpctl.sh logs mysql`、`bash scripts/erpctl.sh logs backend`，核对 `.env.local` 数据库配置

### 4.9 最短启动路径（新机器）

```bash
bash scripts/erpctl.sh install-env
bash scripts/erpctl.sh setup-env
bash scripts/erpctl.sh up
bash scripts/erpctl.sh status
```

## 5. 接口对接盘点

- 见 `API_CRUD_对齐报告.md`：包含“已对齐/部分对齐/未对齐”的 CRUD 映射清单。

## 6. 目录结构
```
src/
├── assets/        # 静态资源
├── components/    # 公共组件
├── layout/        # 布局组件
├── router/        # 路由配置
├── views/         # 页面视图
│   ├── basic/     # 基础信息
│   ├── home/      # 首页
│   ├── inspection/# 质量检验
│   ├── order/     # 订单管理
│   ├── production/# 生产管理
│   ├── query/     # 综合查询
│   └── stock/     # 库存管理
└── App.vue        # 根组件
```
