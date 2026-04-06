<template>
  <div class="production-plan-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">生产排程计划</div>
        <div class="header-actions">
          <el-button type="primary" @click="handleSave">
            <el-icon><Check /></el-icon> 保存排程
          </el-button>
          <el-button type="success" style="margin-left: 10px;" @click="generateTodayTasks">生成今日任务</el-button>
        </div>
      </div>

      <!-- 上半部分：生产订单信息 -->
      <div class="section-container">
        <el-alert
          title="根据客户工艺编码自动引入相关信息，若没有需手动填入"
          type="info"
          show-icon
          :closable="false"
          style="margin-bottom: 20px;"
        />
        
        <el-form :model="orderForm" label-width="120px" class="order-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="生产订单号">
                <el-input v-model="orderForm.productionOrderNo" placeholder="自动生成 PN+年+月+序号" />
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
                <el-input v-model.number="orderForm.orderQuantity" type="number" style="width: 100%" @input="calculatePlanInput" />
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
                <el-select v-model="orderForm.processCode" placeholder="请选择" style="width: 100%" filterable>
                  <el-option
                    v-for="item in processCatalogOptions"
                    :key="item.catalog_id"
                    :label="item.process_code"
                    :value="item.process_code"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="良率(%)">
                <el-input v-model.number="orderForm.yieldRate" type="number" style="width: 100%" @input="calculatePlanInput" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划投入数">
                <el-input v-model="orderForm.planInputQuantity" readonly placeholder="自动计算" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划数量">
                <el-input-number v-model="orderForm.planQuantity" :min="0" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="已排/待排">
                <div style="display: flex; gap: 10px;">
                  <el-input v-model="orderForm.scheduledQuantity" placeholder="已排" readonly />
                  <el-input v-model="orderForm.pendingQuantity" placeholder="待排" readonly />
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-divider />

      <!-- 下半部分：生产排程计划表格 -->
      <div class="section-container">
        <div class="plan-actions" style="margin-bottom: 15px; display: flex; justify-content: flex-end;">
          <el-select v-model="currentOrderNo" placeholder="切换生产订单" style="width: 240px" @change="handleOrderChange">
            <el-option v-for="opt in orderOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </div>

        <el-table
          :data="planTableData"
          border
          style="width: 100%"
          height="500"
          :span-method="objectSpanMethod"
          show-summary
          :summary-method="getSummaries"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionOrderNo" label="生产订单号" width="120" fixed />
          <el-table-column prop="processName" label="工序" width="120" fixed>
             <template #default="scope">
                <div class="process-cell">
                   <span>{{ scope.row.processName }}</span>
                   <el-button 
                      v-if="scope.row.isFirstInProcess"
                      type="primary" 
                      link 
                      size="small" 
                      @click="handleAddMachineToProcess(scope.row)"
                   >
                     <el-icon><Plus /></el-icon> 加机台
                   </el-button>
                </div>
             </template>
          </el-table-column>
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
          <el-table-column prop="shift" label="班次" width="80" fixed />
          
          <!-- 动态日期列：从订单历史排班起点开始展示15天 -->
          <el-table-column
            v-for="date in dateColumns"
            :key="date.iso"
            :label="date.label"
            width="100"
          >
            <template #default="scope">
              <div class="schedule-cell">
                <div class="task-name">{{ resolveCellInfo(scope.row, date.iso).text }}</div>
                <el-tag v-if="resolveCellInfo(scope.row, date.iso).statusText" :type="resolveCellInfo(scope.row, date.iso).statusType" size="small">{{ resolveCellInfo(scope.row, date.iso).statusText }}</el-tag>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { Check, Plus, Minus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { TableColumnCtx } from 'element-plus'
import { productionOrderList } from '@/api/production'
import { useRouter, useRoute } from 'vue-router'
import { scheduleGenerateToday, processTaskList, scheduleSave } from '@/api/processTask'
import { processTaskGenerate } from '@/api/processTask'
import { processCatalogList } from '@/api/processCatalog'
import request from '@/utils/request'

const route = useRoute()
const router = useRouter()

const DATE_WINDOW_DAYS = 15
const SCHEDULABLE_STATUSES = new Set(['unplanned', 'pending'])

const formatDateISO = (value: Date | string | null | undefined): string => {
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
  const iso = `${yyyy}-${mm}-${dd}`
  return iso === '0001-01-01' ? '' : iso
}

const parseISODate = (value: string) => {
  const [yearText = '1970', monthText = '1', dayText = '1'] = value.split('-')
  const year = Number(yearText)
  const month = Number(monthText)
  const day = Number(dayText)
  return new Date(year, month - 1, day)
}

const addDays = (dateISO: string, offset: number) => {
  const nextDate = parseISODate(dateISO)
  nextDate.setDate(nextDate.getDate() + offset)
  return formatDateISO(nextDate)
}

const formatDateLabel = (dateISO: string) => {
  const [, month, day] = dateISO.split('-')
  return `${Number(month)}月${Number(day)}日`
}

const getTodayISO = () => formatDateISO(new Date())

// 订单信息表单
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

const currentOrderNo = ref<string>('')
const orderOptions = ref<Array<{ label: string; value: string; raw: any }>>([])
const processCatalogOptions = ref<any[]>([])

// 获取工艺目录
const fetchProcessCatalog = async () => {
  try {
    const res = await processCatalogList()
    if (res.code === 200) {
      processCatalogOptions.value = res.data || []
    }
  } catch (error) {
    console.error('获取工艺目录失败:', error)
  }
}

// 获取工艺路线步骤
const fetchProcessSteps = async (processCode: string): Promise<string[]> => {
  if (!processCode) return []
  try {
    const res = await request({
      url: `/api/process/steps/${processCode}`,
      method: 'get'
    })
    if (res.code === 200 && res.data && res.data.length > 0) {
      // 获取工序名称列表，并保持顺序
      const steps: string[] = []
      res.data.forEach((item: any) => {
        if (item.step_name && !steps.includes(item.step_name)) {
          steps.push(item.step_name)
        }
      })
      return steps
    }
  } catch (error) {
    console.error('获取工艺路线失败:', error)
  }
  return []
}

// 自动计算计划投入数
const calculatePlanInput = () => {
  const qty = Number(orderForm.orderQuantity) || 0
  const rate = Number(orderForm.yieldRate) || 0
  if (qty > 0 && rate > 0) {
    orderForm.planInputQuantity = Math.ceil(qty / (rate / 100))
  } else {
    orderForm.planInputQuantity = 0
  }
}

const handleSelectProcess = () => {
  ElMessage.info('功能开发中：打开工艺编码选择弹窗')
}

// 生成日期列：优先从当前订单最早排班日开始，否则从今天开始
void handleSelectProcess
const dateWindowStart = ref<string>(getTodayISO())

const dateColumns = computed(() => {
  return Array.from({ length: DATE_WINDOW_DAYS }, (_, index) => {
    const iso = addDays(dateWindowStart.value, index)
    return {
      iso,
      label: formatDateLabel(iso)
    }
  })
})

// 模拟排程数据结构
interface PlanRow {
  id: string
  productionOrderNo: string
  processName: string
  machineName: string
  shift: string
  schedule: Record<string, string>
  isFirstInOrder: boolean
  orderRowSpan: number
  isFirstInProcess: boolean
  processRowSpan: number
  isFirstInMachine: boolean // 用于显示增加/删除按钮
  machineRowSpan: number // 用于合并单元格
  isLastMachine: boolean // 是否是该工序下的最后一个机台（防止删空）
}

// 计算合并单元格的 rowSpan
const calculateSpans = (data: PlanRow[]) => {
  // 重置
  data.forEach(row => {
    row.isFirstInOrder = false
    row.orderRowSpan = 0
    row.isFirstInProcess = false
    row.processRowSpan = 0
  })

  // 计算 Order Span
  // let orderStartIndex = 0 // 预留：后续多订单合并时用于标记起始索引
  const firstRow = data[0]
  if (!firstRow) {
    return
  }
  firstRow.isFirstInOrder = true
  firstRow.orderRowSpan = data.length

  // 计算 Process Span
  // 遍历数据，找到每个工序的起始行和行数
  let processStartIndex = 0
  let currentProcess = firstRow.processName

  for (let i = 0; i < data.length; i++) {
    const currentRow = data[i]
    if (!currentRow) continue
    if (currentRow.processName !== currentProcess) {
      // 结束上一个工序
      const startRow = data[processStartIndex]
      if (startRow) {
        startRow.isFirstInProcess = true
        startRow.processRowSpan = i - processStartIndex
      }
      
      // 开始新工序
      currentProcess = currentRow.processName
      processStartIndex = i
    }
  }
  // 处理最后一个工序
  const lastProcessRow = data[processStartIndex]
  if (lastProcessRow) {
    lastProcessRow.isFirstInProcess = true
    lastProcessRow.processRowSpan = data.length - processStartIndex
  }
  
  // 计算 Machine Span (每3行一个机台)
  for (let i = 0; i < data.length; i += 3) {
    const machineRow = data[i]
    if (!machineRow) continue
    machineRow.isFirstInMachine = true
    machineRow.machineRowSpan = 3
  }
}

// 初始数据生成函数
const inferProcessGroups = (order: any): string[] => {
  const t = (order?.product_type || '').toLowerCase()
  if (t === 'double_polished') return ['研磨组', '抛光组']
  if (t === 'single_polished') return ['精雕组', '抛光组']
  if (t === 'rough') return ['整形组', '滚圆组']
  return ['研磨组', '抛光组']
}

const initialMachinesFor = (_group: string): string[] => {
  // 每个组至少一个机台，用户可通过“加机台”继续新增
  return ['1#']
}

const generateInitialData = (order: any, groups?: string[]): PlanRow[] => {
  const rows: PlanRow[] = []
  const shifts = ['白班', '中班', '夜班']
  const orderNo = order?.production_no || ''
  
  // 优先使用传入的工序组，如果没有则使用 inferProcessGroups 兜底
  let activeGroups = groups && groups.length > 0 ? groups : []
  
  if (activeGroups.length === 0) {
    const processCode = orderForm.processCode
    if (processCode) {
      console.warn(`未找到工艺编码 ${processCode} 的工序定义，将使用默认配置`)
    }
    activeGroups = inferProcessGroups(order)
  }
  
  activeGroups.forEach(groupName => {
    const machines = initialMachinesFor(groupName)
    machines.forEach(mach => {
      shifts.forEach((shift, shiftIndex) => {
        rows.push({
          id: `${orderNo}-${groupName}-${mach}-${shift}`,
          productionOrderNo: orderNo,
          processName: groupName,
          machineName: mach,
          shift: shift,
          schedule: {},
          isFirstInOrder: false,
          orderRowSpan: 0,
          isFirstInProcess: false,
          processRowSpan: 0,
          isFirstInMachine: shiftIndex === 0,
          machineRowSpan: 3,
          isLastMachine: false
        })
      })
    })
  })
  calculateSpans(rows)
  return rows
}

interface ProcessTaskRecord {
  task_id: number
  production_order_no: string
  step_name: string
  step_group: string
  plan_quantity: number
  task_date?: string
  shift?: string
  dispatch_shift?: string
  dispatch_status?: string
  taskDateISO: string
  displayShift: string
}

interface EditableTaskRecord {
  task_id: number
  step_name: string
  plan_quantity: number
  plan_date: string
  shift: string
}

const planTableData = ref<PlanRow[]>([])
const displayTasks = ref<ProcessTaskRecord[]>([])
const editableTasks = ref<EditableTaskRecord[]>([])

const buildTaskCellKey = (orderNo: string, taskDate: string, processName: string, shift: string) => {
  return `${orderNo}__${taskDate}__${processName}__${shift}`
}

const normalizeTaskRecord = (task: any): ProcessTaskRecord => {
  return {
    ...task,
    taskDateISO: formatDateISO(task?.task_date),
    displayShift: task?.dispatch_shift || task?.shift || ''
  }
}

const buildEditableTasks = (taskList: ProcessTaskRecord[]): EditableTaskRecord[] => {
  return taskList
    .filter(task => SCHEDULABLE_STATUSES.has(task.dispatch_status || ''))
    .map(task => ({
      task_id: task.task_id,
      step_name: task.step_name,
      plan_quantity: task.plan_quantity,
      plan_date: task.taskDateISO,
      shift: task.shift || ''
    }))
}

const updateDateWindowStart = (taskList: ProcessTaskRecord[]) => {
  const scheduledDates = taskList
    .map(task => task.taskDateISO)
    .filter(Boolean)
    .sort()

  dateWindowStart.value = scheduledDates[0] || getTodayISO()
}

const displayTaskMap = computed(() => {
  const taskMap = new Map<string, ProcessTaskRecord>()

  displayTasks.value.forEach(task => {
    if (!task.taskDateISO || !task.displayShift || task.dispatch_status === 'unplanned') {
      return
    }

    const processNames = [task.step_name, task.step_group].filter(Boolean)

    processNames.forEach(processName => {
      const cellKey = buildTaskCellKey(task.production_order_no, task.taskDateISO, processName, task.displayShift)
      const existing = taskMap.get(cellKey)
      if (!existing || task.dispatch_status === 'done') {
        taskMap.set(cellKey, task)
      }
    })
  })

  return taskMap
})

const loadOrderScheduleData = async () => {
  if (!orderForm.productionOrderNo) {
    displayTasks.value = []
    editableTasks.value = []
    dateWindowStart.value = getTodayISO()
    return
  }

  try {
    const res = await processTaskList({ production_order_no: orderForm.productionOrderNo })
    const taskList = res.code === 200 && Array.isArray(res.data) ? res.data : []
    const normalizedTasks = taskList.map((task: any) => normalizeTaskRecord(task))
    displayTasks.value = normalizedTasks
    editableTasks.value = buildEditableTasks(normalizedTasks)
    updateDateWindowStart(normalizedTasks)
  } catch (_) {
    displayTasks.value = []
    editableTasks.value = []
    dateWindowStart.value = getTodayISO()
  }
}

const fillOrderForm = (o: any) => {
  orderForm.productionOrderNo = o?.production_no || ''
  orderForm.customerName = o?.customer?.customer_name || ''
  orderForm.purchaseOrderNo = o?.order_no || ''
  orderForm.customerMaterialNo = ''
  orderForm.productName = o?.product_name || ''
  orderForm.productSpec = o?.specification || ''
  orderForm.qualityRequirement = ''
  orderForm.orderQuantity = o?.quantity || 0
  orderForm.price = ''
  orderForm.deliveryDate = o?.delivery_date ? String(o.delivery_date).slice(0, 10) : ''
  orderForm.processCode = o?.process_catalog?.process_code || o?.process?.process_code || ''
  orderForm.planQuantity = o?.quantity || 0
  orderForm.pendingQuantity = Math.max((o?.quantity || 0) - (o?.completed_quantity || 0), 0)
  orderForm.scheduledQuantity = (o?.quantity || 0) - orderForm.pendingQuantity
  calculatePlanInput()
}

const loadOrders = async () => {
  const res = await productionOrderList()
  if (res.code === 200) {
    const list = res.data || []
    orderOptions.value = list.map((o: any) => ({
      label: o.production_no,
      value: o.production_no,
      raw: o
    }))
    
    // 如果路由中有参数，优先跳转到对应订单
    const queryOrderNo = route.query.orderNo as string
    if (queryOrderNo) {
      const target = orderOptions.value.find(o => o.value === queryOrderNo)
      if (target) {
        currentOrderNo.value = target.value
        fillOrderForm(target.raw)
        const steps = await fetchProcessSteps(target.raw.process_catalog?.process_code || target.raw.process?.process_code || '')
        planTableData.value = generateInitialData(target.raw, steps)
        await loadOrderScheduleData()
        return
      }
    }

    if (orderOptions.value.length > 0) {
      const first = orderOptions.value[0]
      if (!first) {
        return
      }
      currentOrderNo.value = first.value
      fillOrderForm(first.raw)
      const steps = await fetchProcessSteps(first.raw.process_catalog?.process_code || first.raw.process?.process_code || '')
      planTableData.value = generateInitialData(first.raw, steps)
      await loadOrderScheduleData()
    }
  }
}

// 监听路由参数变化，实现点击跳转切换订单
watch(() => route.query.orderNo, async (newOrderNo) => {
  if (newOrderNo && newOrderNo !== currentOrderNo.value) {
    const target = orderOptions.value.find(o => o.value === newOrderNo)
    if (target) {
      currentOrderNo.value = target.value as string
      fillOrderForm(target.raw)
      const steps = await fetchProcessSteps(target.raw.process_catalog?.process_code || target.raw.process?.process_code || '')
      planTableData.value = generateInitialData(target.raw, steps)
      await loadOrderScheduleData()
    }
  }
})

watch(() => orderForm.processCode, async (newCode) => {
  if (newCode) {
    const steps = await fetchProcessSteps(newCode)
    const currentOrder = orderOptions.value.find(o => o.value === currentOrderNo.value)?.raw
    if (currentOrder) {
        planTableData.value = generateInitialData(currentOrder, steps)
    }
  }
})

// 合并单元格方法
const objectSpanMethod = ({ row, columnIndex }: any) => {
  if (columnIndex === 0) { // 生产订单号
    if (row.isFirstInOrder) {
      return { rowspan: row.orderRowSpan, colspan: 1 }
    } else {
      return { rowspan: 0, colspan: 0 }
    }
  }
  if (columnIndex === 1) { // 工序
    if (row.isFirstInProcess) {
      return { rowspan: row.processRowSpan, colspan: 1 }
    } else {
      return { rowspan: 0, colspan: 0 }
    }
  }
  if (columnIndex === 2) { // 机台
     if (row.isFirstInMachine) {
        return { rowspan: 3, colspan: 1 }
     } else {
        return { rowspan: 0, colspan: 0 }
     }
  }
}

const handleOrderChange = async (val: string) => {
  const opt = orderOptions.value.find(i => i.value === val)
  if (!opt) return
  fillOrderForm(opt.raw)
  const steps = await fetchProcessSteps(opt.raw.process_catalog?.process_code || opt.raw.process?.process_code || '')
  planTableData.value = generateInitialData(opt.raw, steps)
  ElMessage.success(`已切换至订单 ${val}`)
  await loadOrderScheduleData()
}

const handleAddMachineToProcess = (row: PlanRow) => {
  // 新增机台到指定工序
  const newMachineName = `新增机台${Date.now().toString().slice(-4)}`
  const shifts = ['白班', '中班', '夜班']
  
  // 找到当前工序的最后一行索引
  let insertIndex = -1
  for (let i = planTableData.value.length - 1; i >= 0; i--) {
    const currentRow = planTableData.value[i]
    if (currentRow?.processName === row.processName) {
      insertIndex = i + 1
      break
    }
  }
  
  if (insertIndex === -1) return // Should not happen

  const newRows: PlanRow[] = shifts.map((shift, index) => ({
    id: `${row.productionOrderNo}-${row.processName}-${newMachineName}-${shift}`,
    productionOrderNo: row.productionOrderNo,
    processName: row.processName,
    machineName: newMachineName,
    shift: shift,
    schedule: {},
    isFirstInOrder: false,
    orderRowSpan: 0,
    isFirstInProcess: false,
    processRowSpan: 0,
    isFirstInMachine: index === 0,
    machineRowSpan: 3,
    isLastMachine: false
  }))

  planTableData.value.splice(insertIndex, 0, ...newRows)
  calculateSpans(planTableData.value)
}

const handleRemoveMachine = (row: PlanRow) => {
  // 删除当前机台的3行
  const index = planTableData.value.findIndex(r => r.id === row.id)
  if (index > -1) {
    planTableData.value.splice(index, 3)
    calculateSpans(planTableData.value)
  }
}

type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger' | undefined

const resolveCellInfo = (row: PlanRow, dateISO: string): { text: string; statusText: string; statusType: TagType } => {
  const cellKey = buildTaskCellKey(row.productionOrderNo, dateISO, row.processName, row.shift)
  const task = displayTaskMap.value.get(cellKey)

  if (!task) {
    return { text: '', statusText: '', statusType: undefined }
  }

  if (task.dispatch_status === 'pending') {
    return {
      text: task.step_name || task.step_group || '',
      statusText: '待派工',
      statusType: 'warning'
    }
  }

  if (task.dispatch_status === 'done') {
    return {
      text: task.step_name || task.step_group || '',
      statusText: '已派工',
      statusType: 'success'
    }
  }

  return { text: '', statusText: '', statusType: undefined }
}

const generateTodayTasks = async () => {
  const today = new Date()
  const yyyy = today.getFullYear()
  const mm = String(today.getMonth() + 1).padStart(2, '0')
  const dd = String(today.getDate()).padStart(2, '0')
  const dateISO = `${yyyy}-${mm}-${dd}`
  if (!orderForm.productionOrderNo || !orderForm.processCode) {
    ElMessage.warning('请先选择订单和工艺编码')
    return
  }
  try {
    // 先确保订单已生成工序任务（未排程）
    await processTaskGenerate({
      production_order_no: orderForm.productionOrderNo,
      process_code: orderForm.processCode,
      plan_quantity: Number(orderForm.planQuantity) || 0
    })
    // 再生成今日排程，将状态置为待派工（兼容路径）
    const res2 = await scheduleGenerateToday({ production_order_no: orderForm.productionOrderNo, date: dateISO })
    if (res2.code === 200) {
      ElMessage.success('今日任务已生成')
      router.push({ path: '/production/today-dispatch', query: { date: dateISO } })
    } else {
      ElMessage.error((res2 as any).message || '生成今日任务失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '生成今日任务报错')
  }
}

// 底部总和行计算
const getSummaries = (param: { columns: TableColumnCtx<PlanRow>[]; data: PlanRow[] }) => {
  const { columns, data } = param
  const sums: string[] = []
  
  columns.forEach((column, index) => {
    // 前4列不计算 (生产订单号, 工序, 机台, 班次)
    if (index === 0) {
      sums[index] = '总和'
      return
    }
    if (index < 4) {
      sums[index] = ''
      return
    }
    
    // 计算日期列的总和
    // column.label 是日期字符串，对应 schedule 中的 key
    const dateKey = column.label
    const values = data.map(item => Number(item.schedule[dateKey]))
    
    if (!values.every(value => Number.isNaN(value))) {
      const sum = values.reduce((prev, curr) => {
        const value = Number(curr)
        if (!Number.isNaN(value)) {
          return prev + curr
        } else {
          return prev
        }
      }, 0)
      sums[index] = sum > 0 ? sum.toString() : ''
    } else {
      sums[index] = ''
    }
  })

  return sums
}

const handleSave = async () => {
  const payload = editableTasks.value.map(it => ({
    task_id: it.task_id,
    plan_date: it.plan_date,
    plan_quantity: it.plan_quantity,
    shift: it.shift
  }))
  try {
    const res = await scheduleSave(payload as any)
    if ((res as any).code === 200) {
      ElMessage.success('排程已保存')
      await loadOrderScheduleData()
    } else {
      ElMessage.error((res as any).message || '保存排程失败')
    }
  } catch (e: any) {
    ElMessage.error(e.message || '保存排程报错')
  }
}
loadOrders()
fetchProcessCatalog()
</script>

<style scoped>
.production-plan-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 20px;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.input-with-button {
  display: flex;
  }
.machine-cell {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 5px;
}
:deep(.schedule-cell) {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
:deep(.task-name) {
  font-size: 12px;
  color: #606266;
}
:deep(.el-divider--horizontal) {
  margin: 30px 0;
}
</style>
