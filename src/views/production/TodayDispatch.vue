<template>
  <div class="today-dispatch-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">
          今日待派工
          <el-tag type="success" effect="plain" style="margin-left: 10px; font-weight: normal;">{{ selectedDateDisplay }}</el-tag>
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
          <el-table-column prop="paramSummary" label="工艺参数" min-width="220">
            <template #default="scope">
              <span>{{ scope.row.paramSummary }}</span>
            </template>
          </el-table-column>
          <el-table-column label="白班" min-width="120">
            <template #default="scope">
              <el-link v-if="scope.row.morningShiftStatus === '待派工'" type="primary" @click="openConfirm(scope.row, '白班')">待派工</el-link>
              <el-tag v-else type="success">已派工</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="中班" min-width="120">
            <template #default="scope">
              <el-link v-if="scope.row.middleShiftStatus === '待派工'" type="primary" @click="openConfirm(scope.row, '中班')">待派工</el-link>
              <el-tag v-else type="success">已派工</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="晚班" min-width="120">
            <template #default="scope">
              <el-link v-if="scope.row.nightShiftStatus === '待派工'" type="primary" @click="openConfirm(scope.row, '夜班')">待派工</el-link>
              <el-tag v-else type="success">已派工</el-tag>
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
        <el-form-item label="班次">
          <el-input v-model="confirmForm.shift" readonly />
        </el-form-item>
        <el-form-item label="机台/设备">
          <el-select v-model="confirmForm.machine" placeholder="选择机台">
            <el-option v-for="m in machineOptions" :key="m" :label="m" :value="m" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作工">
          <el-select v-model="confirmForm.operator" placeholder="选择操作工">
            <el-option v-for="o in operatorOptions" :key="o" :label="o" :value="o" />
          </el-select>
        </el-form-item>
        <el-form-item label="计划数量">
          <el-input v-model="confirmForm.planQuantity" readonly />
        </el-form-item>
        <el-form-item label="派工数量">
          <el-input v-model.number="confirmForm.dispatchQuantity" type="number" />
        </el-form-item>
        <el-form-item label="扫描派工单号">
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
 import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { dispatchReference, productionOrderList } from '@/api/production'
import { tasksAwaitingDispatch, processTaskDispatch, processTaskList } from '@/api/processTask'
 
 const route = useRoute()
 const selectedDate = ref<string>(String(route.query.date || dayjs().format('YYYY-MM-DD')))
 const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))
 
type TodayRow = {
  taskId: number
  productionOrderNo: string
  productName: string
  productSpec: string
  processName: string
  processGroup: string
  planQuantity: number
  paramSummary: string
  morningShiftStatus: '待派工' | '已派工'
  middleShiftStatus: '待派工' | '已派工'
  nightShiftStatus: '待派工' | '已派工'
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
}
 
 const processGroups = ref<string[]>([])
 const groupedData = reactive<Record<string, TodayRow[]>>({})
 
 const machineOptions = ref<string[]>(['1#', '2#', '3#'])
 const operatorOptions = ref<string[]>(['张三', '李四', '王五'])
 
 const confirmVisible = ref(false)
const confirmForm = reactive({
  taskId: 0,
   dispatchNo: '',
   productionOrderNo: '',
   processName: '',
   shift: '',
   machine: '',
   operator: '',
   planQuantity: 0,
   dispatchQuantity: 0,
   scanCode: ''
 })
 
 const refresh = () => {
   loadData()
 }
 
const openConfirm = (row: TodayRow, shift: '白班' | '中班' | '夜班') => {
  confirmForm.taskId = row.taskId
   confirmForm.productionOrderNo = row.productionOrderNo
   confirmForm.processName = row.processName
   confirmForm.shift = shift
   confirmForm.planQuantity = row.planQuantity
   confirmForm.dispatchQuantity = row.planQuantity
  confirmForm.machine = machineOptions.value[0] || ''
  confirmForm.operator = operatorOptions.value[0] || ''
   confirmForm.scanCode = ''
   confirmVisible.value = true
   genDispatchNo()
 }
 
const loadOrderMetaMap = async () => {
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

 const genDispatchNo = async () => {
   try {
     const res = await dispatchReference()
     if (res.code === 200 && res.data?.dispatch_no) {
       confirmForm.dispatchNo = res.data.dispatch_no
       return
     }
   } catch (_) {}
   confirmForm.dispatchNo = `DP-${dayjs().format('YYYYMMDDHHmmss')}`
 }
 
 const simulateScan = () => {
   confirmForm.scanCode = confirmForm.dispatchNo
 }
 
const handleConfirm = async () => {
  try {
    const res = await processTaskDispatch(confirmForm.taskId, {
      shift: confirmForm.shift,
      machine: confirmForm.machine,
      operator: confirmForm.operator
    })
    if (res.code === 200) {
      // 更新本地状态
      const groups = Object.keys(groupedData)
      for (const g of groups) {
        const list = groupedData[g] || []
        const row = list.find(r => r.taskId === confirmForm.taskId)
        if (row) {
          if (confirmForm.shift === '白班') row.morningShiftStatus = '已派工'
          if (confirmForm.shift === '中班') row.middleShiftStatus = '已派工'
          if (confirmForm.shift === '夜班') row.nightShiftStatus = '已派工'
          break
        }
      }
      confirmVisible.value = false
    }
  } catch (error) {}
}
 
 const loadData = async () => {
  const orderMetaMap = await loadOrderMetaMap()
  let rows: TodayRow[] = []
  try {
    const res = await tasksAwaitingDispatch({ date: dayjs(selectedDate.value).format('YYYY-MM-DD') })
    if (res.code === 200) {
      const list = res.data || []
      rows = list.map((t: any) => ({
        taskId: t.task_id,
        productionOrderNo: t.production_order_no,
        productName: orderMetaMap.get(t.production_order_no)?.productName || '',
        productSpec: orderMetaMap.get(t.production_order_no)?.productSpec || '',
        processName: t.step_name,
        processGroup: t.step_group,
        planQuantity: t.plan_quantity || 0,
        paramSummary: summarizeParams(t.process_params),
        morningShiftStatus: '待派工',
        middleShiftStatus: '待派工',
        nightShiftStatus: '待派工'
      }))
    }
  } catch (_) {
    try {
      const res2 = await processTaskList({ date: dayjs(selectedDate.value).format('YYYY-MM-DD'), status: 'pending' })
      if (res2.code === 200) {
        const list = res2.data || []
        rows = list.map((t: any) => ({
          taskId: t.task_id,
          productionOrderNo: t.production_order_no,
          productName: orderMetaMap.get(t.production_order_no)?.productName || '',
          productSpec: orderMetaMap.get(t.production_order_no)?.productSpec || '',
          processName: t.step_name,
          processGroup: t.step_group,
          planQuantity: t.plan_quantity || 0,
          paramSummary: summarizeParams(t.process_params),
          morningShiftStatus: '待派工',
          middleShiftStatus: '待派工',
          nightShiftStatus: '待派工'
        }))
      }
    } catch (_) {}
  }
   const byGroup: Record<string, TodayRow[]> = {}
   rows.forEach(r => {
    const key = r.processGroup || r.processName
    if (!byGroup[key]) byGroup[key] = []
    byGroup[key].push(r)
   })
   Object.keys(groupedData).forEach(g => {
    delete groupedData[g]
   })
   processGroups.value = Object.keys(byGroup)
   processGroups.value.forEach(g => {
    groupedData[g] = byGroup[g] || []
   })
 }

const summarizeParams = (jsonStr?: string): string => {
  if (!jsonStr) return ''
  try {
    const obj = JSON.parse(jsonStr)
    const keys = Object.keys(obj)
    if (keys.length === 0) return ''
    const parts = keys.slice(0, 3).map(k => `${k}:${obj[k]}`)
    return parts.join('，')
  } catch (_) {
    return ''
  }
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
   border-left: 4px solid #409EFF;
 }
 .scan-row {
   display: flex;
   gap: 10px;
   align-items: center;
 }
 </style>
