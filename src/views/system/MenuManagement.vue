<template>
  <div class="menu-management">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">菜单管理</div>
        <el-button type="primary">新增菜单</el-button>
      </div>
      <el-table :data="menuList" style="width: 100%" row-key="id" border :tree-props="{ children: 'children' }">
        <el-table-column prop="title" label="菜单名称" />
        <el-table-column prop="icon" label="图标" width="100">
          <template #default="scope">
            <el-icon v-if="scope.row.icon"><component :is="scope.row.icon" /></el-icon>
          </template>
        </el-table-column>
        <el-table-column prop="path" label="路由路径" />
        <el-table-column label="操作" width="180">
          <template #default>
            <el-button size="small" type="primary">编辑</el-button>
            <el-button size="small" type="danger">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

interface MenuItem {
  id: number
  title: string
  icon?: unknown
  path: string
}

const router = useRouter()
const menuList = ref<MenuItem[]>([])

const fetchMenus = () => {
  const allRoutes = router.options.routes
  const mainRoute = allRoutes.find(r => r.path === '/')
  if (mainRoute && mainRoute.children) {
    menuList.value = mainRoute.children.map((r, index) => ({
      id: index,
      title: String(r.meta?.title || r.path),
      icon: r.meta?.icon,
      path: r.path
    }))
  }
}

onMounted(() => {
  fetchMenus()
})
</script>

<style scoped>
.menu-management {
  padding: 20px;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}
</style>
