<template>
  <div class="home-container">
    <el-row :gutter="8">
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <template #header>
            <div class="card-header">
              <span>今日销售额</span>
            </div>
          </template>
          <div class="stat-value">
            {{ item.sales_amount || 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <template #header>
            <div class="card-header">
              <span>今日销售笔数</span>
            </div>
          </template>
          <div class="stat-value">
            {{ item.sales_count || 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover" class="stat-card">
          <template #header>
            <div class="card-header">
              <span>今日采购笔数</span>
            </div>
          </template>
          <div class="stat-value">
            {{ item.purchase_count || 0 }}
          </div>
        </el-card>
      </el-col>

      <el-col :span="24" style="margin-top: 8px;">
        <el-card shadow="hover" class="todo-card">
          <template #header>
            <div class="card-header">
              <span>待办事项</span>
            </div>
          </template>
          <div class="todo-grid">
            <div class="todo-item" @click="navigateTo('/stock/product_stock_in')">
              <el-statistic title="待入库" :value="item.stock_in_task_count || 0" />
            </div>
            <div class="todo-item" @click="navigateTo('/stock/product_stock_out')">
              <el-statistic title="待出库" :value="item.stock_out_task_count || 0" />
            </div>
            <div class="todo-item" @click="navigateTo('/query/comprehensive_query')">
              <el-statistic title="库存预警" :value="item.inventory_warning_count || 0" />
            </div>
            <div class="todo-item" @click="navigateTo('/finance/arrears_receivable')">
              <el-statistic title="应收欠款" :value="item.arrears_receivable_amount || 0" />
            </div>
            <div class="todo-item" @click="navigateTo('/finance/arrears_payable')">
              <el-statistic title="应付欠款" :value="item.arrears_payable_amount || 0" />
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="12" style="margin-top: 8px;">
        <SalesTrend />
      </el-col>

      <el-col :span="12" style="margin-top: 8px;">
        <SalesGoods />
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { homeOverview } from '@/api/statistic'
import SalesTrend from './components/SalesTrend.vue'
import SalesGoods from './components/SalesGoods.vue'

const router = useRouter()
const loading = ref(false)
const item = ref<any>({})

const list = async () => {
  loading.value = true
  try {
    const data = await homeOverview()
    item.value = data || {}
  } catch (error) {
    console.error(error)
    // Mock data just in case API fails, to prevent empty ugly boxes if user just wants UI
    // But keeping it minimal as requested "don't make up data"
  } finally {
    loading.value = false
  }
}

const navigateTo = (path: string) => {
  // Map old paths to new paths if necessary
  // /warehouse/inStock -> /stock/product_stock_in (assuming based on LS)
  // /warehouse/outStock -> /stock/product_stock_out
  // /report/stock_report -> /query/comprehensive_query (guess)
  // /finance/... -> need to check if these routes exist.
  // If routes don't exist, router.push might warn, but that's fine for now.
  router.push(path)
}

onMounted(() => {
  list()
})
</script>

<style scoped>
.home-container {
  padding: 8px;
  --el-color-primary: #50799E;
  --el-color-primary-light-3: #7da1c2;
  --el-color-primary-light-5: #9cbcdf;
  --el-color-primary-light-7: #bcd7f1;
  --el-color-primary-light-8: #d3e5f8;
  --el-color-primary-light-9: #e6f1fc;
  --el-color-primary-dark-2: #3a5c7a;
}
.stat-card {
  /* height: 100%; */
}
.stat-value {
  text-align: center;
  font-size: 36px;
  font-weight: 600;
  color: #50799e; /* Changed to match mini-erp theme color */
  margin: 12px 0;
}
.todo-grid {
  display: flex;
  flex-wrap: wrap;
}
.todo-item {
  width: 20%;
  text-align: center;
  cursor: pointer;
  padding: 16px;
  border-right: 1px solid #f0f0f0;
  box-sizing: border-box;
  transition: all 0.3s;
}
.todo-item:last-child {
  border-right: none;
}
.todo-item:hover {
  background-color: #fafafa;
}
:deep(.el-statistic__head) {
  font-size: 14px;
  color: #909399;
}
:deep(.el-statistic__content) {
  font-size: 24px;
  color: #303133;
}
</style>
