<template>
  <div class="material-query-container">
    <el-card>
      <div class="page-title">原辅材料查询</div>

      <div class="query-area">
        <el-form :inline="true" :model="queryForm" label-width="80px">
          <el-form-item label="查询模式">
            <el-radio-group v-model="queryForm.queryMode" @change="handleSearch">
              <el-radio-button value="combined">综合</el-radio-button>
              <el-radio-button value="inbound">入库</el-radio-button>
              <el-radio-button value="outbound">出库</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="开始日期">
            <el-date-picker
              v-model="queryForm.startDate"
              type="date"
              value-format="YYYY-MM-DD"
              placeholder="开始日期"
              style="width: 160px"
            />
          </el-form-item>
          <el-form-item label="结束日期">
            <el-date-picker
              v-model="queryForm.endDate"
              type="date"
              value-format="YYYY-MM-DD"
              placeholder="结束日期"
              style="width: 160px"
            />
          </el-form-item>
          <el-form-item label="厂家">
            <el-input v-model="queryForm.manufacturer" placeholder="请输入厂家" clearable style="width: 160px" />
          </el-form-item>
          <el-form-item label="材料名称">
            <el-input v-model="queryForm.materialName" placeholder="请输入材料名称" clearable style="width: 160px" />
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="queryForm.spec" placeholder="请输入规格" clearable style="width: 160px" />
          </el-form-item>
          <el-form-item label="物料编码">
            <el-input v-model="queryForm.materialCode" placeholder="请输入物料编码" clearable style="width: 160px" />
          </el-form-item>
          <el-form-item label="查询项目">
            <el-select v-model="queryForm.queryItem" style="width: 140px">
              <el-option label="全部" value="" />
              <el-option label="原材料" value="raw_material" />
              <el-option label="主辅材料" value="main_aux_material" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
            <el-button plain @click="handleExportCsv">
              <el-icon><Download /></el-icon>
              导出
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="statistics-bar">
        <span class="stat-item stat-inbound">入库总量：<strong>{{ totalInboundQty }}</strong></span>
        <span class="stat-item stat-outbound">出库总量：<strong>{{ totalOutboundQty }}</strong></span>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#eef1f6', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="date" label="日期" width="110" />
        <el-table-column prop="materialCode" label="物料编码" width="170" show-overflow-tooltip />
        <el-table-column prop="inboundNo" label="入库单号" width="150" show-overflow-tooltip />
        <el-table-column prop="manufacturer" label="厂家" width="130" show-overflow-tooltip />
        <el-table-column prop="materialType" label="材料类型" width="100" />
        <el-table-column prop="materialName" label="材料名称" width="140" show-overflow-tooltip />
        <el-table-column prop="productType" label="产品类型" width="100" />
        <el-table-column prop="spec" label="规格(mm)" width="150" show-overflow-tooltip />
        <el-table-column prop="unit" label="单位" width="70" />
        <el-table-column v-if="showInboundCol" prop="inboundQty" label="入库数量" width="110" />
        <el-table-column v-if="showOutboundCols" prop="outboundQty" label="领用数量" width="110" />
        <el-table-column v-if="showOutboundCols" prop="outboundPerson" label="领用人" width="110" />
        <el-table-column prop="stockQty" label="结存数量" width="110" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, computed, onMounted } from 'vue'
import dayjs from 'dayjs'
import { Download, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialQueryList } from '@/api/material'

const queryForm = reactive({
  queryMode: 'combined',
  startDate: dayjs().startOf('month').format('YYYY-MM-DD'),
  endDate: dayjs().endOf('month').format('YYYY-MM-DD'),
  manufacturer: '',
  materialCode: '',
  materialName: '',
  spec: '',
  queryItem: ''
})

const loading = ref(false)
const tableData = ref<any[]>([])
const totalInboundQty = computed(() => {
  return tableData.value.reduce((sum, row) => sum + (Number(row.inboundQty) || 0), 0)
})
const totalOutboundQty = computed(() => {
  return tableData.value.reduce((sum, row) => sum + (Number(row.outboundQty) || 0), 0)
})

const showInboundCol = computed(() => queryForm.queryMode !== 'outbound')
const showOutboundCols = computed(() => queryForm.queryMode !== 'inbound')

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialQueryList({ ...queryForm })
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const handleExportCsv = () => {
  const headers = ['日期', '物料编码', '入库单号', '厂家', '材料类型', '材料名称', '产品类型', '规格', '单位']
  if (showInboundCol.value) headers.push('入库数量')
  if (showOutboundCols.value) headers.push('领用数量', '领用人')
  headers.push('结存数量')

  const rows = tableData.value.map((row) => {
    const base = [
      row.date,
      row.materialCode,
      row.inboundNo,
      row.manufacturer,
      row.materialType,
      row.materialName,
      row.productType,
      row.spec,
      row.unit
    ]
    if (showInboundCol.value) base.push(row.inboundQty ?? '')
    if (showOutboundCols.value) base.push(row.outboundQty ?? '', row.outboundPerson ?? '')
    base.push(row.stockQty ?? '')
    return base
  })

  let csvContent = 'data:text/csv;charset=utf-8,\uFEFF'
  csvContent += '入库总量：' + totalInboundQty.value + ',出库总量：' + totalOutboundQty.value + '\n'
  csvContent += headers.join(',') + '\n'
  rows.forEach((row) => {
    csvContent += row.join(',') + '\n'
  })

  const link = document.createElement('a')
  link.href = encodeURI(csvContent)
  link.download = '原辅材料查询.csv'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-query-container {
  padding: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: 700;
  color: #303133;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 2px solid #409eff;
}

.query-area {
  margin-bottom: 16px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.query-area :deep(.el-form-item) {
  margin-bottom: 10px;
  margin-right: 16px;
}

.statistics-bar {
  display: flex;
  gap: 32px;
  align-items: center;
  padding: 14px 24px;
  margin-bottom: 16px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
}

.stat-item {
  font-size: 15px;
  color: #606266;
}

.stat-item strong {
  font-size: 20px;
  margin-left: 4px;
}

.stat-inbound strong {
  color: #67c23a;
}

.stat-outbound strong {
  color: #f56c6c;
}
</style>
