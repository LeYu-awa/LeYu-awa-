<template>
  <div class="pending-shipment-container">
    <!-- 上半部分：待发货明细（延期未交货） -->
    <el-card class="mb-20">
      <div class="page-title-container">
        <div class="page-title">
          待发货明细
          <el-tag type="danger" effect="plain" style="margin-left: 10px; font-weight: normal;">显示所有未完成订单明细</el-tag>
        </div>
      </div>
      
      <el-table 
        :data="overdueList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="deliveryDate" label="交货日期" width="150" sortable>
          <template #default="scope">
            <span :class="{ 'text-danger': isOverdue(scope.row.deliveryDate) }">{{ scope.row.deliveryDate }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="customerName" label="客户名称" width="180" />
        <el-table-column prop="productionOrderNo" label="生产单号" width="180">
          <template #default="scope">
            <el-link type="primary" @click="handleOrderClick(scope.row)">{{ scope.row.productionOrderNo }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="contractNo" label="合同号" width="180" />
        <el-table-column prop="productName" label="产品名称" width="180" />
        <el-table-column prop="productSpec" label="产品规格" width="200" />
        <el-table-column prop="quantity" label="数量" width="120" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleShip(scope.row)">标记发货</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 下半部分：今日交货明细 -->
    <el-card>
      <div class="page-title-container">
        <div class="page-title">
          今日交货明细
          <el-tag type="success" effect="plain" style="margin-left: 10px; font-weight: normal;">{{ selectedDateDisplay }}</el-tag>
        </div>
        <div style="margin: 10px 0;">
          <el-date-picker v-model="selectedDate" type="date" placeholder="选择交期" format="YYYY/MM/DD" value-format="YYYY-MM-DD" style="margin-right: 10px;" />
          <el-button type="primary" @click="fetchList(selectedDate)">查询</el-button>
        </div>
      </div>

      <el-table 
        :data="todayList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="deliveryDate" label="交货日期" width="150" />
        <el-table-column prop="customerName" label="客户名称" width="180" />
        <el-table-column prop="productionOrderNo" label="生产单号" width="180">
          <template #default="scope">
            <el-link type="primary" @click="handleOrderClick(scope.row)">{{ scope.row.productionOrderNo }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="contractNo" label="合同号" width="180" />
        <el-table-column prop="productName" label="产品名称" width="180" />
        <el-table-column prop="productSpec" label="产品规格" width="200" />
        <!-- 今日交货表格不需要数量字段，根据需求省略 -->
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleShip(scope.row)">标记发货</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { pendingShipment, markShipment } from '@/api/production'
import dayjs from 'dayjs'

const router = useRouter()

const overdueList = ref<any[]>([])
const todayList = ref<any[]>([])
const loading = ref(false)
const selectedDate = ref<string | undefined>(dayjs().format('YYYY-MM-DD'))
const selectedDateDisplay = computed(() => selectedDate.value ? dayjs(selectedDate.value).format('YYYY/MM/DD') : '')

const isOverdue = (dateStr: string) => {
  if (!dateStr) return false
  return dayjs(dateStr).isBefore(dayjs(), 'day')
}

const fetchList = async (date?: string) => {
  loading.value = true
  try {
    const res = await pendingShipment(date)
    if (res.code === 200) {
      const data = res.data || {}
      
      overdueList.value = (data.overdueList || []).map((item: any) => ({
        deliveryDate: item.deliveryDate || '',
        customerName: item.customerName || '未知客户',
        productionOrderNo: item.productionOrderNo || '',
        contractNo: item.contractNo || '',
        productName: item.productName || '',
        productSpec: item.productSpec || '',
        quantity: item.quantity || 0
      }))

      todayList.value = (data.todayList || []).map((item: any) => ({
        deliveryDate: item.deliveryDate || '',
        customerName: item.customerName || '未知客户',
        productionOrderNo: item.productionOrderNo || '',
        contractNo: item.contractNo || '',
        productName: item.productName || '',
        productSpec: item.productSpec || '',
        quantity: item.quantity || 0
      }))
    } else {
      ElMessage.error(res.message || '获取待发货数据失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取待发货数据报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList(selectedDate.value)
})

const handleOrderClick = (row: any) => {
  router.push({
    path: '/production/plan',
    query: { orderNo: row.productionOrderNo }
  })
}

const handleShip = async (row: any) => {
  try {
    const res = await markShipment({ productionOrderNo: row.productionOrderNo })
    if (res.code === 200) {
      ElMessage.success(`订单 ${row.productionOrderNo} 已标记为发货`)
      fetchList(selectedDate.value) // 刷新列表，保持当前选择的交期
    } else {
      ElMessage.error(res.message || '发货标记失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '发货操作报错')
  }
}
</script>

<style scoped>
.pending-shipment-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
}
.title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}
.mb-20 {
  margin-bottom: 20px;
}
.ml-10 {
  margin-left: 10px;
}
.text-danger {
  color: #F56C6C;
  font-weight: bold;
}
</style>
