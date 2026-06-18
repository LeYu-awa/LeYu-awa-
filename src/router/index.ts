import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import MainLayout from '../layout/MainLayout.vue'
import {
  ROLE_ADMIN,
  ROLE_PLANNER,
  ROLE_WORKSHOP,
  ROLE_QUALITY,
  ROLE_WAREHOUSE,
} from '@/constants/roles'

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/login/LoginView.vue')
  },
  {
    path: '/user/set_password',
    name: 'SetPassword',
    component: () => import('../views/user/SetPassword.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/',
    component: MainLayout,
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        redirect: '/home'
      },
      {
        path: 'home',
        name: 'Home',
        component: () => import('../views/home/HomeView.vue'),
        meta: { title: '系统首页', icon: 'House', roles: [ROLE_ADMIN, ROLE_PLANNER, ROLE_WORKSHOP, ROLE_QUALITY, ROLE_WAREHOUSE] }
      },
      {
        path: 'order/entry',
        name: 'OrderEntry',
        component: () => import('../views/order/OrderEntry.vue'),
        meta: { title: '订单录入', icon: 'Plus', parentTitle: '订单管理', parentIcon: 'ShoppingCart', roles: ['admin'] }
      },
      {
        path: 'sales/statement',
        name: 'Statement',
        component: () => import('../views/sales/Statement.vue'),
        meta: { title: '对账单管理', icon: 'Document', parentTitle: '销售财务', parentIcon: 'Money', roles: ['admin'] }
      },
      {
        path: 'sales/customer-price',
        name: 'CustomerPrice',
        component: () => import('../views/sales/CustomerPriceList.vue'),
        meta: { title: '客户单价表', icon: 'PriceTag', parentTitle: '销售财务', parentIcon: 'Money', roles: ['admin'] }
      },
      {
        path: 'purchase/request',
        name: 'PurchaseRequest',
        component: () => import('../views/purchase/PurchaseRequest.vue'),
        meta: { title: '采购申请', icon: 'ShoppingCart', parentTitle: '采购管理', parentIcon: 'Goods', roles: ['admin'] }
      },
      {
        path: 'production/scheduling-center',
        name: 'SchedulingCenter',
        component: () => import('../views/production/SchedulingCenter.vue'),
        meta: { title: '排产计划中心', icon: 'List', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'production'] }
      },
      {
        path: 'production/plan',
        name: 'ProductionPlan',
        component: () => import('../views/production/ProductionPlan.vue'),
        meta: { title: '生产排程计划', icon: 'Calendar', parentTitle: '生产管理', parentIcon: 'List', roles: [ROLE_ADMIN, ROLE_PLANNER] }
      },
      {
        path: 'production/dispatch-center',
        name: 'DispatchCenter',
        component: () => import('../views/production/DispatchCenter.vue'),
        meta: { title: '派工计划中心', icon: 'Checked', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'production'] }
      },
      {
        path: 'production/today-task',
        name: 'TodayTask',
        component: () => import('../views/production/TodayTask.vue'),
        meta: { title: '今日任务', icon: 'Timer', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'production'] }
      },
      {
        path: 'production/reporting',
        name: 'ReportingOperation',
        component: () => import('../views/production/ReportingOperation.vue'),
        meta: { title: '生产退库/异常登记', icon: 'EditPen', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'quality', 'production', 'workshop'] }
      },
      {
        path: 'production/wip-order-board',
        name: 'WipOrderBoard',
        component: () => import('../views/production/WipOrderBoard.vue'),
        meta: { title: '半成品去向看板', icon: 'DataBoard', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'quality', 'production', 'workshop'] }
      },
      {
        path: 'production/wip-detail',
        name: 'WipDetailByOrder',
        component: () => import('../views/stock/WipManagement.vue'),
        meta: { title: '半成品明细', icon: 'Files', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'quality', 'production', 'workshop'] }
      },
      {
        path: 'production/task-query',
        name: 'ProductionTaskQuery',
        component: () => import('../views/production/ProductionTaskQuery.vue'),
        meta: { title: '报工记录查询', icon: 'Search', parentTitle: '生产管理', parentIcon: 'List', roles: [ROLE_ADMIN, ROLE_QUALITY] }
      },
      {
        path: 'production/dashboard',
        name: 'WorkshopDashboard',
        redirect: '/production/today-task'
      },
      {
        path: 'production/progress-board',
        name: 'ProgressBoard',
        component: () => import('../views/production/ProgressBoard.vue'),
        meta: { title: '生产进度看板', icon: 'DataLine', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'production'] }
      },
      {
        path: 'inspection/entry',
        name: 'InspectionEntry',
        component: () => import('../views/inspection/InspectionEntry.vue'),
        meta: { title: '检验报工', icon: 'EditPen', parentTitle: '质量检验', parentIcon: 'Checked', roles: ['admin', 'quality'] }
      },
      {
        path: 'production/sales-query',
        name: 'SalesOrderQuery',
        component: () => import('../views/production/SalesOrderQuery.vue'),
        meta: { title: '销售订单查询', icon: 'Files', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin'] }
      },
      {
        path: 'production/pending-shipment',
        name: 'PendingShipment',
        component: () => import('../views/production/PendingShipment.vue'),
        meta: { title: '待发货明细', icon: 'Ship', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin'] }
      },
      {
        path: 'production/dispatch-print',
        name: 'DispatchPrint',
        component: () => import('../views/production/DispatchPrint.vue'),
        meta: { title: '派工单打印', icon: 'Printer', parentTitle: '生产管理', parentIcon: 'List', roles: ['admin', 'production'] }
      },
      {
        path: 'production/process-flow-entry',
        name: 'ProcessFlowEntry',
        component: () => import('../views/production/ProcessFlowEntry.vue'),
        meta: { title: '工艺流程录入', icon: 'Edit', parentTitle: '生产管理', parentIcon: 'List', roles: [ROLE_ADMIN, ROLE_PLANNER] }
      },
      {
        path: 'production/process-material-rule',
        name: 'ProcessMaterialRule',
        component: () => import('../views/production/ProcessMaterialRule.vue'),
        meta: { title: '工序用料维护', icon: 'Goods', parentTitle: '生产管理', parentIcon: 'List', roles: [ROLE_ADMIN, ROLE_PLANNER] }
      },
      {
        path: 'stock/stock',
        name: 'ProductStock',
        component: () => import('../views/stock/ProductStock.vue'),
        meta: { title: '产品库存', icon: 'Box', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin'] }
      },
      {
        path: 'stock/in',
        name: 'ProductStockIn',
        component: () => import('../views/stock/ProductStockIn.vue'),
        meta: { title: '产品入库', icon: 'Download', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin', 'quality', 'warehouse'] }
      },
      {
        path: 'stock/out',
        name: 'ProductStockOut',
        component: () => import('../views/stock/ProductStockOut.vue'),
        meta: { title: '产品出库', icon: 'Upload', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin'] }
      },
      {
        path: 'stock/return',
        name: 'ProductStockReturn',
        component: () => import('../views/stock/ProductStockOut.vue'),
        meta: { title: '产品退库', icon: 'RefreshLeft', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin'] }
      },
      {
        path: 'stock/query',
        name: 'ProductQuery',
        component: () => import('../views/stock/ProductQuery.vue'),
        meta: { title: '产品查询', icon: 'Search', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin'] }
      },
      {
        path: 'stock/wip',
        name: 'WipManagement',
        component: () => import('../views/stock/WipManagement.vue'),
        meta: { title: '半成品库存', icon: 'Files', parentTitle: '库存管理', parentIcon: 'Box', roles: ['admin', 'warehouse', 'production', 'workshop'] }
      },
      {
        path: 'material/stock',
        name: 'MaterialStock',
        component: () => import('../views/material/MaterialStock.vue'),
        meta: { title: '材料库存', icon: 'List', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'material/in',
        name: 'MaterialIn',
        component: () => import('../views/material/MaterialIn.vue'),
        meta: { title: '材料入库', icon: 'Download', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'material/out',
        name: 'MaterialOut',
        component: () => import('../views/material/MaterialOut.vue'),
        meta: { title: '生产领料', icon: 'Upload', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE, ROLE_WORKSHOP] }
      },
      {
        path: 'material/return',
        name: 'MaterialReturn',
        component: () => import('../views/material/MaterialReturn.vue'),
        meta: { title: '材料退库', icon: 'RefreshLeft', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'material/alarm',
        name: 'StockAlarm',
        component: () => import('../views/material/StockAlarm.vue'),
        meta: { title: '库存报警', icon: 'Warning', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'material/query',
        name: 'MaterialQuery',
        component: () => import('../views/material/MaterialQuery.vue'),
        meta: { title: '原辅材料查询', icon: 'Search', parentTitle: '材料管理', parentIcon: 'Files', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'query/comprehensive',
        name: 'ComprehensiveQuery',
        component: () => import('../views/query/ComprehensiveQuery.vue'),
        meta: { title: '综合查询', icon: 'Search', parentTitle: '综合查询', parentIcon: 'Search', roles: [ROLE_ADMIN] }
      },
      {
        path: 'query/inventory-business-report',
        name: 'InventoryBusinessReport',
        component: () => import('../views/query/InventoryBusinessReport.vue'),
        meta: { title: '库存统计报表', icon: 'DataAnalysis', parentTitle: '综合查询', parentIcon: 'Search', roles: [ROLE_ADMIN, ROLE_WAREHOUSE] }
      },
      {
        path: 'query/production-order-cost-report',
        name: 'ProductionOrderCostReport',
        component: () => import('../views/query/ProductionOrderCostReport.vue'),
        meta: { title: '生产单成本核算', icon: 'DataAnalysis', parentTitle: '综合查询', parentIcon: 'Search', roles: [ROLE_ADMIN, ROLE_WAREHOUSE, 'production'] }
      },
      {
        path: 'basic/customer',
        name: 'CustomerManagement',
        component: () => import('../views/basic/CustomerManagement.vue'),
        meta: { title: '客户管理', icon: 'User', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/product',
        name: 'ProductManagement',
        component: () => import('../views/basic/ProductManagement.vue'),
        meta: { title: '产品资料', icon: 'Box', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/equipment',
        name: 'EquipmentManagement',
        component: () => import('../views/basic/EquipmentManagement.vue'),
        meta: { title: '设备机台管理', icon: 'Cpu', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/production-cost-rate',
        name: 'ProductionCostRateManagement',
        component: () => import('../views/basic/ProductionCostRateManagement.vue'),
        meta: { title: '成本费率配置', icon: 'Histogram', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/team',
        name: 'TeamManagement',
        component: () => import('../views/basic/TeamManagement.vue'),
        meta: { title: '班组人员', icon: 'Avatar', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/contract-review',
        name: 'ContractReview',
        component: () => import('../views/basic/ContractReview.vue'),
        meta: { title: '合同评审表', icon: 'DocumentChecked', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'basic/contract-review-list',
        name: 'ContractReviewList',
        component: () => import('../views/basic/ContractReviewList.vue'),
        meta: { title: '合同评审', icon: 'Collection', parentTitle: '基础信息', parentIcon: 'Setting', roles: [ROLE_ADMIN] }
      },
      {
        path: 'system/user',
        name: 'UserManagement',
        component: () => import('../views/system/UserManagement.vue'),
        meta: { title: '用户管理', icon: 'User', parentTitle: '系统管理', parentIcon: 'Tools', roles: [ROLE_ADMIN] }
      },
      {
        path: 'system/role',
        name: 'RoleManagement',
        component: () => import('../views/system/RoleManagement.vue'),
        meta: { title: '角色管理', icon: 'Lock', parentTitle: '系统管理', parentIcon: 'Tools', roles: [ROLE_ADMIN] }
      },
      {
        path: 'system/menu',
        name: 'MenuManagement',
        component: () => import('../views/system/MenuManagement.vue'),
        meta: { title: '菜单管理', icon: 'Menu', parentTitle: '系统管理', parentIcon: 'Tools', roles: [ROLE_ADMIN] }
      },
    ]
  }
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.requiresAuth && !token) {
    next('/login')
    return
  }
  next()
})

export default router