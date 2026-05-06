<template>
  <div class="production-dispatch-container">
    <el-card class="mb-20">
<<<<<<< HEAD
      <template #header>
        <div class="card-header">
          <span>今日可执行任务</span>
          <span class="header-tip">日期 / {{ currentDate }}</span>
=======
      <div class="page-title-container">
        <div class="page-title">生产任务派工</div>
        <div class="header-actions">
          <span class="header-tip">排程日期区间</span>
          <el-date-picker
            v-model="selectedDateRange"
            type="daterange"
            unlink-panels
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 280px"
            @change="handleDateRangeChange"
          />
          <el-select
            v-model="selectedOrderNo"
            clearable
            filterable
            placeholder="筛选生产订单"
            style="width: 220px"
            @change="handleOrderChange"
          >
            <el-option v-for="item in orderOptions" :key="item" :label="item" :value="item" />
          </el-select>
          <span class="header-tip">当前：{{ currentRangeText }}</span>
          <el-button link type="primary" @click="loadData">刷新</el-button>
          <el-button link @click="resetFilters">重置</el-button>
>>>>>>> 1bba7c5638a9a779c7b6cdd15a2e5d3fd45f6154
        </div>
      </div>

      <div class="shift-time-tip">班次时间：{{ shiftTimeLegend }}</div>

      <el-alert
        v-if="selectedCtx.orderNo"
        :title="`来自排程：订单 ${selectedCtx.orderNo} | 工序 ${selectedCtx.processName || '—'} | 机台 ${selectedCtx.machine || '—'} | 班次 ${selectedCtx.shift || '—'} | 日期 ${selectedCtx.date || '—'}`"
        type="success"
        :closable="false"
        style="margin-bottom: 10px"
      />

<<<<<<< HEAD
      <!-- 筛选 Tab -->
      <div class="filter-tabs mb-20">
        <el-tabs v-model="activeTab" @tab-click="handleTabClick">
          <el-tab-pane label="待料" name="待料" />
          <el-tab-pane label="待派工" name="待派工" />
          <el-tab-pane label="进行中" name="进行中" />
          <el-tab-pane label="部分完成" name="部分完成" />
          <el-tab-pane label="已完成" name="已完成" />
        </el-tabs>
      </div>

      <!-- 区块一：生产任务明细 -->
      <div class="section-container mb-20">
        <div class="section-title">生产任务明细</div>
        <el-table 
          :data="filteredTaskList" 
          border 
=======
      <div class="section-container mb-20">
        <el-table
          v-loading="loading"
          :data="taskList"
          border
>>>>>>> 1bba7c5638a9a779c7b6cdd15a2e5d3fd45f6154
          style="width: 100%"
          :fit="true"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          empty-text="当前暂无待派工任务"
        >
<<<<<<< HEAD
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ scope.row.status }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
          <el-table-column prop="customerName" label="客户名称" width="150" />
          <el-table-column prop="productName" label="产品名称" width="150" />
          <el-table-column prop="productSpec" label="产品规格" width="150" />
          <el-table-column prop="planQuantity" label="计划数量" width="100" />
          <el-table-column prop="completedQuantity" label="已完成数量" width="100" />
          <el-table-column prop="remainingQuantity" label="剩余数量" width="100" />
          <el-table-column label="操作" width="200">
            <template #default="scope">
              <el-button type="primary" size="small" @click="handleDispatch(scope.row)">派工</el-button>
              <el-button type="warning" size="small" @click="handleToPendingMaterial(scope.row)">转为待料</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 派工弹窗 -->
      <el-dialog v-model="dispatchDialogVisible" title="生产派工" width="400px">
        <el-form :model="dispatchForm" label-width="100px">
          <el-form-item label="生产单号">
            <el-input v-model="dispatchForm.productionOrderNo" readonly />
          </el-form-item>
          <el-form-item label="可派数量">
            <el-input v-model="dispatchForm.remainingQuantity" readonly />
          </el-form-item>
          <el-form-item label="派工数量">
            <el-input-number v-model="dispatchForm.dispatchQuantity" :min="1" :max="dispatchForm.remainingQuantity" style="width: 100%" />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="dispatchDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmDispatch">确认派工</el-button>
        </template>
      </el-dialog>

      <!-- 区块二：生产工序待派工明细 -->
      <div class="section-container mb-20">
        <div class="section-title">生产工序待派工明细</div>
        <el-table 
          :data="processList" 
          border 
=======
          <el-table-column prop="dispatchStatus" label="状态" width="110">
            <template #default="scope">
              <el-tag :type="statusTagType(scope.row.dispatchStatus)">{{ statusLabel(scope.row.dispatchStatus) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="taskDate" label="任务日期" width="120" />
          <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
          <el-table-column prop="customerName" label="客户名称" min-width="160" />
          <el-table-column prop="contractNo" label="合同号" min-width="150" />
          <el-table-column prop="productName" label="产品名称" min-width="180" />
          <el-table-column prop="productSpec" label="产品规格" min-width="180" />
          <el-table-column prop="planQuantity" label="计划数量" min-width="120" />
        </el-table>
      </div>

      <div class="section-container">
        <el-table
          v-loading="loading"
          :data="processList"
          border
>>>>>>> 1bba7c5638a9a779c7b6cdd15a2e5d3fd45f6154
          style="width: 100%"
          height="420"
          :fit="true"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          empty-text="暂无可展示工序"
        >
          <el-table-column prop="taskDate" label="任务日期" width="120" />
          <el-table-column prop="processName" label="工序" min-width="140" />
          <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
          <el-table-column prop="productName" label="产品名称" min-width="150" />
          <el-table-column prop="productSpec" label="产品规格" min-width="180" />

          <el-table-column :label="shiftHeader('白班')" min-width="180">
            <template #default="scope">
              <div class="shift-cell">
                <el-tag :type="shiftTagType(scope.row, '白班')">{{ shiftText(scope.row, '白班') }}</el-tag>
                <el-button
                  v-if="canDispatch(scope.row, '白班')"
                  type="primary"
                  link
                  size="small"
                  @click.stop="handleDispatch(scope.row, '白班')"
                >
                  派工
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column :label="shiftHeader('中班')" min-width="180">
            <template #default="scope">
              <div class="shift-cell">
                <el-tag :type="shiftTagType(scope.row, '中班')">{{ shiftText(scope.row, '中班') }}</el-tag>
                <el-button
                  v-if="canDispatch(scope.row, '中班')"
                  type="primary"
                  link
                  size="small"
                  @click.stop="handleDispatch(scope.row, '中班')"
                >
                  派工
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column :label="shiftHeader('夜班')" min-width="180">
            <template #default="scope">
              <div class="shift-cell">
                <el-tag :type="shiftTagType(scope.row, '夜班')">{{ shiftText(scope.row, '夜班') }}</el-tag>
                <el-button
                  v-if="canDispatch(scope.row, '夜班')"
                  type="primary"
                  link
                  size="small"
                  @click.stop="handleDispatch(scope.row, '夜班')"
                >
                  派工
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
<<<<<<< HEAD
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

const currentDate = ref(new Date().toLocaleDateString())
const activeTab = ref('待派工')

// 生产任务明细数据
const taskList = ref([
  {
    productionOrderNo: 'PN26030001',
    customerName: '某客户',
    contractNo: 'CON2025001',
    productName: 'BF33单抛片',
    productSpec: '85*85*0.17',
    planQuantity: 2000,
    completedQuantity: 400,
    remainingQuantity: 1600,
    status: '待派工'
  },
  {
    productionOrderNo: 'PN26030002',
    customerName: '某客户',
    contractNo: 'CON2025002',
    productName: 'BF33单抛片',
    productSpec: '85*85*0.17',
    planQuantity: 1000,
    completedQuantity: 0,
    remainingQuantity: 1000,
    status: '待料'
=======
import { computed, onMounted, reactive, ref } from 'vue'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { dispatchReference, productionOrderList } from '@/api/production'
import { processTaskDispatch, processTaskList, tasksAwaitingDispatch } from '@/api/processTask'

type ShiftName = '白班' | '中班' | '夜班'

interface DispatchTask {
  taskId: number
  taskDate: string
  sequence: number
  processName: string
  processGroup: string
  productionOrderNo: string
  customerName: string
  contractNo: string
  productName: string
  productSpec: string
  planQuantity: number
  shift: ShiftName
  machineName: string
  operatorName?: string
  dispatchStatus: string
  dispatchNo: string
}

interface ProcessRow {
  key: string
  taskDate: string
  sequence: number
  processName: string
  productionOrderNo: string
  productName: string
  productSpec: string
  shiftMap: Record<ShiftName, DispatchTask | null>
}

interface OrderMeta {
  customerName: string
  contractNo: string
  productName: string
  productSpec: string
}

const SHIFT_LIST: ShiftName[] = ['白班', '中班', '夜班']
const SHIFT_LABEL: Record<ShiftName, string> = {
  白班: '白班',
  中班: '中班',
  夜班: '晚班'
}
const SHIFT_TIME_MAP: Record<ShiftName, string> = {
  白班: '08:00-16:00',
  中班: '16:00-00:00',
  夜班: '00:00-08:00'
}

const route = useRoute()
const router = useRouter()
const selectedCtx = reactive({
  orderNo: String(route.query.orderNo || ''),
  processName: String(route.query.processName || ''),
  machine: String(route.query.machine || ''),
  shift: String(route.query.shift || ''),
  date: String(route.query.date || '')
})

function initDateRange(): [string, string] {
  const today = dayjs().format('YYYY-MM-DD')
  const startDate = String(route.query.start_date || '')
  const endDate = String(route.query.end_date || '')
  const singleDate = String(route.query.date || '')

  if (startDate && endDate) {
    return [startDate, endDate]
>>>>>>> 1bba7c5638a9a779c7b6cdd15a2e5d3fd45f6154
  }
  if (singleDate) {
    return [singleDate, singleDate]
  }
  return [today, dayjs(today).add(6, 'day').format('YYYY-MM-DD')]
}

<<<<<<< HEAD
const filteredTaskList = computed(() => {
  return taskList.value.filter(task => task.status === activeTab.value)
})

const getStatusType = (status: string) => {
  switch (status) {
    case '待料': return 'danger'
    case '待派工': return 'warning'
    case '进行中': return ''
    case '部分完成': return 'info'
    case '已完成': return 'success'
    default: return 'info'
  }
}

const handleTabClick = () => {
  // 切换 tab 逻辑
}

// 派工相关
const dispatchDialogVisible = ref(false)
const dispatchForm = reactive({
  productionOrderNo: '',
  remainingQuantity: 0,
  dispatchQuantity: 0
})

const handleDispatch = (row: any) => {
  if (row.status === '待料') {
    ElMessageBox.confirm('当前任务处于“待料”状态，是否先确认为“待派工”？', '提示', {
      confirmButtonText: '转待派工',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      row.status = '待派工'
      ElMessage.success('已转为待派工')
    }).catch(() => {})
    return
  }
  
  dispatchForm.productionOrderNo = row.productionOrderNo
  dispatchForm.remainingQuantity = row.remainingQuantity
  dispatchForm.dispatchQuantity = row.remainingQuantity
  dispatchDialogVisible.value = true
}

const confirmDispatch = () => {
  const task = taskList.value.find(t => t.productionOrderNo === dispatchForm.productionOrderNo)
  if (task) {
    task.status = '进行中'
    ElMessage.success(`订单 ${task.productionOrderNo} 已成功派工 ${dispatchForm.dispatchQuantity}`)
    dispatchDialogVisible.value = false
  }
}

const handleToPendingMaterial = (row: any) => {
  row.status = '待料'
  ElMessage.warning(`订单 ${row.productionOrderNo} 已挂起为“待料”`)
}

// 工序待派工明细数据
const processList = ref([
  // 研磨工序 1-9
  { processName: '研磨工序1', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序2', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序3', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'scan' },
  { processName: '研磨工序4', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'report' },
  { processName: '研磨工序5', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序6', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序7', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序8', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序9', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  // 抛光工序 1-5
  { processName: '抛光工序1', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '抛光工序2', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '抛光工序3', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '抛光工序4', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '抛光工序5', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' }
])

const processDetail = reactive({
  operator: '2025年12月19日', // 暂时按要求填日期，实际应为人名
  dispatchNo: '202512-0002',
  thickness: '0.165',
  tolerance: '±0.005'
=======
const selectedDateRange = ref<[string, string]>(initDateRange())
const selectedOrderNo = ref(selectedCtx.orderNo || '')
const currentRangeText = computed(() => {
  const [startDate, endDate] = selectedDateRange.value
  if (!startDate && !endDate) return '-'
  if (startDate === endDate) return startDate
  return `${startDate} ~ ${endDate}`
>>>>>>> 1bba7c5638a9a779c7b6cdd15a2e5d3fd45f6154
})
const shiftTimeLegend = computed(() => SHIFT_LIST.map(shift => `${SHIFT_LABEL[shift]} ${SHIFT_TIME_MAP[shift]}`).join(' ｜ '))

const loading = ref(false)
const taskList = ref<DispatchTask[]>([])
const processList = ref<ProcessRow[]>([])
const orderOptions = ref<string[]>([])

function normalizeShift(value: string): ShiftName {
  if (value === '晚班') return '夜班'
  if (value === '中班' || value === '夜班') return value
  return '白班'
}

function formatTaskDate(rawDate: unknown): string {
  if (!rawDate) return ''
  const text = String(rawDate)
  const parsed = dayjs(text)
  if (parsed.isValid()) return parsed.format('YYYY-MM-DD')
  return text.slice(0, 10)
}

function dispatchStatusWeight(status: string) {
  if (status === 'done') return 3
  if (status === 'pending') return 2
  if (status === 'unplanned') return 1
  return 0
}

function statusLabel(status: string) {
  if (status === 'done') return '已派工'
  if (status === 'unplanned') return '不派工'
  return '待派工'
}

function statusTagType(status: string): 'success' | 'warning' | 'danger' {
  if (status === 'done') return 'success'
  if (status === 'unplanned') return 'danger'
  return 'warning'
}

function shiftText(row: ProcessRow, shift: ShiftName) {
  const task = row.shiftMap[shift]
  if (!task) return '未排班'
  return statusLabel(task.dispatchStatus)
}

function shiftTagType(row: ProcessRow, shift: ShiftName): 'success' | 'warning' | 'danger' | 'info' {
  const task = row.shiftMap[shift]
  if (!task) return 'info'
  return statusTagType(task.dispatchStatus)
}

function canDispatch(row: ProcessRow, shift: ShiftName) {
  const task = row.shiftMap[shift]
  return Boolean(task && task.dispatchStatus === 'pending')
}

function shiftHeader(shift: ShiftName) {
  return `${SHIFT_LABEL[shift]} (${SHIFT_TIME_MAP[shift]})`
}

function getActiveRange(): [string, string] {
  const [startDate, endDate] = selectedDateRange.value
  const start = startDate || dayjs().format('YYYY-MM-DD')
  const end = endDate || start
  if (dayjs(start).isAfter(dayjs(end))) return [end, start]
  return [start, end]
}

function syncRouteQuery() {
  const nextQuery: Record<string, string> = {}
  Object.entries(route.query).forEach(([key, val]) => {
    if (typeof val === 'string' && val) nextQuery[key] = val
  })

  const [startDate, endDate] = getActiveRange()
  if (selectedOrderNo.value) {
    nextQuery.orderNo = selectedOrderNo.value
  } else {
    delete nextQuery.orderNo
  }

  if (startDate === endDate) {
    nextQuery.date = startDate
    delete nextQuery.start_date
    delete nextQuery.end_date
  } else {
    nextQuery.start_date = startDate
    nextQuery.end_date = endDate
    delete nextQuery.date
  }
  router.replace({ query: nextQuery }).catch(() => {})
}

function handleDateRangeChange() {
  syncRouteQuery()
  loadData()
}

function handleOrderChange() {
  syncRouteQuery()
  loadData()
}

function resetFilters() {
  const today = dayjs().format('YYYY-MM-DD')
  selectedDateRange.value = [today, dayjs(today).add(6, 'day').format('YYYY-MM-DD')]
  selectedOrderNo.value = ''
  syncRouteQuery()
  loadData()
}

async function generateDispatchNo() {
  const [startDate] = getActiveRange()
  try {
    const refRes = await dispatchReference()
    if (refRes.code === 200 && refRes.data?.dispatch_no) {
      return String(refRes.data.dispatch_no)
    }
  } catch (_) {}
  return `PG-${dayjs(startDate).format('YYYYMMDD')}${dayjs().format('HHmmss')}`
}

async function loadOrderMetaMap() {
  const map = new Map<string, OrderMeta>()
  try {
    const res = await productionOrderList()
    if (res.code === 200 && Array.isArray(res.data)) {
      res.data.forEach((item: any) => {
        const key = String(item?.production_no || '')
        if (!key) return
        map.set(key, {
          customerName: String(item?.customer_name || item?.customer?.customer_name || ''),
          contractNo: String(item?.order_no || ''),
          productName: String(item?.product_name || ''),
          productSpec: String(item?.specification || '')
        })
      })
    }
  } catch (_) {}
  return map
}

function normalizeTask(raw: any, metaMap: Map<string, OrderMeta>): DispatchTask {
  const productionOrderNo = String(raw?.production_order_no || '')
  const meta = metaMap.get(productionOrderNo)
  return {
    taskId: Number(raw?.task_id || 0),
    taskDate: formatTaskDate(raw?.task_date),
    sequence: Number(raw?.sequence || 0),
    processName: String(raw?.step_name || ''),
    processGroup: String(raw?.step_group || ''),
    productionOrderNo,
    customerName: String(meta?.customerName || ''),
    contractNo: String(meta?.contractNo || ''),
    productName: String(meta?.productName || ''),
    productSpec: String(meta?.productSpec || ''),
    planQuantity: Number(raw?.plan_quantity || 0),
    shift: normalizeShift(String(raw?.shift || '白班')),
    machineName: String(raw?.machine_name || '机台1'),
    dispatchStatus: String(raw?.dispatch_status || 'pending'),
    dispatchNo: String(raw?.dispatch_no || '')
  }
}

function buildProcessRows(tasks: DispatchTask[]) {
  const grouped = new Map<string, ProcessRow>()
  tasks.forEach(task => {
    const groupKey = `${task.taskDate}__${task.productionOrderNo}__${task.sequence}__${task.processName}`
    if (!grouped.has(groupKey)) {
      grouped.set(groupKey, {
        key: groupKey,
        taskDate: task.taskDate,
        sequence: task.sequence,
        processName: task.processName,
        productionOrderNo: task.productionOrderNo,
        productName: task.productName,
        productSpec: task.productSpec,
        shiftMap: {
          白班: null,
          中班: null,
          夜班: null
        }
      })
    }
    const row = grouped.get(groupKey)!
    const existed = row.shiftMap[task.shift]
    if (!existed || dispatchStatusWeight(task.dispatchStatus) >= dispatchStatusWeight(existed.dispatchStatus)) {
      row.shiftMap[task.shift] = task
    }
  })

  return Array.from(grouped.values()).sort((a, b) => {
    if (a.taskDate !== b.taskDate) return a.taskDate.localeCompare(b.taskDate)
    if (a.productionOrderNo !== b.productionOrderNo) return a.productionOrderNo.localeCompare(b.productionOrderNo)
    return a.sequence - b.sequence
  })
}

function buildTaskQuery(activeOrderNo: string) {
  const [startDate, endDate] = getActiveRange()
  const taskQuery: Record<string, string> = {}
  if (startDate === endDate) {
    taskQuery.date = startDate
  } else {
    taskQuery.start_date = startDate
    taskQuery.end_date = endDate
  }
  if (activeOrderNo) taskQuery.production_order_no = activeOrderNo
  return { taskQuery, singleDate: startDate === endDate, startDate, endDate }
}

function updateOrderOptions(orderMetaMap: Map<string, OrderMeta>, allTasks: DispatchTask[], pendingTasks: DispatchTask[]) {
  const mergedOrderNo = new Set<string>([
    ...Array.from(orderMetaMap.keys()),
    ...allTasks.map(item => item.productionOrderNo),
    ...pendingTasks.map(item => item.productionOrderNo)
  ])
  orderOptions.value = Array.from(mergedOrderNo).filter(Boolean).sort((a, b) => a.localeCompare(b))
}

async function handleDispatch(row: ProcessRow, shift: ShiftName) {
  const task = row.shiftMap[shift]
  if (!task || task.dispatchStatus !== 'pending') {
    ElMessage.warning('当前班次没有可派工任务。')
    return
  }

  try {
    const dispatchNo = await generateDispatchNo()
    const res = await processTaskDispatch(task.taskId, {
      dispatch_no: dispatchNo,
      shift,
      machine: task.machineName || selectedCtx.machine || '机台1',
      operator: task.operatorName || '系统派工'
    })

    if (res.code !== 200) {
      ElMessage.error(res.message || '派工失败')
      return
    }
    ElMessage.success(`派工成功：${task.taskDate} ${task.processName} ${SHIFT_LABEL[shift]}`)
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '派工异常')
  }
}

async function loadData() {
  loading.value = true
  try {
    const orderMetaMap = await loadOrderMetaMap()
    const activeOrderNo = String(selectedOrderNo.value || '').trim()
    const { taskQuery, singleDate, startDate, endDate } = buildTaskQuery(activeOrderNo)

    const allTaskRes = await processTaskList(taskQuery)
    const allRaw = allTaskRes.code === 200 && Array.isArray(allTaskRes.data) ? allTaskRes.data : []
    const allTasks = allRaw.map((item: any) => normalizeTask(item, orderMetaMap))

    let pendingRaw: any[] = []
    if (singleDate) {
      try {
        const pendingRes = await tasksAwaitingDispatch({ date: startDate })
        pendingRaw = pendingRes.code === 200 && Array.isArray(pendingRes.data) ? pendingRes.data : []
      } catch (_) {
        pendingRaw = allRaw.filter((item: any) => String(item?.dispatch_status || '') === 'pending')
      }
    } else {
      const pendingRes = await processTaskList({
        start_date: startDate,
        end_date: endDate,
        status: 'pending',
        ...(activeOrderNo ? { production_order_no: activeOrderNo } : {})
      })
      pendingRaw = pendingRes.code === 200 && Array.isArray(pendingRes.data) ? pendingRes.data : []
    }

    const pendingTasks = pendingRaw
      .map((item: any) => normalizeTask(item, orderMetaMap))
      .filter((item: DispatchTask) => (activeOrderNo ? item.productionOrderNo === activeOrderNo : true))

    updateOrderOptions(orderMetaMap, allTasks, pendingTasks)
    taskList.value = pendingTasks
    processList.value = buildProcessRows(activeOrderNo ? allTasks.filter((item: DispatchTask) => item.productionOrderNo === activeOrderNo) : allTasks)
  } catch (error: any) {
    ElMessage.error(error.message || '加载派工数据失败')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await loadData()
})
</script>

<style scoped>
.production-dispatch-container {
  padding: 20px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-tip {
  color: #909399;
  font-size: 14px;
}

.shift-time-tip {
  margin-bottom: 10px;
  color: #606266;
  font-size: 13px;
}

.mb-20 {
  margin-bottom: 20px;
}

.shift-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
</style>
