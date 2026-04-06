import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import MainLayout from '../layout/MainLayout.vue'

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
    redirect: '/',
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Home',
        component: () => import('../views/home/HomeView.vue')
      },
      {
        path: 'order/entry',
        name: 'OrderEntry',
        component: () => import('../views/order/OrderEntry.vue')
      },
      {
        path: 'sales/statement',
        name: 'Statement',
        component: () => import('../views/sales/Statement.vue')
      },
      {
        path: 'sales/customer-price',
        name: 'CustomerPrice',
        component: () => import('../views/sales/CustomerPriceList.vue')
      },
      {
        path: 'production/pending-shipment',
        name: 'PendingShipment',
        component: () => import('../views/production/PendingShipment.vue')
      },
      {
        path: 'production/plan',
        name: 'ProductionPlan',
        component: () => import('../views/production/ProductionPlan.vue')
      },
      {
        path: 'production/today-dispatch',
        name: 'TodayDispatch',
        component: () => import('../views/production/TodayDispatch.vue')
      },
      {
        path: 'production/dispatch',
        name: 'ProductionDispatch',
        component: () => import('../views/production/ProductionDispatch.vue')
      },
      {
        path: 'production/sales-query',
        name: 'SalesOrderQuery',
        component: () => import('../views/production/SalesOrderQuery.vue')
      },
      {
        path: 'production/task-query',
        name: 'ProductionTaskQuery',
        component: () => import('../views/production/ProductionTaskQuery.vue')
      },
      {
        path: 'production/process-flow-entry',
        name: 'ProcessFlowEntry',
        component: () => import('../views/production/ProcessFlowEntry.vue')
      },
      {
        path: 'production/process-route',
        name: 'ProcessRouteConfig',
        component: () => import('../views/production/ProcessRouteConfig.vue')
      },
      {
        path: 'production/process-params',
        name: 'ProcessParamConfig',
        component: () => import('../views/production/ProcessParamConfig.vue')
      },
      {
        path: 'inspection/entry',
        name: 'InspectionEntry',
        component: () => import('../views/inspection/InspectionEntry.vue')
      },
      {
        path: 'stock/in',
        name: 'ProductStockIn',
        component: () => import('../views/stock/ProductStockIn.vue')
      },
      {
        path: 'stock/out',
        name: 'ProductStockOut',
        component: () => import('../views/stock/ProductStockOut.vue')
      },
      {
        path: 'stock/query',
        name: 'ProductQuery',
        component: () => import('../views/stock/ProductQuery.vue')
      },
      {
        path: 'material/stock',
        name: 'MaterialStock',
        component: () => import('../views/material/MaterialStock.vue')
      },
      {
        path: 'material/in',
        name: 'MaterialIn',
        component: () => import('../views/material/MaterialIn.vue')
      },
      {
        path: 'material/out',
        name: 'MaterialOut',
        component: () => import('../views/material/MaterialOut.vue')
      },
      {
        path: 'material/alarm',
        name: 'StockAlarm',
        component: () => import('../views/material/StockAlarm.vue')
      },
      {
        path: 'material/query',
        name: 'MaterialQuery',
        component: () => import('../views/material/MaterialQuery.vue')
      },
      {
        path: 'basic/customer',
        name: 'CustomerManagement',
        component: () => import('../views/basic/CustomerManagement.vue')
      },
      {
        path: 'basic/team',
        name: 'TeamManagement',
        component: () => import('../views/basic/TeamManagement.vue')
      },
      {
        path: 'basic/process',
        name: 'ProcessManagement',
        component: () => import('../views/basic/ProcessManagement.vue')
      },
      {
        path: 'basic/contract-review',
        name: 'ContractReview',
        component: () => import('../views/basic/ContractReview.vue')
      },
      {
        path: 'basic/contract-review-list',
        name: 'ContractReviewList',
        component: () => import('../views/basic/ContractReviewList.vue')
      },
      {
        path: 'query/comprehensive',
        name: 'ComprehensiveQuery',
        component: () => import('../views/query/ComprehensiveQuery.vue')
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  
  if (to.meta.requiresAuth && !token) {
    return '/login'
  } else if (to.path === '/login' && token) {
    return '/'
  } else {
    return true
  }
})

export default router
