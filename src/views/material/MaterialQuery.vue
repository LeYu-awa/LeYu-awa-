<template>
  <div class="material-query-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>主-辅材料查询</span>
        </div>
      </template>

      <!-- 顶部查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="queryForm" class="demo-form-inline">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="起始日期">
                <el-date-picker
                  v-model="queryForm.startDate"
                  type="date"
                  placeholder="选择日期"
                  format="YYYY/MM/DD"
                  value-format="YYYY/MM/DD"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="截止日期">
                <el-date-picker
                  v-model="queryForm.endDate"
                  type="date"
                  placeholder="选择日期"
                  format="YYYY/MM/DD"
                  value-format="YYYY/MM/DD"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="厂家">
                <el-select v-model="queryForm.manufacturer" placeholder="请选择厂家" clearable style="width: 100%">
                  <el-option label="上海高施" value="上海高施" />
                  <el-option label="常州协佳" value="常州协佳" />
                  <el-option label="东海巨辉" value="东海巨辉" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="查询项目">
                <el-select v-model="queryForm.queryItem" placeholder="请选择" style="width: 100%">
                  <el-option label="所有" value="所有" />
                  <el-option label="原材料" value="原材料" />
                  <el-option label="主辅材料" value="主辅材料" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="物料编码">
                <el-input v-model="queryForm.materialCode" placeholder="请输入物料编码" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="材料名称">
                <el-input v-model="queryForm.materialName" placeholder="请输入材料名称" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="规格(mm)">
                <el-input v-model="queryForm.spec" placeholder="请输入规格" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <div class="query-hint">
                <el-icon><InfoFilled /></el-icon>
                <span>上述时间段内所有明细</span>
              </div>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <!-- 中间功能按钮区 -->
      <div class="action-area">
        <el-button type="primary" plain @click="handlePrintInbound">
          <el-icon><Printer /></el-icon> 入库对账单打印
        </el-button>
        <el-button type="primary" plain @click="handlePrintOutbound">
          <el-icon><Printer /></el-icon> 领用查询打印
        </el-button>
        <el-button type="success" plain @click="handleExportExcel">
          <el-icon><Download /></el-icon> ECXLS，导出
        </el-button>
        <el-button type="primary" @click="handleSearch" style="margin-left: auto;">
          <el-icon><Search /></el-icon> 查询
        </el-button>
      </div>

      <!-- 底部表格展示区 -->
      <div class="table-area">
        <el-table
          :data="tableData"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#eef1f6', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="date" label="日期" width="120" />
          <el-table-column prop="materialCode" label="物料编码" width="160" />
          <el-table-column prop="inboundNo" label="入库单号" width="160" />
          <el-table-column prop="manufacturer" label="厂家" width="120" />
          <el-table-column prop="materialType" label="材料类型" width="100" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="100" />
          <el-table-column prop="spec" label="规格(mm)" width="150" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inboundQty" label="入库数量(PCS)" width="120" />
          <el-table-column prop="outboundQty" label="领用数量" width="100" />
          <el-table-column prop="outboundPerson" label="领用人" width="100" />
          <el-table-column prop="stockQty" label="结存数量" width="100" />
        </el-table>
      </div>

    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Search, Printer, Download, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

// 查询表单数据
const queryForm = reactive({
  startDate: '2026/03/01',
  endDate: '2026/03/31',
  manufacturer: '',
  materialCode: '',
  materialName: '',
  spec: '',
  queryItem: '所有'
})

// 表格数据
const tableData = ref([
  {
    date: '2026/3/6',
    materialCode: '01.33.280.254',
    inboundNo: 'RKZ20260306001',
    manufacturer: '上海高施',
    materialType: '原材料',
    materialName: '高硼硅BF33',
    productType: '块料',
    spec: '280*280*25.4mm',
    unit: '块',
    inboundQty: 10,
    outboundQty: 2,
    outboundPerson: '曾凡林',
    stockQty: 2
  },
  {
    date: '2026/3/6',
    materialCode: '02.33.085.025',
    inboundNo: 'RKX20260306002',
    manufacturer: '上海高施',
    materialType: '原材料',
    materialName: '高硼硅BF33',
    productType: '切割片',
    spec: '85*85*0.25mm',
    unit: '片',
    inboundQty: 5000,
    outboundQty: 500,
    outboundPerson: '曾凡林',
    stockQty: 4500
  },
  {
    date: '2026/3/6',
    materialCode: '03.33.085.018',
    inboundNo: 'RKG20260306003',
    manufacturer: '上海高施',
    materialType: '原材料',
    materialName: '高硼硅BF33',
    productType: '研磨片',
    spec: '85*85*0.18mm',
    unit: '片',
    inboundQty: 1500,
    outboundQty: 500,
    outboundPerson: '曾凡林',
    stockQty: 1000
  },
  {
    date: '2026/3/6',
    materialCode: '01.02.085.200',
    inboundNo: 'RKQ20260306004',
    manufacturer: '上海高施',
    materialType: '原材料',
    materialName: '石英JGS2',
    productType: '块料',
    spec: '85*85*2.0mm',
    unit: '片',
    inboundQty: 1550,
    outboundQty: 550,
    outboundPerson: '曾凡林',
    stockQty: 1000
  }
])

const handleSearch = () => {
  ElMessage.success('查询成功')
  // 实际项目中这里会调用后端接口
}

const handlePrintInbound = () => {
  window.print()
  // ElMessage.success('正在打印入库对账单...')
}

const handlePrintOutbound = () => {
  window.print()
  // ElMessage.success('正在打印领用查询...')
}

const handleExportExcel = () => {
  // 简单的 CSV 导出实现
  const headers = ['日期', '物料编码', '入库单号', '厂家', '材料类型', '材料名称', '产品类型', '规格', '单位', '入库数量', '领用数量', '领用人', '结存数量']
  const rows = tableData.value.map(row => [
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
  
  let csvContent = "data:text/csv;charset=utf-8,\uFEFF" 
  csvContent += headers.join(",") + "\n"
  rows.forEach(row => {
    csvContent += row.join(",") + "\n"
  })
  
  const encodedUri = encodeURI(csvContent)
  const link = document.createElement("a")
  link.setAttribute("href", encodedUri)
  link.setAttribute("download", "主辅材料查询明细.csv")
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  ElMessage.success('导出成功')
}
</script>

<style scoped>
.material-query-container {
  padding: 20px;
}
.query-area {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}
.query-hint {
  display: flex;
  align-items: center;
  height: 32px; /* Match input height */
  color: #909399;
  font-size: 14px;
}
.query-hint .el-icon {
  margin-right: 5px;
}
.action-area {
  margin-bottom: 20px;
  display: flex;
  gap: 10px;
  align-items: center;
}
:deep(.el-form-item) {
  margin-bottom: 0;
  width: 100%;
}
:deep(.el-form-item__content) {
  width: 100%;
}
/* Ensure form labels have consistent width or alignment if needed, 
   but element-plus inline form handles it well. 
   Adding some spacing between rows manually since we use el-row/col */
.el-row {
  margin-bottom: 15px;
}
.el-row:last-child {
  margin-bottom: 0;
}
</style>
