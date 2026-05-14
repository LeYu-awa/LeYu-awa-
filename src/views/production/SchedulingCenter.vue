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
        <el-table-column prop="customer_name" label="客户名称" width="150" show-overflow-tooltip />
        <el-table-column prop="customer_order_no" label="订单号" width="120" />
        <el-table-column prop="entry_time" label="订单日期" width="110">
          <template #default="{ row }">
            {{ formatDate(row.entry_time || row.CreatedAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="product_type_label" label="产品类型" width="100" />
        <el-table-column prop="specification" label="规格" width="120" show-overflow-tooltip />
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
        <el-table-column label="排产" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleSchedule(row)">列入排产</el-button>
          </template>
        </el-table-column>
      </el-table>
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
      <el-table
        v-loading="detailLoading"
        :data="detailData"
        border
        style="width: 100%"
        class="matrix-table"
        show-summary
        :summary-method="getSummaries"
      >
        <el-table-column prop="order_date" label="订单日期" width="100" />
        <el-table-column prop="order_no" label="订单号" width="120" />
        <el-table-column prop="production_no" label="生产单号" width="120">
          <template #default="{ row }">
            <span :class="{ 'highlight-yellow': row.production_no === 'PN2605001' }">{{ row.production_no }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="product_name" label="产品名称" width="120" />
        <el-table-column prop="order_qty" label="订单数量" width="90" />
        <el-table-column prop="scheduled_qty" label="已排数量" width="90" />
        <el-table-column prop="delivered_qty" label="已交货" width="80">
          <template #header>
            <div class="header-with-triangle">已交货</div>
          </template>
        </el-table-column>
        <el-table-column prop="pending_qty" label="待完成" width="80">
          <template #header>
            <div class="header-with-triangle">待完成</div>
          </template>
        </el-table-column>
        <el-table-column label="结束订单" width="100">
          <template #default="{ row }">
            <el-button v-if="row.production_no === 'PN2605001'" type="info" link disabled>结束订单</el-button>
          </template>
        </el-table-column>

        <!-- 动态日期列 -->
        <el-table-column v-for="date in dynamicDates" :key="date" :label="formatDateLabel(date)" align="center">
          <el-table-column label="研磨" width="60" align="center">
            <template #default="{ row }">
              <span class="cell-val">{{ getScheduleVal(row, date, '研磨') }}</span>
            </template>
          </el-table-column>
          <el-table-column label="抛光" width="60" align="center">
            <template #default="{ row }">
              <span class="cell-val">{{ getScheduleVal(row, date, '抛光') }}</span>
            </template>
          </el-table-column>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { productionOrderList } from '@/api/production'
import { processTaskList } from '@/api/processTask'

const router = useRouter()

// 待排产计划
const pendingLoading = ref(false)
const pendingOrders = ref<any[]>([])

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
    const res = await productionOrderList({ status: 'pending' })
    if (res.code === 200) {
      pendingOrders.value = (res.data || []).map((item: any) => ({
        ...item,
        product_type_label: item.product_type === 'double_polished' ? '双抛片' : '单抛片',
        isHighlighted: item.production_no === 'PN2605001'
      }))
    }
  } catch (error: any) {
    ElMessage.error('加载待排产计划失败')
  } finally {
    pendingLoading.value = false
  }
}

const handleSchedule = (row: any) => {
  router.push({ name: 'ProductionPlan', query: { orderNo: row.production_no } })
}

// 排产计划明细
const detailLoading = ref(false)
const detailData = ref<any[]>([])
const dateRange = ref<[string, string]>([
  dayjs().startOf('month').format('YYYY-MM-DD'),
  dayjs().startOf('month').add(6, 'day').format('YYYY-MM-DD')
])

const dynamicDates = computed(() => {
  const start = dayjs(dateRange.value[0])
  const dates = []
  for (let i = 0; i < 7; i++) {
    dates.push(start.add(i, 'day').format('YYYY-MM-DD'))
  }
  return dates
})

const formatDateLabel = (date: string) => {
  return dayjs(date).format('M月D日')
}

const getScheduleVal = (row: any, date: string, process: string) => {
  const key = `${date}_${process}`
  return row.schedules?.[key] || ''
}

const fetchScheduleDetail = async () => {
  detailLoading.value = true
  try {
    // 模拟数据聚合逻辑
    const orderRes = await productionOrderList()
    const taskRes = await processTaskList({
      start_date: dateRange.value[0],
      end_date: dateRange.value[1]
    })

    if (orderRes.code === 200 && taskRes.code === 200) {
      const orders = orderRes.data || []
      const tasks = taskRes.data || []

      detailData.value = orders.map((o: any) => {
        const orderTasks = tasks.filter((t: any) => t.production_order_no === o.production_no)
        const schedules: any = {}
        orderTasks.forEach((t: any) => {
          const d = dayjs(t.task_date).format('YYYY-MM-DD')
          const p = t.step_name.includes('研磨') ? '研磨' : t.step_name.includes('抛光') ? '抛光' : ''
          if (p) {
            const key = `${d}_${p}`
            schedules[key] = (schedules[key] || 0) + (t.plan_quantity || 0)
          }
        })

        return {
          order_date: formatDate(o.entry_time || o.CreatedAt),
          order_no: o.customer_order_no || o.order_no,
          production_no: o.production_no,
          product_name: o.product_name,
          order_qty: o.quantity,
          scheduled_qty: orderTasks.reduce((sum: number, t: any) => sum + (t.plan_quantity || 0), 0),
          delivered_qty: 0,
          pending_qty: 0,
          schedules
        }
      })
    }
  } catch (error: any) {
    ElMessage.error('加载排产明细失败')
  } finally {
    detailLoading.value = false
  }
}

const getSummaries = (param: any) => {
  const { columns, data } = param
  const sums: string[] = []
  columns.forEach((column: any, index: number) => {
    if (index === 0) {
      sums[index] = '统计：'
      return
    }
    if (['order_qty', 'scheduled_qty', 'delivered_qty', 'pending_qty'].includes(column.property)) {
      const values = data.map((item: any) => Number(item[column.property]))
      sums[index] = values.reduce((prev: number, curr: number) => prev + curr, 0)
      return
    }
    // 日期列合计
    if (column.label === '研磨' || column.label === '抛光') {
      const date = dynamicDates.value[Math.floor((index - 9) / 2)]
      const process = column.label
      const values = data.map((item: any) => Number(item.schedules?.[`${date}_${process}`] || 0))
      sums[index] = values.reduce((prev: number, curr: number) => prev + curr, 0)
      return
    }
    sums[index] = ''
  })
  return sums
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
