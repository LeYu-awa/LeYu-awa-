<template>
  <div class="process-material-rule-container">
    <el-card shadow="never">
      <div class="page-header">
        <div>
          <div class="page-title">物料最低库存设置</div>
          <div class="page-subtitle">按物料编码维护最低库存量，生产投料时以物料编码汇总判断是否缺料。</div>
        </div>
      </div>

      <el-alert
        type="info"
        show-icon
        :closable="false"
        class="mb-16"
        title="维护说明：最低库存量以物料编码为准，不关联工艺编码。生产投料缺料判断会按物料编码汇总任务用料后，与库存安全线进行比较。"
      />

      <el-form :model="queryForm" class="filter-form" label-width="90px">
        <el-row :gutter="16">
          <el-col :span="9">
            <el-form-item label="物料搜索">
              <el-input v-model="materialKeyword" clearable placeholder="编码/名称/规格" @keyup.enter="loadMaterials" />
            </el-form-item>
          </el-col>
          <el-col :span="3">
            <el-button type="primary" plain @click="loadMaterials">查物料</el-button>
          </el-col>
        </el-row>
      </el-form>

      <el-row :gutter="16">
        <el-col :span="10">
          <div class="panel-title">材料库存</div>
          <el-table v-loading="materialLoading" :data="materialOptions" border height="520" :header-cell-style="tableHeaderStyle" :cell-style="tableCellStyle">
            <el-table-column prop="materialCode" label="物料编码" min-width="150" show-overflow-tooltip />
            <el-table-column prop="materialName" label="材料名称" width="110" show-overflow-tooltip />
            <el-table-column prop="spec" label="规格" width="110" show-overflow-tooltip />
            <el-table-column prop="unit" label="单位" width="70" />
            <el-table-column prop="currentStock" label="库存" width="80" />
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link @click="addMaterial(row)">加入</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-col>

        <el-col :span="14">
          <div class="panel-title">物料最低库存量</div>
          <el-table :data="stockRows" border height="520" :header-cell-style="tableHeaderStyle" :cell-style="tableCellStyle">
            <el-table-column prop="materialCode" label="物料编码" min-width="150" show-overflow-tooltip />
            <el-table-column prop="materialName" label="材料名称" width="120" show-overflow-tooltip />
            <el-table-column prop="spec" label="规格" width="120" show-overflow-tooltip />
            <el-table-column prop="unit" label="单位" width="70" />
            <el-table-column prop="currentStock" label="当前库存" width="100" />
            <el-table-column label="最低库存量" width="160">
              <template #default="{ row }">
                <el-input-number v-model="row.tempMinStock" :min="0" :precision="4" :step="1" style="width: 130px" />
              </template>
            </el-table-column>
            <el-table-column label="预警状态" width="110">
              <template #default="{ row }">
                <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
                <el-tag v-else-if="row.warningStatus === 'low_stock'" type="warning">{{ row.alarm }}</el-tag>
                <el-tag v-else type="success">{{ row.alarm }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="90" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link :loading="row.saving" @click="saveStockConfig(row)">保存</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import type { CSSProperties } from 'vue'
import { ElMessage } from 'element-plus'
import { materialStockList, materialStockUpdate } from '@/api/material'

type StockRow = {
  id: number
  materialCode: string
  materialName: string
  spec?: string
  unit?: string
  currentStock: number
  minStock: number
  tempMinStock: number
  warningStatus: string
  alarm: string
  saving?: boolean
}

const materialLoading = ref(false)
const materialOptions = ref<any[]>([])
const stockRows = ref<StockRow[]>([])
const materialKeyword = ref('')
const queryForm = reactive({})

const tableHeaderStyle: CSSProperties = { background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }
const tableCellStyle: CSSProperties = { textAlign: 'center' }

function normalizeStockRow(item: any): StockRow {
  const minStock = Number(item.minStock || 0)
  return {
    id: item.id,
    materialCode: item.materialCode,
    materialName: item.materialName,
    spec: item.spec,
    unit: item.unit,
    currentStock: Number(item.currentStock || 0),
    minStock,
    tempMinStock: minStock,
    warningStatus: item.warningStatus || 'normal',
    alarm: item.alarm || '正常'
  }
}

async function loadMaterials() {
  materialLoading.value = true
  try {
    const keyword = materialKeyword.value.trim()
    const params = keyword ? { materialCode: keyword } : {}
    const res = await materialStockList(params)
    if (res.code === 200) {
      const rows = (res.data || []).map(normalizeStockRow)
      materialOptions.value = rows
      stockRows.value = rows.map((item: StockRow) => ({ ...item }))
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取物料失败')
  } finally {
    materialLoading.value = false
  }
}

function addMaterial(row: any) {
  if (stockRows.value.some(item => item.id === row.id)) {
    ElMessage.warning('该物料已在最低库存设置中')
    return
  }
  stockRows.value.push({ ...normalizeStockRow(row) })
}

async function saveStockConfig(row: StockRow) {
  row.saving = true
  try {
    const minStock = Number(row.tempMinStock || 0)
    const res = await materialStockUpdate(row.id, { minStock })
    if (res.code === 200) {
      const updated = normalizeStockRow(res.data || { ...row, minStock })
      Object.assign(row, updated)
      const materialIndex = materialOptions.value.findIndex(item => item.id === row.id)
      if (materialIndex >= 0) {
        materialOptions.value[materialIndex] = { ...updated }
      }
      ElMessage.success('最低库存设置成功')
    } else {
      ElMessage.error(res.message || '设置失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '设置失败')
  } finally {
    row.saving = false
  }
}

onMounted(() => {
  loadMaterials()
})
</script>

<style scoped>
.process-material-rule-container {
  padding: 20px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 16px;
}
.page-title {
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
}
.page-subtitle {
  margin-top: 6px;
  color: #606266;
  font-size: 13px;
}
.mb-16 {
  margin-bottom: 16px;
}
.filter-form {
  margin-bottom: 10px;
}
.panel-title {
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 10px;
}
</style>
