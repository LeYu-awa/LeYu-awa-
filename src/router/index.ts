import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import MainLayout from '../layout/MainLayout.vue'
import { useUserStore } from '../stores/user'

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
        path: 'order/query',
        name: 'OrderQuery',
        component: () => import('../views/order/OrderQuery.vue')
      },
      {
        path: 'production/dispatch',
        name: 'ProductionDispatch',
        component: () => import('../views/production/ProductionDispatch.vue')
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

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  const token = localStorage.getItem('token')
  
  if (to.meta.requiresAuth && !token) {
    next('/login')
  } else if (to.path === '/login' && token) {
    next('/')
  } else {
    next()
  }
})

export default router
