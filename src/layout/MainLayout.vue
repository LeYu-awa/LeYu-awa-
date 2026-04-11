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
          background-color="#fff"
          text-color="#6e6e6e"
          active-text-color="#50799e"
        >
          <template v-for="menu in filteredMenus" :key="menu.title || menu.path">
            <el-menu-item v-if="menu.isSingle" :index="menu.path">
              <el-icon><component :is="menu.icon" /></el-icon>
              <span>{{ menu.title }}</span>
            </el-menu-item>
            <el-sub-menu v-else-if="menu.children && menu.children.length > 0" :index="menu.title">
              <template #title>
                <el-icon><component :is="menu.icon" /></el-icon>
                <span>{{ menu.title }}</span>
              </template>
              <el-menu-item v-for="child in menu.children" :key="child.path" :index="child.path">
                <el-icon><component :is="child.icon" /></el-icon>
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
        background-color="#fff"
        text-color="#6e6e6e"
        active-text-color="#50799e"
        @select="mobileDrawerVisible = false"
      >
        <template v-for="menu in filteredMenus" :key="menu.title || menu.path">
          <el-menu-item v-if="menu.isSingle" :index="menu.path">
            <el-icon><component :is="menu.icon" /></el-icon>
            <span>{{ menu.title }}</span>
          </el-menu-item>
          <el-sub-menu v-else-if="menu.children && menu.children.length > 0" :index="menu.title">
            <template #title>
              <el-icon><component :is="menu.icon" /></el-icon>
              <span>{{ menu.title }}</span>
            </template>
            <el-menu-item v-for="child in menu.children" :key="child.path" :index="child.path">
              <el-icon><component :is="child.icon" /></el-icon>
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
          </div>
          <div class="header-title">{{ isMobile ? '铜陵智芯' : '铜陵智芯半导体' }}</div>
          <el-dropdown @command="handleCommand" class="user-dropdown">
            <span class="el-dropdown-link user-info">
              <el-avatar :size="32" :icon="UserFilled" class="user-avatar" />
              <span v-show="!isMobile" class="username">{{ userInfo?.username || '用户' }}</span>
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
  HomeFilled,
  Tools,
  Checked,
  Box,
  Setting,
  Search,
  ArrowDown,
  Expand,
  Fold,
  Files,
  Money,
  UserFilled
} from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'
import logo from '../assets/logo.png'

const route = useRoute()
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
  if (!userInfo) return 'user'
  
  // 1. 优先检查 role 对象的 role_name
  if (userInfo.role?.role_name === 'admin') return 'admin'
  
  // 2. 检查直接的 role_name 属性
  if (userInfo.role_name === 'admin') return 'admin'
  
  // 3. 最后兜底检查 role_id (假设 1 是 admin)
  return userInfo.role_id === 1 ? 'admin' : 'user'
})

const activeMenu = computed(() => route.path)

// 菜单过滤逻辑
const filteredMenus = computed(() => {
  const allRoutes = router.options.routes
  const mainRoute = allRoutes.find(r => r.path === '/')
  if (!mainRoute || !mainRoute.children) return []

  const currentRole = userRole.value
  const menus: any[] = []

  mainRoute.children.forEach(r => {
    // 过滤掉没有 meta 或 meta.title 的路由
    if (!r.meta || !r.meta.title) return
    
    // 如果是管理员，不过滤权限；否则检查 roles
    if (currentRole !== 'admin') {
      if (r.meta.roles && !(r.meta.roles as string[]).includes(currentRole)) {
        return
      }
    }

    const parentTitle = r.meta.parentTitle as string
    // 如果没有父级标题，说明是顶级菜单项（如系统首页）
    if (!parentTitle) {
      menus.push({
        path: '/' + r.path,
        title: r.meta.title,
        icon: r.meta.icon,
        isSingle: true // 标记为独立菜单项
      })
      return
    }

    let parent = menus.find(item => item.title === parentTitle && !item.isSingle)
    if (!parent) {
      parent = { 
        title: parentTitle, 
        icon: r.meta.parentIcon || 'Menu', 
        children: [] 
      }
      menus.push(parent)
    }
    
    parent.children.push({
      path: '/' + r.path,
      title: r.meta.title,
      icon: r.meta.icon
    })
  })

  return menus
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
  background-color: #fff;
  box-shadow: 1px 0px 10px rgba(119, 119, 119, 0.27);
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
  background-color: #e4e7ed;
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
  height: 64px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  border-bottom: 1px solid rgba(102, 102, 102, 0.13);
  cursor: pointer;
  font-weight: bold;
  overflow: hidden;
  white-space: nowrap;
  box-sizing: border-box;
}

.logo img {
  width: 60px;
  margin-left: 8px;
  margin-top: -6px;
}

.logo span {
  color: #50799e;
  margin-left: 6px;
  font-size: 14px;
  white-space: nowrap;
}

.el-menu {
  border-right: none;
  flex: 1;
}

:deep(.el-menu-item), :deep(.el-sub-menu__title) {
  height: 40px;
  line-height: 40px;
  color: #6e6e6e;
  font-size: 14px;
  margin-bottom: 4px;
}

:deep(.el-menu-item.is-active) {
  background-color: #D1DADE !important;
  color: #50799e !important;
  border-right: 3px solid #50799e;
}

:deep(.el-sub-menu__title:hover), :deep(.el-menu-item:hover) {
  color: #50799e !important;
  background-color: transparent; 
}

:deep(.el-icon) {
  color: inherit;
}

.el-header {
  background-color: #fff;
  border-bottom: 1px solid rgba(102, 102, 102, 0.13);
  height: 64px;
  display: flex;
  align-items: center;
  padding: 0 20px;
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
}

.trigger {
  font-size: 18px;
  cursor: pointer;
  transition: color 0.3s;
  margin-right: 20px;
}

.trigger:hover {
  color: #50799e;
}

.header-title {
  color: #50799e;
  font-weight: bold;
  font-size: 20px;
  flex: 1;
  text-align: center;
}

.el-main {
  background-color: #fff;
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
  padding: 0 10px;
  height: 100%;
  transition: all 0.3s;
}

.el-dropdown-link:hover {
  background-color: #f5f7fa;
}

.user-avatar {
  background-color: #50799e;
  margin-right: 8px;
}

.username {
  font-size: 14px;
  color: #606266;
  margin-right: 4px;
}

/* 移动端样式适配 */
@media screen and (max-width: 768px) {
  .header-title {
    font-size: 16px;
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
</style>
