<template>
  <div class="stock-alarm-container">
    <el-card>
      <div class="page-title">库存报警</div>
      <section class="section-block">
        <div class="section-title">最低库存设置</div>
        <el-form :model="searchForm" inline class="search-form">
          <el-form-item label="物料编码">
            <el-input v-model="searchForm.materialCode" placeholder="请输入物料编码" clearable @keyup.enter="fetchStockList" />
          </el-form-item>
          <el-form-item label="材料名称">
            <el-input v-model="searchForm.materialName" placeholder="请输入材料名称" clearable @keyup.enter="fetchStockList" />
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="searchForm.spec" placeholder="请输入规格" clearable @keyup.enter="fetchStockList" />
          </el-form-item>
          <el-form-item label="厂家">
            <el-input v-model="searchForm.manufacturer" placeholder="请输入厂家" clearable @keyup.enter="fetchStockList" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="fetchStockList">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>

        <el-table
          v-loading="stockLoading"
          :data="stockData"
          border
          stripe
          max-height="420"
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="supplierName" label="厂家" min-width="130" />
          <el-table-column prop="materialCode" label="物料编码" min-width="140" />
          <el-table-column prop="materialCategoryLabel" label="材料类型" width="100" />
          <el-table-column prop="materialName" label="材料名称" min-width="150" />
          <el-table-column prop="spec" label="规格" min-width="140" />
          <el-table-column prop="unit" label="单位" width="80" />
          <el-table-column prop="currentStock" label="当前库存" width="110" />
          <el-table-column prop="minStock" label="最低库存量" width="120" />
          <el-table-column prop="alarm" label="库存状态" width="110">
            <template #default="{ row }">
              <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
              <el-tag v-else-if="row.warningStatus === 'low_stock'" type="warning">{{ row.alarm }}</el-tag>
              <el-tag v-else type="success">{{ row.alarm }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" fixed="right">
            <template #default="{ row }">
              <el-button type="primary" link @click="openStockDialog(row)">编辑</el-button>
            </template>
          </el-table-column>
        </el-table>
      </section>

      <section class="section-block alarm-section">
        <div class="section-title">报警列表</div>
        <el-table
          v-loading="alarmLoading"
          :data="alarmData"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="date" label="日期" width="120" />
          <el-table-column prop="materialCode" label="物料编码" min-width="140" />
          <el-table-column prop="materialName" label="材料名称" min-width="150" />
          <el-table-column prop="spec" label="规格" min-width="140" />
          <el-table-column prop="currentStock" label="当前库存" width="110" />
          <el-table-column prop="minStock" label="最低库存" width="120" />
          <el-table-column prop="alarm" label="报警状态" width="110">
            <template #default="{ row }">
              <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
              <el-tag v-else type="warning">{{ row.alarm }}</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </section>
    </el-card>

    <el-dialog v-model="dialogVisible" title="设置最低库存" width="520px">
      <el-descriptions :column="1" border class="stock-descriptions">
        <el-descriptions-item label="物料编码">{{ currentRow?.materialCode || '-' }}</el-descriptions-item>
        <el-descriptions-item label="材料名称">{{ currentRow?.materialName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="规格">{{ currentRow?.spec || '-' }}</el-descriptions-item>
        <el-descriptions-item label="当前库存">{{ currentRow?.currentStock ?? 0 }} {{ currentRow?.unit || '' }}</el-descriptions-item>
      </el-descriptions>

      <el-form label-width="110px" class="dialog-form">
        <el-form-item label="最低库存量">
          <el-input-number v-model="stockForm.minStock" :min="0" :precision="2" style="width: 100%" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveStockConfig">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialAlarmList, materialStockList, materialStockUpdate } from '@/api/material'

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
  warningStatus?: string
  alarm?: string
  date?: string
}

const stockData = ref<MaterialStockRow[]>([])
const alarmData = ref<MaterialStockRow[]>([])
const stockLoading = ref(false)
const alarmLoading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const currentRow = ref<MaterialStockRow>()

const stockForm = reactive({
  minStock: 0
})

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

const fetchStockList = async () => {
  stockLoading.value = true
  try {
    const res = await materialStockList(buildSearchParams())
    if (res.code === 200) {
      stockData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取最低库存设置失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取最低库存设置报错')
  } finally {
    stockLoading.value = false
  }
}

const fetchAlarmList = async () => {
  alarmLoading.value = true
  try {
    const res = await materialAlarmList()
    if (res.code === 200) {
      alarmData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取报警列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取报警列表报错')
  } finally {
    alarmLoading.value = false
  }
}

const handleReset = () => {
  Object.assign(searchForm, {
    materialCode: '',
    materialName: '',
    spec: '',
    manufacturer: ''
  })
  fetchStockList()
}

const openStockDialog = (row: MaterialStockRow) => {
  currentRow.value = row
  stockForm.minStock = Number(row.minStock || 0)
  dialogVisible.value = true
}

const saveStockConfig = async () => {
  if (!currentRow.value) return

  saving.value = true
  try {
    const minStock = Number(stockForm.minStock || 0)
    const res = await materialStockUpdate(currentRow.value.id, { minStock })
    if (res.code === 200) {
      ElMessage.success('最低库存设置已保存')
      dialogVisible.value = false
      await Promise.all([fetchStockList(), fetchAlarmList()])
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  fetchStockList()
  fetchAlarmList()
})
</script>

<style scoped>
.stock-alarm-container {
  padding: 20px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
  margin-bottom: 16px;
}

.header-tips {
  margin-bottom: 16px;
}

.section-block {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 16px;
  background: #fff;
}

.alarm-section {
  margin-top: 18px;
}

.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #303133;
  margin-bottom: 14px;
}

.search-form {
  margin-bottom: 18px;
}

.search-form :deep(.el-form-item) {
  margin-bottom: 12px;
}

.stock-descriptions {
  margin-bottom: 18px;
}

.dialog-form {
  margin-top: 18px;
}
</style>
