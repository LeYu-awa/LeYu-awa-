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
        <el-table-column prop="order_date" label="订单日期" width="100">
          <template #default="{ row }">
            {{ formatDate(row.entry_time || row.CreatedAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="customer_order_no" label="订单号" width="120" />
        <el-table-column prop="production_no" label="生产单号" width="120" />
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
        <el-table-column prop="product_name" label="产品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="quantity" label="订单数量" width="90" />
        <el-table-column prop="scheduledQty" label="已排产数量" width="100" />
        <el-table-column prop="completed_quantity" label="已交付数量" width="100" />
        <el-table-column prop="progress" label="生产进度" width="150">
          <template #default="{ row }">
            <el-progress :percentage="calculateProgress(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleSchedule(row)">继续排产</el-button>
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { productionOrderList, scheduleDetailList } from '@/api/production'

const router = useRouter()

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
  if (!row.quantity || row.quantity <= 0) return 0
  const completed = row.completed_quantity || 0
  const rate = Math.floor((completed / row.quantity) * 100)
  return rate > 100 ? 100 : rate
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
