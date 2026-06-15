<template>
  <div class="scheduling-center-container">
    <!-- 待排产计划 (Image 2) -->
    <el-card shadow="never" class="mb-20">
      <template #header>
        <div class="card-header">
          <span class="title">待排产计划（订单录入后信息）</span>
          <span class="hint red-text">点击列入排产信息进入排产明细表</span>
        </div>
      </template>
      <el-table
        v-loading="pendingLoading"
        :data="pendingOrders"
        border
        stripe
        style="width: 100%"
        class="modern-table"
        :header-cell-style="{ background: '#f5f7fa', color: '#303133', fontWeight: 'bold' }"
      >
        <el-table-column prop="production_no" label="生产单号" width="120">
          <template #default="{ row }">
            <span :class="{ 'highlight-cell': row.isHighlighted }">{{ row.production_no }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="customer_name" label="客户名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="customer_order_no" label="订单号" width="120" />
        <el-table-column prop="entry_time" label="订单日期" width="110">
          <template #default="{ row }">
            {{ formatDate(row.entry_time || row.CreatedAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="product_type_label" label="产品类型" width="100" />
        <el-table-column prop="specification" label="规格" min-width="120" show-overflow-tooltip />
        <el-table-column prop="quantity" label="订单数量" width="90" />
        <el-table-column prop="yield_rate" label="预计良率" width="90">
          <template #default="{ row }">
            {{ row.yield_rate || 90 }}%
          </template>
        </el-table-column>
        <el-table-column label="预计投入数" width="100">
          <template #default="{ row }">
            {{ calculateInput(row) }}
          </template>
        </el-table-column>
        <el-table-column prop="plan_quantity" label="计划数" width="90">
          <template #default="{ row }">
            {{ row.plan_quantity || row.quantity }}
          </template>
        </el-table-column>
        <el-table-column prop="delivery_date" label="销售承诺日期" width="120">
          <template #default="{ row }">
            <el-tag type="warning">{{ formatDate(row.delivery_date) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="production_plan_date" label="生产计划日期" width="120">
          <template #default="{ row }">
            <el-tag type="success">{{ formatDate(row.production_plan_date || row.delivery_date) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="排产" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleSchedule(row)">列入排产</el-button>
          </template>
        </el-table-column>
      </el-table>
      <!-- 分页控制 -->
      <div class="pagination-container" v-if="pendingTotal > 0">
        <el-pagination
          v-model:current-page="pendingPage"
          v-model:page-size="pendingPageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="pendingTotal"
          @size-change="handlePendingSizeChange"
          @current-change="handlePendingCurrentChange"
        />
      </div>
      <div class="footer-note">以上仅显示接到订单，尚未进入生产信息</div>
    </el-card>

    <!-- 排产计划明细 (Image 1) -->
    <el-card shadow="never">
      <template #header>
        <div class="card-header centered">
          <span class="title large">排产计划明细</span>
        </div>
      </template>
      <div class="detail-actions mb-10">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          @change="fetchScheduleDetail"
        />
      </div>
      <el-table :data="detailData" border style="width: 100%" v-loading="detailLoading">
        <el-table-column prop="order_date" label="订单日期" width="110">
          <template #default="{ row }">
            {{ formatDate(row.entry_time || row.CreatedAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="customer_order_no" label="订单号" width="130" />
        <el-table-column prop="production_no" label="生产单号" width="130" />
        <el-table-column prop="delivery_date" label="销售承诺日期" width="120">
          <template #default="{ row }">
            <el-tag type="warning">{{ formatDate(row.delivery_date) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="production_plan_date" label="生产计划日期" width="120">
          <template #default="{ row }">
            <el-tag type="success">{{ formatDate(row.production_plan_date || row.delivery_date) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="product_name" label="产品名称" min-width="130" show-overflow-tooltip />
        <el-table-column prop="quantity" label="订单数量" width="95" />
        <el-table-column prop="scheduledQty" label="已排产数量" width="100" />
        <el-table-column prop="completed_quantity" label="已交付数量" width="100" />
        <el-table-column prop="progress" label="生产进度" width="140">
          <template #default="{ row }">
            <el-progress :percentage="calculateProgress(row)" />
          </template>
        </el-table-column>
        <el-table-column prop="order_status" label="状态" width="95" align="center">
          <template #default="{ row }">
            <el-tag :type="row.order_status === 'completed' ? 'success' : 'primary'">
              {{ row.order_status === 'completed' ? '已完结' : '生产中' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleSchedule(row)">继续排产</el-button>
            <el-button type="success" link @click="handleTrace(row)">追溯</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页控制 -->
      <div class="pagination-container" v-if="detailTotal > 0">
        <el-pagination
          v-model:current-page="detailPage"
          v-model:page-size="detailPageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="detailTotal"
          @size-change="handleDetailSizeChange"
          @current-change="handleDetailCurrentChange"
        />
      </div>
    </el-card>

    <el-dialog v-model="traceVisible" title="生产订单追溯" width="90%" top="5vh">
      <div v-loading="traceLoading">
        <el-descriptions v-if="traceData?.order" :column="3" border class="mb-20">
          <el-descriptions-item label="生产单号">{{ traceData.order.production_no }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ traceData.order.product_name }}</el-descriptions-item>
          <el-descriptions-item label="订单数量">{{ traceData.order.quantity }}</el-descriptions-item>
          <el-descriptions-item label="完成数量">{{ traceData.order.completed_quantity }}</el-descriptions-item>
          <el-descriptions-item label="状态">{{ traceData.order.order_status === 'completed' ? '已完结' : traceData.order.order_status }}</el-descriptions-item>
          <el-descriptions-item label="完成率">{{ calculateProgress(traceData.order) }}%</el-descriptions-item>
        </el-descriptions>

        <el-table :data="traceRows" border stripe max-height="360" empty-text="暂无工序追溯数据">
          <el-table-column prop="sequence" label="序号" width="70" />
          <el-table-column prop="process_name" label="工序" min-width="100" />
          <el-table-column prop="operator_name" label="派给谁" min-width="110" show-overflow-tooltip />
          <el-table-column prop="dispatch_no" label="派工单号" min-width="130" show-overflow-tooltip />
          <el-table-column prop="machine_shift" label="机台/班次" min-width="120" show-overflow-tooltip />
          <el-table-column prop="plan_qty" label="计划" width="75" />
          <el-table-column prop="dispatch_qty" label="派工" width="75" />
          <el-table-column prop="report_qty" label="报工" width="75" />
          <el-table-column prop="qualified_qty" label="合格" width="75" />
          <el-table-column prop="defective_qty" label="不良" width="75" />
          <el-table-column prop="stock_in_qty" label="入库" width="75" />
          <el-table-column prop="returned_qty" label="退库/回仓" width="100" />
          <el-table-column prop="scrapped_qty" label="报废" width="75" />
          <el-table-column prop="line_side_qty" label="留线" width="75" />
          <el-table-column prop="exception_text" label="异常原因/不良明细" min-width="180" show-overflow-tooltip />
        </el-table>

        <el-tabs class="trace-tabs">
          <el-tab-pane label="生产退库/异常登记">
            <el-table :data="traceData?.wip_inventories || []" border max-height="220" empty-text="暂无生产退库/异常库存数据">
              <el-table-column prop="batch_no" label="批次号" min-width="120" />
              <el-table-column prop="current_process" label="当前工序" min-width="100" />
              <el-table-column prop="quantity" label="数量" width="90" />
              <el-table-column prop="scrapped_qty" label="报废" width="90" />
              <el-table-column prop="material_returned" label="已退库" width="90">
                <template #default="{ row }">{{ row.material_returned ? '是' : '否' }}</template>
              </el-table-column>
              <el-table-column prop="storage_state" label="存放状态" width="110" />
              <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="WIP出库/退库">
            <el-table :data="traceData?.wip_outbounds || []" border max-height="220" empty-text="暂无WIP出库数据">
              <el-table-column prop="outbound_no" label="出库单号" min-width="130" />
              <el-table-column prop="outbound_type" label="类型" width="130" />
              <el-table-column prop="dispatch_no" label="派工单号" min-width="130" />
              <el-table-column prop="current_process" label="当前工序" min-width="100" />
              <el-table-column prop="quantity" label="数量" width="90" />
              <el-table-column prop="operator_name" label="操作人" width="110" />
              <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
            </el-table>
          </el-tab-pane>
          <el-tab-pane label="WIP入库">
            <el-table :data="traceData?.wip_inbounds || []" border max-height="220" empty-text="暂无WIP入库数据">
              <el-table-column prop="inbound_no" label="入库单号" min-width="130" />
              <el-table-column prop="inbound_type" label="类型" width="120" />
              <el-table-column prop="dispatch_no" label="派工单号" min-width="130" />
              <el-table-column prop="current_process" label="当前工序" min-width="100" />
              <el-table-column prop="quantity" label="数量" width="90" />
              <el-table-column prop="operator_name" label="操作人" width="110" />
              <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
            </el-table>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { productionOrderList, productionOrderTrace, scheduleDetailList } from '@/api/production'

const router = useRouter()
const traceVisible = ref(false)
const traceLoading = ref(false)
const traceData = ref<any>(null)

// 待排产计划
const pendingLoading = ref(false)
const pendingOrders = ref<any[]>([])
const pendingPage = ref(1)
const pendingPageSize = ref(10)
const pendingTotal = ref(0)

const formatDate = (date: any) => {
  if (!date) return '-'
  return dayjs(date).format('YYYY/M/D')
}

const calculateInput = (row: any) => {
  const qty = row.quantity || 0
  const rate = (row.yield_rate || 90) / 100
  return Math.ceil(qty / rate)
}

const fetchPending = async () => {
  pendingLoading.value = true
  try {
    const res = await productionOrderList({ 
      status: 'pending',
      exclude_scheduled: true,
      page: pendingPage.value,
      page_size: pendingPageSize.value
    })
    if (res.code === 200) {
      pendingOrders.value = (res.data || []).map((item: any) => ({
        ...item,
        product_type_label: item.product_type === 'double_polished' ? '双抛片' : '单抛片',
        isHighlighted: item.production_no === 'PN2605001'
      }))
      pendingTotal.value = res.total || 0
    }
  } catch (error: any) {
    ElMessage.error('加载待排产计划失败')
  } finally {
    pendingLoading.value = false
  }
}

const handlePendingSizeChange = (val: number) => {
  pendingPageSize.value = val
  fetchPending()
}

const handlePendingCurrentChange = (val: number) => {
  pendingPage.value = val
  fetchPending()
}

const handleSchedule = (row: any) => {
  router.push({ name: 'ProductionPlan', query: { orderNo: row.production_no } })
}

// 排产计划明细
const detailLoading = ref(false)
const detailData = ref<any[]>([])
const detailPage = ref(1)
const detailPageSize = ref(10)
const detailTotal = ref(0)
const dateRange = ref<[string, string]>([
  dayjs().format('YYYY-MM-DD'),
  dayjs().add(6, 'day').format('YYYY-MM-DD')
])

const calculateProgress = (row: any) => {
  if (row.order_status === 'completed') return 100
  if (!row.quantity || row.quantity <= 0) return 0
  const completed = row.completed_quantity || 0
  const rate = Math.floor((completed / row.quantity) * 100)
  return rate > 100 ? 100 : rate
}

const defectDetailNames: Record<string, string> = {
  crack_qty: '裂纹',
  scratch_qty: '划伤',
  missing_corner_qty: '缺角',
  dirty_qty: '脏污',
  other_defect_qty: '其它'
}

const formatDefectDetailObject = (details: any) => {
  if (!details || typeof details !== 'object' || Array.isArray(details)) return ''
  return Object.entries(defectDetailNames)
    .map(([key, name]) => ({ name, qty: Number(details[key] || 0) }))
    .filter(item => item.qty > 0)
    .map(item => `${item.name} ${item.qty}`)
    .join('、')
}

const formatDefectDetailText = (value: any) => {
  if (!value) return ''
  if (typeof value === 'object') return formatDefectDetailObject(value)

  const text = String(value).trim()
  if (!text) return ''
  if (!text.startsWith('{')) return text

  try {
    const details = JSON.parse(text)
    return formatDefectDetailObject(details)
  } catch (_) {
    return text
  }
}

const traceRows = computed(() => {
  const data = traceData.value
  if (!data) return []
  const dispatchByTask = new Map<number, any[]>()
  ;(data.dispatch_records || []).forEach((record: any) => {
    const list = dispatchByTask.get(record.task_id) || []
    list.push(record)
    dispatchByTask.set(record.task_id, list)
  })
  const reportsByDispatch = new Map<string, any[]>()
  ;(data.work_reports || []).forEach((report: any) => {
    const list = reportsByDispatch.get(report.dispatch_no) || []
    list.push(report)
    reportsByDispatch.set(report.dispatch_no, list)
  })
  return (data.tasks || []).flatMap((task: any) => {
    const records = dispatchByTask.get(task.task_id) || []
    if (records.length === 0) {
      return [{
        sequence: task.sequence,
        process_name: task.step_name,
        operator_name: task.operator_name || '-',
        dispatch_no: '-',
        machine_shift: [task.machine_name, task.shift].filter(Boolean).join('/') || '-',
        plan_qty: task.target_quantity || 0,
        dispatch_qty: 0,
        report_qty: task.reported_quantity || 0,
        qualified_qty: task.good_quantity || 0,
        defective_qty: task.defect_quantity || 0,
        stock_in_qty: task.inbound_qty || 0,
        returned_qty: 0,
        scrapped_qty: 0,
        line_side_qty: 0,
        exception_text: '-'
      }]
    }
    return records.map((record: any) => {
      const reports = reportsByDispatch.get(record.dispatch_no) || []
      const reportQty = reports.reduce((sum: number, item: any) => sum + Number(item.report_qty || 0), 0)
      const qualifiedQty = reports.reduce((sum: number, item: any) => sum + Number(item.qualified_qty || 0), 0)
      const defectiveQty = reports.reduce((sum: number, item: any) => sum + Number(item.defective_qty || 0), 0)
      const stockInQty = reports.reduce((sum: number, item: any) => sum + Number(item.stock_in_qty || 0), 0)
      const defects = reports
        .map((item: any) => formatDefectDetailText(item.defect_details || item.defective_reasons))
        .filter(Boolean)
      return {
        sequence: task.sequence,
        process_name: task.step_name,
        operator_name: record.operator_name || '-',
        dispatch_no: record.dispatch_no || '-',
        machine_shift: [record.machine_name || task.machine_name, record.shift || task.shift].filter(Boolean).join('/') || '-',
        plan_qty: task.target_quantity || 0,
        dispatch_qty: record.dispatch_quantity || 0,
        report_qty: reportQty || record.reported_quantity || 0,
        qualified_qty: qualifiedQty || record.good_quantity || 0,
        defective_qty: defectiveQty || record.defect_quantity || 0,
        stock_in_qty: stockInQty,
        returned_qty: record.returned_qty || 0,
        scrapped_qty: record.scrapped_qty || 0,
        line_side_qty: record.line_side_qty || 0,
        exception_text: [record.defect_reason, ...defects].filter(Boolean).join('；') || '-'
      }
    })
  })
})

const handleTrace = async (row: any) => {
  if (!row?.order_id) return
  traceVisible.value = true
  traceLoading.value = true
  traceData.value = null
  try {
    const res = await productionOrderTrace(row.order_id)
    if (res.code === 200) {
      traceData.value = res.data
    } else {
      ElMessage.error(res.message || '加载追溯数据失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '加载追溯数据失败')
  } finally {
    traceLoading.value = false
  }
}

const fetchScheduleDetail = async () => {
  detailLoading.value = true
  try {
    const res = await scheduleDetailList({
      page: detailPage.value,
      page_size: detailPageSize.value
    })
    if (res.code === 200) {
      detailData.value = res.data || []
      detailTotal.value = res.total || 0
    }
  } catch (error: any) {
    ElMessage.error('加载排产明细失败')
  } finally {
    detailLoading.value = false
  }
}

const handleDetailSizeChange = (val: number) => {
  detailPageSize.value = val
  fetchScheduleDetail()
}

const handleDetailCurrentChange = (val: number) => {
  detailPage.value = val
  fetchScheduleDetail()
}

onMounted(() => {
  fetchPending()
  fetchScheduleDetail()
})
</script>

<style scoped>
.scheduling-center-container {
  padding: 20px;
}
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.card-header.centered {
  justify-content: center;
}
.title {
  font-size: 16px;
  font-weight: bold;
}
.title.large {
  font-size: 24px;
  font-family: "SimSun", "STSong", serif;
}
.hint {
  font-size: 12px;
}
.red-text {
  color: #f56c6c;
}
.highlight-cell {
  background-color: #ffff00;
  padding: 2px 4px;
}
.highlight-yellow {
  background-color: #ffff00;
  display: block;
}
.footer-note {
  margin-top: 10px;
  text-align: center;
  font-size: 12px;
  color: #909399;
}
.header-with-triangle {
  position: relative;
}
.header-with-triangle::after {
  content: "";
  position: absolute;
  top: -8px;
  right: -8px;
  border-style: solid;
  border-width: 0 6px 6px 0;
  border-color: transparent #f56c6c transparent transparent;
}
.mb-20 { margin-bottom: 20px; }
.mb-10 { margin-bottom: 10px; }
.trace-tabs {
  margin-top: 16px;
}
.cell-val {
  font-size: 13px;
}

:deep(.matrix-table .el-table__footer-wrapper tbody td) {
  background-color: #ffff00;
  font-weight: bold;
}
/* 间隔绿色 */
:deep(.matrix-table .el-table__footer-wrapper tbody td:nth-child(even)) {
  background-color: #90ee90;
}
</style>
