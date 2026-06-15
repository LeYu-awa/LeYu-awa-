<template>
  <div class="dispatch-center-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <div>
            <span class="title">派工计划中心</span>
            <el-tag type="primary" effect="plain" class="title-tag">按订单派工工作台</el-tag>
          </div>
          <el-button type="primary" @click="fetchData">查询</el-button>
        </div>
      </template>

      <div class="filter-panel mb-20">
        <el-form :model="filterForm" label-width="82px">
          <el-row :gutter="14">
            <el-col :xs="24" :sm="24" :md="10" :lg="8">
              <el-form-item label="日期范围">
                <el-date-picker
                  v-model="filterForm.dateRange"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                  value-format="YYYY-MM-DD"
                  style="width: 100%"
                  @change="fetchData"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="7" :lg="6">
              <el-form-item label="生产单号">
                <el-input
                  v-model.trim="filterForm.productionNo"
                  clearable
                  placeholder="输入 CG2026-05099"
                  @keyup.enter="fetchData"
                  @clear="fetchData"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="7" :lg="5">
              <el-form-item label="工序">
                <el-select v-model="filterForm.processName" clearable filterable placeholder="全部工序" style="width: 100%" @change="fetchData">
                  <el-option v-for="item in processOptions" :key="item" :label="item" :value="item" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="24" :md="24" :lg="5">
              <div class="quick-actions">
                <el-button @click="setToday">今天</el-button>
                <el-button @click="setThisWeek">本周</el-button>
                <el-button @click="resetFilters">重置</el-button>
              </div>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-row :gutter="16" class="summary-row mb-20">
        <el-col :xs="12" :sm="6">
          <div class="summary-card">
            <div class="summary-label">订单数</div>
            <div class="summary-value">{{ orderCards.length }}</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="summary-card">
            <div class="summary-label">待派工数量</div>
            <div class="summary-value primary">{{ totalPlannedQuantity }}</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="summary-card">
            <div class="summary-label">延期数量</div>
            <div class="summary-value danger">{{ totalDelayedQuantity }}</div>
          </div>
        </el-col>
        <el-col :xs="12" :sm="6">
          <div class="summary-card">
            <div class="summary-label">工序行数</div>
            <div class="summary-value warning">{{ filteredTableData.length }}</div>
          </div>
        </el-col>
      </el-row>

      <el-row :gutter="16" class="order-workbench mb-20">
        <el-col :xs="24" :md="7" :lg="6">
          <div class="order-list-panel">
            <div class="panel-title">订单列表</div>
            <el-input v-model.trim="orderKeyword" clearable placeholder="在当前结果中搜索订单/产品" class="order-search" />
            <div v-loading="loading" class="order-list">
              <div
                v-for="order in visibleOrderCards"
                :key="order.productionNo"
                class="order-card"
                :class="{ active: order.productionNo === selectedOrderNo }"
                @click="selectOrder(order.productionNo)"
              >
                <div class="order-main-line">
                  <span class="order-no">{{ order.productionNo }}</span>
                  <el-tag v-if="order.delayedQuantity > 0" size="small" type="danger">延期 {{ order.delayedQuantity }}</el-tag>
                </div>
                <div class="order-product">{{ order.productName || '未维护产品名称' }}</div>
                <div class="order-meta">
                  <span>{{ order.processCount }} 道工序</span>
                  <span>待派工 {{ order.totalQuantity }}</span>
                </div>
                <div class="order-card-actions" @click.stop>
                  <el-button type="success" size="small" link @click="handleForceComplete(order.productionNo)">已全完结</el-button>
                </div>
              </div>
              <el-empty v-if="visibleOrderCards.length === 0 && !loading" description="暂无订单" :image-size="80" />
            </div>
            
            <div class="pagination-container" style="margin-top: 10px; display: flex; justify-content: center;">
              <el-pagination
                v-model:current-page="page"
                v-model:page-size="pageSize"
                :page-sizes="[8, 15, 30, 50]"
                layout="total, sizes, prev, next"
                :total="total"
                @size-change="fetchData"
                @current-change="fetchData"
                small
              />
            </div>
          </div>
        </el-col>

        <el-col :xs="24" :md="17" :lg="18">
          <div class="process-panel">
            <div class="panel-header">
              <div>
                <div class="panel-title">当前订单：{{ selectedOrder?.productionNo || '请选择订单' }}</div>
                <div class="panel-subtitle" v-if="selectedOrder">产品：{{ selectedOrder.productName || '未维护产品名称' }}</div>
              </div>
              <div v-if="selectedOrder" class="panel-actions">
                <el-button type="success" plain :loading="forceCompleteLoading" @click="handleForceComplete(selectedOrder.productionNo)">已全完结</el-button>
                <el-button type="primary" plain @click="goOrderDispatch(selectedOrder.productionNo)">处理该订单</el-button>
              </div>
            </div>

            <el-table
              v-loading="loading"
              :data="selectedOrderRows"
              border
              stripe
              style="width: 100%"
              row-key="process_name"
              :header-cell-style="{ background: '#f5f7fa', color: '#303133', fontWeight: 'bold' }"
              empty-text="请选择左侧订单或调整筛选条件"
            >
              <el-table-column prop="process_name" label="工序" min-width="110" />
              <el-table-column label="延期" width="90" align="center">
                <template #default="{ row }">
                  <el-tag v-if="row.delayed > 0" type="danger">{{ row.delayed }}</el-tag>
                  <span v-else class="muted-text">-</span>
                </template>
              </el-table-column>
              <el-table-column label="日期任务" min-width="220">
                <template #default="{ row }">
                  <div class="date-chip-wrap">
                    <el-tag v-for="item in rowDateChips(row)" :key="item.date" effect="plain" :type="item.statusType">
                      {{ item.label }}：{{ item.quantity }} / {{ item.statusText }}
                    </el-tag>
                    <span v-if="rowDateChips(row).length === 0" class="muted-text">当前日期范围无任务</span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="待派工数量" width="120" align="center">
                <template #default="{ row }">
                  <strong>{{ rowTotalQuantity(row) }}</strong>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="170" fixed="right" align="center">
                <template #default="{ row }">
                  <el-button type="primary" size="small" @click="handleDispatch(row, firstDispatchDate(row))">派工</el-button>
                  <el-button v-if="row.delayed > 0" type="danger" size="small" link @click="handleDispatch(row, 'delayed')">处理延期</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-col>
      </el-row>

      <div class="matrix-section">
        <div class="matrix-title-line">
          <div>
            <div class="panel-title">日期矩阵明细</div>
            <div class="panel-subtitle">保留原有按日期查看方式，方便你横向检查某天任务负荷。</div>
          </div>
        </div>
        <el-table
          v-loading="loading"
          :data="filteredTableData"
          border
          style="width: 100%"
          class="dispatch-matrix-table"
          :header-cell-style="{ background: '#f5f7fa', color: '#303133', fontWeight: 'bold' }"
          empty-text="当前筛选条件下暂无待派工任务"
        >
          <el-table-column prop="production_no" label="生产单号" width="140" fixed />
          <el-table-column prop="product_name" label="产品名称" min-width="150" fixed show-overflow-tooltip />
          <el-table-column prop="process_name" label="工序" width="110" fixed />
          <el-table-column label="已延期" align="center" width="120">
            <template #default="{ row }">
              <div class="action-cell">
                <span class="qty delayed-text" v-if="row.delayed > 0">{{ row.delayed }}</span>
                <el-button v-if="row.delayed > 0" type="danger" link @click="handleDispatch(row, 'delayed')">派工</el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column v-for="date in dynamicDates" :key="date" :label="formatDateLabel(date)" align="center" width="120">
            <template #default="{ row }">
              <div class="action-cell">
                <el-tag v-if="row.dates?.[date]" :type="resolveDateTaskStatusType(row, date)" effect="plain" size="small">
                  {{ row.dates[date] }} / {{ resolveDateTaskStatusText(row, date) }}
                </el-tag>
                <el-button v-if="row.dates?.[date]" type="primary" link @click="handleDispatch(row, date)">处理</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import dayjs from 'dayjs'
import { forceCompleteProductionOrder, productionOrderList, getDispatchPlan } from '@/api/production'

type DispatchPlanTaskInfo = {
  task_id: number
  quantity: number
  dispatch_status: string
  shift: string
  machine_name: string
}

type DispatchPlanRow = {
  production_no: string
  product_name: string
  process_name: string
  delayed: number
  dates: Record<string, number>
  date_tasks?: Record<string, DispatchPlanTaskInfo[]>
}

type OrderCard = {
  productionNo: string
  productName: string
  processCount: number
  totalQuantity: number
  delayedQuantity: number
}

const router = useRouter()
const loading = ref(false)
const forceCompleteLoading = ref(false)
const tableData = ref<DispatchPlanRow[]>([])
const selectedOrderNo = ref('')
const orderKeyword = ref('')
const page = ref(1)
const pageSize = ref(15)
const total = ref(0)
const filterForm = reactive({
  dateRange: [dayjs().format('YYYY-MM-DD'), dayjs().format('YYYY-MM-DD')] as [string, string],
  productionNo: '',
  processName: ''
})

const selectedDates = computed(() => {
  const [startDate, endDate] = filterForm.dateRange || ['', '']
  if (!startDate || !endDate) return [] as string[]
  const start = dayjs(startDate)
  const end = dayjs(endDate)
  if (!start.isValid() || !end.isValid()) return [] as string[]
  const dates: string[] = []
  let cursor = start
  while (cursor.isBefore(end) || cursor.isSame(end, 'day')) {
    dates.push(cursor.format('YYYY-MM-DD'))
    cursor = cursor.add(1, 'day')
  }
  return dates
})

const dynamicDates = computed(() => selectedDates.value)

const processOptions = computed(() => {
  return Array.from(new Set(tableData.value.map(row => row.process_name).filter(Boolean))).sort()
})

const filteredTableData = computed(() => {
  const processName = filterForm.processName
  return tableData.value.filter(row => {
    const matchProcess = !processName || row.process_name === processName
    return matchProcess
  })
})

const orderCards = computed<OrderCard[]>(() => {
  const orderMap = new Map<string, OrderCard>()
  filteredTableData.value.forEach(row => {
    const current = orderMap.get(row.production_no) || {
      productionNo: row.production_no,
      productName: row.product_name,
      processCount: 0,
      totalQuantity: 0,
      delayedQuantity: 0
    }
    current.processCount += 1
    current.delayedQuantity += Number(row.delayed || 0)
    current.totalQuantity += rowTotalQuantity(row)
    if (!current.productName && row.product_name) {
      current.productName = row.product_name
    }
    orderMap.set(row.production_no, current)
  })
  return Array.from(orderMap.values()).sort((a, b) => a.productionNo.localeCompare(b.productionNo))
})

const visibleOrderCards = computed(() => {
  const keyword = orderKeyword.value.trim().toLowerCase()
  if (!keyword) return orderCards.value
  return orderCards.value.filter(order => {
    return order.productionNo.toLowerCase().includes(keyword) || order.productName.toLowerCase().includes(keyword)
  })
})

const selectedOrder = computed(() => orderCards.value.find(order => order.productionNo === selectedOrderNo.value))
const selectedOrderRows = computed(() => filteredTableData.value.filter(row => row.production_no === selectedOrderNo.value))
const totalDelayedQuantity = computed(() => filteredTableData.value.reduce((sum, row) => sum + Number(row.delayed || 0), 0))
const totalPlannedQuantity = computed(() => filteredTableData.value.reduce((sum, row) => sum + rowTotalQuantity(row), 0))

const formatDateLabel = (dateStr: string) => {
  if (dateStr === dayjs().format('YYYY-MM-DD')) return '今日'
  return dayjs(dateStr).format('M月D日')
}

function rowDateChips(row: DispatchPlanRow) {
  return dynamicDates.value
    .filter(date => Number(row.dates?.[date] || 0) > 0)
    .map(date => ({
      date,
      label: formatDateLabel(date),
      quantity: Number(row.dates[date]),
      statusText: resolveDateTaskStatusText(row, date),
      statusType: resolveDateTaskStatusType(row, date)
    }))
}

function resolveDateTaskStatusText(row: DispatchPlanRow, date: string) {
  const tasks = row.date_tasks?.[date] || []
  if (tasks.some(task => task.dispatch_status === 'material_missing')) return '待料'
  if (tasks.some(task => task.dispatch_status === 'pending')) return '待派工'
  if (tasks.some(task => task.dispatch_status === 'in_progress')) return '进行中'
  if (tasks.some(task => task.dispatch_status === 'partial')) return '部分完成'
  if (tasks.some(task => task.dispatch_status === 'done')) return '已完成'
  return '待派工'
}

function resolveDateTaskStatusType(row: DispatchPlanRow, date: string): 'danger' | 'warning' | 'success' | 'primary' {
  const text = resolveDateTaskStatusText(row, date)
  if (text === '待料') return 'danger'
  if (text === '进行中' || text === '部分完成') return 'warning'
  if (text === '已完成') return 'success'
  return 'primary'
}

function firstDateTask(row: DispatchPlanRow, date: string) {
  return row.date_tasks?.[date]?.[0]
}

function rowTotalQuantity(row: DispatchPlanRow) {
  const dateQuantity = Object.values(row.dates || {}).reduce((sum, value) => sum + Number(value || 0), 0)
  return Number(row.delayed || 0) + dateQuantity
}

function firstDispatchDate(row: DispatchPlanRow) {
  const matched = dynamicDates.value.find(date => Number(row.dates?.[date] || 0) > 0)
  return matched || (row.delayed > 0 ? 'delayed' : dayjs().format('YYYY-MM-DD'))
}

function selectOrder(orderNo: string) {
  selectedOrderNo.value = orderNo
}

function syncSelectedOrder() {
  const firstOrder = orderCards.value[0]
  if (!firstOrder) {
    selectedOrderNo.value = ''
    return
  }
  if (!selectedOrderNo.value || !orderCards.value.some(order => order.productionNo === selectedOrderNo.value)) {
    selectedOrderNo.value = firstOrder.productionNo
  }
}

function setToday() {
  const today = dayjs().format('YYYY-MM-DD')
  filterForm.dateRange = [today, today]
  fetchData()
}

function setThisWeek() {
  filterForm.dateRange = [dayjs().startOf('week').add(1, 'day').format('YYYY-MM-DD'), dayjs().startOf('week').add(7, 'day').format('YYYY-MM-DD')]
  fetchData()
}

function resetFilters() {
  const today = dayjs().format('YYYY-MM-DD')
  filterForm.dateRange = [today, today]
  filterForm.productionNo = ''
  filterForm.processName = ''
  orderKeyword.value = ''
  page.value = 1
  fetchData()
}

const fetchData = async () => {
  loading.value = true
  try {
    const [start_date, end_date] = filterForm.dateRange || ['', '']
    const res = await getDispatchPlan({
      start_date,
      end_date,
      production_no: filterForm.productionNo || undefined,
      process_name: filterForm.processName || undefined,
      page: page.value,
      page_size: pageSize.value
    })
    if (res.code === 200) {
      tableData.value = Array.isArray(res.data) ? res.data : []
      total.value = res.total || 0
      await nextTick()
      syncSelectedOrder()
    } else {
      ElMessage.error(res.message || '加载派工计划失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载派工计划失败')
  } finally {
    loading.value = false
  }
}

const findProductionOrderId = async (productionNo: string) => {
  const res = await productionOrderList({ production_no: productionNo, page: 1, page_size: 1 })
  if (res.code !== 200 || !Array.isArray(res.data) || !res.data[0]?.order_id) {
    throw new Error('未找到该生产订单')
  }
  return Number(res.data[0].order_id)
}

const handleForceComplete = async (productionNo: string) => {
  if (!productionNo || forceCompleteLoading.value) return
  try {
    await ElMessageBox.confirm(
      `确认将生产订单 ${productionNo} 强制标记为已全完结？该订单未完成/待派工/待料/进行中的工序任务也会同步标记完成。`,
      '已全完结确认',
      { type: 'warning', confirmButtonText: '确认完结', cancelButtonText: '取消' }
    )
    forceCompleteLoading.value = true
    const orderId = await findProductionOrderId(productionNo)
    const res = await forceCompleteProductionOrder(orderId)
    if (res.code === 200) {
      ElMessage.success('订单已全完结')
      await fetchData()
    } else {
      ElMessage.error(res.message || '订单完结失败')
    }
  } catch (error: any) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error(error.message || '订单完结失败')
    }
  } finally {
    forceCompleteLoading.value = false
  }
}

const handleDispatch = (row: DispatchPlanRow, targetDate: string) => {
  const task = firstDateTask(row, targetDate)
  router.push({
    name: 'TodayTask',
    query: {
      orderNo: row.production_no,
      date: targetDate === 'delayed' ? undefined : targetDate,
      processName: row.process_name,
      taskId: task?.task_id,
      shift: task?.shift,
      machineName: task?.machine_name,
      status: task?.dispatch_status
    }
  })
}

function goOrderDispatch(orderNo: string) {
  const queryDate = dynamicDates.value.length === 1 ? dynamicDates.value[0] : dayjs().format('YYYY-MM-DD')
  router.push({ name: 'TodayTask', query: { orderNo, date: queryDate } })
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
.dispatch-center-container {
  padding: 20px;
  background: #f5f7fb;
}
.card-header,
.panel-header,
.matrix-title-line {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.title {
  font-size: 20px;
  font-weight: 700;
  color: #1f2d3d;
}
.title-tag {
  margin-left: 10px;
}
.mb-20 {
  margin-bottom: 20px;
}
.filter-panel,
.order-list-panel,
.process-panel,
.matrix-section {
  border: 1px solid #e4e7ed;
  border-radius: 10px;
  background: #fff;
  padding: 16px;
}
.order-list-panel {
  padding: 12px;
}
.quick-actions {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}
.summary-row :deep(.el-col) {
  margin-bottom: 10px;
}
.summary-card {
  border-radius: 10px;
  background: linear-gradient(135deg, #ffffff 0%, #eef5ff 100%);
  border: 1px solid #e4eaf5;
  padding: 16px;
}
.summary-label {
  color: #667085;
  font-size: 13px;
  margin-bottom: 8px;
}
.summary-value {
  font-size: 24px;
  font-weight: 700;
  color: #303133;
}
.summary-value.primary {
  color: #2563eb;
}
.summary-value.danger {
  color: #ef4444;
}
.summary-value.warning {
  color: #f59e0b;
}
.order-workbench {
  align-items: stretch;
}
.panel-title {
  font-size: 16px;
  font-weight: 700;
  color: #1f2937;
}
.panel-subtitle {
  color: #7a8699;
  font-size: 13px;
  margin-top: 6px;
}
.order-search {
  margin: 10px 0;
}
.order-list {
  max-height: 520px;
  overflow-y: auto;
  padding-right: 4px;
}
.order-card {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 8px 10px;
  margin-bottom: 7px;
  cursor: pointer;
  transition: all 0.2s ease;
  background: #fff;
}
.order-card:hover,
.order-card.active {
  border-color: #2563eb;
  box-shadow: 0 8px 22px rgba(37, 99, 235, 0.12);
}
.order-card.active {
  background: #eff6ff;
}
.order-main-line,
.order-meta,
.panel-actions {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  align-items: center;
}
.order-no {
  color: #1d4ed8;
  font-weight: 700;
  font-size: 13px;
}
.order-product {
  color: #374151;
  margin: 6px 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12px;
}
.order-meta {
  color: #7a8699;
  font-size: 12px;
}
.order-card-actions {
  margin-top: 6px;
  text-align: right;
}
.date-chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.muted-text {
  color: #9ca3af;
}
.qty {
  font-weight: bold;
  font-size: 14px;
  margin-right: 8px;
}
.delayed-text {
  color: #f56c6c;
}
.action-cell {
  display: flex;
  align-items: center;
  justify-content: center;
}
@media (max-width: 768px) {
  .card-header,
  .panel-header,
  .matrix-title-line {
    align-items: flex-start;
    flex-direction: column;
    gap: 10px;
  }
  .quick-actions {
    flex-wrap: wrap;
  }
}
</style>
