<template>
  <div class="production-plan-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">生产排班计划</div>
        <div class="header-actions">
          <el-button type="primary" @click="handleSave">
            <el-icon><Check /></el-icon>
            保存排程
          </el-button>
          <el-button type="success" style="margin-left: 10px" @click="generateTodayTasks">
            生成今日任务
          </el-button>
        </div>
      </div>

      <div class="section-container">
        <el-alert
          title="排班按订单对应的工艺路线展开，机台在排班表内增减，不再依赖独立机台配置。"
          type="info"
          show-icon
          :closable="false"
          style="margin-bottom: 20px"
        />
        <el-alert
          v-if="validationMessage"
          :title="validationMessage"
          type="warning"
          show-icon
          :closable="false"
          style="margin-bottom: 20px"
        />

        <el-form :model="orderForm" label-width="120px" class="order-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="生产订单">
                <el-select
                  v-model="orderForm.productionOrderNo"
                  placeholder="选择生产订单"
                  style="width: 100%"
                  filterable
                  @change="handleOrderChange"
                >
                  <el-option
                    v-for="item in orderOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="工艺代码">
                <el-input v-model="orderForm.processCode" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划数量">
                <el-input v-model="orderForm.planQuantity" readonly />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>

        <div class="table-actions-bar">
          <el-button type="primary" plain @click="refreshTable">
            刷新排班表
          </el-button>
        </div>

        <el-table
          :data="planTableRows"
          border
          stripe
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          class="plan-table"
        >
          <el-table-column prop="productionOrderNo" label="生产订单" min-width="140" />
          <el-table-column prop="sequence" label="工序序号" width="90" />
          <el-table-column prop="stepName" label="工序" min-width="120" />
          <el-table-column label="机台" width="160">
            <template #default="scope">
              <div class="machine-cell">
                <span>{{ scope.row.machineName }}</span>
                <el-button
                  link
                  type="primary"
                  size="small"
                  @click="addMachine(scope.row.sequence)"
                >
                  <el-icon><Plus /></el-icon>
                </el-button>
                <el-button
                  link
                  type="danger"
                  size="small"
                  @click="removeMachine(scope.row.sequence, scope.row.machineName)"
                >
                  <el-icon><Minus /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="shift" label="班次" width="100" />
          <el-table-column
            v-for="date in dateColumns"
            :key="date.iso"
            :label="date.label"
            width="120"
          >
            <template #default="scope">
              <div
                class="schedule-cell"
                :class="{
                  'is-active': Boolean(resolveCellInfo(scope.row, date.iso).statusText),
                  'is-draft': isDraftCell(scope.row, date.iso),
                  'is-empty': isCellEmpty(scope.row, date.iso)
                }"
                @click="handleCellClick(scope.row, date.iso)"
              >
                <div v-if="resolveCellInfo(scope.row, date.iso).text" class="task-text">
                  {{ resolveCellInfo(scope.row, date.iso).text }}
                </div>
                <div class="task-hint">{{ resolveCellInfo(scope.row, date.iso).hint }}</div>
                <el-tag
                  v-if="resolveCellInfo(scope.row, date.iso).statusText"
                  size="small"
                  :type="resolveCellInfo(scope.row, date.iso).statusType"
                >
                  {{ resolveCellInfo(scope.row, date.iso).statusText }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { Check, Minus, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { processStepsList } from '@/api/processRoute'
import { processTaskGenerate, processTaskList, scheduleGenerateToday, scheduleSave } from '@/api/processTask'
import { productionOrderList } from '@/api/production'

interface ProcessRouteItem {
  sequence: number
  step_name: string
  step_group: string
}

interface PlanRow {
  productionOrderNo: string
  sequence: number
  stepName: string
  stepGroup: string
  machineName: string
  shift: string
}

interface ProcessTaskRecord {
  task_id: number
  production_order_no: string
  sequence: number
  step_name: string
  step_group: string
  plan_quantity: number
  task_date?: string
  shift?: string
  machine_name?: string
  dispatch_status?: string
  taskDateISO: string
}

const route = useRoute()
const router = useRouter()

const DATE_WINDOW_DAYS = 15
const SHIFTS = ['白班', '中班', '夜班']

const orderForm = reactive({
  productionOrderNo: '',
  processCode: '',
  planQuantity: 0
})

const currentOrderNo = ref('')
const orderOptions = ref<Array<{ label: string; value: string; raw: any }>>([])
const processRoutes = ref<ProcessRouteItem[]>([])
const displayTasks = ref<ProcessTaskRecord[]>([])
const dateWindowStart = ref(getTodayISO())
const validationErrors = ref<string[]>([])
const syncingOrderContext = ref(false)

const draftAssignments = reactive<Record<string, { plan_date: string; shift: string; machine_name: string }>>({})
const machineAllocations = reactive<Record<number, string[]>>({})

const planTableRows = computed<PlanRow[]>(() => {
  const rows: PlanRow[] = []
  processRoutes.value.forEach(routeItem => {
    const machines = machineAllocations[routeItem.sequence] || ['默认机台']
    machines.forEach(machine => {
      SHIFTS.forEach(shift => {
        rows.push({
          productionOrderNo: orderForm.productionOrderNo,
          sequence: routeItem.sequence,
          stepName: routeItem.step_name,
          stepGroup: routeItem.step_group,
          machineName: machine,
          shift
        })
      })
    })
  })
  return rows
})

const dateColumns = computed(() =>
  Array.from({ length: DATE_WINDOW_DAYS }, (_, index) => {
    const iso = addDays(dateWindowStart.value, index)
    return { iso, label: formatDateLabel(iso) }
  })
)

const savedTaskMap = computed(() => {
  const map = new Map<string, { plan_quantity: number; dispatch_status: string }>()
  displayTasks.value.forEach(task => {
    if (!task.taskDateISO || !task.shift || !task.machine_name) return
    const key = buildTaskCellKey(task.production_order_no, task.taskDateISO, task.sequence, task.machine_name, task.shift)
    map.set(key, { plan_quantity: task.plan_quantity, dispatch_status: task.dispatch_status || 'pending' })
  })
  return map
})

const taskLookupBySequence = computed(() => {
  const map = new Map<number, ProcessTaskRecord>()
  displayTasks.value.forEach(task => {
    if (!map.has(task.sequence)) {
      map.set(task.sequence, task)
    }
  })
  return map
})

const validationMessage = computed(() => validationErrors.value.join('；'))

function getTodayISO() {
  const now = new Date()
  const yyyy = now.getFullYear()
  const mm = String(now.getMonth() + 1).padStart(2, '0')
  const dd = String(now.getDate()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd}`
}

function addDays(dateISO: string, offset: number) {
  const date = new Date(dateISO)
  date.setDate(date.getDate() + offset)
  const yyyy = date.getFullYear()
  const mm = String(date.getMonth() + 1).padStart(2, '0')
  const dd = String(date.getDate()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd}`
}

function formatDateLabel(dateISO: string) {
  const [, month, day] = dateISO.split('-')
  return `${Number(month)}-${Number(day)}`
}

function buildTaskCellKey(orderNo: string, dateISO: string, sequence: number, machine: string, shift: string) {
  return `${orderNo}__${dateISO}__${sequence}__${machine}__${shift}`
}

function buildDraftKey(sequence: number, dateISO: string, shift: string, machine: string) {
  return `${sequence}|${dateISO}|${shift}|${machine}`
}

function refreshValidationErrors() {
  const errors: string[] = []
  if (!orderForm.productionOrderNo) errors.push('请选择生产订单')
  if (!orderForm.processCode) errors.push('生产订单缺少工艺代码')
  validationErrors.value = Array.from(new Set(errors))
}

function clearDraftAssignments() {
  Object.keys(draftAssignments).forEach(key => {
    delete draftAssignments[key]
  })
}

function initializeMachineAllocations() {
  Object.keys(machineAllocations).forEach(key => {
    delete machineAllocations[Number(key)]
  })
  processRoutes.value.forEach(routeItem => {
    machineAllocations[routeItem.sequence] = []
  })
  displayTasks.value.forEach(task => {
    if (!task.machine_name) return
    if (!machineAllocations[task.sequence]) {
      machineAllocations[task.sequence] = []
    }
    if (!machineAllocations[task.sequence].includes(task.machine_name)) {
      machineAllocations[task.sequence].push(task.machine_name)
    }
  })
  processRoutes.value.forEach(routeItem => {
    if (!machineAllocations[routeItem.sequence] || machineAllocations[routeItem.sequence].length === 0) {
      machineAllocations[routeItem.sequence] = ['默认机台']
    }
  })
}

function normalizeTasks(tasks: any[]): ProcessTaskRecord[] {
  return tasks.map(task => ({
    task_id: task.task_id,
    production_order_no: task.production_order_no,
    sequence: task.sequence,
    step_name: task.step_name,
    step_group: task.step_group,
    plan_quantity: task.plan_quantity || 0,
    task_date: task.task_date,
    shift: task.shift || '',
    machine_name: task.machine_name || '',
    dispatch_status: task.dispatch_status || 'pending',
    taskDateISO: (task.task_date || '').slice(0, 10)
  }))
}

async function fetchProcessRoutes(processCode: string) {
  const res = await processStepsList(processCode)
  if (res.code === 200) {
    processRoutes.value = (res.data || []).map((item: any) => ({
      sequence: Number(item.sequence),
      step_name: item.step_name,
      step_group: item.step_group
    }))
  } else {
    processRoutes.value = []
  }
}

async function loadOrderScheduleData() {
  if (!orderForm.productionOrderNo) return
  const res = await processTaskList({ production_order_no: orderForm.productionOrderNo })
  if (res.code === 200) {
    const normalized = normalizeTasks(res.data || [])
    displayTasks.value = normalized
    updateDateWindowStart(normalized)
  } else {
    displayTasks.value = []
  }
  initializeMachineAllocations()
}

function updateDateWindowStart(taskList: ProcessTaskRecord[]) {
  const dates = taskList
    .map(task => task.taskDateISO)
    .filter(Boolean)
    .sort()
  dateWindowStart.value = dates[0] || getTodayISO()
}

function resolveCellInfo(row: PlanRow, dateISO: string) {
  if (isDraftCell(row, dateISO)) {
    return {
      text: `数量: ${orderForm.planQuantity || 0}`,
      hint: '待保存 / 点击取消',
      statusText: '草稿',
      statusType: 'info'
    }
  }

  const assignment = getSavedAssignment(row, dateISO)
  if (assignment) {
    const statusText = assignment.dispatch_status === 'done' ? '已派工' : '已排班'
    const statusType = assignment.dispatch_status === 'done' ? 'success' : 'warning'
    return {
      text: `数量: ${assignment.plan_quantity}`,
      hint: assignment.dispatch_status === 'done' ? '已派工不可修改' : '点击可调整',
      statusText,
      statusType
    }
  }

  return {
    text: '',
    hint: '点击添加排班',
    statusText: '',
    statusType: undefined
  }
}

function getSavedAssignment(row: PlanRow, dateISO: string) {
  return savedTaskMap.value.get(buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift))
}

function isDraftCell(row: PlanRow, dateISO: string) {
  return Boolean(draftAssignments[buildDraftKey(row.sequence, dateISO, row.shift, row.machineName)])
}

function isCellEmpty(row: PlanRow, dateISO: string) {
  return !isDraftCell(row, dateISO) && !getSavedAssignment(row, dateISO)
}

function toggleDraftAssignment(sequence: number, dateISO: string, shift: string, machine: string) {
  const key = buildDraftKey(sequence, dateISO, shift, machine)
  if (draftAssignments[key]) {
    delete draftAssignments[key]
    return
  }

  Object.keys(draftAssignments)
    .filter(draftKey => draftKey.startsWith(`${sequence}|`))
    .forEach(draftKey => delete draftAssignments[draftKey])

  draftAssignments[key] = {
    plan_date: dateISO,
    shift,
    machine_name: machine
  }
}

function handleCellClick(row: PlanRow, dateISO: string) {
  const assignment = getSavedAssignment(row, dateISO)
  if (assignment && assignment.dispatch_status === 'done') {
    ElMessage.warning('已派工的任务不可修改')
    return
  }
  toggleDraftAssignment(row.sequence, dateISO, row.shift, row.machineName)
}

function addMachine(sequence: number) {
  if (!machineAllocations[sequence]) {
    machineAllocations[sequence] = []
  }
  const current = machineAllocations[sequence]
  let index = current.length + 1
  let candidate = `机台${index}`
  while (current.includes(candidate)) {
    index += 1
    candidate = `机台${index}`
  }
  current.push(candidate)
}

function removeMachine(sequence: number, machine: string) {
  const current = machineAllocations[sequence] || []
  const hasSaved = Array.from(savedTaskMap.value.keys()).some(key => key.includes(`__${sequence}__${machine}__`))
  if (hasSaved) {
    ElMessage.warning('该机台已有排班任务，无法移除')
    return
  }
  Object.keys(draftAssignments)
    .filter(draftKey => draftKey.startsWith(`${sequence}|`) && draftKey.endsWith(`|${machine}`))
    .forEach(draftKey => delete draftAssignments[draftKey])
  machineAllocations[sequence] = current.filter(item => item !== machine)
  if (machineAllocations[sequence].length === 0) {
    machineAllocations[sequence] = ['默认机台']
  }
}

async function ensureProcessTasks() {
  await processTaskGenerate({
    production_order_no: orderForm.productionOrderNo,
    process_code: orderForm.processCode,
    plan_quantity: Number(orderForm.planQuantity) || 0
  })
  await loadOrderScheduleData()
}

function buildSchedulePayload() {
  return Object.entries(draftAssignments)
    .map(([key, assignment]) => {
      const sequence = Number(key.split('|')[0])
      const task = taskLookupBySequence.value.get(sequence)
      return {
        task_id: task?.task_id || 0,
        plan_date: assignment.plan_date,
        plan_quantity: task?.plan_quantity || Number(orderForm.planQuantity) || 0,
        shift: assignment.shift,
        machine_name: assignment.machine_name
      }
    })
    .filter(item => item.task_id > 0)
}

async function handleSave() {
  refreshValidationErrors()
  if (validationErrors.value.length > 0) {
    ElMessage.warning(validationErrors.value[0])
    return
  }

  if (Object.keys(draftAssignments).length === 0) {
    ElMessage.warning('没有草稿可保存')
    return
  }

  try {
    const missingTask = Object.keys(draftAssignments).some(key => !taskLookupBySequence.value.get(Number(key.split('|')[0])))
    if (missingTask) {
      await ensureProcessTasks()
    }
    const payload = buildSchedulePayload()
    if (payload.length === 0) {
      ElMessage.warning('无法找到对应任务，请先生成任务')
      return
    }
    const res = await scheduleSave(payload)
    if (res.code === 200) {
      ElMessage.success('保存成功')
      clearDraftAssignments()
      await loadOrderScheduleData()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存异常')
  }
}

async function generateTodayTasks() {
  const todayISO = getTodayISO()
  refreshValidationErrors()
  if (validationErrors.value.length > 0) {
    ElMessage.warning(validationErrors.value[0])
    return
  }

  try {
    if (Object.keys(draftAssignments).length > 0) {
      const missingTask = Object.keys(draftAssignments).some(key => !taskLookupBySequence.value.get(Number(key.split('|')[0])))
      if (missingTask) {
        await ensureProcessTasks()
      }
      const payload = buildSchedulePayload()
      if (payload.length === 0) {
        ElMessage.warning('无法找到对应任务，请先生成任务')
        return
      }
      const res = await scheduleSave(payload)
      if (res.code !== 200) {
        ElMessage.error(res.message || '保存并生成今日任务失败')
        return
      }
      clearDraftAssignments()
      await loadOrderScheduleData()
    } else {
      await ensureProcessTasks()
      const res = await scheduleGenerateToday({ production_order_no: orderForm.productionOrderNo, date: todayISO })
      if (res.code !== 200) {
        ElMessage.error(res.message || '生成今日任务失败')
        return
      }
    }
    router.push({ path: '/production/today-dispatch', query: { date: todayISO } })
  } catch (error: any) {
    ElMessage.error(error.message || '生成今日任务异常')
  }
}

function fillOrderForm(order: any) {
  orderForm.productionOrderNo = order?.production_no || ''
  orderForm.processCode = order?.process_code || ''
  orderForm.planQuantity = Number(order?.plan_quantity || order?.quantity || order?.order_quantity || 0)
}

async function loadOrderContext(order: any) {
  syncingOrderContext.value = true
  try {
    fillOrderForm(order)
    clearDraftAssignments()
    await Promise.all([fetchProcessRoutes(orderForm.processCode), loadOrderScheduleData()])
    refreshValidationErrors()
  } finally {
    syncingOrderContext.value = false
  }
}

async function handleOrderChange(orderNo: string) {
  const target = orderOptions.value.find(item => item.value === orderNo)
  if (!target) return
  currentOrderNo.value = target.value
  await loadOrderContext(target.raw)
}

async function loadOrders() {
  const res = await productionOrderList()
  if (res.code !== 200) return

  orderOptions.value = (res.data || []).map((item: any) => ({
    label: item.production_no,
    value: item.production_no,
    raw: item
  }))

  const queryOrderNo = String(route.query.orderNo || '')
  const firstOrder = orderOptions.value.find(item => item.value === queryOrderNo) || orderOptions.value[0]
  if (!firstOrder) return

  currentOrderNo.value = firstOrder.value
  await loadOrderContext(firstOrder.raw)
}

function refreshTable() {
  loadOrderScheduleData()
}

watch(
  () => route.query.orderNo,
  async newOrderNo => {
    const orderNo = String(newOrderNo || '')
    if (!orderNo || orderNo === currentOrderNo.value) {
      return
    }
    const target = orderOptions.value.find(item => item.value === orderNo)
    if (target) {
      currentOrderNo.value = target.value
      await loadOrderContext(target.raw)
    }
  }
)

watch(
  () => orderForm.processCode,
  async (newCode, oldCode) => {
    if (!newCode || newCode === oldCode || syncingOrderContext.value) {
      return
    }
    clearDraftAssignments()
    await fetchProcessRoutes(newCode)
    initializeMachineAllocations()
    refreshValidationErrors()
  }
)

onMounted(async () => {
  await loadOrders()
})
</script>

<style scoped>
.production-plan-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.table-actions-bar {
  margin-bottom: 10px;
  display: flex;
  justify-content: flex-start;
}

.order-form {
  margin-bottom: 10px;
}

.machine-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
}

:deep(.schedule-cell) {
  min-height: 52px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

:deep(.schedule-cell:hover) {
  background: #f5f7fa;
}

:deep(.schedule-cell.is-active) {
  background: #f0f9eb;
}

:deep(.schedule-cell.is-draft) {
  background: #ecf5ff;
}

:deep(.schedule-cell.is-empty) {
  background: #fafafa;
}

.task-text {
  font-size: 12px;
  color: #606266;
}

.task-hint {
  font-size: 12px;
  color: #909399;
}
</style>