<template>
  <el-container class="layout-container" @mousemove="handleMouseMove" @mouseup="handleMouseUp">
    <!-- PC 端侧边栏 -->
    <div v-if="!isMobile" class="aside-wrapper" :style="{ width: isCollapse ? '64px' : asideWidth + 'px', flexShrink: 0 }">
      <el-aside width="100%" class="aside-container">
        <div class="logo">
          <img :src="logo" alt="logo" />
          <span v-show="!isCollapse">铜陵智芯半导体</span>
        </div>
        <el-menu
          :default-active="activeMenu"
          class="el-menu-vertical"
          :collapse="isCollapse"
          router
          background-color="transparent"
          text-color="#b0bec5"
          active-text-color="#ffffff"
        >
          <template v-for="menu in filteredMenus" :key="menu.title || menu.path">
            <el-menu-item v-if="menu.isSingle" :index="menu.path">
              <el-icon v-if="!isBase64Icon(menu.icon)" :class="menu.iconClass"><component :is="getMenuIcon(menu.icon)" /></el-icon>
              <el-icon v-else :class="menu.iconClass"><CustomIcon :src="menu.icon" /></el-icon>
              <span>{{ menu.title }}</span>
            </el-menu-item>
            <el-sub-menu v-else-if="menu.children && menu.children.length > 0" :index="menu.title">
              <template #title>
                <el-icon v-if="!isBase64Icon(menu.icon)" :class="menu.iconClass"><component :is="getMenuIcon(menu.icon)" /></el-icon>
                <el-icon v-else :class="menu.iconClass"><CustomIcon :src="menu.icon" /></el-icon>
                <span>{{ menu.title }}</span>
              </template>
              <el-menu-item v-for="child in menu.children" :key="child.path" :index="child.path">
                <el-icon v-if="!isBase64Icon(child.icon)" :class="child.iconClass"><component :is="getMenuIcon(child.icon)" /></el-icon>
                <el-icon v-else :class="child.iconClass"><CustomIcon :src="child.icon" /></el-icon>
                <span>{{ child.title }}</span>
              </el-menu-item>
            </el-sub-menu>
          </template>
        </el-menu>
      </el-aside>
      <div v-if="!isCollapse" class="resizer" @mousedown="handleMouseDown"></div>
    </div>

    <!-- 移动端侧边栏 (Drawer) -->
    <el-drawer
      v-else
      v-model="mobileDrawerVisible"
      direction="ltr"
      size="256px"
      :with-header="false"
      class="mobile-drawer"
    >
      <div class="logo">
        <img :src="logo" alt="logo" />
        <span>铜陵智芯半导体</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        class="el-menu-vertical"
        router
        background-color="transparent"
        text-color="#b0bec5"
        active-text-color="#ffffff"
        @select="mobileDrawerVisible = false"
      >
        <template v-for="menu in filteredMenus" :key="menu.title || menu.path">
          <el-menu-item v-if="menu.isSingle" :index="menu.path">
            <el-icon v-if="!isBase64Icon(menu.icon)" :class="menu.iconClass"><component :is="getMenuIcon(menu.icon)" /></el-icon>
            <el-icon v-else :class="menu.iconClass"><CustomIcon :src="menu.icon" /></el-icon>
            <span>{{ menu.title }}</span>
          </el-menu-item>
          <el-sub-menu v-else-if="menu.children && menu.children.length > 0" :index="menu.title">
            <template #title>
              <el-icon v-if="!isBase64Icon(menu.icon)" :class="menu.iconClass"><component :is="getMenuIcon(menu.icon)" /></el-icon>
              <el-icon v-else :class="menu.iconClass"><CustomIcon :src="menu.icon" /></el-icon>
              <span>{{ menu.title }}</span>
            </template>
            <el-menu-item v-for="child in menu.children" :key="child.path" :index="child.path">
              <el-icon v-if="!isBase64Icon(child.icon)" :class="child.iconClass"><component :is="getMenuIcon(child.icon)" /></el-icon>
              <el-icon v-else :class="child.iconClass"><CustomIcon :src="child.icon" /></el-icon>
              <span>{{ child.title }}</span>
            </el-menu-item>
          </el-sub-menu>
        </template>
      </el-menu>
    </el-drawer>

    <el-container>
      <el-header>
        <div class="header-content">
          <div class="header-left">
            <el-icon class="trigger" @click="handleToggle">
              <component :is="isCollapse && !isMobile ? Expand : Fold" />
            </el-icon>
            <el-breadcrumb v-if="!isMobile && breadcrumbs.length" class="header-breadcrumb" :separator-icon="ArrowRight">
              <el-breadcrumb-item v-for="item in breadcrumbs" :key="item">{{ item }}</el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-title">{{ isMobile ? '铜陵智芯' : '铜陵智芯半导体' }}</div>
          <el-dropdown @command="handleCommand" class="user-dropdown">
            <span class="el-dropdown-link user-info">
              <el-avatar :size="32" :icon="UserFilled" class="user-avatar" />
              <span v-show="!isMobile" class="username">{{ userInfo?.username || '用户' }} · {{ currentRoleLabel }}</span>
              <el-icon class="el-icon--right">
                <arrow-down />
              </el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="change_password">修改密码</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import {
  ArrowDown,
  ArrowRight,
  Avatar,
  Box,
  Calendar,
  Checked,
  Collection,
  Cpu,
  DataBoard,
  Document,
  DocumentChecked,
  Download,
  Edit,
  EditPen,
  Expand,
  Files,
  Fold,
  Goods,
  House,
  List,
  Menu,
  Money,
  Plus,
  PriceTag,
  Search,
  Setting,
  Ship,
  ShoppingCart,
  Timer,
  Upload,
  User,
  UserFilled,
  Warning
} from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'
import logo from '../assets/logo.png'
import CustomIcon from '../components/CustomIcon.vue'
import { ROLE_ADMIN, getRoleLabel, hasAnyRole, normalizeRoleName } from '@/constants/roles'

const menuIconMap = {
  Avatar,
  Box,
  Calendar,
  Checked,
  Collection,
  Cpu,
  DataBoard,
  Document,
  DocumentChecked,
  Download,
  Edit,
  EditPen,
  Files,
  Goods,
  House,
  List,
  Menu,
  Money,
  Plus,
  PriceTag,
  Search,
  Setting,
  Ship,
  ShoppingCart,
  Timer,
  Upload,
  User,
  Warning
} as const

const getMenuIcon = (icon: string) => menuIconMap[icon as keyof typeof menuIconMap] || Menu

const route = useRoute()

const isBase64Icon = (icon: string) => icon && (icon.startsWith('data:image') || icon.startsWith('iVBOR') || icon.startsWith('/9j/'))

const menuColorClassMap: Record<string, string> = {
  '系统首页': 'color-home',
  '订单管理': 'color-order',
  '销售财务': 'color-sales',
  '采购管理': 'color-purchase',
  '生产管理': 'color-production',
  '质量检验': 'color-inspection',
  '库存管理': 'color-inventory',
  '产品出入库管理': 'color-stock',
  '材料管理': 'color-material',
  '基础信息': 'color-basic',
  '综合查询': 'color-query',
  '系统管理': 'color-system'
}

const getIconClass = (title: unknown) => menuColorClassMap[String(title || '')] || ''

const menuOrderMap: Record<string, number> = {
  '系统首页': 1,
  '订单管理': 2,
  '生产管理': 3,
  '质量检验': 4,
  '产品出入库管理': 5,
  '材料管理': 6,
  '库存管理': 7,
  '采购管理': 8,
  '销售财务': 9,
  '综合查询': 10,
  '基础信息': 11,
  '系统管理': 12
}

const router = useRouter()
const userStore = useUserStore()
const { userInfo } = storeToRefs(userStore)

// 响应式状态
const isMobile = ref(false)
const mobileDrawerVisible = ref(false)
const isCollapse = ref(false)
const asideWidth = ref(256)
const isResizing = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth <= 768
  if (isMobile.value) {
    isCollapse.value = false
  }
}

const handleToggle = () => {
  if (isMobile.value) {
    mobileDrawerVisible.value = !mobileDrawerVisible.value
  } else {
    isCollapse.value = !isCollapse.value
  }
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})

// 获取用户角色名称，判断是否为管理员
const userRole = computed(() => {
  const userInfo = userStore.userInfo
  if (!userInfo) return ''
  if (userInfo.role?.role_name) return normalizeRoleName(userInfo.role.role_name)
  if (userInfo.role_name) return normalizeRoleName(userInfo.role_name)
  if (userInfo.role_id === 1) return ROLE_ADMIN
  return ''
})

const activeMenu = computed(() => route.path)

const breadcrumbs = computed(() => {
  const parentTitle = route.meta.parentTitle as string | undefined
  const currentTitle = route.meta.title as string | undefined
  return [parentTitle, currentTitle].filter(Boolean) as string[]
})

// 菜单过滤逻辑
const filteredMenus = computed(() => {
  const allRoutes = router.options.routes
  const mainRoute = allRoutes.find(r => r.path === '/')
  if (!mainRoute || !mainRoute.children) return []

  const currentRole = userRole.value
  const menus: any[] = []

  mainRoute.children.forEach(r => {
    // 过滤掉没有 meta、没有标题或标记隐藏的路由
    if (!r.meta || !r.meta.title || r.meta.hidden) return
    
    // 如果是管理员，不过滤权限；否则检查 roles
    if (currentRole !== ROLE_ADMIN && !hasAnyRole(currentRole, (r.meta.roles as string[] | undefined) || [])) {
      return
    }

    const parentTitle = r.meta.parentTitle as string
    // 如果没有父级标题，说明是顶级菜单项（如系统首页）
    if (!parentTitle) {
      menus.push({
        path: '/' + r.path,
        title: r.meta.title,
        icon: r.meta.icon,
        isSingle: true,
        iconClass: getIconClass(r.meta.title),
        sortIndex: menus.length
      })
      return
    }

    let parent = menus.find(item => item.title === parentTitle && !item.isSingle)
    if (!parent) {
      parent = { 
        title: parentTitle, 
        icon: r.meta.parentIcon || 'Menu', 
        iconClass: getIconClass(parentTitle),
        children: [],
        sortIndex: menus.length
      }
      menus.push(parent)
    }
    
    parent.children.push({
      path: '/' + r.path,
      title: r.meta.title,
      icon: r.meta.icon,
      iconClass: getIconClass(parentTitle)
    })
  })

  return menus.slice().sort((a, b) => {
    const orderA = menuOrderMap[String(a.title)] ?? Number.MAX_SAFE_INTEGER
    const orderB = menuOrderMap[String(b.title)] ?? Number.MAX_SAFE_INTEGER
    if (orderA !== orderB) {
      return orderA - orderB
    }
    return (a.sortIndex ?? 0) - (b.sortIndex ?? 0)
  })
})

const handleMouseDown = () => {
  isResizing.value = true
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none' // 防止拖拽时选中文本
}

const handleMouseMove = (e: MouseEvent) => {
  if (!isResizing.value) return
  
  let newWidth = e.clientX
  if (newWidth < 150) newWidth = 150
  if (newWidth > 500) newWidth = 500
  
  asideWidth.value = newWidth
}

const handleMouseUp = () => {
  if (isResizing.value) {
    isResizing.value = false
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
  }
}

const handleCommand = (command: string) => {
  if (command === 'logout') {
    userStore.logout()
    router.push('/login')
  } else if (command === 'change_password') {
    router.push('/user/set_password')
  }
}

const currentRoleLabel = computed(() => getRoleLabel(userRole.value, userStore.userInfo?.role_id))
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.aside-wrapper {
  position: relative;
  height: 100%;
  display: flex;
  transition: width 0.3s;
}

.aside-container {
  background: linear-gradient(180deg, #1e2a3a 0%, #172030 50%, #131b28 100%);
  z-index: 10;
  display: flex;
  flex-direction: column;
  overflow-x: hidden;
  overflow-y: auto;
  height: 100%;
}

.resizer {
  position: absolute;
  top: 0;
  right: -3px;
  width: 6px;
  height: 100%;
  cursor: col-resize;
  z-index: 20;
  background-color: transparent;
}

.resizer:hover,
.resizer:active {
  background-color: rgba(255, 255, 255, 0.1);
}

/* 隐藏侧边栏的滚动条但保留滚动功能 */
.aside-container::-webkit-scrollbar {
  display: none;
}
.aside-container {
  -ms-overflow-style: none;
  scrollbar-width: none;
}

.logo {
  height: 80px;
  padding: 0 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  cursor: pointer;
  font-weight: bold;
  overflow: hidden;
  white-space: nowrap;
  box-sizing: border-box;
  flex-shrink: 0;
  background: #1e2a3a;
}

.logo img {
  width: 44px;
  height: 44px;
  object-fit: contain;
  filter: none;
  transition: transform 0.25s ease;
}

.logo:hover img {
  transform: scale(1.03);
}

.logo span {
  color: #eef4f8;
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 2px;
}

.el-menu {
  border-right: none;
  flex: 1;
  padding: 8px 0;
}

:deep(.el-menu-item), :deep(.el-sub-menu__title) {
  height: 46px;
  line-height: 46px;
  color: #b0bec5;
  font-size: 16px;
  font-weight: 600;
  margin: 2px 8px;
  border-radius: 8px;
  transition: all 0.25s ease;
  letter-spacing: 0.4px;
}

:deep(.el-menu-item.is-active) {
  background: linear-gradient(135deg, rgba(80, 121, 158, 0.35) 0%, rgba(80, 121, 158, 0.18) 100%) !important;
  color: #ffffff !important;
  border-right: none;
  font-weight: 500;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
}

:deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: 0;
  top: 8px;
  bottom: 8px;
  width: 3px;
  background: #50799e;
  border-radius: 0 3px 3px 0;
}

:deep(.el-sub-menu__title:hover), :deep(.el-menu-item:hover) {
  color: #ffffff !important;
  background-color: rgba(255, 255, 255, 0.06);
  border-radius: 8px;
}

:deep(.el-sub-menu .el-menu-item) {
  height: 42px;
  line-height: 42px;
  font-size: 15px;
  font-weight: 600;
  padding-left: 48px !important;
}

:deep(.el-icon) {
  color: inherit;
}

/* Sub-menu 展开箭头 */
:deep(.el-sub-menu__icon-arrow) {
  color: rgba(255, 255, 255, 0.35);
}

:deep(.el-sub-menu.is-opened > .el-sub-menu__title) {
  color: #ffffff;
}

/* Header */
.el-header {
  background: #ffffff;
  border-bottom: 1px solid #e8eef5;
  box-shadow: 0 2px 10px rgba(30, 42, 58, 0.05);
  height: 64px;
  display: flex;
  align-items: center;
  padding: 0 24px;
  z-index: 5;
}

.header-content {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(280px, 1fr) auto minmax(220px, 1fr);
  align-items: center;
  gap: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  min-width: 0;
}

.trigger {
  width: 36px;
  height: 36px;
  font-size: 18px;
  cursor: pointer;
  transition: all 0.25s ease;
  margin-right: 16px;
  border-radius: 10px;
  color: #50799e;
  background-color: #f4f8fb;
}

.trigger:hover {
  color: #ffffff;
  background-color: #50799e;
}

.header-breadcrumb {
  min-width: 0;
  padding: 8px 14px;
  background: linear-gradient(135deg, #233448 0%, #1e2a3a 100%);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 999px;
  box-shadow: 0 3px 10px rgba(30, 42, 58, 0.12);
}

.header-breadcrumb :deep(.el-breadcrumb__item) {
  display: inline-flex;
  align-items: center;
}

.header-breadcrumb :deep(.el-breadcrumb__inner) {
  color: #b8c6d4;
  font-size: 13px;
  font-weight: 500;
}

.header-breadcrumb :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: #ffffff;
  font-weight: 700;
}

.header-breadcrumb :deep(.el-breadcrumb__separator) {
  color: #7890a6;
  margin: 0 8px;
}

.header-title {
  color: #2f4052;
  font-weight: 700;
  font-size: 19px;
  text-align: center;
  letter-spacing: 1px;
  white-space: nowrap;
}

.user-dropdown {
  justify-self: end;
}

.el-main {
  background-color: #f0f2f5;
  padding: 0;
  margin: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.el-main > div {
  flex: 1;
}

.el-dropdown-link {
  cursor: pointer;
  display: flex;
  align-items: center;
  padding: 0 12px;
  height: 40px;
  border-radius: 999px;
  background-color: #f7fafc;
  border: 1px solid #e6edf3;
  transition: all 0.25s ease;
}

.el-dropdown-link:hover {
  background-color: #eef5fa;
  border-color: #d7e5f0;
}

.user-avatar {
  background-color: #50799e;
  margin-right: 8px;
}

.username {
  font-size: 14px;
  color: #2f4052;
  margin-right: 4px;
  font-weight: 600;
}

/* 移动端样式适配 */
@media screen and (max-width: 768px) {
  .header-content {
    display: flex;
    justify-content: space-between;
    gap: 10px;
  }

  .header-title {
    font-size: 16px;
    flex: 1;
  }
  
  .trigger {
    margin-right: 10px;
  }
  
  .el-header {
    padding: 0 10px;
  }
}

:deep(.mobile-drawer) .el-drawer__body {
  padding: 0;
  display: flex;
  flex-direction: column;
}

:deep(.mobile-drawer) .el-drawer {
  background: linear-gradient(180deg, #1e2a3a 0%, #131b28 100%);
}

:deep(.mobile-drawer) .logo {
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

:deep(.mobile-drawer) .el-menu-vertical {
  background: transparent;
}

/* 图标颜色 - 深色背景下提亮 */
.color-home { color: #7fb0d4 !important; }
.color-order { color: #f0c16c !important; }
.color-sales { color: #95d76b !important; }
.color-purchase { color: #f79090 !important; }
.color-production { color: #6cb4ff !important; }
.color-inspection { color: #b794f6 !important; }
.color-inventory { color: #38e08f !important; }
.color-stock { color: #4dd8e5 !important; }
.color-material { color: #ff9670 !important; }
.color-basic { color: #ffd166 !important; }
.color-query { color: #5ecdb8 !important; }
.color-system { color: #ff8ac8 !important; }

:deep(.el-menu-item.is-active) .color-home,
:deep(.el-menu-item.is-active) .color-order,
:deep(.el-menu-item.is-active) .color-sales,
:deep(.el-menu-item.is-active) .color-purchase,
:deep(.el-menu-item.is-active) .color-production,
:deep(.el-menu-item.is-active) .color-inspection,
:deep(.el-menu-item.is-active) .color-inventory,
:deep(.el-menu-item.is-active) .color-stock,
:deep(.el-menu-item.is-active) .color-material,
:deep(.el-menu-item.is-active) .color-basic,
:deep(.el-menu-item.is-active) .color-query,
:deep(.el-menu-item.is-active) .color-system {
  opacity: 1;
  filter: brightness(1.15);
}
</style>
