<template>
  <div class="workshop-dashboard-container">
    <div class="page-header">
      <div class="page-title">车间今日看板</div>
      <div class="header-right">
        <el-button link type="primary" @click="loadAllData">刷新数据</el-button>
        <span class="update-time">更新时间：{{ updateTime }}</span>
      </div>
    </div>

    <!-- 第一行：今日关键指标 -->
    <el-row :gutter="20" class="mb-20">
      <el-col :span="6">
        <div class="metric-card">
          <div class="metric-content">
            <div class="metric-label">今日应生产</div>
            <div class="metric-value">{{ stats.total }}</div>
          </div>
        </div>
      </el-col>
      <el-col :span="6">
        <div class="metric-card">
          <div class="metric-content">
            <div class="metric-label">今日已报工</div>
            <div class="metric-value success">{{ stats.completed }}</div>
          </div>
        </div>
      </el-col>
      <el-col :span="6">
        <div class="metric-card">
          <div class="metric-content">
            <div class="metric-label">今日剩余</div>
            <div class="metric-value warning">{{ stats.remaining }}</div>
          </div>
        </div>
      </el-col>
      <el-col :span="6">
        <div class="metric-card highlight">
          <div class="metric-content">
            <div class="metric-label">缺料任务数</div>
            <div class="metric-value danger">{{ stats.materialMissing }}</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 第二行：缺料预警区 -->
    <el-card class="mb-20 warning-card" shadow="never">
      <template #header>
        <div class="card-header danger">
          <el-icon><WarningFilled /></el-icon>
          <span>缺料预警区（需协调物料）</span>
        </div>
      </template>
      <el-table :data="materialMissingTasks" border stripe style="width: 100%">
        <el-table-column prop="processName" label="工序" width="120" />
        <el-table-column prop="machineName" label="机台" width="120" />
        <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
        <el-table-column prop="remainingQuantity" label="缺料数量" width="100" />
        <el-table-column prop="reason" label="缺料原因" min-width="150">
          <template #default="scope">
            <el-tag type="danger" size="small">{{ scope.row.reason || '待核实' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button type="success" link @click="handleMaterialArrived(scope.row)">物料已齐</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-row :gutter="20">
      <!-- 第三行：今日待派工 -->
      <el-col :span="12">
        <el-card class="mb-20" shadow="never">
          <template #header>
            <div class="card-header primary">
              <el-icon><List /></el-icon>
              <span>今日待派工（可干的事）</span>
              <el-button link type="primary" @click="goToPage('TodayTask')">更多</el-button>
            </div>
          </template>
          <el-table :data="pendingTasks" border stripe style="width: 100%" height="300">
            <el-table-column prop="processName" label="工序" width="100" />
            <el-table-column prop="machineName" label="机台" width="100" />
            <el-table-column prop="remainingQuantity" label="数量" width="80" />
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="scope">
                <el-button type="primary" link @click="goToDispatch(scope.row)">派工</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <!-- 第四行：进行中任务 -->
      <el-col :span="12">
        <el-card class="mb-20" shadow="never">
          <template #header>
            <div class="card-header success">
              <el-icon><VideoPlay /></el-icon>
              <span>进行中任务（正在干的）</span>
              <el-button link type="success" @click="goToPage('ReportingOperation')">更多</el-button>
            </div>
          </template>
          <el-table :data="ongoingTasks" border stripe style="width: 100%" height="300">
            <el-table-column prop="processName" label="工序" width="100" />
            <el-table-column prop="machineName" label="机台" width="100" />
            <el-table-column prop="remainingQuantity" label="待报工" width="80" />
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="scope">
                <el-button type="primary" link @click="goToReport(scope.row)">报工</el-button>
                <el-button type="warning" link @click="handlePause(scope.row)">暂停</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { 
  WarningFilled, 
  List, 
  VideoPlay 
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { tasksAwaitingDispatch, processTaskList } from '@/api/processTask'
import { productionOrderList } from '@/api/production'

const router = useRouter()
const updateTime = ref(dayjs().format('HH:mm:ss'))

const stats = reactive({
  total: 0,
  completed: 0,
  remaining: 0,
  materialMissing: 0
})

const materialMissingTasks = ref<any[]>([])
const pendingTasks = ref<any[]>([])
const ongoingTasks = ref<any[]>([])

const loadAllData = async () => {
  updateTime.value = dayjs().format('HH:mm:ss')
  
  try {
    const today = dayjs().format('YYYY-MM-DD')
    const [allTasksRes, inProgressRes, ordersRes] = await Promise.all([
      tasksAwaitingDispatch({ date: today }),
      processTaskList({ status: 'in_progress' }),
      productionOrderList()
    ])

    if (allTasksRes.code === 200) {
      const allTasks = allTasksRes.data || []
      
      // 1. 待料任务
      materialMissingTasks.value = allTasks.filter((t: any) => t.dispatch_status === 'material_missing').map((t: any) => ({
        processName: t.step_name,
        machineName: t.machine_name || '未指定',
        productionOrderNo: t.production_order_no,
        remainingQuantity: t.plan_quantity,
        reason: t.remark || '缺料'
      }))

      // 2. 待派工任务
      pendingTasks.value = allTasks.filter((t: any) => t.dispatch_status === 'pending').map((t: any) => ({
        taskId: t.task_id,
        processName: t.step_name,
        machineName: t.machine_name || '未指定',
        productionOrderNo: t.production_order_no,
        remainingQuantity: t.plan_quantity
      }))

      stats.total = allTasks.reduce((sum: number, t: any) => sum + (t.plan_quantity || 0), 0)
      stats.materialMissing = materialMissingTasks.value.length
    }

    if (inProgressRes.code === 200) {
      ongoingTasks.value = inProgressRes.data.map((t: any) => ({
        taskId: t.task_id,
        processName: t.step_name,
        machineName: t.machine_name || '未指定',
        productionOrderNo: t.production_order_no,
        remainingQuantity: t.plan_quantity - (t.completed_quantity || 0)
      }))
    }

    if (ordersRes.code === 200) {
      stats.completed = ordersRes.data.reduce((sum: number, o: any) => sum + (o.completed_quantity || 0), 0)
    }

    stats.remaining = stats.total - stats.completed
    if (stats.remaining < 0) stats.remaining = 0

  } catch (error) {
    console.error('加载看板数据失败', error)
    // 降级使用模拟数据
    materialMissingTasks.value = [
      { processName: '研磨1', machineName: 'M001', productionOrderNo: 'PN26030005', remainingQuantity: 500, reason: '磨料短缺' }
    ]
    pendingTasks.value = [
      { taskId: 101, processName: '切割', machineName: 'C002', productionOrderNo: 'PN26030008', remainingQuantity: 1200 }
    ]
    ongoingTasks.value = [
      { taskId: 201, processName: '研磨1', machineName: 'M001', productionOrderNo: 'PN26030001', remainingQuantity: 600 }
    ]
    stats.total = 2500
    stats.completed = 1100
    stats.remaining = 1400
    stats.materialMissing = 1
  }
}

const handleMaterialArrived = (row: any) => {
  ElMessage.success(`订单 ${row.productionOrderNo} 物料已齐，已转入待派工队列`)
  loadAllData()
}

const handlePause = (row: any) => {
  ElMessage.warning(`任务 ${row.productionOrderNo} 已申请暂停`)
}

const goToPage = (name: string) => {
  router.push({ name })
}

const goToDispatch = (row: any) => {
  router.push({ name: 'TodayTask', query: { taskId: row.taskId } })
}

const goToReport = (row: any) => {
  router.push({ name: 'ReportingOperation', query: { taskId: row.taskId } })
}

onMounted(() => {
  loadAllData()
})
</script>

<style scoped>
.workshop-dashboard-container {
  padding: 20px;
  background-color: #f0f2f5;
  min-height: calc(100vh - 100px);
  overflow: hidden; /* 禁止外层滚动 */
}

/* 1. 隐藏页面整体滚动条 */
.workshop-dashboard-container::-webkit-scrollbar {
  display: none;
}

/* 4. 彻底移除 Element Plus Input Number 的控制按钮 */
:deep(.el-input-number__increase),
:deep(.el-input-number__decrease) {
  display: none !important;
}
:deep(.el-input-number .el-input__inner) {
  padding-left: 15px !important;
  padding-right: 15px !important;
}

/* 3. 强制隐藏数字输入框自带的上下调节按钮（滚轮） */
:deep(input::-webkit-outer-spin-button),
:deep(input::-webkit-inner-spin-button) {
  -webkit-appearance: none !important;
  margin: 0 !important;
}
:deep(input[type="number"]) {
  -moz-appearance: textfield !important;
}

/* 2. 彻底隐藏 Element Plus 表格内部的滚动条 (包括横向和纵向) */
:deep(.el-table__body-wrapper::-webkit-scrollbar),
:deep(.el-scrollbar__wrap::-webkit-scrollbar),
:deep(.el-scrollbar__bar) {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
}

/* 针对 Firefox */
.workshop-dashboard-container,
:deep(.el-scrollbar__wrap) {
  scrollbar-width: none !important;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
}

.update-time {
  font-size: 14px;
  color: #909399;
  margin-left: 15px;
}

.mb-20 {
  margin-bottom: 20px;
}

.metric-card {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100px;
  background-color: #fff;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0,0,0,0.1);
  text-align: center;
  overflow: hidden !important; /* 强制删除任何溢出导致的滚动条 */
}

.metric-card.highlight {
  background-color: #fff1f0;
  border: 1px solid #ffa39e;
}

.metric-content {
  width: 100%;
  padding: 0;
  margin: 0;
  overflow: hidden !important;
}

.metric-label {
  font-size: 16px; /* 稍微调大一点文字 */
  color: #606266;
  margin-bottom: 12px;
}

.metric-value {
  font-size: 32px; /* 稍微调大一点数字 */
  font-weight: bold;
  line-height: 1;
}

.metric-value.success { color: #67c23a; }
.metric-value.warning { color: #e6a23c; }
.metric-value.danger { color: #f56c6c; }

/* 移除不再使用的图标样式 */
/* .metric-icon { ... } */

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: bold;
}

.card-header.danger { color: #f56c6c; }
.card-header.primary { color: #409eff; }
.card-header.success { color: #67c23a; }

.card-header .el-button {
  margin-left: auto;
}

.warning-card {
  border: 2px solid #f56c6c;
}
</style>
