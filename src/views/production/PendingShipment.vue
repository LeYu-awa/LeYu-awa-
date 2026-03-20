<template>
  <div class="pending-shipment-container">
    <!-- 上半部分：待发货明细（延期未交货） -->
    <el-card class="mb-20">
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span class="title">待发货明细</span>
            <el-tag type="danger" effect="plain" class="ml-10">显示延期未交货的产品</el-tag>
          </div>
        </div>
      </template>
      
      <el-table 
        :data="overdueList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="deliveryDate" label="交货日期" width="150" sortable>
          <template #default="scope">
            <span class="text-danger">{{ scope.row.deliveryDate }}</span>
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
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span class="title">今日交货明细</span>
            <el-tag type="success" effect="plain" class="ml-10">{{ currentDate }}</el-tag>
          </div>
        </div>
      </template>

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
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { pendingShipment, markShipment } from '@/api/production'
import dayjs from 'dayjs'

const router = useRouter()
const currentDate = dayjs().format('YYYY/MM/DD')

const overdueList = ref<any[]>([])
const todayList = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await pendingShipment()
    if (res.code === 200) {
      const allData = (res.data || []).map((item: any) => ({
        deliveryDate: item.delivery_date ? dayjs(item.delivery_date).format('YYYY-MM-DD') : '',
        customerName: item.customer?.customer_name || '未知客户',
        productionOrderNo: item.production_no || '',
        contractNo: item.contract_no || '',
        productName: item.product_name || '',
        productSpec: item.specification || '',
        quantity: item.quantity || 0,
        rawDate: item.delivery_date ? dayjs(item.delivery_date).startOf('day') : null
      }))

      const today = dayjs().startOf('day')

      overdueList.value = allData.filter((d: any) => d.rawDate && d.rawDate.isBefore(today))
      todayList.value = allData.filter((d: any) => d.rawDate && d.rawDate.isSame(today))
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
  fetchList()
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
      fetchList() // 刷新列表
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
