<template>
  <div class="today-dispatch-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title">今日待派工</div>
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
            [刷新]
          </el-button>
        </div>
      </div>
      
      <div v-for="group in processGroups" :key="group" class="group-section">
        <div class="group-header" @click="toggleGroup(group)">
          <el-icon class="toggle-icon" :class="{ 'is-collapsed': collapsedGroups.includes(group) }">
            <CaretBottom />
          </el-icon>
          <span class="group-name">{{ group }}</span>
          <el-tag v-if="groupedData[group]?.length > 0" size="small" type="success" style="margin-left: 10px">
            {{ groupedData[group].length }} 个任务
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
              :header-cell-style="{ background: '#f5f7fa', color: '#333', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
            >
              <template #empty>
                <div class="empty-text">该工序组暂无派工任务</div>
              </template>
              <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
              <el-table-column prop="processName" label="工序" min-width="120" />
              <el-table-column prop="productName" label="产品名称" min-width="150" show-overflow-tooltip />
              <el-table-column prop="planQuantity" label="计划数量" width="100" />
              <el-table-column prop="paramSummary" label="工艺参数" min-width="200" show-overflow-tooltip />
              
              <el-table-column label="白班" width="100">
                <template #default="scope">
                  <div v-if="scope.row.shift === '白班'">
                    <el-button v-if="scope.row.dispatchStatus !== 'done'" type="primary" link @click="openConfirm(scope.row, '白班')">派工</el-button>
                    <el-tag v-else type="success" size="small">已派工</el-tag>
                  </div>
                  <span v-else class="empty-cell">-</span>
                </template>
              </el-table-column>
              
              <el-table-column label="中班" width="100">
                <template #default="scope">
                  <div v-if="scope.row.shift === '中班'">
                    <el-button v-if="scope.row.dispatchStatus !== 'done'" type="primary" link @click="openConfirm(scope.row, '中班')">派工</el-button>
                    <el-tag v-else type="success" size="small">已派工</el-tag>
                  </div>
                  <span v-else class="empty-cell">-</span>
                </template>
              </el-table-column>
              
              <el-table-column label="晚班" width="100">
                <template #default="scope">
                  <div v-if="scope.row.shift === '夜班' || scope.row.shift === '晚班'">
                    <el-button v-if="scope.row.dispatchStatus !== 'done'" type="primary" link @click="openConfirm(scope.row, '晚班')">派工</el-button>
                    <el-tag v-else type="success" size="small">已派工</el-tag>
                  </div>
                  <span v-else class="empty-cell">-</span>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-transition>
      </div>

      <div v-if="processGroups.length === 0" class="empty-state">
        <el-empty description="系统暂无已配置的工序组，请先前往工艺路线配置页面添加" />
      </div>
    </el-card>

    <el-dialog v-model="confirmVisible" title="派工确认" width="600px" destroy-on-close>
      <el-form :model="confirmForm" label-width="120px" ref="confirmFormRef">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工单号">
              <el-input v-model="confirmForm.dispatchNo" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="生产单号">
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
            <el-form-item label="计划班次">
              <el-input v-model="confirmForm.shift" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="计划数量">
              <el-input v-model="confirmForm.planQuantity" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="派工数量" prop="dispatchQuantity">
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="1" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">执行人员与设备</el-divider>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="机台/设备" prop="machine">
              <el-select v-model="confirmForm.machine" placeholder="选择机台" style="width: 100%" filterable>
                <el-option v-for="m in machineOptions" :key="m" :label="m" :value="m" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="操作工" prop="operator">
              <el-select v-model="confirmForm.operator" placeholder="选择操作工" style="width: 100%" filterable>
                <el-option v-for="o in operatorOptions" :key="o" :label="o" :value="o" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注">
          <el-input v-model="confirmForm.remark" type="textarea" placeholder="请输入备注信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="confirmVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleConfirm">确认派工</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { CaretBottom } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { dispatchReference, productionOrderList } from '@/api/production'
import { tasksAwaitingDispatch, processTaskDispatch, processTaskList } from '@/api/processTask'
import { processCatalogList } from '@/api/processCatalog'
import { processRouteList } from '@/api/processRoute'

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
  shift: string
  dispatchStatus: string
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
}

const processGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const collapsedGroups = ref<string[]>([])

const machineOptions = ref<string[]>(['1#', '2#', '3#', '4#', '5#'])
const operatorOptions = ref<string[]>(['张三', '李四', '王五', '赵六', '钱七'])

const confirmVisible = ref(false)
const submitLoading = ref(false)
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
  remark: ''
})

const refresh = () => {
  loadData()
}

const handleDateChange = (val: string) => {
  if (val) {
    loadData()
  }
}

const toggleGroup = (group: string) => {
  const index = collapsedGroups.value.indexOf(group)
  if (index > -1) {
    collapsedGroups.value.splice(index, 1)
  } else {
    collapsedGroups.value.push(group)
  }
}

const openConfirm = (row: TodayRow, shift: string) => {
  confirmForm.taskId = row.taskId
  confirmForm.productionOrderNo = row.productionOrderNo
  confirmForm.processName = row.processName
  confirmForm.shift = shift
  confirmForm.planQuantity = row.planQuantity
  confirmForm.dispatchQuantity = row.planQuantity
  confirmForm.machine = ''
  confirmForm.operator = ''
  confirmForm.remark = ''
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

const handleConfirm = async () => {
  if (!confirmForm.machine || !confirmForm.operator) {
    ElMessage.warning('请选择机台和操作工')
    return
  }
  
  submitLoading.value = true
  try {
    const res = await processTaskDispatch(confirmForm.taskId, {
      shift: confirmForm.shift,
      machine: confirmForm.machine,
      operator: confirmForm.operator,
      dispatch_no: confirmForm.dispatchNo,
      remark: confirmForm.remark
    })
    if (res.code === 200) {
      ElMessage.success('派工成功')
      confirmVisible.value = false
      loadData()
    } else {
      ElMessage.error(res.message || '派工失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '派工报错')
  } finally {
    submitLoading.value = false
  }
}

const loadData = async () => {
  const orderMetaMap = await loadOrderMetaMap()
  
  // 1. 获取所有工序组（从所有工艺编码的工艺路线中提取）
  let allGroups: string[] = []
  try {
    const catalogRes = await processCatalogList()
    if (catalogRes.code === 200 && Array.isArray(catalogRes.data)) {
      const groupSet = new Set<string>()
      // 并发请求所有工艺的路线以获取工序组
      const routePromises = catalogRes.data.map(item => processRouteList(item.process_code))
      const routeResults = await Promise.all(routePromises)
      routeResults.forEach(res => {
        if (res.code === 200 && Array.isArray(res.data)) {
          res.data.forEach((r: any) => {
            if (r.step_group) groupSet.add(r.step_group)
            if (r.step_name) groupSet.add(r.step_name)
          })
        }
      })
      allGroups = Array.from(groupSet).sort()
    }
  } catch (error) {
    console.error('获取工序组失败:', error)
  }

  // 如果无法从接口获取，使用 fallback 默认组
  if (allGroups.length === 0) {
    allGroups = ['研磨组', '抛光组', '清洗组', '检测组']
  }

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
        shift: t.shift || '白班',
        dispatchStatus: t.dispatch_status
      }))
    }
  } catch (_) {
    // 降级调用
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
        shift: t.shift || '白班',
        dispatchStatus: t.dispatch_status
      }))
    }
  }

  const byGroup: Record<string, TodayRow[]> = {}
  // 先初始化所有已知组
  allGroups.forEach(g => {
    byGroup[g] = []
  })

  // 填充任务到对应组
  rows.forEach(r => {
    const key = r.processGroup || r.processName || '未分组'
    if (!byGroup[key]) byGroup[key] = []
    byGroup[key].push(r)
  })

  // 更新分组数据
  processGroups.value = Object.keys(byGroup).sort()
  Object.keys(groupedData).forEach(k => delete groupedData[k])
  processGroups.value.forEach(g => {
    groupedData[g] = byGroup[g]
  })
}

const summarizeParams = (jsonStr?: string): string => {
  if (!jsonStr) return ''
  try {
    const obj = JSON.parse(jsonStr)
    const entries = Object.entries(obj)
    if (entries.length === 0) return ''
    return entries.map(([k, v]) => `${k}:${v}`).join('，')
  } catch (_) {
    return jsonStr || ''
  }
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.today-dispatch-container {
  padding: 20px;
  background-color: #f0f2f5;
  min-height: calc(100vh - 84px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 15px;
}

.date-label {
  font-size: 14px;
  color: #606266;
}

.refresh-btn {
  font-size: 14px;
}

.group-section {
  margin-bottom: 25px;
}

.group-header {
  display: flex;
  align-items: center;
  padding: 10px 15px;
  background-color: #fff;
  border: 1px solid #ebeef5;
  border-bottom: none;
  cursor: pointer;
  user-select: none;
  transition: background-color 0.3s;
}

.group-header:hover {
  background-color: #f5f7fa;
}

.toggle-icon {
  margin-right: 10px;
  font-size: 18px;
  color: #909399;
  transition: transform 0.3s;
}

.toggle-icon.is-collapsed {
  transform: rotate(-90deg);
}

.group-name {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.dispatch-table {
  border-top: none;
}

.empty-cell {
  color: #c0c4cc;
}

.empty-state {
  margin-top: 50px;
}

.empty-text {
  padding: 20px;
  color: #909399;
  font-style: italic;
}

:deep(.el-card__body) {
  padding: 20px;
}

:deep(.el-table th.el-table__cell) {
  background-color: #f5f7fa !important;
}
</style>

