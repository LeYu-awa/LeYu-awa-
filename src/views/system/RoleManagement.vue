<template>
  <div class="role-management">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">角色管理</div>
        <el-button type="primary">新增角色</el-button>
      </div>
      <el-table :data="roleList" style="width: 100%">
        <el-table-column prop="role_id" label="ID" width="80" />
        <el-table-column prop="role_name" label="角色名称" />
        <el-table-column prop="description" label="描述" />
        <el-table-column label="操作" width="180">
          <template #default="scope">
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
import axios from 'axios'

const roleList = ref([])

const fetchRoles = async () => {
  try {
    const res = await axios.get('/api/role')
    if (res.data.code === 200) {
      roleList.value = res.data.data
    }
  } catch (error) {
    console.error('Failed to fetch roles:', error)
  }
}

onMounted(() => {
  fetchRoles()
})
</script>

<style scoped>
.role-management {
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