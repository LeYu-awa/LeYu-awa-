<template>
  <div class="material-query-container">
    <el-card>
      <div class="page-title">主辅材料查询</div>

      <div class="query-area">
        <el-form :inline="true" :model="queryForm">
          <el-form-item label="开始日期">
            <el-date-picker
              v-model="queryForm.startDate"
              type="date"
              value-format="YYYY-MM-DD"
              placeholder="开始日期"
            />
          </el-form-item>
          <el-form-item label="结束日期">
            <el-date-picker
              v-model="queryForm.endDate"
              type="date"
              value-format="YYYY-MM-DD"
              placeholder="结束日期"
            />
          </el-form-item>
          <el-form-item label="厂家">
            <el-input v-model="queryForm.manufacturer" placeholder="请输入厂家" clearable />
          </el-form-item>
          <el-form-item label="查询项目">
            <el-select v-model="queryForm.queryItem" style="width: 140px">
              <el-option label="全部" value="" />
              <el-option label="原材料" value="raw_material" />
              <el-option label="主辅材料" value="main_aux_material" />
            </el-select>
          </el-form-item>
          <el-form-item label="物料编码">
            <el-input v-model="queryForm.materialCode" placeholder="请输入物料编码" clearable />
          </el-form-item>
          <el-form-item label="材料名称">
            <el-input v-model="queryForm.materialName" placeholder="请输入材料名称" clearable />
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="queryForm.spec" placeholder="请输入规格" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
          </el-form-item>
          <el-form-item>
            <el-button plain @click="handleExportCsv">
              <el-icon><Download /></el-icon>
              导出
            </el-button>
          </el-form-item>
        </el-form>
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
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="inboundNo" label="入库单号" width="160" />
        <el-table-column prop="manufacturer" label="厂家" width="140" />
        <el-table-column prop="materialType" label="材料类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="inboundQty" label="入库数量" width="100" />
        <el-table-column prop="outboundQty" label="领用数量" width="100" />
        <el-table-column prop="outboundPerson" label="领用人" width="100" />
        <el-table-column prop="stockQty" label="结存数量" width="100" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import dayjs from 'dayjs'
import { Download, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialQueryList } from '@/api/material'

const queryForm = reactive({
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
  const headers = ['日期', '物料编码', '入库单号', '厂家', '材料类型', '材料名称', '产品类型', '规格', '单位', '入库数量', '领用数量', '领用人', '结存数量']
  const rows = tableData.value.map((row) => [
    row.date,
    row.materialCode,
    row.inboundNo,
    row.manufacturer,
    row.materialType,
    row.materialName,
    row.productType,
    row.spec,
    row.unit,
    row.inboundQty,
    row.outboundQty,
    row.outboundPerson,
    row.stockQty
  ])

  let csvContent = 'data:text/csv;charset=utf-8,\uFEFF'
  csvContent += headers.join(',') + '\n'
  rows.forEach((row) => {
    csvContent += row.join(',') + '\n'
  })

  const link = document.createElement('a')
  link.href = encodeURI(csvContent)
  link.download = '主辅材料查询.csv'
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

.query-area {
  margin-bottom: 20px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}
</style>
