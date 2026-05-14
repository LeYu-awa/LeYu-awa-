<template>
  <div class="dispatch-center-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span class="title">派工计划中心（待派工任务看板）</span>
        </div>
      </template>

      <div class="actions-bar mb-20">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          @change="fetchData"
          style="width: 300px"
        />
        <el-button type="primary" class="ml-10" @click="fetchData">刷新</el-button>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        style="width: 100%"
        class="dispatch-matrix-table"
        :header-cell-style="{ background: '#f5f7fa', color: '#303133', fontWeight: 'bold' }"
      >
        <el-table-column prop="production_no" label="生产单号" width="120" fixed />
        <el-table-column prop="product_name" label="产品名称" min-width="150" fixed show-overflow-tooltip />
        <el-table-column prop="process_name" label="工序" width="100" fixed />

        <!-- 延期派工计划数 -->
        <el-table-column label="已延期" align="center" width="120">
          <template #default="{ row }">
            <div class="action-cell">
              <span class="qty delayed-text" v-if="row.delayed > 0">{{ row.delayed }}</span>
              <el-button v-if="row.delayed > 0" type="danger" link @click="handleDispatch(row, 'delayed')">派工</el-button>
            </div>
          </template>
        </el-table-column>

        <!-- 动态日期计划数 -->
        <el-table-column
          v-for="date in dynamicDates"
          :key="date"
          :label="formatDateLabel(date)"
          align="center"
          width="120"
        >
          <template #default="{ row }">
            <div class="action-cell">
              <span class="qty" v-if="row.dates?.[date]">{{ row.dates[date] }}</span>
              <el-button v-if="row.dates?.[date]" type="primary" link @click="handleDispatch(row, date)">派工</el-button>
            </div>
          </template>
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
import { getDispatchPlan } from '@/api/production'

const router = useRouter()
const loading = ref(false)
const tableData = ref<any[]>([])
const dateRange = ref<[string, string]>([
  dayjs().format('YYYY-MM-DD'),
  dayjs().add(6, 'day').format('YYYY-MM-DD')
])

const selectedDates = computed(() => {
  const [startDate, endDate] = dateRange.value || ['', '']
  if (!startDate || !endDate) return [] as string[]

  const start = dayjs(startDate)
  const end = dayjs(endDate)
  if (!start.isValid() || !end.isValid()) return [] as string[]

  const dates: string[] = []
  let cursor = start
  while (cursor.isBefore(end) || cursor.isSame(end, 'day')) {
    dates.push(cursor.format('YYYY-MM-DD'))
    cursor = cursor.add(1, 'day')
  }
  return dates
})

const dynamicDates = computed(() => {
  return selectedDates.value
})

const formatDateLabel = (dateStr: string) => {
  if (dateStr === dayjs().format('YYYY-MM-DD')) {
    return '今日'
  }
  return dayjs(dateStr).format('M月D日')
}

const fetchData = async () => {
  loading.value = true
  try {
    const [start_date, end_date] = dateRange.value || ['', '']
    const res = await getDispatchPlan({ start_date, end_date })
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '加载派工计划失败')
    }
  } catch (error: any) {
    ElMessage.error('加载派工计划失败')
  } finally {
    loading.value = false
  }
}

const handleDispatch = (row: any, targetDate: string) => {
  router.push({ 
    name: 'TodayTask', 
    query: { 
      orderNo: row.production_no,
      date: targetDate === 'delayed' ? undefined : targetDate
    } 
  })
}

onMounted(() => {
  fetchData()
})
</script>

<style scoped>
.dispatch-center-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.title {
  font-size: 18px;
  font-weight: bold;
}
.mb-20 {
  margin-bottom: 20px;
}
.ml-10 {
  margin-left: 10px;
}
.qty {
  font-weight: bold;
  font-size: 14px;
  margin-right: 8px;
}
.delayed-text {
  color: #f56c6c;
}
.action-cell {
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
