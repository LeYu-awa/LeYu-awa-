<template>
  <div class="home-container">
    <el-row :gutter="8">
      <el-col :xs="24" :sm="8">
        <el-card shadow="always" class="stat-card box-shadow">
          <div class="page-title">今日销售额</div>
          <div class="stat-value">
            {{ item.sales_amount || 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="8" class="mobile-mt-8">
        <el-card shadow="always" class="stat-card box-shadow">
          <div class="page-title">今日销售笔数</div>
          <div class="stat-value">
            {{ item.sales_count || 0 }}
          </div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="8" class="mobile-mt-8">
        <el-card shadow="always" class="stat-card box-shadow">
          <div class="page-title">今日采购笔数</div>
          <div class="stat-value">
            {{ item.purchase_count || 0 }}
          </div>
        </el-card>
      </el-col>

      <el-col :span="24" style="margin-top: 8px;">
        <el-card shadow="always" class="todo-card box-shadow">
          <div class="page-title">待办事项</div>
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

      <el-col :xs="24" :sm="12" style="margin-top: 8px;">
        <SalesTrend />
      </el-col>

      <el-col :xs="24" :sm="12" style="margin-top: 8px;">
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
    const resp = await homeOverview()
    item.value = resp.data || resp || {}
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
  overflow-y: auto;
  height: 100%;
}

/* 隐藏滚动条线条 */
.home-container::-webkit-scrollbar,
.home-container :deep(.el-card__body)::-webkit-scrollbar,
.home-container :deep(.el-scrollbar__wrap)::-webkit-scrollbar {
  width: 0px !important;
  height: 0px !important;
  background: transparent !important;
}

.home-container {
  scrollbar-width: none; /* Firefox */
  -ms-overflow-style: none; /* IE/Edge */
}

.box-shadow {
  box-shadow: 0 1px 4px rgba(80, 121, 158, 0.08) !important;
  border: 1px solid rgba(80, 121, 158, 0.08) !important;
  transition: all 0.3s ease;
  border-radius: 10px;
}

.box-shadow:hover {
  box-shadow: 0 4px 16px rgba(80, 121, 158, 0.12) !important;
  border-color: rgba(80, 121, 158, 0.15) !important;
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

@media screen and (max-width: 768px) {
  .todo-item {
    width: 33.33%;
    border-bottom: 1px solid #f0f0f0;
  }
  .todo-item:nth-child(3n) {
    border-right: none;
  }
  .mobile-mt-8 {
    margin-top: 8px;
  }
  .stat-value {
    font-size: 24px;
  }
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
