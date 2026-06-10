<template>
  <div class="wip-page">
    <div class="page-header">
      <div>
        <div class="page-title">车间在制品</div>
        <div class="page-subtitle">查看半成品当前卡在哪道工序、下一步去哪道工序，以及剩余可派数量。</div>
      </div>
      <el-button type="primary" @click="fetchData">刷新</el-button>
    </div>

    <el-card shadow="never" class="page-card">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="生产单号">
          <el-input v-model="searchForm.productionOrderNo" placeholder="输入生产单号" clearable @keyup.enter="fetchData" />
        </el-form-item>
        <el-form-item label="工序">
          <el-input v-model="searchForm.processName" placeholder="已完成或下一道工序" clearable @keyup.enter="fetchData" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" clearable placeholder="全部" style="width: 140px">
            <el-option label="可派工" value="available" />
            <el-option label="已派完" value="depleted" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchData">查询</el-button>
          <el-button @click="resetSearch">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="tableData" v-loading="loading" border stripe class="wip-table">
        <el-table-column prop="production_order_no" label="生产单号" min-width="150" fixed />
        <el-table-column prop="product_name" label="产品" min-width="150">
          <template #default="{ row }">{{ row.product_name || '-' }}</template>
        </el-table-column>
        <el-table-column prop="completed_process" label="已完成工序" min-width="130" />
        <el-table-column prop="next_process" label="下一道工序" min-width="130" />
        <el-table-column prop="quantity" label="剩余可派" width="110">
          <template #default="{ row }">
            <span class="qty-text">{{ row.quantity || 0 }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="dispatched_qty" label="已派出" width="100" />
        <el-table-column prop="last_source_dispatch_no" label="来源派工单" min-width="150">
          <template #default="{ row }">{{ row.last_source_dispatch_no || '-' }}</template>
        </el-table-column>
        <el-table-column prop="operator_name" label="操作人" width="110">
          <template #default="{ row }">{{ row.operator_name || '-' }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'available' ? 'success' : 'info'">
              {{ row.status === 'available' ? '可派工' : '已派完' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_transaction_at" label="最近变动" min-width="170">
          <template #default="{ row }">{{ formatTime(row.last_transaction_at) }}</template>
        </el-table-column>
      </el-table>

      <div class="pager-row">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @size-change="fetchData"
          @current-change="fetchData"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getWorkshopWip } from '@/api/dispatchOrder'

const loading = ref(false)
const tableData = ref<any[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)

const searchForm = reactive({
  productionOrderNo: '',
  processName: '',
  status: 'available'
})

async function fetchData() {
  loading.value = true
  try {
    const res = await getWorkshopWip({
      page: page.value,
      page_size: pageSize.value,
      production_order_no: searchForm.productionOrderNo,
      process_name: searchForm.processName,
      status: searchForm.status
    })
    if (res.code === 200) {
      tableData.value = Array.isArray(res.data) ? res.data : []
      total.value = Number(res.total || 0)
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取车间在制品失败')
  } finally {
    loading.value = false
  }
}

function resetSearch() {
  searchForm.productionOrderNo = ''
  searchForm.processName = ''
  searchForm.status = 'available'
  page.value = 1
  fetchData()
}

function formatTime(value?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
}

onMounted(fetchData)
</script>

<style scoped>
.wip-page {
  min-height: 100vh;
  padding: 20px;
  background: #f5f7fb;
}

.page-header {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  margin-bottom: 16px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.page-subtitle {
  margin-top: 6px;
  color: #667085;
  font-size: 14px;
}

.page-card {
  border-radius: 8px;
}

.search-form {
  margin-bottom: 12px;
}

.wip-table {
  width: 100%;
}

.qty-text {
  color: #2f9e44;
  font-weight: 700;
}

.pager-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

@media (max-width: 900px) {
  .page-header {
    align-items: stretch;
    flex-direction: column;
  }
}
</style>
