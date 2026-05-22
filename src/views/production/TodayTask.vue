﻿﻿﻿﻿﻿<template>
  <div class="today-dispatch-container">
    <el-card shadow="never" v-loading="loading">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">
            今日任务/车间工作台
            <el-tag type="success" effect="plain" class="page-title-tag">
              {{ selectedDateDisplay }}
            </el-tag>
          </div>
        </div>
        <div class="header-right">
          <el-date-picker
            v-model="selectedDate"
            type="date"
            placeholder="选择日期"
            value-format="YYYY-MM-DD"
            style="width: 160px"
            @change="handleDateChange"
          />
          <el-button link type="primary" @click="refresh" class="refresh-btn">
            刷新
          </el-button>
        </div>
      </div>

      <!-- 今日统计指标 (取代原车间看板) -->
      <el-row :gutter="20" class="mb-20">
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日计划投入</div>
              <div class="metric-value">{{ stats.total }}</div>
              <div class="metric-sub-label">待派工: {{ pendingCount }} | 进行中: {{ inProgressCount }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日已入库</div>
              <div class="metric-value success">{{ stats.completed }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日剩余</div>
              <div class="metric-value warning">{{ stats.remaining }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">缺料任务数</div>
              <div class="metric-value danger">{{ materialMissingCount }}</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <!-- 筛选 Tab -->
      <div class="filter-tabs mb-20">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="待料" name="material_missing" />
          <el-tab-pane label="待派工" name="pending" />
          <el-tab-pane label="进行中" name="in_progress" />
          <el-tab-pane label="部分完成" name="partial" />
          <el-tab-pane label="已完成" name="done" />
        </el-tabs>
      </div>

      <el-alert
        v-if="totalTasks === 0"
        type="info"
        show-icon
        :closable="false"
        title="今日暂无符合条件的任务。"
        style="margin-bottom: 16px"
      />

      <div class="dispatch-hint mb-10" v-if="activeTab === 'pending' || activeTab === 'material_missing'">
        <el-icon><InfoFilled /></el-icon>
        <span class="hint-text">只有 <b>待派工</b> 状态的任务才能执行派工操作。待料任务需先确认物料到齐。</span>
      </div>

      <!-- 任务列表 -->
      <div v-for="orderNo in orderGroups" :key="orderNo" class="group-section" :class="{ 'is-highlighted': highlightedTaskId && (groupedData[orderNo] || []).some(item => item.taskId === highlightedTaskId) }">
        <div class="group-header" @click="toggleGroup(orderNo)">
          <el-icon class="toggle-icon" :class="{ 'is-collapsed': collapsedGroups.includes(orderNo) }">
            <CaretBottom />
          </el-icon>
          <span class="group-name">订单：{{ orderNo }}</span>
          <span class="product-info ml-20" v-if="groupedData[orderNo]?.[0]">
            产品：{{ groupedData[orderNo][0].productName }} ({{ groupedData[orderNo][0].productSpec }})
          </span>
          <el-tag v-if="(groupedData[orderNo] || []).length > 0" size="small" type="success" style="margin-left: auto">
            {{ (groupedData[orderNo] || []).length }} 道工序
          </el-tag>
        </div>

        <el-collapse-transition>
          <div v-show="!collapsedGroups.includes(orderNo)">
            <el-table
              :data="groupedData[orderNo] || []"
              border
              stripe
              style="width: 100%"
              class="dispatch-table"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
              :row-class-name="tableRowClassName"
              row-key="taskId"
            >
              <el-table-column label="定位" width="70">
                <template #default="scope">
                  <el-tag v-if="scope.row.taskId === highlightedTaskId" type="danger" effect="dark">当前</el-tag>
                  <span v-else class="muted-text">-</span>
                </template>
              </el-table-column>
              <el-table-column prop="processName" label="工序" min-width="120" />
              <el-table-column prop="plannedShift" label="计划班次" width="110" />
              <el-table-column prop="machineName" label="计划机台" width="130">
                <template #default="scope">
                  <span>{{ resolveMachineName(scope.row.machineName) }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="planQuantity" label="计划数量" width="100" />
              <el-table-column prop="dispatchedQuantity" label="已派工" width="90" />
              <el-table-column prop="remainingDispatchQuantity" label="待派工" width="90" />
              <el-table-column prop="reportedQty" label="已退库" width="90" />
              <el-table-column prop="goodQuantity" label="合格" width="80" />
              <el-table-column prop="inboundQty" label="已入库" width="90" />
              <el-table-column label="当前卡点" min-width="130">
                <template #default="scope">
                  <el-tag :type="scope.row.stageType" effect="plain">{{ scope.row.stageText }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="dispatchNo" label="派工单号" min-width="160" show-overflow-tooltip />
              <el-table-column prop="operatorName" label="操作人" width="120" show-overflow-tooltip />
              <el-table-column label="操作" width="340" fixed="right">
                <template #default="scope">
                  <div class="table-actions">
                    <el-button
                      v-if="scope.row.dispatchStatus === 'pending'"
                      type="info"
                      size="small"
                      @click="handleMaterialCheck(scope.row)"
                    >
                      物料检查
                    </el-button>
                    <el-button
                      v-if="scope.row.dispatchStatus === 'pending'"
                      type="primary"
                      size="small"
                      @click="openConfirm(scope.row)"
                    >
                      派工
                    </el-button>
                    <el-button
                      v-if="scope.row.hasDispatch"
                      type="success"
                      size="small"
                      link
                      @click="goReporting(scope.row)"
                    >
                      去退库
                    </el-button>
                    <el-tag v-else-if="scope.row.inboundStatus === 'completed'" type="success">已完成</el-tag>
                    <el-tag v-else-if="scope.row.dispatchStatus === 'material_missing'" type="danger">待料</el-tag>
                    <el-tag v-else type="warning">{{ scope.row.stageText }}</el-tag>

                    <el-button
                      v-if="scope.row.dispatchStatus === 'pending'"
                      type="warning"
                      size="small"
                      link
                      @click="handleToPendingMaterial(scope.row)"
                    >
                      转待料
                    </el-button>
                    <el-button
                      v-if="scope.row.dispatchStatus === 'material_missing'"
                      type="success"
                      size="small"
                      link
                      @click="handleMaterialArrived(scope.row)"
                    >
                      物料已齐
                    </el-button>
                  </div>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-transition>
      </div>

      <div v-if="orderGroups.length === 0" class="empty-state">
        <el-empty description="暂无符合条件的任务" />
      </div>
    </el-card>

    <el-dialog v-model="confirmVisible" title="派工确认" width="600px" destroy-on-close>
      <el-form :model="confirmForm" label-width="110px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="计划总量">
              <el-input v-model="confirmForm.targetQuantity" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="本次派工数量">
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="1" :max="confirmForm.remainingQuantity" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工单号">
              <el-input v-model="confirmForm.dispatchNo" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="生产订单">
              <el-input v-model="confirmForm.productionOrderNo" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="工序">
              <el-input v-model="confirmForm.processName" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工序组">
              <el-input v-model="confirmForm.processGroup" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="班次">
              <el-select v-model="confirmForm.shift" placeholder="选择班次" style="width: 100%" :disabled="confirmForm.shiftLocked">
                <el-option v-for="item in shiftOptions" :key="item" :label="item" :value="item" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="机台">
              <el-select v-model="confirmForm.machine" placeholder="选择机台" style="width: 100%">
                <el-option v-for="item in machineOptions" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="操作员">
              <el-select v-model="confirmForm.operator" placeholder="选择操作员" style="width: 100%">
                <el-option v-for="item in operatorOptions" :key="item" :label="item" :value="item" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="计划数量">
              <el-input v-model="confirmForm.planQuantity" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工数量">
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="扫码">
              <el-input v-model="confirmForm.scanCode" placeholder="扫描派工单号" />
            </el-form-item>
          </el-col>
        </el-row>

        <div class="dialog-actions">
          <el-button @click="simulateScan">模拟扫码</el-button>
          <div class="dialog-spacer"></div>
          <el-button @click="confirmVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="handleConfirm">确认派工</el-button>
        </div>
      </el-form>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { CaretBottom, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getEquipmentList } from '@/api/equipment'
import { dispatchReference, productionOrderList } from '@/api/production'
<<<<<<< HEAD
import { processTaskDispatch, processTaskList, processTaskStatusUpdate } from '@/api/processTask'
=======
import { processTaskDispatch, processTaskList, processTaskStatusUpdate, tasksAwaitingDispatch, processTaskMaterialCheck } from '@/api/processTask'
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d
import { getEmployeeList } from '@/api/employee'
import {
  buildEquipmentLookup,
  createEquipmentOptions,
  createLegacyEquipmentOption,
  isSchedulableEquipment,
  normalizeEquipmentList,
  resolveEquipmentDisplay,
  type EquipmentOption,
  type EquipmentRecord
} from '@/utils/equipment'

type TodayRow = {
  taskId: number
  productionOrderNo: string
  productName: string
  productSpec: string
  processName: string
  processGroup: string
  taskDate: string
  planQuantity: number
  completedQuantity: number
  remainingQuantity: number
  targetQuantity: number
  goodQuantity: number
  paramSummary: string
  plannedShift: string
  machineName: string
  dispatchStatus: string
  inboundStatus: string
  reportedQty: number
  inboundQty: number
  hasDispatch: boolean
  dispatchedQuantity: number
  remainingDispatchQuantity: number
  dispatchNo: string
  operatorName: string
  stageText: string
  stageType: 'success' | 'warning' | 'danger' | 'primary' | 'info'
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
  completedQuantity?: number
}

const route = useRoute()
const router = useRouter()
const selectedDate = ref<string>(String(route.query.date || dayjs().format('YYYY-MM-DD')))
const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))
const activeTab = ref(String(route.query.status || 'pending'))
const loading = ref(false)
const highlightedTaskId = ref<number | null>(route.query.taskId ? Number(route.query.taskId) : null)
const totalTasks = computed(() => orderGroups.value.reduce((sum, orderNo) => sum + (groupedData[orderNo]?.length || 0), 0))

// 统计各状态任务数
const pendingCount = ref(0)
const materialMissingCount = ref(0)
const inProgressCount = ref(0)

// 增加统计数据源
const stats = reactive({
  total: 0,
  completed: 0,
  remaining: 0
})

const orderGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const collapsedGroups = ref<string[]>([])
const machineOptions = ref<EquipmentOption[]>([])
const operatorOptions = ref<string[]>([])
const shiftOptions = ['白班', '中班', '夜班']
const equipmentList = ref<EquipmentRecord[]>([])
const equipmentLookup = computed(() => buildEquipmentLookup(equipmentList.value))

const confirmVisible = ref(false)
const submitLoading = ref(false)
const confirmForm = reactive({
  taskId: 0,
  dispatchNo: '',
  productionOrderNo: '',
  processName: '',
  processGroup: '',
  shift: '',
  shiftLocked: false,
  machine: '',
  operator: '',
  planQuantity: 0,
  targetQuantity: 0,
  dispatchQuantity: 0,
  scanCode: '',
  remainingQuantity: 0
})

function handleTabChange(tabName: string | number) {
  activeTab.value = String(tabName)
  loadData()
}

async function handleMaterialCheck(row: TodayRow) {
  try {
    const res = await processTaskMaterialCheck(row.taskId, { auto_update: true })
    const result = res.data
    if (result?.is_enough) {
      ElMessage.success(result.message || '物料齐套，可派工')
    } else {
      ElMessage.warning(result?.message || '物料不足，已标记待料')
    }
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '物料检查失败')
  }
}

async function handleToPendingMaterial(row: TodayRow) {
  try {
    const { value } = await ElMessageBox.prompt('请填写待料原因，便于采购/仓库追踪处理', '转待料确认', {
      confirmButtonText: '确认转待料',
      cancelButtonText: '取消',
      inputType: 'textarea',
      inputPlaceholder: '例如：主材未到、辅料不足、仓库未备料',
      inputValidator: value => Boolean(value && value.trim()),
      inputErrorMessage: '待料原因不能为空'
    })
    const reason = String(value || '').trim()
    const res = await processTaskStatusUpdate(row.taskId, {
      dispatch_status: 'material_missing',
      reason,
      material_info: reason
    })
    if (res.code !== 200) {
      ElMessage.error(res.message || '标记待料失败')
      return
    }
    activeTab.value = 'material_missing'
    ElMessage.warning(`订单 ${row.productionOrderNo} 已转入“待料”`)
    await loadData()
  } catch (error: any) {
    if (error === 'cancel' || error === 'close') {
      return
    }
    ElMessage.error(error.message || '标记待料失败')
  }
}

async function handleMaterialArrived(row: TodayRow) {
  try {
    const res = await processTaskStatusUpdate(row.taskId, { dispatch_status: 'pending' })
    if (res.code !== 200) {
      ElMessage.error(res.message || '更新待派工失败')
      return
    }
    activeTab.value = 'pending'
    ElMessage.success(`订单 ${row.productionOrderNo} 物料已齐，已转回“待派工”`)
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '更新待派工失败')
  }
}

function resolveMachineName(machineValue: string) {
  if (!machineValue) return '未配置机台'
  return machineValue.split(',').map(m => resolveEquipmentDisplay(m.trim(), equipmentLookup.value)).join(', ')
}

function tableRowClassName({ row }: { row: TodayRow }) {
  const classNames: string[] = []
  if (row.dispatchStatus === 'material_missing') {
    classNames.push('material-missing-row')
  }
  if (row.taskId === highlightedTaskId.value) {
    classNames.push('highlighted-task-row')
  }
  return classNames.join(' ')
}

async function loadEquipmentCatalog() {
  try {
    const res = await getEquipmentList()
    if (res.code === 200) {
      equipmentList.value = normalizeEquipmentList(res.data)
      return
    }
  } catch (_) {}
  equipmentList.value = []
}

async function loadOperatorOptions() {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      operatorOptions.value = res.data.map((emp: any) => emp.name || emp.employee_name)
    }
  } catch (_) {}
}

async function loadOrderMetaMap() {
  const orderMetaMap = new Map<string, ProductionOrderMeta>()
  try {
    const res = await productionOrderList()
    if (res.code === 200 && Array.isArray(res.data)) {
      res.data.forEach((item: any) => {
        const productionNo = item?.production_no
        if (!productionNo) {
          return
        }
        orderMetaMap.set(productionNo, {
          productName: item?.product_name || '',
          productSpec: item?.specification || '',
          completedQuantity: item?.completed_quantity || 0
        })
      })
    }
  } catch (_) {}
  return orderMetaMap
}

async function genDispatchNo() {
  try {
    const res = await dispatchReference()
    if (res.code === 200 && res.data?.dispatch_no) {
      confirmForm.dispatchNo = res.data.dispatch_no
      return
    }
  } catch (_) {}
  confirmForm.dispatchNo = `DP-${dayjs().format('YYYYMMDDHHmmss')}`
}

function getTaskStage(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'planQuantity' | 'dispatchedQuantity' | 'reportedQty' | 'goodQuantity' | 'inboundQty' | 'hasDispatch'>) {
  if (row.dispatchStatus === 'material_missing') {
    return { stageText: '待料', stageType: 'danger' as const }
  }
  if (row.inboundStatus === 'completed') {
    return { stageText: '已入库完成', stageType: 'success' as const }
  }
  if (row.dispatchedQuantity > 0 && row.dispatchedQuantity < row.planQuantity && row.reportedQty > 0) {
    return { stageText: '部分派工', stageType: 'warning' as const }
  }
  if (row.reportedQty > 0 && row.reportedQty < row.dispatchedQuantity) {
    return { stageText: '部分退库', stageType: 'warning' as const }
  }
  if (row.goodQuantity > 0 && row.inboundQty < row.goodQuantity) {
    return { stageText: '待入库', stageType: 'warning' as const }
  }
  if (row.hasDispatch) {
    return { stageText: '生产进行中', stageType: 'warning' as const }
  }
  return { stageText: '待派工', stageType: 'primary' as const }
}

function goReporting(row: TodayRow) {
  const dispatchNo = row.dispatchNo.split(',').map(item => item.trim()).find(Boolean)
  router.push({ name: 'ReportingOperation', query: dispatchNo ? { dispatchNo } : { orderNo: row.productionOrderNo } })
}

function summarizeParams(jsonStr?: string) {
  if (!jsonStr) {
    return ''
  }
  try {
    const obj = JSON.parse(jsonStr)
    const entries = Object.entries(obj)
    if (entries.length === 0) {
      return ''
    }
    return entries
      .slice(0, 3)
      .map(([key, value]) => `${key}:${value}`)
      .join('，')
  } catch (_) {
    return jsonStr || ''
  }
}

function mergeTextList(source: string, incoming: string) {
  const items = new Set<string>()
  source.split(',').map(item => item.trim()).filter(Boolean).forEach(item => items.add(item))
  incoming.split(',').map(item => item.trim()).filter(Boolean).forEach(item => items.add(item))
  return Array.from(items).join(', ')
}

function toggleGroup(group: string) {
  const index = collapsedGroups.value.indexOf(group)
  if (index > -1) {
    collapsedGroups.value.splice(index, 1)
    return
  }
  collapsedGroups.value.push(group)
}

function handleDateChange(val?: string) {
  if (val) {
    loadData()
  }
}

function loadMachineOptions(row: TodayRow) {
  const options = createEquipmentOptions(equipmentList.value.filter(item => isSchedulableEquipment(item)))
  const seen = new Set(options.map(item => item.value))
  const legacy = createLegacyEquipmentOption(row.machineName, equipmentLookup.value)
  if (legacy && !seen.has(legacy.value)) {
    options.push(legacy)
  }
  machineOptions.value = options
}

async function openConfirm(row: TodayRow) {
  if (row.dispatchStatus === 'material_missing') {
    ElMessage.error('当前任务缺料，请先确认为“待派工”后再进行操作。')
    return
  }

  confirmForm.taskId = row.taskId
  confirmForm.productionOrderNo = row.productionOrderNo
  confirmForm.processName = row.processName
  confirmForm.processGroup = row.processGroup
  confirmForm.shift = row.plannedShift || shiftOptions[0] || ''
  confirmForm.shiftLocked = Boolean(row.plannedShift)
  confirmForm.planQuantity = row.planQuantity
  confirmForm.targetQuantity = row.targetQuantity
  confirmForm.remainingQuantity = row.remainingDispatchQuantity
  confirmForm.dispatchQuantity = row.remainingDispatchQuantity
  confirmForm.scanCode = ''
  confirmForm.operator = operatorOptions.value[0] || ''

  loadMachineOptions(row)
  await genDispatchNo()
  confirmForm.machine = row.machineName || machineOptions.value[0]?.value || ''
  confirmVisible.value = true
}

function simulateScan() {
  confirmForm.scanCode = confirmForm.dispatchNo
}

async function handleConfirm() {
  if (!confirmForm.shift) {
    ElMessage.warning('请先选择班次')
    return
  }
  if (!confirmForm.machine) {
    ElMessage.warning('请先选择机台')
    return
  }
  if (!confirmForm.operator) {
    ElMessage.warning('请先选择操作员')
    return
  }

  submitLoading.value = true
  try {
    const res = await processTaskDispatch(confirmForm.taskId, {
      dispatch_no: confirmForm.dispatchNo,
      dispatch_quantity: confirmForm.dispatchQuantity,
      shift: confirmForm.shift,
      machine: confirmForm.machine,
      operator: confirmForm.operator
    })
    if (res.code === 200) {
      ElMessage.success('派工成功，正在跳转打印页面...')
      confirmVisible.value = false
      router.push({
        name: 'DispatchPrint',
        query: { dispatchNo: confirmForm.dispatchNo }
      })
    } else {
      ElMessage.error(res.message || '派工失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '派工异常')
  } finally {
    submitLoading.value = false
  }
}

async function loadData() {
  loading.value = true
  try {
    const [orderMetaMap] = await Promise.all([loadOrderMetaMap()])
  let rows: TodayRow[] = []
  const selectedDateText = dayjs(selectedDate.value).format('YYYY-MM-DD')
  const queryOrderNo = String(route.query.orderNo || '')

  const res = await processTaskList({
    date: selectedDateText
  })
  if (res.code === 200) {
    rows = (res.data || []).map((task: any) => {
      const meta = orderMetaMap.get(task.production_order_no)
      const targetQty = task.target_quantity || 0
      const goodQty = task.good_quantity || 0
      return {
        taskId: task.task_id,
        productionOrderNo: task.production_order_no,
        productName: meta?.productName || '',
        productSpec: meta?.productSpec || '',
        processName: task.step_name,
        processGroup: task.step_group || task.step_name || '未分组',
        taskDate: String(task.task_date || '').slice(0, 10),
        targetQuantity: targetQty,
        goodQuantity: goodQty,
        planQuantity: targetQty,
        completedQuantity: goodQty,
        remainingQuantity: Math.max(targetQty - goodQty, 0),
        paramSummary: summarizeParams(task.process_params),
        plannedShift: task.shift || '',
        machineName: task.machine_name || '',
        dispatchStatus: task.dispatch_status || 'pending',
        inboundStatus: task.inbound_status || 'none',
        reportedQty: task.reported_quantity || task.reported_qty || 0,
        inboundQty: task.inbound_qty || 0,
        hasDispatch: ['in_progress', 'partial', 'done'].includes(String(task.dispatch_status || '')) || Number(task.reported_quantity || task.reported_qty || 0) > 0
      }
    })
<<<<<<< HEAD
  }

  const allRows = rows
  const currentDateRows = allRows.filter(row => row.taskDate === selectedDateText)
  rows = currentDateRows.filter(row => matchesActiveTab(row, activeTab.value))
=======
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => {
        const meta = orderMetaMap.get(task.production_order_no)
        const targetQty = task.target_quantity || 0
        const goodQty = task.good_quantity || 0
        return {
          taskId: task.task_id,
          productionOrderNo: task.production_order_no,
          productName: meta?.productName || '',
          productSpec: meta?.productSpec || '',
          processName: task.step_name,
          processGroup: task.step_group || task.step_name || '未分组',
          targetQuantity: targetQty,
          goodQuantity: goodQty,
          planQuantity: targetQty, // backward compatibility
          completedQuantity: goodQty, // backward compatibility
          remainingQuantity: Math.max(targetQty - goodQty, 0),
          paramSummary: summarizeParams(task.process_params),
          plannedShift: task.shift || '',
          machineName: task.machine_name || '',
          dispatchStatus: task.dispatch_status || 'pending',
          inboundStatus: task.inbound_status || 'none',
          reportedQty: task.reported_quantity || task.reported_qty || 0,
          inboundQty: task.inbound_qty || 0,
          hasDispatch: Boolean(task.dispatch_no || task.dispatched_quantity),
          dispatchedQuantity: task.dispatched_quantity || 0,
          remainingDispatchQuantity: Math.max(targetQty - (task.dispatched_quantity || 0), 0),
          dispatchNo: task.dispatch_no || '',
          operatorName: task.operator_name || '',
          stageText: '',
          stageType: 'info'
        } as TodayRow
      })
    }
  } catch (_) {
    const res = await processTaskList({
      date: selectedDateText
      // 移除 status: activeTab.value
    })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => {
        const meta = orderMetaMap.get(task.production_order_no)
        const targetQty = task.target_quantity || 0
        const goodQty = task.good_quantity || 0
        return {
          taskId: task.task_id,
          productionOrderNo: task.production_order_no,
          productName: meta?.productName || '',
          productSpec: meta?.productSpec || '',
          processName: task.step_name,
          processGroup: task.step_group || task.step_name || '未分组',
          targetQuantity: targetQty,
          goodQuantity: goodQty,
          planQuantity: targetQty, // backward compatibility
          completedQuantity: goodQty, // backward compatibility
          remainingQuantity: Math.max(targetQty - goodQty, 0),
          paramSummary: summarizeParams(task.process_params),
          plannedShift: task.shift || '',
          machineName: task.machine_name || '',
          dispatchStatus: task.dispatch_status || 'pending',
          inboundStatus: task.inbound_status || 'none',
          reportedQty: task.reported_quantity || task.reported_qty || 0,
          inboundQty: task.inbound_qty || 0,
          hasDispatch: Boolean(task.dispatch_no || task.dispatched_quantity),
          dispatchedQuantity: task.dispatched_quantity || 0,
          remainingDispatchQuantity: Math.max(targetQty - (task.dispatched_quantity || 0), 0),
          dispatchNo: task.dispatch_no || '',
          operatorName: task.operator_name || '',
          stageText: '',
          stageType: 'info'
        } as TodayRow
      })
    }
  }

  const allRows = rows
  applyRouteTarget(allRows)
  rows = allRows.filter(row => matchesActiveTab(row, activeTab.value))
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d
  
  if (queryOrderNo) {
    rows = rows.filter(row => row.productionOrderNo === queryOrderNo)
  }

<<<<<<< HEAD
  pendingCount.value = currentDateRows.filter(r => matchesActiveTab(r, 'pending')).length
  materialMissingCount.value = currentDateRows.filter(r => r.dispatchStatus === 'material_missing').length
  inProgressCount.value = currentDateRows.filter(r => matchesActiveTab(r, 'in_progress')).length
=======
  // 聚合：按 生产单号+工序 去重，合并计划数量和机台显示
  const rowMap = new Map<string, TodayRow>()
  rows.forEach(row => {
    const key = `${row.productionOrderNo}_${row.processName}`
    if (rowMap.has(key)) {
      const existing = rowMap.get(key)!
      existing.targetQuantity += row.targetQuantity
      existing.goodQuantity += row.goodQuantity
      existing.planQuantity += row.planQuantity
      existing.completedQuantity += row.completedQuantity
      existing.remainingQuantity += row.remainingQuantity
      existing.reportedQty += row.reportedQty
      existing.inboundQty += row.inboundQty
      existing.dispatchedQuantity += row.dispatchedQuantity
      existing.remainingDispatchQuantity += row.remainingDispatchQuantity
      existing.hasDispatch = existing.hasDispatch || row.hasDispatch
      if (row.dispatchNo) {
        existing.dispatchNo = mergeTextList(existing.dispatchNo, row.dispatchNo)
      }
      if (row.operatorName) {
        existing.operatorName = mergeTextList(existing.operatorName, row.operatorName)
      }
      if (existing.machineName !== row.machineName && row.machineName && row.machineName !== '机台1') {
        if (!existing.machineName.includes(row.machineName)) {
          existing.machineName = existing.machineName ? `${existing.machineName}, ${row.machineName}` : row.machineName
        }
      }
      if (existing.plannedShift !== row.plannedShift && row.plannedShift && row.plannedShift !== '白班') {
        if (!existing.plannedShift.includes(row.plannedShift)) {
          existing.plannedShift = existing.plannedShift ? `${existing.plannedShift}, ${row.plannedShift}` : row.plannedShift
        }
      }
    } else {
      rowMap.set(key, { ...row })
    }
  })
  rows = Array.from(rowMap.values()).map(row => {
    const stage = getTaskStage(row)
    return {
      ...row,
      ...stage
    }
  })

<<<<<<< HEAD
  pendingCount.value = allRows.filter(r => matchesActiveTab(r, 'pending')).length
  materialMissingCount.value = allRows.filter(r => r.dispatchStatus === 'material_missing').length
  inProgressCount.value = allRows.filter(r => r.dispatchStatus === 'in_progress').length
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12

  stats.total = currentDateRows.length
  stats.completed = currentDateRows.filter(r => matchesActiveTab(r, 'done')).length
  stats.remaining = stats.total - stats.completed
=======
  const enrichedAllRows = allRows.map(row => {
    const stage = getTaskStage(row)
    return {
      ...row,
      ...stage
    }
  })

  pendingCount.value = enrichedAllRows.filter(r => matchesActiveTab(r, 'pending')).length
  materialMissingCount.value = enrichedAllRows.filter(r => r.dispatchStatus === 'material_missing').length
  inProgressCount.value = enrichedAllRows.filter(r => matchesActiveTab(r, 'in_progress')).length

  stats.total = enrichedAllRows.reduce((sum, row) => sum + row.planQuantity, 0)
  stats.completed = enrichedAllRows.reduce((sum, row) => sum + row.inboundQty, 0)
  stats.remaining = Math.max(stats.total - stats.completed, 0)
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d

  const byOrder: Record<string, TodayRow[]> = {}
  rows.forEach(row => {
    const key = row.productionOrderNo
    if (!byOrder[key]) {
      byOrder[key] = []
    }
    byOrder[key].push(row)
  })

  Object.keys(groupedData).forEach(key => {
    delete groupedData[key]
  })
  orderGroups.value = Object.keys(byOrder).sort()
  orderGroups.value.forEach(orderNo => {
    groupedData[orderNo] = byOrder[orderNo] || []
  })
    await nextTick()
    scrollToHighlightedTask()
  } finally {
    loading.value = false
  }
}

function resolveTabByStatus(status: string) {
  if (status === 'material_missing') return 'material_missing'
  if (status === 'in_progress') return 'in_progress'
  if (status === 'partial') return 'partial'
  if (status === 'done') return 'done'
  return 'pending'
}

function resolveTabByRow(row: TodayRow) {
  if (row.dispatchStatus === 'material_missing') return 'material_missing'
  if (matchesActiveTab(row, 'done')) return 'done'
  if (matchesActiveTab(row, 'partial')) return 'partial'
  if (matchesActiveTab(row, 'in_progress')) return 'in_progress'
  return 'pending'
}

function applyRouteTarget(rows: TodayRow[]) {
  const routeTaskId = route.query.taskId ? Number(route.query.taskId) : null
  highlightedTaskId.value = routeTaskId
  const targetRow = routeTaskId ? rows.find(row => row.taskId === routeTaskId) : null
  if (targetRow) {
    activeTab.value = resolveTabByRow(targetRow)
    collapsedGroups.value = collapsedGroups.value.filter(orderNo => orderNo !== targetRow.productionOrderNo)
    return
  }
  const routeStatus = String(route.query.status || '')
  if (routeStatus) {
    activeTab.value = resolveTabByStatus(routeStatus)
  }
}

function scrollToHighlightedTask() {
  if (!highlightedTaskId.value) return
  const element = document.querySelector('.highlighted-task-row')
  if (element instanceof HTMLElement) {
    element.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }
}

function matchesActiveTab(row: TodayRow, tab: string) {
  if (tab === 'material_missing') {
    return row.dispatchStatus === 'material_missing'
  }
  if (tab === 'pending') {
    return row.dispatchStatus === 'pending' && row.remainingDispatchQuantity > 0 && !row.hasDispatch
  }
  if (tab === 'in_progress') {
    return row.hasDispatch && row.inboundStatus !== 'completed' && row.reportedQty < row.dispatchedQuantity && row.dispatchStatus !== 'partial'
  }
  if (tab === 'partial') {
    return row.hasDispatch && row.inboundStatus !== 'completed' && (
      row.remainingDispatchQuantity > 0 ||
      (row.reportedQty > 0 && row.reportedQty < row.dispatchedQuantity) ||
      (row.goodQuantity > 0 && row.inboundQty < row.goodQuantity) ||
      row.dispatchStatus === 'partial'
    )
  }
  if (tab === 'done') {
    return row.inboundStatus === 'completed'
  }
  return row.dispatchStatus === tab
}

function refresh() {
  loadData()
}

onMounted(() => {
  Promise.all([loadEquipmentCatalog(), loadOperatorOptions()]).finally(() => {
    loadData()
  })
})
</script>

<style scoped>
.today-dispatch-container {
  padding: 20px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-title {
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
}
.page-title-tag {
  margin-left: 10px;
  font-weight: normal;
}
.page-title-wrap {
  display: flex;
  align-items: center;
}
.metric-card {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #ebeef5;
  box-shadow: 0 2px 12px 0 rgba(0,0,0,0.02);
}
.metric-content {
  text-align: center;
}
.metric-label {
  font-size: 14px;
  color: #606266;
  margin-bottom: 10px;
}
.metric-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}
.metric-value.success { color: #67c23a; }
.metric-value.warning { color: #e6a23c; }
.metric-value.danger { color: #f56c6c; }
.metric-sub-label {
  font-size: 12px;
  color: #909399;
  margin-top: 8px;
}
.ml-20 {
  margin-left: 20px;
}
.mr-10 {
  margin-right: 10px;
}
.mb-20 {
  margin-bottom: 20px;
}
.mb-10 {
  margin-bottom: 10px;
}
.group-section {
  margin-bottom: 15px;
  border: 1px solid rgba(80, 121, 158, 0.1);
  border-radius: 10px;
  overflow: hidden;
  transition: box-shadow 0.3s ease;
}
.group-section:hover {
  box-shadow: 0 4px 16px rgba(80, 121, 158, 0.06);
}
.group-section.is-highlighted {
  border-color: #f56c6c;
  box-shadow: 0 0 0 2px rgba(245, 108, 108, 0.12);
}
.dispatch-table :deep(.highlighted-task-row) {
  --el-table-tr-bg-color: #fff1f0;
}
.muted-text {
  color: #c0c4cc;
}
.group-header {
  padding: 12px 18px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  cursor: pointer;
  display: flex;
  align-items: center;
}
.group-name {
  font-weight: 700;
  font-size: 15px;
  color: #1d2129;
}
.toggle-icon {
  margin-right: 8px;
  transition: transform 0.3s;
}
.toggle-icon.is-collapsed {
  transform: rotate(-90deg);
}
.dispatch-hint {
  display: flex;
  align-items: center;
  padding: 10px 16px;
  background-color: #fdf6ec;
  color: #e6a23c;
  border-radius: 8px;
  font-size: 14px;
}
.hint-text {
  margin-left: 8px;
}
.table-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: center;
}
.dialog-actions {
  display: flex;
  margin-top: 20px;
}
.dialog-spacer {
  flex: 1;
}

/* 待料行灰色背景 */
:deep(.material-missing-row) {
  background-color: #f5f7fa !important;
  color: #909399;
}
:deep(.material-missing-row .el-table__cell) {
  background-color: #f5f7fa !important;
}
</style>
