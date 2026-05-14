<template>
  <div class="dispatch-center-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span class="title">今日任务（生产派工计划）</span>
        </div>
      </template>

      <div class="actions-bar mb-10">
        <el-date-picker
          v-model="customDate"
          type="date"
          placeholder="选择日期（默认明日）"
          value-format="YYYY-MM-DD"
          @change="fetchData"
        />
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        style="width: 100%"
        class="dispatch-matrix-table"
        :header-cell-style="{ background: '#f5f7fa', color: '#303133', fontWeight: 'bold' }"
      >
        <!-- 基础列 -->
        <el-table-column prop="production_no" label="生产单号" width="120" fixed />
        <el-table-column prop="product_name" label="产品名称" width="150" fixed show-overflow-tooltip />

        <!-- 延期派工计划数 -->
        <el-table-column label="延期派工计划数" align="center">
          <el-table-column label="研磨" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.delayed?.grinding || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.delayed?.grinding" type="primary" link @click="handleDispatch(row, 'delayed', '研磨')">派工</el-button>
            </template>
          </el-table-column>
          <el-table-column label="抛光" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.delayed?.polishing || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.delayed?.polishing" type="primary" link @click="handleDispatch(row, 'delayed', '抛光')">派工</el-button>
            </template>
          </el-table-column>
        </el-table-column>

        <!-- 今日派工计划数 -->
        <el-table-column label="今日派工计划数" align="center">
          <el-table-column label="研磨" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.today?.grinding || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.today?.grinding" type="primary" link @click="handleDispatch(row, 'today', '研磨')">派工</el-button>
            </template>
          </el-table-column>
          <el-table-column label="抛光" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.today?.polishing || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.today?.polishing" type="primary" link @click="handleDispatch(row, 'today', '抛光')">派工</el-button>
            </template>
          </el-table-column>
        </el-table-column>

        <!-- 选择日期计划数 -->
        <el-table-column :label="customDateLabel" align="center">
          <el-table-column label="研磨" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.custom?.grinding || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.custom?.grinding" type="primary" link @click="handleDispatch(row, 'custom', '研磨')">派工</el-button>
            </template>
          </el-table-column>
          <el-table-column label="抛光" width="60" align="center">
            <template #default="{ row }">
              <span class="qty">{{ row.custom?.polishing || '' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="派工" width="60" align="center">
            <template #default="{ row }">
              <el-button v-if="row.custom?.polishing" type="primary" link @click="handleDispatch(row, 'custom', '抛光')">派工</el-button>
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
import { processTaskList } from '@/api/processTask'

const router = useRouter()
const loading = ref(false)
const tableData = ref<any[]>([])
const customDate = ref(dayjs().add(1, 'day').format('YYYY-MM-DD'))

const customDateLabel = computed(() => {
  return `选择日期计划数（${dayjs(customDate.value).format('M月D日')}）`
})

const fetchData = async () => {
  loading.value = true
  try {
    const today = dayjs().format('YYYY-MM-DD')
    
    // 获取所有待派工任务
    const res = await processTaskList({ status: 'pending' })
    if (res.code === 200) {
      const tasks = res.data || []
      const groups: Record<string, any> = {}

      tasks.forEach((t: any) => {
        const orderNo = t.production_order_no
        if (!groups[orderNo]) {
          groups[orderNo] = {
            production_no: orderNo,
            product_name: t.product_name,
            delayed: { grinding: 0, polishing: 0 },
            today: { grinding: 0, polishing: 0 },
            custom: { grinding: 0, polishing: 0 }
          }
        }

        const taskDate = dayjs(t.task_date).format('YYYY-MM-DD')
        const processType = t.step_name.includes('研磨') ? 'grinding' : t.step_name.includes('抛光') ? 'polishing' : ''
        
        if (processType) {
          if (taskDate < today) {
            groups[orderNo].delayed[processType] += t.plan_quantity || 0
          } else if (taskDate === today) {
            groups[orderNo].today[processType] += t.plan_quantity || 0
          } else if (taskDate === customDate.value) {
            groups[orderNo].custom[processType] += t.plan_quantity || 0
          }
        }
      })

      tableData.value = Object.values(groups)
    }
  } catch (error: any) {
    ElMessage.error('加载派工计划失败')
  } finally {
    loading.value = false
  }
}

const handleDispatch = (row: any, period: string, process: string) => {
  let date = ''
  if (period === 'delayed') date = 'delayed'
  else if (period === 'today') date = dayjs().format('YYYY-MM-DD')
  else date = customDate.value

  router.push({ 
    name: 'TodayTask', 
    query: { 
      orderNo: row.production_no,
      date: date === 'delayed' ? undefined : date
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
  align-items: center;
}
.title {
  font-size: 18px;
  font-weight: bold;
}
.actions-bar {
  display: flex;
  justify-content: flex-start;
}
.qty {
  font-weight: bold;
  color: #409eff;
}
.mb-10 { margin-bottom: 10px; }

:deep(.dispatch-matrix-table th) {
  background-color: #f5f7fa !important;
}
:deep(.dispatch-matrix-table .el-table__cell) {
  padding: 8px 0;
}
</style>
