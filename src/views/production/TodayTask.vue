﻿﻿<template>
  <div class="today-dispatch-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">
            今日任务
            <el-tag type="success" effect="plain" class="page-title-tag">
              {{ selectedDateDisplay }}
            </el-tag>
          </div>
          <div class="today-summary ml-20">
            <el-tag type="success" effect="dark" class="mr-10">今天可干：{{ pendingCount }} 个任务</el-tag>
            <el-tag type="danger" effect="dark">缺料卡住：{{ materialMissingCount }} 个</el-tag>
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

      <div v-for="group in processGroups" :key="group" class="group-section">
        <div class="group-header" @click="toggleGroup(group)">
          <el-icon class="toggle-icon" :class="{ 'is-collapsed': collapsedGroups.includes(group) }">
            <CaretBottom />
          </el-icon>
          <span class="group-name">{{ group }}</span>
          <el-tag v-if="(groupedData[group] || []).length > 0" size="small" type="success" style="margin-left: 10px">
            {{ (groupedData[group] || []).length }} 条任务
          </el-tag>
        </div>

        <el-collapse-transition>
          <div v-show="!collapsedGroups.includes(group)">
            <el-table
              :data="groupedData[group] || []"
              border
              stripe
              style="width: 100%"
              class="dispatch-table"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
              :row-class-name="tableRowClassName"
            >
              <template #empty>
                <div class="empty-text">暂无数据</div>
              </template>

              <el-table-column prop="productionOrderNo" label="生产订单" min-width="150" />
              <el-table-column prop="processName" label="工序" min-width="120" />
              <el-table-column prop="productName" label="产品名称" min-width="150" show-overflow-tooltip />
              <el-table-column prop="productSpec" label="规格" min-width="160" show-overflow-tooltip />
              <el-table-column prop="plannedShift" label="班次" width="110">
                <template #default="scope">
                  <span>{{ scope.row.plannedShift || '未指定' }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="machineName" label="机台" width="130">
                <template #default="scope">
                  <span>{{ resolveMachineName(scope.row.machineName) }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="planQuantity" label="计划数量" width="100" />
              <el-table-column prop="completedQuantity" label="已完成" width="100" />
              <el-table-column prop="remainingQuantity" label="剩余" width="100" />
              <el-table-column prop="paramSummary" label="参数摘要" min-width="220" show-overflow-tooltip />
              <el-table-column label="操作" width="160" fixed="right">
                <template #default="scope">
                  <div class="table-actions">
                    <el-button
                      v-if="scope.row.dispatchStatus !== 'done'"
                      type="primary"
                      link
                      @click="openConfirm(scope.row)"
                    >
                      派工
                    </el-button>
                    <el-button
                      v-if="scope.row.dispatchStatus === 'pending'"
                      type="warning"
                      link
                      @click="handleToPendingMaterial(scope.row)"
                    >
                      转待料
                    </el-button>
                    <el-button
                      v-if="scope.row.dispatchStatus === 'material_missing'"
                      type="success"
                      link
                      @click="handleMaterialArrived(scope.row)"
                    >
                      物料已齐
                    </el-button>
                    <el-tag v-else-if="scope.row.dispatchStatus === 'done'" type="success" size="small">已派工</el-tag>
                    <el-tag v-else-if="scope.row.dispatchStatus === 'material_missing'" type="danger" size="small">待料中</el-tag>
                  </div>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-transition>
      </div>

      <div v-if="processGroups.length === 0" class="empty-state">
        <el-empty description="暂无符合条件的任务" />
      </div>
    </el-card>

    <el-dialog v-model="confirmVisible" title="派工确认" width="600px" destroy-on-close>
      <el-form :model="confirmForm" label-width="110px">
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
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { CaretBottom, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { getEquipmentList } from '@/api/equipment'
import { dispatchReference, productionOrderList } from '@/api/production'
import { processTaskDispatch, processTaskList, processTaskStatusUpdate, tasksAwaitingDispatch } from '@/api/processTask'
import { processCatalogList } from '@/api/processCatalog'
import { processRouteList } from '@/api/processRoute'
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
  planQuantity: number
  completedQuantity: number
  remainingQuantity: number
  paramSummary: string
  plannedShift: string
  machineName: string
  dispatchStatus: string
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
  completedQuantity?: number
}

const route = useRoute()
const selectedDate = ref<string>(String(route.query.date || dayjs().format('YYYY-MM-DD')))
const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))
const activeTab = ref('pending')
const totalTasks = computed(() => processGroups.value.reduce((sum, group) => sum + (groupedData[group]?.length || 0), 0))

// 统计各状态任务数
const pendingCount = ref(0)
const materialMissingCount = ref(0)

const processGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const collapsedGroups = ref<string[]>([])
const machineOptions = ref<EquipmentOption[]>([])
const operatorOptions = ref<string[]>(['操作员A', '操作员B', '操作员C', '操作员D', '操作员E'])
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
  dispatchQuantity: 0,
  scanCode: '',
  remainingQuantity: 0
})

function handleTabChange() {
  loadData()
}

async function handleToPendingMaterial(row: TodayRow) {
  try {
    const res = await processTaskStatusUpdate(row.taskId, { dispatch_status: 'material_missing' })
    if (res.code !== 200) {
      ElMessage.error(res.message || '标记待料失败')
      return
    }
    ElMessage.warning(`订单 ${row.productionOrderNo} 已标记为“待料”`)
    await loadData()
  } catch (error: any) {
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
    ElMessage.success(`订单 ${row.productionOrderNo} 物料已齐，已转为“待派工”`)
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '更新待派工失败')
  }
}

function resolveMachineName(machineValue: string) {
  return resolveEquipmentDisplay(machineValue, equipmentLookup.value)
}

function tableRowClassName({ row }: { row: TodayRow }) {
  if (row.dispatchStatus === 'material_missing') {
    return 'material-missing-row'
  }
  return ''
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

async function loadKnownGroups() {
  const groupSet = new Set<string>()
  try {
    const catalogRes = await processCatalogList()
    if (catalogRes.code === 200 && Array.isArray(catalogRes.data)) {
      const routePromises = catalogRes.data.map((item: any) => processRouteList(item.process_code))
      const routeResults = await Promise.all(routePromises)
      routeResults.forEach((res: any) => {
        if (res.code === 200 && Array.isArray(res.data)) {
          res.data.forEach((route: any) => {
            if (route.step_group) {
              groupSet.add(route.step_group)
            } else if (route.step_name) {
              groupSet.add(route.step_name)
            }
          })
        }
      })
    }
  } catch (error) {
    console.error('加载工艺分组失败', error)
  }
  return Array.from(groupSet).sort()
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
  confirmForm.remainingQuantity = row.remainingQuantity
  confirmForm.dispatchQuantity = row.remainingQuantity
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
  } catch (error: any) {
    ElMessage.error(error.message || '派工异常')
  } finally {
    submitLoading.value = false
  }
}

async function loadData() {
  const [orderMetaMap, knownGroups] = await Promise.all([loadOrderMetaMap(), loadKnownGroups()])
  let rows: TodayRow[] = []

  try {
    const res = await tasksAwaitingDispatch({ 
      date: dayjs(selectedDate.value).format('YYYY-MM-DD'),
      status: activeTab.value 
    })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => {
        const meta = orderMetaMap.get(task.production_order_no)
        const planQty = task.plan_quantity || 0
        const completedQty = meta?.completedQuantity || 0
        return {
          taskId: task.task_id,
          productionOrderNo: task.production_order_no,
          productName: meta?.productName || '',
          productSpec: meta?.productSpec || '',
          processName: task.step_name,
          processGroup: task.step_group || task.step_name || '未分组',
          planQuantity: planQty,
          completedQuantity: completedQty,
          remainingQuantity: Math.max(planQty - completedQty, 0),
          paramSummary: summarizeParams(task.process_params),
          plannedShift: task.shift || '',
          machineName: task.machine_name || '',
          dispatchStatus: task.dispatch_status || 'pending'
        }
      })
    }
  } catch (_) {
    const res = await processTaskList({ 
      date: dayjs(selectedDate.value).format('YYYY-MM-DD'), 
      status: activeTab.value 
    })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => {
        const meta = orderMetaMap.get(task.production_order_no)
        const planQty = task.plan_quantity || 0
        const completedQty = meta?.completedQuantity || 0
        return {
          taskId: task.task_id,
          productionOrderNo: task.production_order_no,
          productName: meta?.productName || '',
          productSpec: meta?.productSpec || '',
          processName: task.step_name,
          processGroup: task.step_group || task.step_name || '未分组',
          planQuantity: planQty,
          completedQuantity: completedQty,
          remainingQuantity: Math.max(planQty - completedQty, 0),
          paramSummary: summarizeParams(task.process_params),
          plannedShift: task.shift || '',
          machineName: task.machine_name || '',
          dispatchStatus: task.dispatch_status || 'pending'
        }
      })
    }
  }

  // 过滤掉不符合当前 Tab 状态的任务 (由于后端 API 可能不支持 status 过滤)
  const allRows = rows; // 保留所有行用于统计
  rows = allRows.filter(row => row.dispatchStatus === activeTab.value)

  // 更新统计数据
  pendingCount.value = allRows.filter(r => r.dispatchStatus === 'pending').length
  materialMissingCount.value = allRows.filter(r => r.dispatchStatus === 'material_missing').length

  const byGroup: Record<string, TodayRow[]> = {}
  knownGroups.forEach(group => {
    byGroup[group] = []
  })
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
  processGroups.value = Object.keys(byGroup).sort()
  processGroups.value.forEach(group => {
    groupedData[group] = byGroup[group] || []
  })
}

function refresh() {
  loadData()
}

onMounted(() => {
  loadEquipmentCatalog().finally(() => {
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
.today-summary {
  display: flex;
  align-items: center;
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
  gap: 10px;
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
