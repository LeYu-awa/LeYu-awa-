<template>
  <el-container class="layout-container">
    <el-aside width="200px">
      <el-menu
        :default-active="activeMenu"
        class="el-menu-vertical"
        router
      >
        <el-menu-item index="/">
          <el-icon><HomeFilled /></el-icon>
          <span>系统首页</span>
        </el-menu-item>
        <el-sub-menu index="/order">
          <template #title>
            <el-icon><List /></el-icon>
            <span>订单管理</span>
          </template>
          <el-menu-item index="/order/entry">订单录入</el-menu-item>
          <el-menu-item index="/order/query">订单查询</el-menu-item>
        </el-sub-menu>
        <el-sub-menu index="/production">
          <template #title>
            <el-icon><Tools /></el-icon>
            <span>生产管理</span>
          </template>
          <el-menu-item index="/production/dispatch">生产派工</el-menu-item>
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
        </el-sub-menu>
        <el-sub-menu index="/basic">
          <template #title>
            <el-icon><Setting /></el-icon>
            <span>基础信息</span>
          </template>
          <el-menu-item index="/basic/customer">客户管理</el-menu-item>
          <el-menu-item index="/basic/team">班组人员</el-menu-item>
          <el-menu-item index="/basic/process">工艺流程</el-menu-item>
        </el-sub-menu>
        <el-menu-item index="/query/comprehensive">
          <el-icon><Search /></el-icon>
          <span>综合查询</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header>
        <div class="header-content">
          <h2>生产管理 ERP</h2>
          <el-dropdown @command="handleCommand">
            <span class="el-dropdown-link user-info">
              {{ userInfo.name }}
              <el-icon class="el-icon--right">
                <arrow-down />
              </el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人中心</el-dropdown-item>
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
import { computed } from 'vue'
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
  ArrowDown
} from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { userInfo } = storeToRefs(userStore)

const activeMenu = computed(() => route.path)

const handleCommand = (command: string) => {
  if (command === 'logout') {
    userStore.logout()
    router.push('/login')
  }
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}
.el-aside {
  background-color: #545c64;
  color: #fff;
}
.el-menu {
  border-right: none;
}
.el-header {
  background-color: #fff;
  border-bottom: 1px solid #dcdfe6;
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
.el-main {
  background-color: #f0f2f5;
  padding: 20px;
}
.el-dropdown-link {
  cursor: pointer;
  display: flex;
  align-items: center;
}
</style>
