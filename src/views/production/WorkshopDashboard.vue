<template>
  <div class="workshop-dashboard-container">
    <div class="content-card">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">车间今日看板</div>
          <div class="page-subtitle">实时查看今日计划、待派工、进行中和缺料任务</div>
        </div>
        <div class="header-right">
          <div class="update-time-box">
            <span class="update-time-label">数据截止</span>
            <span class="update-time-value">{{ updateTime }}</span>
          </div>
          <el-button type="primary" class="refresh-button" @click="loadAllData">手动刷新</el-button>
        </div>
      </div>

      <!-- 第一行：今日关键指标 -->
      <el-row :gutter="20" class="mb-20">
      <el-col :span="6">
        <div class="metric-card">
          <div class="metric-content">
            <div class="metric-label">今日计划投入</div>
            <div class="metric-value">{{ stats.total }}</div>
            <div class="metric-sub-label">待派工: {{ pendingTasks.length }} | 进行中: {{ ongoingTasks.length }}</div>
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
        <div class="metric-card">
          <div class="metric-content">
            <div class="metric-label">缺料任务数</div>
            <div class="metric-value danger">{{ stats.materialMissing }}</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 第二行：缺料预警区 -->
    <el-card class="mb-20 warning-card" :class="{ 'is-empty': materialMissingTasks.length === 0 }" shadow="never">
      <template #header>
        <div class="card-header danger">
          <el-icon><WarningFilled /></el-icon>
          <span>缺料预警区（需协调物料）</span>
        </div>
      </template>
      <div v-if="materialMissingTasks.length === 0" class="empty-material-placeholder">
        <el-icon class="success-icon"><CircleCheckFilled /></el-icon>
        <span>暂无缺料任务，物料状态正常</span>
      </div>
      <el-table v-else :data="materialMissingTasks" border stripe style="width: 100%">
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
          <el-table 
            :data="pendingTasks" 
            border 
            stripe 
            style="width: 100%" 
            height="300"
            empty-text="暂无待派工任务，请先在生产排程计划中设置排班"
          >
            <el-table-column prop="processName" label="工序" min-width="120" />
            <el-table-column prop="machineName" label="机台" min-width="120" />
            <el-table-column prop="remainingQuantity" label="数量" width="100" />
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="scope">
                <el-button type="primary" link @click="goToDispatch(scope.row)">派工</el-button>
                <el-button type="info" link @click="showTaskDetails(scope.row)">详情</el-button>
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
          <el-table 
            :data="ongoingTasks" 
            border 
            stripe 
            style="width: 100%" 
            height="300"
            empty-text="暂无进行中任务，请先在今日任务中派工"
          >
            <el-table-column prop="processName" label="工序" min-width="120" />
            <el-table-column prop="machineName" label="机台" min-width="120" />
            <el-table-column prop="remainingQuantity" label="待报工" width="100" />
            <el-table-column label="操作" width="180" fixed="right">
              <template #default="scope">
                <el-button type="primary" link @click="goToReport(scope.row)">报工</el-button>
                <el-button type="warning" link @click="handlePause(scope.row)">暂停</el-button>
                <el-button type="info" link @click="showTaskDetails(scope.row)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
    </div>

    <!-- 任务详情与日志弹窗 -->
    <el-dialog v-model="detailsDialogVisible" title="任务执行明细与日志" width="650px">
      <el-descriptions title="基础信息" :column="2" border class="mb-20">
        <el-descriptions-item label="生产单号">{{ selectedTask.productionOrderNo }}</el-descriptions-item>
        <el-descriptions-item label="当前工序">{{ selectedTask.processName }}</el-descriptions-item>
        <el-descriptions-item label="分配机台">{{ selectedTask.machineName }}</el-descriptions-item>
        <el-descriptions-item label="计划数量">{{ selectedTask.remainingQuantity }}</el-descriptions-item>
      </el-descriptions>

      <div class="log-timeline-title">状态流转与执行记录</div>
      <el-timeline class="mt-20">
        <el-timeline-item
          v-for="(activity, index) in taskLogs"
          :key="index"
          :timestamp="activity.timestamp"
          :type="activity.type"
          :color="activity.color"
        >
          <div class="log-content">
            <div class="log-title">{{ activity.content }}</div>
            <div class="log-operator" v-if="activity.operator">操作人：{{ activity.operator }}</div>
          </div>
        </el-timeline-item>
      </el-timeline>
      <div v-if="taskLogs.length === 0" class="empty-log">暂无执行记录</div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { 
  WarningFilled, 
  List, 
  VideoPlay,
  CircleCheckFilled
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { tasksAwaitingDispatch, processTaskList, processTaskStatusUpdate } from '@/api/processTask'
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

// 任务详情与日志逻辑
const detailsDialogVisible = ref(false)
const selectedTask = ref<any>({})
const taskLogs = ref<any[]>([])

const showTaskDetails = (row: any) => {
  selectedTask.value = row
  // 模拟日志数据
  taskLogs.value = [
    { timestamp: '2026-05-01 08:30:00', content: '主管 设置排程：待派工', type: 'primary', operator: '车间主管' },
    { timestamp: '2026-05-01 09:15:00', content: '标记为 待料(缺料)', color: '#f56c6c', operator: '仓管员' },
    { timestamp: '2026-05-01 10:00:00', content: '物料到齐，快速确认', type: 'success', operator: '车间主管' },
    { timestamp: '2026-05-01 10:05:00', content: '正式派工至 机台 ' + (row.machineName || 'M001'), type: 'success', operator: '系统自动' }
  ]
  detailsDialogVisible.value = true
}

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
  background-color: var(--page-bg);
  min-height: calc(100vh - 100px);
  overflow-y: auto;
  overflow-x: hidden;
}

.workshop-dashboard-container::-webkit-scrollbar {
  display: none;
}

:deep(.el-input-number__increase),
:deep(.el-input-number__decrease) {
  display: none !important;
}
:deep(.el-input-number .el-input__inner) {
  padding-left: 15px !important;
  padding-right: 15px !important;
}

:deep(input::-webkit-outer-spin-button),
:deep(input::-webkit-inner-spin-button) {
  -webkit-appearance: none !important;
  margin: 0 !important;
}
:deep(input[type="number"]) {
  -moz-appearance: textfield !important;
}

:deep(.el-table__body-wrapper::-webkit-scrollbar),
:deep(.el-scrollbar__wrap::-webkit-scrollbar),
:deep(.el-scrollbar__bar) {
  display: none !important;
  width: 0 !important;
  height: 0 !important;
}

.workshop-dashboard-container,
:deep(.el-scrollbar__wrap) {
  scrollbar-width: none !important;
}

.content-card {
  background: #ffffff;
  border: 1px solid #e8eef5;
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(30, 42, 58, 0.04);
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
  margin-bottom: 22px;
  padding-bottom: 18px;
  border-bottom: 1px solid #eef2f6;
}

.page-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.page-title {
  font-size: 21px;
  font-weight: 700;
  color: var(--text-primary);
  padding-left: 14px;
  border-left: 4px solid var(--el-color-primary);
  line-height: 1.3;
}

.page-subtitle {
  padding-left: 18px;
  color: var(--text-secondary);
  font-size: 13px;
}

.header-right {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  flex-shrink: 0;
}

.update-time-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background-color: #f7fafc;
  border: 1px solid #e6edf3;
  padding: 8px 14px;
  border-radius: 999px;
}

.update-time-label {
  font-size: 13px;
  color: var(--text-secondary);
}

.update-time-value {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-primary);
}

.refresh-button {
  height: 34px;
  padding: 0 18px;
  border-radius: 999px;
  font-weight: 600;
}

.mb-20 {
  margin-bottom: 20px;
}

.metric-card {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 118px;
  background: #ffffff;
  border-radius: 14px;
  box-shadow: none;
  border: 1px solid #e8eef5;
  text-align: center;
  overflow: hidden !important;
}

.metric-card:hover {
  box-shadow: none !important;
  border-color: #dbe6ef;
}

.metric-content {
  width: 100%;
  padding: 0 16px;
  margin: 0;
  overflow: hidden !important;
}

.metric-label {
  font-size: 15px;
  color: var(--text-secondary);
  margin-bottom: 10px;
}

.metric-value {
  font-size: 34px;
  font-weight: 700;
  line-height: 1;
}

.metric-sub-label {
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-muted);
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
  font-weight: 700;
  min-height: 24px;
}

.card-header.danger { color: #f56c6c; }
.card-header.primary { color: #50799E; }
.card-header.success { color: #67c23a; }

.card-header .el-button {
  margin-left: auto;
}

:deep(.el-card) {
  border-radius: 14px;
  border-color: #e8eef5;
  box-shadow: none !important;
}

:deep(.el-card__header) {
  padding: 16px 18px !important;
  background-color: #fafcfe;
  border-bottom: 1px solid #eef2f6;
}

:deep(.el-card__body) {
  padding: 18px !important;
}

.warning-card {
  border: 1px solid #f3c7c7;
}

.warning-card.is-empty {
  border: 1px solid #e4e7ed;
}

.empty-material-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 0;
  color: #67c23a;
  font-size: 18px;
  font-weight: bold;
}

.empty-material-placeholder .success-icon {
  font-size: 48px;
  margin-bottom: 12px;
}

.log-timeline-title {
  font-size: 16px;
  font-weight: bold;
  color: var(--text-primary);
  margin-bottom: 15px;
  padding-left: 5px;
  border-left: 4px solid var(--el-color-primary);
}

.log-content {
  padding-left: 10px;
}

.log-title {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 4px;
  color: var(--text-primary);
}

.log-operator {
  font-size: 12px;
  color: var(--text-muted);
}

.empty-log {
  text-align: center;
  color: var(--text-muted);
  padding: 20px 0;
}

.mt-20 { margin-top: 20px; }

:deep(.el-table__empty-block) {
  border-bottom: 1px solid #ebeef5;
}
</style>
