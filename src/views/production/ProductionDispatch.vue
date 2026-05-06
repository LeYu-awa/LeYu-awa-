<template>
  <div class="production-dispatch-container">
    <el-card class="mb-20">
      <template #header>
        <div class="card-header">
          <span>今日可执行任务</span>
          <span class="header-tip">日期 / {{ currentDate }}</span>
        </div>
      </template>

      <!-- 筛选 Tab -->
      <div class="filter-tabs mb-20">
        <el-tabs v-model="activeTab" @tab-click="handleTabClick">
          <el-tab-pane label="待料" name="待料" />
          <el-tab-pane label="待派工" name="待派工" />
          <el-tab-pane label="进行中" name="进行中" />
          <el-tab-pane label="部分完成" name="部分完成" />
          <el-tab-pane label="已完成" name="已完成" />
        </el-tabs>
      </div>

      <!-- 区块一：生产任务明细 -->
      <div class="section-container mb-20">
        <div class="section-title">生产任务明细</div>
        <el-table 
          :data="filteredTaskList" 
          border 
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ scope.row.status }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
          <el-table-column prop="customerName" label="客户名称" width="150" />
          <el-table-column prop="productName" label="产品名称" width="150" />
          <el-table-column prop="productSpec" label="产品规格" width="150" />
          <el-table-column prop="planQuantity" label="计划数量" width="100" />
          <el-table-column prop="completedQuantity" label="已完成数量" width="100" />
          <el-table-column prop="remainingQuantity" label="剩余数量" width="100" />
          <el-table-column label="操作" width="200">
            <template #default="scope">
              <el-button type="primary" size="small" @click="handleDispatch(scope.row)">派工</el-button>
              <el-button type="warning" size="small" @click="handleToPendingMaterial(scope.row)">转为待料</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 派工弹窗 -->
      <el-dialog v-model="dispatchDialogVisible" title="生产派工" width="400px">
        <el-form :model="dispatchForm" label-width="100px">
          <el-form-item label="生产单号">
            <el-input v-model="dispatchForm.productionOrderNo" readonly />
          </el-form-item>
          <el-form-item label="可派数量">
            <el-input v-model="dispatchForm.remainingQuantity" readonly />
          </el-form-item>
          <el-form-item label="派工数量">
            <el-input-number v-model="dispatchForm.dispatchQuantity" :min="1" :max="dispatchForm.remainingQuantity" style="width: 100%" />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="dispatchDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmDispatch">确认派工</el-button>
        </template>
      </el-dialog>

      <!-- 区块二：生产工序待派工明细 -->
      <div class="section-container mb-20">
        <div class="section-title">生产工序待派工明细</div>
        <el-table 
          :data="processList" 
          border 
          style="width: 100%"
          height="400"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="processName" label="工序" width="150" />
          <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
          <el-table-column prop="productName" label="产品名称" width="150" />
          <el-table-column prop="productSpec" label="产品规格" width="150" />
          <el-table-column prop="morningShift" label="白班" width="150">
            <template #default="scope">
              <el-tag v-if="scope.row.morningShift === '已派工'" type="success">已派工</el-tag>
              <el-tag v-else type="warning">待派工1</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="middleShift" label="中班" width="150">
             <template #default="scope">
              <el-tag v-if="scope.row.middleShift === '已派工'" type="success">已派工</el-tag>
              <el-tag v-else type="warning">待派工</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="nightShift" label="晚班" width="250">
            <template #default="scope">
               <div v-if="scope.row.nightAction === 'print'">
                 <el-button type="primary" link size="small">打印生成加工任务单</el-button>
               </div>
               <div v-else-if="scope.row.nightAction === 'scan'">
                 <el-button type="primary" link size="small">生成扫描码</el-button>
               </div>
               <div v-else-if="scope.row.nightAction === 'report'">
                 <el-button type="primary" link size="small">录入</el-button>
                 <el-button type="primary" link size="small">查找</el-button>
                 <el-button type="primary" link size="small">报工</el-button>
               </div>
               <el-tag v-else type="warning">待派工2</el-tag>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 区块三 & 四：工序详情与设备信息 -->
      <div class="detail-section">
         <div class="detail-header">铜陵智芯半导体有限公司</div>
         <el-row :gutter="20">
           <!-- 左侧卡片：研磨工序详情 -->
           <el-col :span="12">
             <el-card shadow="hover">
               <template #header>
                 <div class="card-title">研磨工序详情</div>
               </template>
               <el-form label-width="100px">
                 <el-form-item label="操作人">
                   <el-input v-model="processDetail.operator" readonly />
                 </el-form-item>
                 <el-form-item label="派工单号">
                   <el-input v-model="processDetail.dispatchNo" readonly />
                 </el-form-item>
                 <el-form-item label="加工厚度">
                   <el-input v-model="processDetail.thickness" readonly>
                     <template #append>mm</template>
                   </el-input>
                 </el-form-item>
                 <el-form-item label="加工公差">
                   <el-input v-model="processDetail.tolerance" readonly>
                     <template #append>mm</template>
                   </el-input>
                 </el-form-item>
               </el-form>
             </el-card>
           </el-col>
           
           <!-- 右侧卡片：加工设备信息 -->
           <el-col :span="12">
             <el-card shadow="hover">
               <template #header>
                 <div class="card-title">加工设备信息</div>
               </template>
               <el-form label-width="100px">
                 <el-form-item label="加工设备">
                    <div class="flex-row">
                      <el-input v-model="deviceInfo.device" />
                      <el-button type="primary" plain class="ml-10">扫描派工单号</el-button>
                    </div>
                 </el-form-item>
                 <el-form-item label="检验员">
                   <el-input v-model="deviceInfo.inspector" />
                 </el-form-item>
                 <el-form-item label="检验结果">
                   <div class="flex-row gap-10">
                      <el-input v-model="deviceInfo.qualified" placeholder="合格数" />
                      <el-input v-model="deviceInfo.unqualified" placeholder="不合格数" />
                      <el-input v-model="deviceInfo.defective" placeholder="不良品" />
                   </div>
                 </el-form-item>
               </el-form>
             </el-card>
           </el-col>
         </el-row>
      </div>

    
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

const currentDate = ref(new Date().toLocaleDateString())
const activeTab = ref('待派工')

// 生产任务明细数据
const taskList = ref([
  {
    productionOrderNo: 'PN26030001',
    customerName: '某客户',
    contractNo: 'CON2025001',
    productName: 'BF33单抛片',
    productSpec: '85*85*0.17',
    planQuantity: 2000,
    completedQuantity: 400,
    remainingQuantity: 1600,
    status: '待派工'
  },
  {
    productionOrderNo: 'PN26030002',
    customerName: '某客户',
    contractNo: 'CON2025002',
    productName: 'BF33单抛片',
    productSpec: '85*85*0.17',
    planQuantity: 1000,
    completedQuantity: 0,
    remainingQuantity: 1000,
    status: '待料'
  }
])

const filteredTaskList = computed(() => {
  return taskList.value.filter(task => task.status === activeTab.value)
})

const getStatusType = (status: string) => {
  switch (status) {
    case '待料': return 'danger'
    case '待派工': return 'warning'
    case '进行中': return ''
    case '部分完成': return 'info'
    case '已完成': return 'success'
    default: return 'info'
  }
}

const handleTabClick = () => {
  // 切换 tab 逻辑
}

// 派工相关
const dispatchDialogVisible = ref(false)
const dispatchForm = reactive({
  productionOrderNo: '',
  remainingQuantity: 0,
  dispatchQuantity: 0
})

const handleDispatch = (row: any) => {
  if (row.status === '待料') {
    ElMessageBox.confirm('当前任务处于“待料”状态，是否先确认为“待派工”？', '提示', {
      confirmButtonText: '转待派工',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      row.status = '待派工'
      ElMessage.success('已转为待派工')
    }).catch(() => {})
    return
  }
  
  dispatchForm.productionOrderNo = row.productionOrderNo
  dispatchForm.remainingQuantity = row.remainingQuantity
  dispatchForm.dispatchQuantity = row.remainingQuantity
  dispatchDialogVisible.value = true
}

const confirmDispatch = () => {
  const task = taskList.value.find(t => t.productionOrderNo === dispatchForm.productionOrderNo)
  if (task) {
    task.status = '进行中'
    ElMessage.success(`订单 ${task.productionOrderNo} 已成功派工 ${dispatchForm.dispatchQuantity}`)
    dispatchDialogVisible.value = false
  }
}

const handleToPendingMaterial = (row: any) => {
  row.status = '待料'
  ElMessage.warning(`订单 ${row.productionOrderNo} 已挂起为“待料”`)
}

// 工序待派工明细数据
const processList = ref([
  // 研磨工序 1-9
  { processName: '研磨工序1', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序2', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序3', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'scan' },
  { processName: '研磨工序4', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'report' },
  { processName: '研磨工序5', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序6', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序7', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '研磨工序8', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '研磨工序9', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  // 抛光工序 1-5
  { processName: '抛光工序1', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '抛光工序2', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '抛光工序3', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' },
  { processName: '抛光工序4', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'wait' },
  { processName: '抛光工序5', productionOrderNo: 'PN26030001', productName: 'BF33单抛片', productSpec: '85*85*0.17', morningShift: '待派工1', middleShift: '已派工', nightAction: 'print' }
])

const processDetail = reactive({
  operator: '2025年12月19日', // 暂时按要求填日期，实际应为人名
  dispatchNo: '202512-0002',
  thickness: '0.165',
  tolerance: '±0.005'
})

const deviceInfo = reactive({
  device: '',
  inspector: '',
  qualified: '',
  unqualified: '',
  defective: ''
})

</script>

<style scoped>
.production-dispatch-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-tip {
  color: #909399;
  font-size: 14px;
}
.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 15px;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
}
.mb-20 {
  margin-bottom: 20px;
}
.ml-10 {
  margin-left: 10px;
}
.flex-row {
  display: flex;
  align-items: center;
  width: 100%;
}
.gap-10 {
  gap: 10px;
}
.detail-section {
  margin-top: 30px;
  border-top: 1px solid #ebeef5;
  padding-top: 20px;
}
.detail-header {
  text-align: center;
  font-size: 20px;
  font-weight: bold;
  margin-bottom: 20px;
}
.card-title {
  font-weight: bold;
}
.bottom-actions {
  margin-top: 20px;
  display: flex;
  gap: 15px;
  justify-content: center;
  border-top: 1px dashed #dcdfe6;
  padding-top: 20px;
}
</style>
