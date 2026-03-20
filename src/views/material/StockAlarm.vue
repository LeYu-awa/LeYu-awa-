<template>
  <div class="stock-alarm-container">
    <el-card>
      <template #header>
        <div class="card-header-wrapper">
          <div class="main-title">铜陵智芯半导体有限公司</div>
          <div class="sub-title">最低库存报警表</div>
          <div class="header-tips">
            <el-alert
              title="说明：已订购后显示灰色（表示已处理）；物料入库后将不再显示在此表中。"
              type="info"
              show-icon
              :closable="false"
            />
          </div>
        </div>
      </template>

      <!-- 表格区域 -->
      <el-table 
        :data="tableData" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        :row-class-name="tableRowClassName"
      >
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="materialCode" label="物料编码" width="180" />
        <el-table-column prop="materialType" label="材料类型" width="120" />
        <el-table-column prop="productType" label="产品类型" width="120" />
        <el-table-column prop="materialName" label="材料名称" width="150" />
        <el-table-column prop="spec" label="规格(mm)" width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="stockQty" label="结存数量" width="100" />
        <el-table-column prop="minStock" label="最低库存" width="100" />
        <el-table-column prop="alarm" label="报警" width="120">
          <template #default="scope">
            <el-tag v-if="scope.row.alarm === '紧急采购'" type="danger" effect="dark">{{ scope.row.alarm }}</el-tag>
            <el-tag v-else-if="scope.row.alarm === '低仓库'" type="warning" effect="dark">{{ scope.row.alarm }}</el-tag>
            <span v-else>{{ scope.row.alarm }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="orderedQty" label="已订购数量" width="120">
           <template #default="scope">
             <span v-if="scope.row.orderedQty">{{ scope.row.orderedQty }}</span>
             <span v-else>-</span>
           </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { materialAlarmList } from '@/api/material'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

const tableData = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialAlarmList()
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        date: item.date ? dayjs(item.date).format('YYYY/MM/DD') : dayjs().format('YYYY/MM/DD'),
        materialCode: item.material_code || item.materialCode || '',
        materialType: item.material_type || item.materialType || '',
        productType: item.product_type || item.productType || '',
        materialName: item.material_name || item.materialName || '',
        spec: item.spec || '',
        unit: item.unit || '',
        stockQty: item.stock_qty || item.stockQty || 0,
        minStock: item.min_stock || item.minStock || 0,
        alarm: item.alarm || '',
        orderedQty: item.ordered_qty || item.orderedQty || ''
      }))
    } else {
      ElMessage.error(res.message || '获取报警列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取报警列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})

// 只要有已订购数量，该行就显示灰色背景
const tableRowClassName = ({ row }: { row: any }) => {
  if (row.orderedQty) {
    return 'ordered-row'
  }
  return ''
}
</script>

<style scoped>
.stock-alarm-container {
  padding: 20px;
}
.card-header-wrapper {
  text-align: center;
}
.main-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 8px;
}
.sub-title {
  font-size: 16px;
  color: #606266;
  margin-bottom: 15px;
}
.header-tips {
  text-align: left;
  margin-top: 10px;
}
:deep(.ordered-row) {
  background-color: #f0f2f5 !important;
  color: #909399;
}
/* 鼠标悬停时保持灰色背景 */
:deep(.el-table .ordered-row:hover > td) {
  background-color: #f0f2f5 !important;
}
</style>
