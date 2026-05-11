<template>
  <div class="production-execution-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">报工操作</div>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="handleScan">
            <el-icon><FullScreen /></el-icon> 扫码报工
          </el-button>
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <!-- 上半区：今日进行中任务 -->
      <div class="section-container">
        <el-tabs v-model="activeExecutionTab">
          <el-tab-pane label="进行中任务" name="ongoing">
            <el-table 
              :data="ongoingTasks" 
              border 
              stripe
              style="width: 100%"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
            >
              <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
              <el-table-column prop="processName" label="工序" width="120" />
              <el-table-column prop="machineName" label="机台" width="120" />
              <el-table-column prop="productName" label="产品名称" min-width="150" show-overflow-tooltip />
              <el-table-column prop="planQuantity" label="计划数量" width="100" />
              <el-table-column prop="completedQuantity" label="已报工" width="100" />
              <el-table-column prop="remainingQuantity" label="剩余" width="100" />
              <el-table-column label="操作" width="180" fixed="right">
                <template #default="scope">
                  <el-button type="primary" link @click="openReportDialog(scope.row)">报工</el-button>
                  <el-button type="warning" link @click="handlePause(scope.row)">暂停</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
          
          <el-tab-pane label="今日报工历史" name="history">
            <el-table 
              :data="reportHistory" 
              border 
              stripe
              style="width: 100%"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
              empty-text="今日暂无报工记录"
            >
              <el-table-column prop="reportTime" label="报工时间" width="160" />
              <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
              <el-table-column prop="processName" label="工序" width="100" />
              <el-table-column prop="machineName" label="机台" width="100" />
              <el-table-column prop="currentCompleted" label="本次报工数" width="100" />
              <el-table-column prop="status" label="状态" width="100">
                <template #default="scope">
                  <el-tag :type="scope.row.status === 'done' ? 'success' : 'info'">
                    {{ scope.row.status === 'done' ? '全部完成' : '部分完成' }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="nextPlanDate" label="剩余任务计划日" width="130" />
            </el-table>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-card>

    <!-- 报工弹窗 -->
    <el-dialog v-model="reportDialogVisible" title="生产报工" width="500px" destroy-on-close>
      <el-form :model="reportForm" label-width="120px">
        <el-form-item label="生产单号">
          <el-input v-model="reportForm.productionOrderNo" readonly />
        </el-form-item>
        <el-form-item label="工序">
          <el-input v-model="reportForm.processName" readonly />
        </el-form-item>
        <el-form-item label="剩余待办数量">
          <el-input v-model="reportForm.remainingQuantity" readonly />
        </el-form-item>
        <el-form-item label="本次完成数量">
          <el-input-number v-model="reportForm.currentCompleted" :min="1" style="width: 100%" />
        </el-form-item>
        
        <div v-if="reportForm.currentCompleted < reportForm.remainingQuantity">
          <el-divider content-position="left">差异处理</el-divider>
          <el-form-item label="剩余任务计划日">
            <el-radio-group v-model="reportForm.dateOption">
              <el-radio label="today">今天</el-radio>
              <el-radio label="tomorrow">明天</el-radio>
              <el-radio label="custom">自定义</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item v-if="reportForm.dateOption === 'custom'" label="选择日期">
            <el-date-picker v-model="reportForm.customDate" type="date" value-format="YYYY-MM-DD" style="width: 100%" />
          </el-form-item>
          <div class="warning-box">
            <el-alert
              title="报工数量小于剩余数量，系统将自动更新/生成剩余任务。"
              type="warning"
              :closable="false"
              show-icon
            />
          </div>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="reportDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitReport">确认报工</el-button>
      </template>
    </el-dialog>

    <!-- 暂停弹窗 -->
    <el-dialog v-model="pauseDialogVisible" title="任务暂停" width="400px">
      <el-form :model="pauseForm" label-width="100px">
        <el-form-item label="暂停原因">
          <el-select v-model="pauseForm.reason" placeholder="请选择暂停原因" style="width: 100%">
            <el-option label="缺料" value="缺料" />
            <el-option label="设备故障" value="设备故障" />
            <el-option label="前工序未完" value="前工序未完" />
            <el-option label="其他" value="其他" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="pauseForm.remark" type="textarea" placeholder="请输入备注信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pauseDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmPause">确认暂停</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { FullScreen } from '@element-plus/icons-vue'
import { processTaskList } from '@/api/processTask'
import { productionOrderList } from '@/api/production'

interface Task {
  taskId: number
  productionOrderNo: string
  processName: string
  machineName: string
  productName: string
  planQuantity: number
  completedQuantity: number
  remainingQuantity: number
  status: string
}

const ongoingTasks = ref<Task[]>([])
const reportHistory = ref<any[]>([])
const activeExecutionTab = ref('ongoing')

async function loadData() {
  try {
    const [tasksRes, ordersRes] = await Promise.all([
      processTaskList({ status: 'in_progress' }),
      productionOrderList()
    ])
    
    if (tasksRes.code === 200 && ordersRes.code === 200) {
      const orderMap = new Map()
      ordersRes.data.forEach((order: any) => {
        orderMap.set(order.production_no, order)
      })

      ongoingTasks.value = tasksRes.data.map((task: any) => {
        const order = orderMap.get(task.production_order_no)
        const planQty = task.plan_quantity || 0
        const completedQty = order?.completed_quantity || 0
        return {
          taskId: task.task_id,
          productionOrderNo: task.production_order_no,
          processName: task.step_name,
          machineName: task.machine_name || '未指定',
          productName: order?.product_name || '',
          planQuantity: planQty,
          completedQuantity: completedQty,
          remainingQuantity: Math.max(planQty - completedQty, 0),
          status: task.dispatch_status
        }
      })
    }
  } catch (error) {
    // 模拟数据用于演示
    ongoingTasks.value = [
      {
        taskId: 1,
        productionOrderNo: 'PN26030001',
        processName: '研磨1',
        machineName: 'M001',
        productName: 'BF33单抛片',
        planQuantity: 1000,
        completedQuantity: 400,
        remainingQuantity: 600,
        status: 'in_progress'
      }
    ]
  }
}

const handleScan = () => {
  ElMessage.info('正在调起扫码枪/摄像头...')
}

// 报工相关
const reportDialogVisible = ref(false)
const reportForm = reactive({
  productionOrderNo: '',
  processName: '',
  remainingQuantity: 0,
  currentCompleted: 0,
  taskId: 0,
  dateOption: 'today',
  customDate: ''
})

const openReportDialog = (row: Task) => {
  reportForm.taskId = row.taskId
  reportForm.productionOrderNo = row.productionOrderNo
  reportForm.processName = row.processName
  reportForm.remainingQuantity = row.remainingQuantity
  reportForm.currentCompleted = row.remainingQuantity
  reportForm.dateOption = 'today'
  reportForm.customDate = ''
  reportDialogVisible.value = true
}

const submitReport = () => {
  const task = ongoingTasks.value.find(t => t.taskId === reportForm.taskId)
  if (!task) return

  const completed = reportForm.currentCompleted
  const remaining = reportForm.remainingQuantity
  
  // 计算计划日期
  let planDate = ''
  if (completed < remaining) {
    if (reportForm.dateOption === 'today') {
      planDate = new Date().toISOString().split('T')[0] || ''
    } else if (reportForm.dateOption === 'tomorrow') {
      const tomorrow = new Date()
      tomorrow.setDate(tomorrow.getDate() + 1)
      planDate = tomorrow.toISOString().split('T')[0] || ''
    } else {
      planDate = reportForm.customDate || new Date().toISOString().split('T')[0] || ''
    }
  }

  if (completed > remaining) {
    ElMessageBox.confirm('报工数量大于剩余数量，是否确认？', '校验提示', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      processReport(task, completed, remaining, planDate)
    }).catch(() => {})
  } else {
    processReport(task, completed, remaining, planDate)
  }
}

const processReport = (task: Task, completed: number, remaining: number, planDate: string) => {
  let status = 'done'
  if (completed < remaining) {
    status = 'partial'
    // 1000 -> 400 -> 更新或生成剩余任务
    const leftover = remaining - completed
    
    // 查找是否已经存在该订单、该工序、该机台的“待派工”剩余任务
    const existingLeftoverTask = ongoingTasks.value.find(t => 
      t.productionOrderNo === task.productionOrderNo && 
      t.processName === task.processName && 
      t.machineName === task.machineName &&
      t.status === 'pending'
    )

    if (existingLeftoverTask) {
      // 如果已存在，则直接累加剩余数量
      existingLeftoverTask.remainingQuantity += leftover
    } else {
      // 如果不存在，则创建新记录
      ongoingTasks.value.push({
        taskId: Date.now(),
        productionOrderNo: task.productionOrderNo,
        processName: task.processName,
        machineName: task.machineName,
        productName: task.productName,
        planQuantity: task.planQuantity,
        completedQuantity: 0,
        remainingQuantity: leftover,
        status: 'pending'
      })
    }

    ElMessage.success({      dangerouslyUseHTMLString: true,
      message: `✅ <b>报工完成</b><br/>本次完成 ${completed}，剩余 ${leftover} 已更新至待派工任务中（计划日：${planDate}）。<br/><a href="javascript:void(0)" style="color: #409eff; text-decoration: underline;">立即查看</a>`,
      duration: 5000
    })
  } else {
    ElMessage.success(`✅ 报工完成！任务已全部结束。`)
  }
  
  // 记录历史
  reportHistory.value.unshift({
    reportTime: new Date().toLocaleString(),
    productionOrderNo: task.productionOrderNo,
    processName: task.processName,
    machineName: task.machineName,
    currentCompleted: completed,
    status: status,
    nextPlanDate: planDate || '-'
  })

  // 更新原任务状态
  task.status = status
  task.completedQuantity += completed
  
  // 模拟刷新列表
  ongoingTasks.value = ongoingTasks.value.filter(t => t.status !== 'done' && t.status !== 'partial')
  reportDialogVisible.value = false
}

// 暂停相关
const pauseDialogVisible = ref(false)
const pauseForm = reactive({
  taskId: 0,
  reason: '缺料',
  remark: ''
})

const handlePause = (row: Task) => {
  pauseForm.taskId = row.taskId
  pauseForm.reason = '缺料'
  pauseForm.remark = ''
  pauseDialogVisible.value = true
}

const confirmPause = () => {
  ElMessage.warning(`任务已暂停，原因：${pauseForm.reason}`)
  pauseDialogVisible.value = false
  loadData()
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.production-execution-container {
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
.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 15px;
  padding-left: 12px;
  border-left: 4px solid #50799E;
  letter-spacing: 0.3px;
}
.mb-20 {
  margin-bottom: 20px;
}
.warning-box {
  margin-top: 10px;
}
</style>
