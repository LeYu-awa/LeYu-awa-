<template>
  <div class="today-dispatch-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">
          今日待派工
          <el-tag type="success" effect="plain" style="margin-left: 10px; font-weight: normal">
            {{ selectedDateDisplay }}
          </el-tag>
        </div>
        <div class="header-actions">
          <el-button type="primary" @click="refresh">刷新</el-button>
        </div>
      </div>

      <el-divider />

      <div v-for="group in processGroups" :key="group" class="group-section">
        <div class="group-title">{{ group }}</div>
        <el-table
          :data="groupedData[group] || []"
          border
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionOrderNo" label="生产单号" min-width="140" />
          <el-table-column prop="productName" label="产品名称" min-width="160" />
          <el-table-column prop="productSpec" label="产品规格" min-width="180" />
          <el-table-column prop="processName" label="工序" min-width="140" />
          <el-table-column prop="plannedShift" label="计划班次" width="120">
            <template #default="scope">
              <span>{{ scope.row.plannedShift || '未指定' }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="machineName" label="计划机台" width="140">
            <template #default="scope">
              <span>{{ scope.row.machineName || '未指定' }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="planQuantity" label="计划数量" width="120" />
          <el-table-column prop="paramSummary" label="工艺参数" min-width="220" />
          <el-table-column label="操作" width="140" fixed="right">
            <template #default="scope">
              <el-button type="primary" link @click="openConfirm(scope.row)">派工</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>

    <el-dialog v-model="confirmVisible" title="派工确认" width="600px">
      <el-form :model="confirmForm" label-width="120px">
        <el-form-item label="派工单号">
          <el-input v-model="confirmForm.dispatchNo" />
        </el-form-item>
        <el-form-item label="生产单号">
          <el-input v-model="confirmForm.productionOrderNo" readonly />
        </el-form-item>
        <el-form-item label="工序">
          <el-input v-model="confirmForm.processName" readonly />
        </el-form-item>
        <el-form-item label="所属组">
          <el-input v-model="confirmForm.processGroup" readonly />
        </el-form-item>
        <el-form-item label="班次">
          <el-select v-model="confirmForm.shift" style="width: 100%" :disabled="confirmForm.shiftLocked">
            <el-option v-for="shift in shiftOptions" :key="shift" :label="shift" :value="shift" />
          </el-select>
        </el-form-item>
        <el-form-item label="机台/设备">
          <el-select
            v-model="confirmForm.machine"
            placeholder="输入或选择机台"
            style="width: 100%"
            filterable
            allow-create
            default-first-option
          >
            <el-option v-for="machine in machineOptions" :key="machine" :label="machine" :value="machine" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作工">
          <el-select v-model="confirmForm.operator" placeholder="选择操作工" style="width: 100%">
            <el-option v-for="operator in operatorOptions" :key="operator" :label="operator" :value="operator" />
          </el-select>
        </el-form-item>
        <el-form-item label="计划数量">
          <el-input v-model="confirmForm.planQuantity" readonly />
        </el-form-item>
        <el-form-item label="派工数量">
          <el-input v-model.number="confirmForm.dispatchQuantity" type="number" />
        </el-form-item>
        <el-form-item label="扫码派工单号">
          <div class="scan-row">
            <el-input v-model="confirmForm.scanCode" placeholder="扫描或手输派工单号" />
            <el-button type="primary" plain @click="simulateScan">扫码</el-button>
          </div>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="confirmVisible = false">取消</el-button>
        <el-button type="primary" @click="handleConfirm">确认派工</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { ElMessage } from 'element-plus'
import { dispatchReference, productionOrderList } from '@/api/production'
import { processTaskDispatch, processTaskList, tasksAwaitingDispatch } from '@/api/processTask'

type TodayRow = {
  taskId: number
  productionOrderNo: string
  productName: string
  productSpec: string
  processName: string
  processGroup: string
  planQuantity: number
  paramSummary: string
  plannedShift: string
  machineName: string
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
}

const route = useRoute()
const selectedDate = ref(String(route.query.date || dayjs().format('YYYY-MM-DD')))
const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))

const processGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const machineOptions = ref<string[]>([])
const operatorOptions = ref<string[]>(['张三', '李四', '王五'])
const shiftOptions = ['白班', '中班', '夜班']

const confirmVisible = ref(false)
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
  dispatchQuantity: 0,
  scanCode: ''
})

function uniqueStrings(values: string[]) {
  return Array.from(new Set(values.filter(Boolean)))
}

async function loadOrderMetaMap() {
  const orderMetaMap = new Map<string, ProductionOrderMeta>()
  try {
    const res = await productionOrderList()
    if (res.code === 200 && Array.isArray(res.data)) {
      res.data.forEach((item: any) => {
        const productionNo = item?.production_no
        if (!productionNo) return
        orderMetaMap.set(productionNo, {
          productName: item?.product_name || '',
          productSpec: item?.specification || ''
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

function summarizeParams(jsonStr?: string) {
  if (!jsonStr) return ''
  try {
    const obj = JSON.parse(jsonStr)
    const keys = Object.keys(obj)
    if (keys.length === 0) return ''
    return keys
      .slice(0, 3)
      .map(key => `${key}:${obj[key]}`)
      .join('；')
  } catch (_) {
    return ''
  }
}

function loadMachineOptions(row: TodayRow) {
  const sameGroupRows = groupedData[row.processGroup] || []
  const machines = uniqueStrings([
    ...sameGroupRows.map(item => item.machineName || ''),
    row.machineName || ''
  ])
  machineOptions.value = machines
}

async function openConfirm(row: TodayRow) {
  confirmForm.taskId = row.taskId
  confirmForm.productionOrderNo = row.productionOrderNo
  confirmForm.processName = row.processName
  confirmForm.processGroup = row.processGroup
  confirmForm.shift = row.plannedShift || shiftOptions[0] || ''
  confirmForm.shiftLocked = Boolean(row.plannedShift)
  confirmForm.planQuantity = row.planQuantity
  confirmForm.dispatchQuantity = row.planQuantity
  confirmForm.scanCode = ''
  confirmForm.operator = operatorOptions.value[0] || ''

  loadMachineOptions(row)
  await genDispatchNo()
  confirmForm.machine = row.machineName || machineOptions.value[0] || ''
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
    ElMessage.warning('请先输入或选择机台')
    return
  }

  const res = await processTaskDispatch(confirmForm.taskId, {
    shift: confirmForm.shift,
    machine: confirmForm.machine,
    operator: confirmForm.operator
  })

  if (res.code === 200) {
    ElMessage.success('派工成功')
    confirmVisible.value = false
    await loadData()
  } else {
    ElMessage.error(res.message || '派工失败')
  }
}

async function loadData() {
  const orderMetaMap = await loadOrderMetaMap()
  let rows: TodayRow[] = []

  try {
    const res = await tasksAwaitingDispatch({ date: dayjs(selectedDate.value).format('YYYY-MM-DD') })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => ({
        taskId: task.task_id,
        productionOrderNo: task.production_order_no,
        productName: orderMetaMap.get(task.production_order_no)?.productName || '',
        productSpec: orderMetaMap.get(task.production_order_no)?.productSpec || '',
        processName: task.step_name,
        processGroup: task.step_group,
        planQuantity: task.plan_quantity || 0,
        paramSummary: summarizeParams(task.process_params),
        plannedShift: task.shift || '',
        machineName: task.machine_name || ''
      }))
    }
  } catch (_) {
    const res = await processTaskList({ date: dayjs(selectedDate.value).format('YYYY-MM-DD'), status: 'pending' })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => ({
        taskId: task.task_id,
        productionOrderNo: task.production_order_no,
        productName: orderMetaMap.get(task.production_order_no)?.productName || '',
        productSpec: orderMetaMap.get(task.production_order_no)?.productSpec || '',
        processName: task.step_name,
        processGroup: task.step_group,
        planQuantity: task.plan_quantity || 0,
        paramSummary: summarizeParams(task.process_params),
        plannedShift: task.shift || '',
        machineName: task.machine_name || ''
      }))
    }
  }

  const byGroup: Record<string, TodayRow[]> = {}
  rows.forEach(row => {
    const key = row.processGroup || row.processName || '未分组'
    if (!byGroup[key]) {
      byGroup[key] = []
    }
    byGroup[key].push(row)
  })

  Object.keys(groupedData).forEach(key => {
    delete groupedData[key]
  })
  processGroups.value = Object.keys(byGroup)
  processGroups.value.forEach(group => {
    groupedData[group] = byGroup[group] || []
  })
}

function refresh() {
  loadData()
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.today-dispatch-container {
  padding: 20px;
}

.group-section {
  margin-bottom: 20px;
}

.group-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 10px;
  padding-left: 10px;
  border-left: 4px solid #409eff;
}

.scan-row {
  display: flex;
  gap: 10px;
  align-items: center;
}
</style>
