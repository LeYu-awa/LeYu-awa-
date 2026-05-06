<template>
  <div class="production-plan-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>生产排程计划</span>
          <div class="header-actions">
            <el-button type="primary" @click="handleSave">
              <el-icon><Check /></el-icon> 保存排程
            </el-button>
          </div>
        </div>
      </template>

      <!-- 上半部分：生产订单信息 -->
      <div class="section-container">
        <div class="section-title">生产订单信息</div>
        <el-alert
          title="根据客户工艺编码自动引入相关信息，若没有需手动填入"
          type="info"
          show-icon
          :closable="false"
          style="margin-bottom: 20px;"
        />
        
        <el-form :model="orderForm" label-width="120px" class="order-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="生产订单号">
                <el-input v-model="orderForm.productionOrderNo" placeholder="自动生成 PN+年+月+序号" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="客户名称">
                <el-input v-model="orderForm.customerName" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="采购单号">
                <el-input v-model="orderForm.purchaseOrderNo" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="客户物料号">
                <el-input v-model="orderForm.customerMaterialNo" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="产品名称">
                <el-input v-model="orderForm.productName" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="产品规格">
                <el-input v-model="orderForm.productSpec" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="品质要求">
                <el-input v-model="orderForm.qualityRequirement" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="订单数量">
                <el-input-number v-model="orderForm.orderQuantity" :min="1" style="width: 100%" @change="calculatePlanInput" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="单价">
                <el-input v-model="orderForm.price" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="交期">
                <el-date-picker v-model="orderForm.deliveryDate" type="date" placeholder="选择日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="工艺编码">
                <div class="input-with-button">
                  <el-input v-model="orderForm.processCode" placeholder="请选择" readonly />
                  <el-button type="primary" plain @click="handleSelectProcess">选取</el-button>
                </div>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="良率(%)">
                <el-input-number v-model="orderForm.yieldRate" :min="0" :max="100" style="width: 100%" @change="calculatePlanInput" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划投入数">
                <el-input v-model="orderForm.planInputQuantity" readonly placeholder="自动计算" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划数量">
                <el-input-number v-model="orderForm.planQuantity" :min="0" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="已排/待排">
                <div style="display: flex; gap: 10px;">
                  <el-input v-model="orderForm.scheduledQuantity" placeholder="已排" readonly />
                  <el-input v-model="orderForm.pendingQuantity" placeholder="待排" readonly />
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-divider />

      <!-- 下半部分：生产排程计划表格 -->
      <div class="section-container">
        <div class="section-title">
          <span>生产排程计划</span>
          <div class="plan-actions">
            <el-select v-model="currentOrderNo" placeholder="切换生产订单" style="width: 200px" @change="handleOrderChange">
              <el-option label="PN26030001" value="PN26030001" />
              <el-option label="PN26030002" value="PN26030002" />
            </el-select>
          </div>
        </div>

        <el-table
          :data="planTableData"
          border
          style="width: 100%"
          height="500"
          :span-method="objectSpanMethod"
          show-summary
          :summary-method="getSummaries"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionOrderNo" label="生产订单号" width="120" fixed />
          <el-table-column prop="processName" label="工序" width="120" fixed>
             <template #default="scope">
                <div class="process-cell">
                   <span>{{ scope.row.processName }}</span>
                   <el-button 
                      v-if="scope.row.isFirstInProcess"
                      type="primary" 
                      link 
                      size="small" 
                      @click="handleAddMachineToProcess(scope.row)"
                   >
                     <el-icon><Plus /></el-icon> 加机台
                   </el-button>
                </div>
             </template>
          </el-table-column>
          <el-table-column label="机台" width="150" fixed>
            <template #default="scope">
              <div class="machine-cell">
                <span>{{ scope.row.machineName }}</span>
                <el-button 
                   v-if="scope.row.isFirstInMachine"
                   type="danger" 
                   link 
                   size="small"
                   @click="handleRemoveMachine(scope.row)"
                >
                  <el-icon><Minus /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="shift" label="班次" width="80" fixed />
          
          <!-- 动态日期列：展示未来15天 -->
          <el-table-column 
            v-for="(date, index) in dateColumns" 
            :key="index" 
            :label="date" 
            width="120"
          >
            <template #default="scope">
              <div class="schedule-cell">
                <el-input 
                  v-model="scope.row.schedule[date].quantity" 
                  size="small" 
                  placeholder="数量"
                  @change="(val) => handleQuantityChange(scope.row, date, val)"
                />
                <div v-if="scope.row.schedule[date].quantity" class="status-tag-container">
                  <el-tag :type="getStatusType(scope.row.schedule[date].status)" size="small">
                    {{ scope.row.schedule[date].status || '待派工' }}
                  </el-tag>
                </div>
                <el-button 
                  v-if="scope.row.schedule[date].quantity"
                  type="primary" 
                  link 
                  size="small" 
                  @click="handleMaterialConfirm(scope.row, date)"
                >
                  物料确认
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.schedule-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 4px 0;
}
.status-tag-container {
  margin: 2px 0;
}
</style>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { Check, Plus, Minus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { TableColumnCtx } from 'element-plus'

// 订单信息表单
const orderForm = reactive({
  productionOrderNo: 'PN26030001',
  customerName: '某客户',
  purchaseOrderNo: 'PO20250101',
  customerMaterialNo: '01.01.025.121',
  productName: 'BF33单抛片',
  productSpec: '85*85*0.17',
  qualityRequirement: '85*85*0.4005±0.008mm 单面磨砂...',
  orderQuantity: 2000,
  price: '¥18',
  deliveryDate: '2025-01-31',
  processCode: 'GY001',
  yieldRate: 85,
  planInputQuantity: 2353,
  planQuantity: 2000,
  scheduledQuantity: 0,
  pendingQuantity: 2000
})

const currentOrderNo = ref('PN26030001')

// 自动计算计划投入数
const calculatePlanInput = () => {
  if (orderForm.orderQuantity && orderForm.yieldRate) {
    orderForm.planInputQuantity = Math.ceil(orderForm.orderQuantity / (orderForm.yieldRate / 100))
  }
}

const handleSelectProcess = () => {
  ElMessage.info('功能开发中：打开工艺编码选择弹窗')
}

// 生成日期列（从3月1日开始往后15天）
const dateColumns = computed(() => {
  const dates = []
  const startDate = new Date('2026-03-01')
  for (let i = 0; i < 15; i++) {
    const d = new Date(startDate)
    d.setDate(startDate.getDate() + i)
    dates.push(`${d.getMonth() + 1}月${d.getDate()}日`)
  }
  return dates
})

// 模拟排程数据结构
interface PlanRow {
  id: string
  productionOrderNo: string
  processName: string
  machineName: string
  shift: string
  schedule: Record<string, string>
  isFirstInOrder: boolean
  orderRowSpan: number
  isFirstInProcess: boolean
  processRowSpan: number
  isFirstInMachine: boolean // 用于显示增加/删除按钮
  machineRowSpan: number // 用于合并单元格
  isLastMachine: boolean // 是否是该工序下的最后一个机台（防止删空）
}

// 计算合并单元格的 rowSpan
const calculateSpans = (data: PlanRow[]) => {
  // 重置
  data.forEach(row => {
    row.isFirstInOrder = false
    row.orderRowSpan = 0
    row.isFirstInProcess = false
    row.processRowSpan = 0
  })

  // 计算 Order Span
  // let orderStartIndex = 0 // 预留：后续多订单合并时用于标记起始索引
  if (data.length > 0) {
    data[0].isFirstInOrder = true
    if (data[0]) {
      data[0].orderRowSpan = data.length
    }
  }

  // 计算 Process Span
  // 遍历数据，找到每个工序的起始行和行数
  let processStartIndex = 0
  let currentProcess = ''
  if (data.length > 0) {
    currentProcess = data[0].processName
  }

  for (let i = 0; i < data.length; i++) {
    if (data[i].processName !== currentProcess) {
      // 结束上一个工序
      data[processStartIndex].isFirstInProcess = true
      data[processStartIndex].processRowSpan = i - processStartIndex
      
      // 开始新工序
      currentProcess = data[i].processName
      processStartIndex = i
    }
  }
  // 处理最后一个工序
  if (data.length > 0) {
    data[processStartIndex].isFirstInProcess = true
    data[processStartIndex].processRowSpan = data.length - processStartIndex
  }
  
  // 计算 Machine Span (每3行一个机台)
  for (let i = 0; i < data.length; i += 3) {
      data[i].isFirstInMachine = true
      data[i].machineRowSpan = 3
  }
}

// 初始数据生成函数
const generateInitialData = (orderNo: string): PlanRow[] => {
  const rows: PlanRow[] = []
  const shifts = ['白班', '中班', '夜班']
  
  // 初始化日期列的数据结构
  const emptySchedule: Record<string, { quantity: string; status: string }> = {}
  dateColumns.value.forEach(date => {
    emptySchedule[date] = { quantity: '', status: '' }
  })
  
  if (orderNo === 'PN26030001') {
    // 研磨组
    const grindingMachines = ['1#', '2#']
    grindingMachines.forEach(mach => {
        shifts.forEach((shift, shiftIndex) => {
            rows.push({
                id: `${orderNo}-研磨组-${mach}-${shift}`,
                productionOrderNo: orderNo,
                processName: '研磨组',
                machineName: mach,
                shift: shift,
                schedule: JSON.parse(JSON.stringify(emptySchedule)),
                isFirstInOrder: false,
                orderRowSpan: 0,
                isFirstInProcess: false,
                processRowSpan: 0,
                isFirstInMachine: shiftIndex === 0,
                machineRowSpan: 3,
                isLastMachine: false
            })
        })
    })

    // 抛光组
    const polishingMachines = ['1#-3#', '4#-6#']
    polishingMachines.forEach(mach => {
        shifts.forEach((shift, shiftIndex) => {
            rows.push({
                id: `${orderNo}-抛光组-${mach}-${shift}`,
                productionOrderNo: orderNo,
                processName: '抛光组',
                machineName: mach,
                shift: shift,
                schedule: JSON.parse(JSON.stringify(emptySchedule)),
                isFirstInOrder: false,
                orderRowSpan: 0,
                isFirstInProcess: false,
                processRowSpan: 0,
                isFirstInMachine: shiftIndex === 0,
                machineRowSpan: 3,
                isLastMachine: false
            })
        })
    })
  } else {
    // 默认空数据或另一组数据
     const machs = ['1#']
     shifts.forEach((shift, shiftIndex) => {
        rows.push({
            id: `${orderNo}-默认工序-${machs[0]}-${shift}`,
            productionOrderNo: orderNo,
            processName: '默认工序',
            machineName: machs[0],
            shift: shift,
            schedule: JSON.parse(JSON.stringify(emptySchedule)),
            isFirstInOrder: false,
            orderRowSpan: 0,
            isFirstInProcess: false,
            processRowSpan: 0,
            isFirstInMachine: shiftIndex === 0,
            machineRowSpan: 3,
            isLastMachine: false
        })
     })
  }
  
  calculateSpans(rows)
  return rows
}

const planTableData = ref<PlanRow[]>(generateInitialData('PN26030001'))

const getStatusType = (status: string) => {
  switch (status) {
    case '待料': return 'danger'
    case '待派工': return 'warning'
    case '进行中': return ''
    case '部分完成': return 'info'
    case '已完成': return 'success'
    default: return 'warning'
  }
}

const handleQuantityChange = (row: PlanRow, date: string, val: string) => {
  if (val && !row.schedule[date].status) {
    row.schedule[date].status = '待派工'
  }
}

const handleMaterialConfirm = (row: PlanRow, date: string) => {
  // 模拟物料确认逻辑
  const hasMaterial = Math.random() > 0.3 // 模拟70%几率有物料
  if (hasMaterial) {
    row.schedule[date].status = '待派工'
    ElMessage.success(`${date} 物料已到齐 -> 待派工`)
  } else {
    row.schedule[date].status = '待料'
    ElMessage.warning(`${date} 物料未到 -> 待料`)
  }
}

// 合并单元格方法
const objectSpanMethod = ({ row, column, rowIndex, columnIndex }: any) => {
  if (columnIndex === 0) { // 生产订单号
    if (row.isFirstInOrder) {
      return { rowspan: row.orderRowSpan, colspan: 1 }
    } else {
      return { rowspan: 0, colspan: 0 }
    }
  }
  if (columnIndex === 1) { // 工序
    if (row.isFirstInProcess) {
      return { rowspan: row.processRowSpan, colspan: 1 }
    } else {
      return { rowspan: 0, colspan: 0 }
    }
  }
  if (columnIndex === 2) { // 机台
     if (row.isFirstInMachine) {
        return { rowspan: 3, colspan: 1 }
     } else {
        return { rowspan: 0, colspan: 0 }
     }
  }
}

const handleOrderChange = (val: string) => {
  orderForm.productionOrderNo = val
  planTableData.value = generateInitialData(val)
  ElMessage.success(`已切换至订单 ${val}`)
}

const handleAddMachineToProcess = (row: PlanRow) => {
  // 新增机台到指定工序
  const newMachineName = `新增机台${Date.now().toString().slice(-4)}`
  const shifts = ['白班', '中班', '夜班']
  
  // 找到当前工序的最后一行索引
  let insertIndex = -1
  for (let i = planTableData.value.length - 1; i >= 0; i--) {
    if (planTableData.value[i].processName === row.processName) {
      insertIndex = i + 1
      break
    }
  }
  
  if (insertIndex === -1) return // Should not happen

  const newRows: PlanRow[] = shifts.map((shift, index) => ({
    id: `${row.productionOrderNo}-${row.processName}-${newMachineName}-${shift}`,
    productionOrderNo: row.productionOrderNo,
    processName: row.processName,
    machineName: newMachineName,
    shift: shift,
    schedule: {},
    isFirstInOrder: false,
    orderRowSpan: 0,
    isFirstInProcess: false,
    processRowSpan: 0,
    isFirstInMachine: index === 0,
    machineRowSpan: 3,
    isLastMachine: false
  }))

  planTableData.value.splice(insertIndex, 0, ...newRows)
  calculateSpans(planTableData.value)
}

const handleRemoveMachine = (row: PlanRow) => {
  // 删除当前机台的3行
  const index = planTableData.value.findIndex(r => r.id === row.id)
  if (index > -1) {
    planTableData.value.splice(index, 3)
    calculateSpans(planTableData.value)
  }
}

// 底部总和行计算
const getSummaries = (param: { columns: TableColumnCtx<PlanRow>[]; data: PlanRow[] }) => {
  const { columns, data } = param
  const sums: string[] = []
  
  columns.forEach((column, index) => {
    // 前4列不计算 (生产订单号, 工序, 机台, 班次)
    if (index === 0) {
      sums[index] = '总和'
      return
    }
    if (index < 4) {
      sums[index] = ''
      return
    }
    
    // 计算日期列的总和
    // column.label 是日期字符串，对应 schedule 中的 key
    const dateKey = column.label
    const values = data.map(item => Number(item.schedule[dateKey]?.quantity || 0))
    
    if (!values.every(value => Number.isNaN(value))) {
      const sum = values.reduce((prev, curr) => {
        const value = Number(curr)
        if (!Number.isNaN(value)) {
          return prev + value
        } else {
          return prev
        }
      }, 0)
      sums[index] = sum.toString()
    } else {
      sums[index] = ''
    }
  })

  return sums
}

const handleSave = () => {
  console.log('保存排程:', planTableData.value)
  ElMessage.success('排程已保存')
}
</script>

<style scoped>
.production-plan-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 20px;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.input-with-button {
  display: flex;
  gap: 10px;
}
.machine-cell {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 5px;
}
:deep(.el-divider--horizontal) {
  margin: 30px 0;
}
</style>
