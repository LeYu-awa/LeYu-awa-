<template>
  <div class="material-stock-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">材料库存</div>
      </div>

      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="物料编码">
          <el-input v-model="searchForm.materialCode" placeholder="请输入物料编码" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="材料名称">
          <el-input v-model="searchForm.materialName" placeholder="请输入材料名称" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="规格">
          <el-input v-model="searchForm.spec" placeholder="请输入规格" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="厂家">
          <el-input v-model="searchForm.manufacturer" placeholder="请输入厂家" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            查询
          </el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="supplierName" label="厂家" min-width="160" show-overflow-tooltip />
        <el-table-column prop="materialCode" label="物料编码" min-width="140" show-overflow-tooltip />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="100" />
        <el-table-column prop="materialName" label="材料名称" min-width="140" show-overflow-tooltip />
        <el-table-column prop="spec" label="规格" min-width="140" show-overflow-tooltip />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="currentStock" label="当前库存" width="100" />
        <el-table-column prop="minStock" label="最低库存量" width="110" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialStockList } from '@/api/material'

type MaterialStockRow = {
  id: number
  supplierName?: string
  materialCode?: string
  materialCategoryLabel?: string
  materialName?: string
  spec?: string
  unit?: string
  currentStock?: number
  minStock?: number
}

const loading = ref(false)
const tableData = ref<MaterialStockRow[]>([])

const searchForm = reactive({
  materialCode: '',
  materialName: '',
  spec: '',
  manufacturer: ''
})

const buildSearchParams = () => {
  const params: Record<string, string> = {}
  Object.entries(searchForm).forEach(([key, value]) => {
    const trimmed = String(value || '').trim()
    if (trimmed) params[key] = trimmed
  })
  return params
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialStockList(buildSearchParams())
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取库存列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存列表报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const handleReset = () => {
  Object.assign(searchForm, {
    materialCode: '',
    materialName: '',
    spec: '',
    manufacturer: ''
  })
  fetchList()
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-stock-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.search-form {
  margin-bottom: 18px;
}

.search-form :deep(.el-form-item) {
  margin-bottom: 12px;
}
</style>
