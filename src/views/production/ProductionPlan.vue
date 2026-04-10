<template>
  <div class="production-plan-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">生产排程计划</div>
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
          title="排班按订单对应的工艺路线逐道工序展开，机台在当前排班页手动增减，不再依赖单独的组机台配置。"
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
              <el-form-item label="生产订单号">
                <el-select
                  v-model="orderForm.productionOrderNo"
                  placeholder="选择订单"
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
              <el-form-item label="客户名称">
                <el-input v-model="orderForm.customerName" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="采购单号">
                <el-input v-model="orderForm.purchaseOrderNo" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="客户物料号">
                <el-input v-model="orderForm.customerMaterialNo" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="产品名称">
                <el-input v-model="orderForm.productName" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="产品规格">
                <el-input v-model="orderForm.productSpec" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="品质要求">
                <el-input v-model="orderForm.qualityRequirement" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="订单数量">
                <el-input v-model.number="orderForm.orderQuantity" type="number" @input="calculatePlanInput" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="单价">
                <el-input v-model="orderForm.price" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="交期">
                <el-date-picker v-model="orderForm.deliveryDate" type="date" placeholder="选择日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="工艺编码">
                <el-input v-model="orderForm.processCode" readonly placeholder="未绑定工艺" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="良率(%)">
                <el-input v-model.number="orderForm.yieldRate" type="number" @input="calculatePlanInput" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划投入数">
                <el-input v-model="orderForm.planInputQuantity" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划数量">
                <el-input-number v-model="orderForm.planQuantity" :min="0" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="已排/待排">
                <div style="display: flex; gap: 10px">
                  <el-input v-model="orderForm.scheduledQuantity" placeholder="已排" readonly />
                  <el-input v-model="orderForm.pendingQuantity" placeholder="待排" readonly />
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-divider />

      <div class="section-container">
        <div class="plan-actions">
          <el-select v-model="currentOrderNo" placeholder="切换生产订单" style="width: 260px" @change="handleOrderChange">
            <el-option v-for="opt in orderOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </div>

        <div class="table-actions-bar">
          <el-button type="primary" size="small" @click="handleSave">
            <el-icon><Check /></el-icon>
            保存
          </el-button>
        </div>
        <el-table
          :data="planTableData"
          border
          style="width: 100%"
          height="540"
          :span-method="objectSpanMethod"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          empty-text="当前订单暂无可排工序"
        >
          <el-table-column prop="productionOrderNo" label="生产订单号" width="140" fixed />

          <el-table-column prop="stepName" label="工序" width="180" fixed>
            <template #default="scope">
              <div class="process-cell">
                <div>
                  <div>{{ scope.row.stepName }}</div>
                  <div class="process-seq">序号 {{ scope.row.sequence }}</div>
                </div>
                <el-button
                  v-if="scope.row.isFirstInProcess"
                  type="primary"
                  link
                  size="small"
                  @click="handleAddMachineToProcess(scope.row)"
                >
                  <el-icon><Plus /></el-icon>
                  加机台
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="stepGroup" label="所属组" width="120" fixed />

          <el-table-column label="机台" width="150" fixed>
            <template #default="scope">
              <div class="machine-cell">
                <span>{{ scope.row.machineName }}</span>
                <el-button
                  v-if="scope.row.isFirstInMachine"
                  type="danger"
                  link
                  size="small"
                  @click="handleRemoveMachine(scope.row)"
                >
                  <el-icon><Minus /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="shift" label="班次" width="90" fixed />

          <el-table-column v-for="date in dateColumns" :key="date.iso" :label="date.label" width="110">
            <template #default="scope">
              <div
                class="schedule-cell"
                :class="{ 'is-active': Boolean(resolveCellInfo(scope.row, date.iso).statusText) }"
                @click="handleCellClick(scope.row, date.iso)"
              >
                <div class="task-text">{{ resolveCellInfo(scope.row, date.iso).text }}</div>
                <el-tag
                  v-if="resolveCellInfo(scope.row, date.iso).statusText"
                  :type="resolveCellInfo(scope.row, date.iso).statusType"
                  size="small"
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

type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger' | undefined

interface ProcessRouteItem {
  sequence: number
  step_name: string
  step_group: string
}

interface PlanRow {
  id: string
  productionOrderNo: string
  sequence: number
  stepName: string
  stepGroup: string
  machineName: string
  shift: string
  isFirstInOrder: boolean
  orderRowSpan: number
  isFirstInProcess: boolean
  processRowSpan: number
  isFirstInMachine: boolean
  machineRowSpan: number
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
  dispatch_shift?: string
  dispatch_status?: string
  taskDateISO: string
  displayShift: string
  displayMachine: string
}

interface AssignmentRecord {
  sequence: number
  plan_date: string
  shift: string
  machine_name: string
  plan_quantity: number
  dispatch_status: string
}

const route = useRoute()
const router = useRouter()

const DATE_WINDOW_DAYS = 15
const SHIFTS = ['白班', '中班', '夜班']

const orderForm = reactive({
  productionOrderNo: '',
  customerName: '',
  purchaseOrderNo: '',
  customerMaterialNo: '',
  productName: '',
  productSpec: '',
  qualityRequirement: '',
  orderQuantity: 0,
  price: '',
  deliveryDate: '',
  processCode: '',
  yieldRate: 85,
  planInputQuantity: 0,
  planQuantity: 0,
  scheduledQuantity: 0,
  pendingQuantity: 0
})

const currentOrderNo = ref('')
const orderOptions = ref<Array<{ label: string; value: string; raw: any }>>([])
const processRoutes = ref<ProcessRouteItem[]>([])
const displayTasks = ref<ProcessTaskRecord[]>([])
const planTableData = ref<PlanRow[]>([])
const dateWindowStart = ref(getTodayISO())
const validationErrors = ref<string[]>([])
const syncingOrderContext = ref(false)

const draftAssignments = reactive<Record<string, { plan_date: string; shift: string; machine_name: string }>>({})
const machineAllocations = reactive<Record<number, string[]>>({})

function formatDateISO(value: Date | string | null | undefined): string {
  if (!value) return ''
  if (typeof value === 'string') {
    const matched = value.match(/^(\d{4}-\d{2}-\d{2})/)
    if (matched?.[1]) {
      return matched[1] === '0001-01-01' ? '' : matched[1]
    }
    const parsed = new Date(value)
    if (Number.isNaN(parsed.getTime())) {
      return ''
    }
    return formatDateISO(parsed)
  }

  const yyyy = value.getFullYear()
  const mm = String(value.getMonth() + 1).padStart(2, '0')
  const dd = String(value.getDate()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd}`
}

function parseISODate(value: string) {
  const [yearText = '1970', monthText = '1', dayText = '1'] = value.split('-')
  return new Date(Number(yearText), Number(monthText) - 1, Number(dayText))
}

function addDays(dateISO: string, offset: number) {
  const nextDate = parseISODate(dateISO)
  nextDate.setDate(nextDate.getDate() + offset)
  return formatDateISO(nextDate)
}

function formatDateLabel(dateISO: string) {
  const [, month, day] = dateISO.split('-')
  return `${Number(month)}月${Number(day)}日`
}

function getTodayISO() {
  return formatDateISO(new Date())
}

function uniqueStrings(values: string[]) {
  return Array.from(new Set(values.filter(Boolean)))
}

function calculatePlanInput() {
  const qty = Number(orderForm.orderQuantity) || 0
  const rate = Number(orderForm.yieldRate) || 0
  orderForm.planInputQuantity = qty > 0 && rate > 0 ? Math.ceil(qty / (rate / 100)) : 0
}

function buildRowID(orderNo: string, sequence: number, machineName: string, shift: string) {
  return `${orderNo}__${sequence}__${machineName}__${shift}`
}

function buildTaskCellKey(orderNo: string, dateISO: string, sequence: number, machineName: string, shift: string) {
  return `${orderNo}__${dateISO}__${sequence}__${machineName}__${shift}`
}

function clearDraftAssignments() {
  Object.keys(draftAssignments).forEach(key => {
    delete draftAssignments[key]
  })
}

function clearMachineAllocations() {
  Object.keys(machineAllocations).forEach(key => {
    delete machineAllocations[Number(key)]
  })
}

function fillOrderForm(order: any) {
  orderForm.productionOrderNo = order?.production_no || ''
  orderForm.customerName = order?.customer_name || order?.customer?.customer_name || ''
  orderForm.purchaseOrderNo = order?.order_no || ''
  orderForm.customerMaterialNo = ''
  orderForm.productName = order?.product_name || ''
  orderForm.productSpec = order?.specification || ''
  orderForm.qualityRequirement = ''
  orderForm.orderQuantity = order?.quantity || 0
  orderForm.price = ''
  orderForm.deliveryDate = order?.delivery_date ? String(order.delivery_date).slice(0, 10) : ''
  orderForm.processCode = order?.process_catalog?.process_code || order?.process?.process_code || ''
  orderForm.planQuantity = order?.quantity || 0
  orderForm.pendingQuantity = Math.max((order?.quantity || 0) - (order?.completed_quantity || 0), 0)
  orderForm.scheduledQuantity = (order?.quantity || 0) - orderForm.pendingQuantity
  calculatePlanInput()
}

async function fetchProcessRoutes(processCode: string) {
  if (!processCode) {
    processRoutes.value = []
    return
  }
  const res = await processStepsList(processCode)
  if (res.code === 200 && Array.isArray(res.data)) {
    processRoutes.value = [...res.data].sort((a: ProcessRouteItem, b: ProcessRouteItem) => a.sequence - b.sequence)
  } else {
    processRoutes.value = []
  }
}

function normalizeTaskRecord(task: any): ProcessTaskRecord {
  return {
    ...task,
    taskDateISO: formatDateISO(task?.task_date),
    displayShift: task?.dispatch_shift || task?.shift || '',
    displayMachine: task?.machine_name || ''
  }
}

function updateDateWindowStart(taskList: ProcessTaskRecord[]) {
  const scheduledDates = taskList.map(task => task.taskDateISO).filter(Boolean).sort()
  dateWindowStart.value = scheduledDates[0] || getTodayISO()
}

async function loadOrderScheduleData() {
  if (!orderForm.productionOrderNo) {
    displayTasks.value = []
    dateWindowStart.value = getTodayISO()
    return
  }
  const res = await processTaskList({ production_order_no: orderForm.productionOrderNo })
  const taskList = res.code === 200 && Array.isArray(res.data) ? res.data : []
  const normalized = taskList.map((task: any) => normalizeTaskRecord(task))
  displayTasks.value = normalized
  updateDateWindowStart(normalized)
}

function initializeMachineAllocations() {
  clearMachineAllocations()
  processRoutes.value.forEach(step => {
    const savedMachines = uniqueStrings(
      displayTasks.value
        .filter(task => task.sequence === step.sequence)
        .map(task => task.machine_name || '')
    )
    machineAllocations[step.sequence] = savedMachines.length > 0 ? savedMachines : ['机台1']
  })
}

function refreshValidationErrors() {
  const errors: string[] = []
  if (!orderForm.productionOrderNo) {
    errors.push('请先选择生产订单。')
  }
  if (!orderForm.processCode) {
    errors.push('当前订单未绑定工艺流程。')
  }
  if (processRoutes.value.length === 0 && orderForm.processCode) {
    errors.push('当前工艺流程没有配置工序。')
  }
  processRoutes.value.forEach(step => {
    if (!step.step_group) {
      errors.push(`工序 ${step.step_name || step.sequence} 未配置所属组。`)
    }
  })
  validationErrors.value = uniqueStrings(errors)
}

function calculateSpans(rows: PlanRow[]) {
  rows.forEach(row => {
    row.isFirstInOrder = false
    row.orderRowSpan = 0
    row.isFirstInProcess = false
    row.processRowSpan = 0
    row.isFirstInMachine = false
    row.machineRowSpan = 0
  })

  const firstRow = rows[0]
  if (!firstRow) {
    return
  }

  firstRow.isFirstInOrder = true
  firstRow.orderRowSpan = rows.length

  let processStart = 0
  let currentSequence = firstRow.sequence
  for (let index = 1; index <= rows.length; index += 1) {
    const row = rows[index]
    if (!row || row.sequence !== currentSequence) {
      const startRow = rows[processStart]
      if (startRow) {
        startRow.isFirstInProcess = true
        startRow.processRowSpan = index - processStart
      }
      if (row) {
        processStart = index
        currentSequence = row.sequence
      }
    }
  }

  let machineStart = 0
  let currentMachineKey = `${firstRow.sequence}__${firstRow.machineName}`
  for (let index = 1; index <= rows.length; index += 1) {
    const row = rows[index]
    const nextKey = row ? `${row.sequence}__${row.machineName}` : ''
    if (!row || nextKey !== currentMachineKey) {
      const startRow = rows[machineStart]
      if (startRow) {
        startRow.isFirstInMachine = true
        startRow.machineRowSpan = index - machineStart
      }
      if (row) {
        machineStart = index
        currentMachineKey = nextKey
      }
    }
  }
}

function rebuildPlanTable() {
  const orderNo = orderForm.productionOrderNo
  const rows: PlanRow[] = []

  processRoutes.value.forEach(step => {
    const machines = machineAllocations[step.sequence] || ['机台1']
    machines.forEach(machineName => {
      SHIFTS.forEach(shift => {
        rows.push({
          id: buildRowID(orderNo, step.sequence, machineName, shift),
          productionOrderNo: orderNo,
          sequence: step.sequence,
          stepName: step.step_name,
          stepGroup: step.step_group,
          machineName,
          shift,
          isFirstInOrder: false,
          orderRowSpan: 0,
          isFirstInProcess: false,
          processRowSpan: 0,
          isFirstInMachine: false,
          machineRowSpan: 0
        })
      })
    })
  })

  calculateSpans(rows)
  planTableData.value = rows
}

const dateColumns = computed(() =>
  Array.from({ length: DATE_WINDOW_DAYS }, (_, index) => {
    const iso = addDays(dateWindowStart.value, index)
    return { iso, label: formatDateLabel(iso) }
  })
)

const validationMessage = computed(() => validationErrors.value.join('；'))

const taskLookupBySequence = computed(() => {
  const taskMap = new Map<number, ProcessTaskRecord>()
  displayTasks.value.forEach(task => {
    const existing = taskMap.get(task.sequence)
    if (!existing || task.dispatch_status === 'done') {
      taskMap.set(task.sequence, task)
    }
  })
  return taskMap
})

const assignmentBySequence = computed(() => {
  const result = new Map<number, AssignmentRecord>()

  displayTasks.value.forEach(task => {
    if (!task.taskDateISO || !task.displayShift || !task.displayMachine) {
      return
    }
    result.set(task.sequence, {
      sequence: task.sequence,
      plan_date: task.taskDateISO,
      shift: task.displayShift,
      machine_name: task.displayMachine,
      plan_quantity: task.plan_quantity || 0,
      dispatch_status: task.dispatch_status || 'pending'
    })
  })

  Object.entries(draftAssignments).forEach(([key, assignment]) => {
    const sequence = parseInt(key.split('|')[0])
    const existingTask = taskLookupBySequence.value.get(sequence)
    result.set(sequence, {
      sequence,
      plan_date: assignment.plan_date,
      shift: assignment.shift,
      machine_name: assignment.machine_name,
      plan_quantity: existingTask?.plan_quantity || Number(orderForm.planQuantity) || 0,
      dispatch_status: existingTask?.dispatch_status || 'pending'
    })
  })

  return result
})

const displayTaskMap = computed(() => {
  const result = new Map<string, AssignmentRecord>()
  assignmentBySequence.value.forEach(assignment => {
    if (!assignment.plan_date || !assignment.shift || !assignment.machine_name) {
      return
    }
    result.set(
      buildTaskCellKey(
        orderForm.productionOrderNo,
        assignment.plan_date,
        assignment.sequence,
        assignment.machine_name,
        assignment.shift
      ),
      assignment
    )
  })
  return result
})

function resolveCellInfo(row: PlanRow, dateISO: string): { text: string; statusText: string; statusType: TagType } {
  const assignment = displayTaskMap.value.get(
    buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift)
  )
  if (!assignment) {
    return { text: '', statusText: '', statusType: undefined }
  }
  return {
    text: String(assignment.plan_quantity || ''),
    statusText: assignment.dispatch_status === 'done' ? '已派工' : '待派工',
    statusType: assignment.dispatch_status === 'done' ? 'success' : 'warning'
  }
}

function validatePlanContext(showMessage = false) {
  refreshValidationErrors()
  if (validationErrors.value.length > 0) {
    if (showMessage) {
      ElMessage.warning(validationErrors.value[0] || '当前排班条件不完整')
    }
    return false
  }
  return true
}

function objectSpanMethod({ row, columnIndex }: { row: PlanRow; columnIndex: number }) {
  if (columnIndex === 0) {
    return row.isFirstInOrder ? { rowspan: row.orderRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  if (columnIndex === 1 || columnIndex === 2) {
    return row.isFirstInProcess ? { rowspan: row.processRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  if (columnIndex === 3) {
    return row.isFirstInMachine ? { rowspan: row.machineRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  return undefined
}

function handleCellClick(row: PlanRow, dateISO: string) {
  const existingTask = taskLookupBySequence.value.get(row.sequence)
  if (existingTask?.dispatch_status === 'done') {
    ElMessage.warning('该工序已经派工完成，不能再修改排班。')
    return
  }
  toggleDraftAssignment(row.sequence, dateISO, row.shift, row.machineName)
}

function toggleDraftAssignment(sequence: number, dateISO: string, shift: string, machine: string) {
  const key = `${sequence}|${dateISO}|${shift}|${machine}`
  if (draftAssignments[key]) {
    delete draftAssignments[key]
  } else {
    draftAssignments[key] = {
      plan_date: dateISO,
      shift: shift,
      machine_name: machine
    }
  }
  rebuildPlanTable()
}

function isDraftActive(sequence: number, dateISO: string, shift: string, machine: string) {
  const key = `${sequence}|${dateISO}|${shift}|${machine}`
  return !!draftAssignments[key]
}

function nextMachineName(sequence: number) {
  const currentMachines = machineAllocations[sequence] || []
  let index = currentMachines.length + 1
  let candidate = `机台${index}`
  while (currentMachines.includes(candidate)) {
    index += 1
    candidate = `机台${index}`
  }
  return candidate
}

function handleAddMachineToProcess(row: PlanRow) {
  const currentMachines = machineAllocations[row.sequence] || ['机台1']
  machineAllocations[row.sequence] = [...currentMachines, nextMachineName(row.sequence)]
  rebuildPlanTable()
}

function handleRemoveMachine(row: PlanRow) {
  const currentMachines = machineAllocations[row.sequence] || []
  if (currentMachines.length <= 1) {
    ElMessage.warning('每道工序至少保留一台机台。')
    return
  }

  const assignment = assignmentBySequence.value.get(row.sequence)
  if (assignment?.machine_name === row.machineName) {
    ElMessage.warning('当前排班已经落在这台机台上，请先切换到别的机台后再删除。')
    return
  }

  machineAllocations[row.sequence] = currentMachines.filter(machine => machine !== row.machineName)
  rebuildPlanTable()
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
  return Array.from(assignmentBySequence.value.values())
    .map(assignment => {
      const task = taskLookupBySequence.value.get(assignment.sequence)
      return {
        task_id: task?.task_id || 0,
        sequence: assignment.sequence,
        plan_date: assignment.plan_date,
        plan_quantity: task?.plan_quantity || Number(orderForm.planQuantity) || 0,
        shift: assignment.shift,
        machine_name: assignment.machine_name
      }
    })
}

async function handleSave() {
  if (assignmentBySequence.value.size === 0) {
    ElMessage.warning('没有需要保存的修改。')
    return
  }
  
  try {
    const payload = buildSchedulePayload()
    const res = await scheduleSave(orderForm.productionOrderNo, payload as any)
    if (res.code === 200) {
      ElMessage.success('保存成功')
      clearDraftAssignments()
      await loadOrderScheduleData()
      rebuildPlanTable()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  }
}

async function generateTodayTasks() {
  const todayISO = getTodayISO()
  if (!orderForm.productionOrderNo || !orderForm.processCode) {
    ElMessage.warning('请先选择订单和工艺编码。')
    return
  }

  try {
    if (assignmentBySequence.value.size > 0) {
      // 如果有未保存的排班，先执行保存
      const payload = buildSchedulePayload()
      const res = await scheduleSave(orderForm.productionOrderNo, payload as any)
      if (res.code !== 200) {
        ElMessage.error(res.message || '保存并生成任务失败')
        return
      }
    } else {
      await ensureProcessTasks()
      const res = await scheduleGenerateToday({ production_order_no: orderForm.productionOrderNo, date: todayISO })
      if (res.code !== 200) {
        ElMessage.error((res as any).message || '生成今日任务失败')
        return
      }
    }
    router.push({ path: '/production/today-dispatch', query: { date: todayISO } })
  } catch (error: any) {
    ElMessage.error(error.message || '生成今日任务报错')
  }
}

async function loadOrderContext(order: any) {
  syncingOrderContext.value = true
  try {
    fillOrderForm(order)
    clearDraftAssignments()
    await Promise.all([fetchProcessRoutes(orderForm.processCode), loadOrderScheduleData()])
    initializeMachineAllocations()
    refreshValidationErrors()
    rebuildPlanTable()
  } finally {
    syncingOrderContext.value = false
  }
}

async function handleOrderChange(orderNo: string) {
  const target = orderOptions.value.find(item => item.value === orderNo)
  if (!target) {
    return
  }
  currentOrderNo.value = target.value
  await loadOrderContext(target.raw)
}

async function loadOrders() {
  const res = await productionOrderList()
  if (res.code !== 200) {
    return
  }

  orderOptions.value = (res.data || []).map((item: any) => ({
    label: item.production_no,
    value: item.production_no,
    raw: item
  }))

  const queryOrderNo = String(route.query.orderNo || '')
  const firstOrder = orderOptions.value.find(item => item.value === queryOrderNo) || orderOptions.value[0]
  if (!firstOrder) {
    return
  }

  currentOrderNo.value = firstOrder.value
  await loadOrderContext(firstOrder.raw)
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
    rebuildPlanTable()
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

.table-actions-bar {
  margin-bottom: 10px;
  display: flex;
  justify-content: flex-start;
}

.plan-actions {
  margin-bottom: 15px;
  display: flex;
  justify-content: flex-end;
}

.process-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.process-seq {
  font-size: 12px;
  color: #909399;
}

.machine-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

:deep(.schedule-cell) {
  min-height: 48px;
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

.task-text {
  font-size: 12px;
  color: #606266;
}

:deep(.el-divider--horizontal) {
  margin: 30px 0;
}
</style>
