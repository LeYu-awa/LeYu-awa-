<template>
  <div class="wip-order-board-page">
    <el-card class="panel-card hero-card">
      <template #header>
        <div class="hero-header">
          <div>
            <div class="page-title">生产退库 / 半成品去向看板</div>
            <div class="page-desc">先按订单与派工单看结余去向，再进入半成品明细看板追踪规格、工序与库位。</div>
          </div>
          <el-button type="primary" @click="() => goDetail()">打开半成品明细看板</el-button>
        </div>
      </template>

      <el-form :model="filters" inline class="search-form">
        <el-form-item label="生产单号">
          <el-input v-model="filters.productionOrderNo" clearable placeholder="按生产单号查询" style="width: 220px" />
        </el-form-item>
        <el-form-item label="派工单号">
          <el-input v-model="filters.dispatchNo" clearable placeholder="输入派工单号查询" style="width: 220px" />
        </el-form-item>
        <el-form-item label="产品名称">
          <el-input v-model="filters.productName" clearable placeholder="按产品名称筛选" style="width: 180px" />
        </el-form-item>
        <el-form-item label="工序">
          <el-select v-model="filters.processName" clearable placeholder="全部工序" style="width: 160px">
            <el-option label="切割片" value="切割片" />
            <el-option label="研磨片" value="研磨片" />
            <el-option label="抛光片" value="抛光片" />
            <el-option label="成品待入库" value="成品待入库" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="searchBoard">查询</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="panel-card">
      <div class="table-toolbar">
        <span>共 {{ pagination.total }} 条，每页只显示 {{ pagination.pageSize }} 条，建议先按生产单号/派工单号筛选后查看。</span>
      </div>
      <el-table v-loading="loading" :data="list" border stripe row-key="dispatchNo">
        <el-table-column type="expand">
          <template #default="{ row }">
            <div class="expand-wrap">
              <div class="summary-blocks">
                <div class="summary-panel">
                  <div class="summary-panel-title">按工序小计</div>
                  <div class="chip-list">
                    <div v-for="item in row.processSummary" :key="item.label" class="summary-chip">
                      <span>{{ item.label }}</span>
                      <strong>{{ item.quantity }}</strong>
                    </div>
                  </div>
                </div>
                <div class="summary-panel">
                  <div class="summary-panel-title">按库位小计</div>
                  <div class="chip-list">
                    <div v-for="item in row.locationSummary" :key="item.label" class="summary-chip alt">
                      <span>{{ item.label }}</span>
                      <strong>{{ item.quantity }}</strong>
                    </div>
                  </div>
                </div>
              </div>

              <div class="expand-grid">
                <div class="expand-card warning">
                  <div class="expand-title">留线明细</div>
                  <div v-if="row.lineSideItems?.length" class="detail-list">
                    <div v-for="item in row.lineSideItems" :key="item.batchNo" class="detail-item">
                      <div>{{ item.productName }} / {{ item.specification }}</div>
                      <div>{{ item.currentProcess }} / {{ item.workshopLocation }}</div>
                      <div>数量：{{ item.quantity }} / 批次：{{ item.batchNo }}</div>
                    </div>
                  </div>
                  <el-empty v-else description="无留线记录" :image-size="40" />
                </div>
                <div class="expand-card primary">
                  <div class="expand-title">留车间明细</div>
                  <div v-if="row.wipItems?.length" class="detail-list">
                    <div v-for="item in row.wipItems" :key="item.batchNo" class="detail-item">
                      <div>{{ item.productName }} / {{ item.specification }}</div>
                      <div>{{ item.currentProcess }} / {{ item.workshopLocation }}</div>
                      <div>数量：{{ item.quantity }} / 状态：{{ item.storageState }}</div>
                    </div>
                  </div>
                  <el-empty v-else description="无留车间记录" :image-size="40" />
                </div>
                <div class="expand-card danger">
                  <div class="expand-title">不良明细</div>
                  <div v-if="row.defectiveItems?.length" class="detail-list">
                    <div v-for="item in row.defectiveItems" :key="item.batchNo" class="detail-item defect-item">
                      <div>{{ item.productName }} / {{ item.specification }}</div>
                      <div>{{ item.currentProcess }} / {{ item.workshopLocation }}</div>
                      <div>数量：{{ item.quantity }} / 批次：{{ item.batchNo }}</div>
                      <div class="defect-actions">
                        <el-button link type="danger" @click="goInspectionReport(row, item)">查看检验报告</el-button>
                      </div>
                    </div>
                  </div>
                  <el-empty v-else description="无不良记录" :image-size="40" />
                </div>
                <div class="expand-card success">
                  <div class="expand-title">待入库明细</div>
                  <div v-if="row.pendingStockItems?.length" class="detail-list">
                    <div v-for="item in row.pendingStockItems" :key="item.batchNo" class="detail-item">
                      <div>{{ item.productName }} / {{ item.specification }}</div>
                      <div>{{ item.currentProcess }} / {{ item.workshopLocation }}</div>
                      <div>数量：{{ item.quantity }} / 批次：{{ item.batchNo }}</div>
                    </div>
                  </div>
                  <el-empty v-else description="无待入库记录" :image-size="40" />
                </div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="productionOrderNo" label="生产单号" min-width="140" />
        <el-table-column prop="dispatchNo" label="派工单号" min-width="140" />
        <el-table-column prop="productName" label="产品名称" min-width="120" />
        <el-table-column prop="productSpec" label="规格" min-width="140" />
        <el-table-column prop="processName" label="当前工序" min-width="120" />
        <el-table-column prop="planQty" label="派工数量" width="100" />
        <el-table-column prop="reportedQty" label="已生产" width="90" />
        <el-table-column prop="remainingQty" label="剩余待处理" width="110">
          <template #default="{ row }">
            <span class="danger-text">{{ row.remainingQty }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="lineSideQty" label="留线" width="80" />
        <el-table-column prop="wipQty" label="留车间" width="90" />
        <el-table-column prop="returnedQty" label="回仓库" width="90" />
        <el-table-column prop="defectiveQty" label="不良" width="80" />
        <el-table-column prop="pendingStockInQty" label="待入库" width="90" />
        <el-table-column prop="currentLocation" label="当前库位" min-width="150" />
        <el-table-column prop="currentState" label="当前状态" min-width="120">
          <template #default="{ row }">
            <el-tag :type="tagType(row.currentState)">{{ row.currentState || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="goDetail(row.dispatchNo)">看半成品去向</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        class="pagination"
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[15, 30, 50, 100]"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next, jumper"
        background
        @size-change="handlePageSizeChange"
        @current-change="fetchBoard"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { extractPaginated, wipOrderBoard } from '@/api/wip'

const router = useRouter()
const loading = ref(false)
const list = ref<any[]>([])
const filters = reactive({
  productionOrderNo: '',
  dispatchNo: '',
  productName: '',
  processName: '',
})
const pagination = reactive({
  page: 1,
  pageSize: 15,
  total: 0,
})

const fetchBoard = async () => {
  loading.value = true
  try {
    const res = await wipOrderBoard({
      ...filters,
      page: pagination.page,
      pageSize: pagination.pageSize,
    })
    const result = extractPaginated(res)
    list.value = result.data
    pagination.total = result.total
  } finally {
    loading.value = false
  }
}

const searchBoard = async () => {
  pagination.page = 1
  await fetchBoard()
}

const handlePageSizeChange = async () => {
  pagination.page = 1
  await fetchBoard()
}

const resetFilters = async () => {
  Object.assign(filters, {
    productionOrderNo: '',
    dispatchNo: '',
    productName: '',
    processName: '',
  })
  await searchBoard()
}

const goDetail = (dispatchNo?: string) => {
  router.push({ name: 'WipDetailByOrder', query: dispatchNo ? { dispatchNo } : {} })
}

const goInspectionReport = (row: any, item: any) => {
  const dispatchNo = item.dispatchNo || item.dispatch_no || row.dispatchNo || row.dispatch_no
  if (!dispatchNo) return
  router.push({ name: 'InspectionEntry', query: { dispatch_no: dispatchNo, source: 'wip_defective', batchNo: item.batchNo || '' } })
}

const tagType = (state?: string) => {
  switch (state) {
    case '待成品入库':
      return 'success'
    case '线上暂存':
      return 'warning'
    case '不良品':
      return 'danger'
    default:
      return 'info'
  }
}

onMounted(() => {
  fetchBoard()
})
</script>

<style scoped>
.wip-order-board-page {
  padding: 20px;
  background: #f5f7fb;
  min-height: 100%;
}

.panel-card {
  border: none;
  border-radius: 16px;
  margin-bottom: 16px;
}

.hero-card {
  background: linear-gradient(135deg, #ffffff 0%, #eef4ff 100%);
}

.hero-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #1f2d3d;
}

.page-desc {
  margin-top: 8px;
  color: #5b6b7b;
}

.search-form {
  margin-bottom: 0;
}

.table-toolbar {
  margin-bottom: 12px;
  color: #64748b;
  font-size: 13px;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.danger-text {
  color: #f56c6c;
  font-weight: 700;
}

.expand-wrap {
  padding: 8px 4px;
}

.summary-blocks {
  display: grid;
  grid-template-columns: repeat(2, minmax(280px, 1fr));
  gap: 14px;
  margin-bottom: 14px;
}

.summary-panel {
  background: #ffffff;
  border-radius: 14px;
  padding: 14px;
  border: 1px solid #dbeafe;
}

.summary-panel-title {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 10px;
  color: #1e3a8a;
}

.chip-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.summary-chip {
  min-width: 120px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #eff6ff;
  display: flex;
  justify-content: space-between;
  gap: 10px;
  color: #1f2937;
}

.summary-chip.alt {
  background: #f8fafc;
}

.expand-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(280px, 1fr));
  gap: 14px;
}

.expand-card {
  border-radius: 14px;
  padding: 14px;
  background: #fff;
}

.expand-card.warning { border: 1px solid #f59e0b; }
.expand-card.primary { border: 1px solid #3b82f6; }
.expand-card.danger { border: 1px solid #ef4444; }
.expand-card.success { border: 1px solid #22c55e; }

.expand-title {
  font-size: 15px;
  font-weight: 700;
  margin-bottom: 10px;
}

.detail-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.detail-item {
  border-radius: 10px;
  background: #f8fafc;
  padding: 10px 12px;
  line-height: 1.8;
  color: #334155;
}

.defect-item {
  border: 1px solid #fee2e2;
  background: #fff7f7;
}

.defect-actions {
  margin-top: 4px;
  text-align: right;
}
</style>
