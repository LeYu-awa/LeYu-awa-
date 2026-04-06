<template>
  <el-container class="layout-container" @mousemove="handleMouseMove" @mouseup="handleMouseUp">
    <div class="aside-wrapper" :style="{ width: isCollapse ? '64px' : asideWidth + 'px', flexShrink: 0 }">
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
        <el-menu-item index="/">
          <el-icon><HomeFilled /></el-icon>
          <span>系统首页</span>
        </el-menu-item>
        <el-sub-menu index="2">
          <template #title>
            <el-icon><Tickets /></el-icon>
            <span>订单管理</span>
          </template>
          <el-menu-item index="/order/entry">订单录入</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/sales">
          <template #title>
            <el-icon><Money /></el-icon>
            <span>销售管理</span>
          </template>
          <el-menu-item index="/sales/statement">对账单</el-menu-item>
          <el-menu-item index="/sales/customer-price">客户价格表单</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/production">
          <template #title>
            <el-icon><Tools /></el-icon>
            <span>生产管理</span>
          </template>
          <el-menu-item index="/production/pending-shipment">生产任务</el-menu-item>
          <el-menu-item index="/production/plan">生产排程计划</el-menu-item>
          <el-menu-item index="/production/today-dispatch">今日待派工</el-menu-item>
          <el-menu-item index="/production/sales-query">销售订单查询</el-menu-item>
          <el-menu-item index="/production/task-query">生产查询</el-menu-item>
          <el-menu-item index="/production/process-flow-entry">工艺流程录入</el-menu-item>
          <el-menu-item index="/production/process-route">工艺路线配置</el-menu-item>
          <el-menu-item index="/production/process-params">工艺参数配置</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/inspection">
          <template #title>
            <el-icon><Checked /></el-icon>
            <span>质量检验</span>
          </template>
          <el-menu-item index="/inspection/entry">检验录入</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/stock">
          <template #title>
            <el-icon><Box /></el-icon>
            <span>库存管理</span>
          </template>
          <el-menu-item index="/stock/in">产品入库</el-menu-item>
          <el-menu-item index="/stock/out">产品出库</el-menu-item>
          <el-menu-item index="/stock/query">产品查询</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/material">
          <template #title>
            <el-icon><Files /></el-icon>
            <span>材料管理</span>
          </template>
          <el-menu-item index="/material/stock">材料库存量</el-menu-item>
          <el-menu-item index="/material/in">材料入库</el-menu-item>
          <el-menu-item index="/material/out">材料领用</el-menu-item>
          <el-menu-item index="/material/alarm">库存报警</el-menu-item>
          <el-menu-item index="/material/query">主-辅材料查询</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/basic">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>基础信息</span>
          </template>
          <el-menu-item index="/basic/customer">客户管理</el-menu-item>
          <el-menu-item index="/basic/team">班组人员</el-menu-item>
          <el-menu-item index="/basic/process">工艺流程</el-menu-item>
          <el-menu-item index="/basic/contract-review-list">合同评审</el-menu-item>
        </el-sub-menu>
        <el-menu-item index="/query/comprehensive">
          <el-icon><Search /></el-icon>
          <span>综合查询</span>
        </el-menu-item>
      </el-menu>
      </el-aside>
      <div 
        v-if="!isCollapse" 
        class="resizer" 
        @mousedown="handleMouseDown"
      ></div>
    </div>
    <el-container>
      <el-header>
        <div class="header-content">
          <div class="header-left">
            <el-icon class="trigger" @click="toggleCollapse">
              <component :is="isCollapse ? Expand : Fold" />
            </el-icon>
          </div>
          <div class="header-title">铜陵智芯半导体</div>
          <el-dropdown @command="handleCommand" class="user-dropdown">
            <span class="el-dropdown-link user-info">
              <el-avatar :size="32" :icon="UserFilled" class="user-avatar" />
              <span class="username">{{ userInfo?.username || '用户' }}</span>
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
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import {
  HomeFilled,
  List,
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

const activeMenu = computed(() => route.path)
const isCollapse = ref(false)
const asideWidth = ref(256)
const isResizing = ref(false)

const toggleCollapse = () => {
  isCollapse.value = !isCollapse.value
}

// 拖拽相关逻辑
const handleMouseDown = (e: MouseEvent) => {
  isResizing.value = true
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none' // 防止拖拽时选中文本
}

const handleMouseMove = (e: MouseEvent) => {
  if (!isResizing.value) return
  
  let newWidth = e.clientX
  // 限制最小和最大宽度，将最小宽度从 200 改为 150，允许向左拉伸更多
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
  right: -3px; /* 稍微往外一点，方便鼠标抓取 */
  width: 6px;
  height: 100%;
  cursor: col-resize;
  z-index: 20;
  background-color: transparent;
}

.resizer:hover,
.resizer:active {
  background-color: #e4e7ed; /* 浅灰色 */
}

/* 隐藏侧边栏的滚动条但保留滚动功能 */
.aside-container::-webkit-scrollbar {
  display: none; /* Chrome Safari */
}
.aside-container {
  -ms-overflow-style: none; /* IE 10+ */
  scrollbar-width: none; /* Firefox */
}

.logo {
  height: 64px;
  padding: 0 16px; /* 去掉上下 padding，避免撑破 64px */
  display: flex;
  align-items: center;
  border-bottom: 1px solid rgba(102, 102, 102, 0.13);
  cursor: pointer;
  font-weight: bold;
  overflow: hidden;
  white-space: nowrap;
  box-sizing: border-box; /* 确保 height: 64px 包含 border 和 padding */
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

/* Override menu item styles to match Ant Design Vue (mini-erp) */
:deep(.el-menu-item), :deep(.el-sub-menu__title) {
  height: 40px;
  line-height: 40px;
  color: #6e6e6e; /* Match mini-erp text-color */
  font-size: 14px;
  margin-bottom: 4px; /* Match mini-erp margin */
}

:deep(.el-menu-item.is-active) {
  background-color: #D1DADE !important; /* Match mini-erp active background from screenshot */
  color: #50799e !important; /* Match mini-erp primary-color */
  border-right: 3px solid #50799e; /* Match mini-erp primary-color */
}

:deep(.el-sub-menu__title:hover), :deep(.el-menu-item:hover) {
  color: #50799e !important; /* Match mini-erp primary-color */
  background-color: transparent; 
}

/* Fix icon colors to match text */
:deep(.el-icon) {
  color: inherit; /* Follow text color */
}

.el-header {
  background-color: #fff;
  border-bottom: 1px solid rgba(102, 102, 102, 0.13); /* 统一颜色 */
  height: 64px; /* 统一高度，和 logo 的 64px 对应 */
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
  background-color: #fff; /* 强制背景为纯白 */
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
.el-dropdown-link:focus, .el-dropdown-link:focus-visible {
  outline: none;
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
</style>
