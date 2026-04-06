<template>
  <div class="production-dispatch-container">
    <el-card class="mb-20">
      <div class="page-title-container">
        <div class="page-title">生产任务派工</div>
        <span class="header-tip">今日待派 / {{ currentDate }}</span>
      </div>
      <el-alert
        v-if="selectedCtx.orderNo"
        :title="`来自排程：订单 ${selectedCtx.orderNo} | 组 ${selectedCtx.processName || '—'} | 机台 ${selectedCtx.machine || '—'} | 班次 ${selectedCtx.shift || '—'} | 日期 ${selectedCtx.date || '—'}`"
        type="success"
        :closable="false"
        style="margin-bottom: 10px"
      />

      <!-- 区块一：生产任务明细 -->
      <div class="section-container mb-20">
        <el-table 
          :data="taskList" 
          border 
          style="width: 100%"
          :fit="true"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="status" label="状态" width="100">
            <template #default>
              <el-tag type="warning">延期待派</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
          <el-table-column prop="customerName" label="客户名称" min-width="160" />
          <el-table-column prop="contractNo" label="合同号" min-width="150" />
          <el-table-column prop="productName" label="产品名称" min-width="180" />
          <el-table-column prop="productSpec" label="产品规格" min-width="200" />
          <el-table-column prop="planQuantity" label="计划数量" min-width="120" />
        </el-table>
      </div>

      <!-- 区块二：生产工序待派工明细 -->
      <div class="section-container mb-20">
        <el-table 
          :data="processList" 
          border 
          style="width: 100%"
          height="400"
          :fit="true"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          @row-click="loadProcessParams"
        >
          <el-table-column prop="processName" label="工序" min-width="140" />
          <el-table-column prop="productionOrderNo" label="生产单号" min-width="150" />
          <el-table-column prop="productName" label="产品名称" min-width="150" />
          <el-table-column prop="productSpec" label="产品规格" min-width="180" />
          <el-table-column prop="morningShift" label="白班" min-width="150">
            <template #default="scope">
              <el-tag v-if="scope.row.morningShift === '已派工'" type="success">已派工</el-tag>
              <el-tag v-else type="warning">待派工1</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="middleShift" label="中班" min-width="150">
             <template #default="scope">
              <el-tag v-if="scope.row.middleShift === '已派工'" type="success">已派工</el-tag>
              <el-tag v-else type="warning">待派工</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="nightShift" label="晚班" min-width="250">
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
               <div class="page-title">工艺参数</div>
               <el-form label-width="100px">
                 <el-form-item label="操作人">
                   <el-input v-model="processDetail.operator" readonly />
                 </el-form-item>
                 <el-form-item label="派工单号">
                   <el-input v-model="processDetail.dispatchNo" />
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
           
           <!-- 右侧卡片：检验录入 -->
           <el-col :span="12">
             <el-card shadow="hover">
               <div class="page-title">检验录入</div>
               <el-form label-width="100px">
                 <el-form-item label="派工单号">
                   <div class="flex-row">
                     <el-input v-model="deviceInfo.dispatchNo" placeholder="手工录入单号" />
                     <el-button type="primary" plain class="ml-10">扫描派工单号</el-button>
                   </div>
                 </el-form-item>
                 <el-form-item label="加工设备">
                    <div class="flex-row">
                      <el-input v-model="deviceInfo.device" />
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
                 <el-form-item label="备注">
                   <el-input v-model="deviceInfo.remark" type="textarea" />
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
import { ref, reactive, onMounted } from 'vue'
import { workOrderOptions, dispatchReference, dispatchCreate } from '@/api/production'
import { ElMessage } from 'element-plus'
import { processList as fetchProcessList } from '@/api/process'
import { useRoute } from 'vue-router'

const currentDate = ref(new Date().toLocaleDateString())

// 生产任务明细数据
const taskList = ref<any[]>([])

// 工序待派工明细数据
const processList = ref<any[]>([])

const processDetail = reactive({
  operator: '', 
  dispatchNo: '',
  thickness: '',
  tolerance: ''
})

const deviceInfo = reactive({
  dispatchNo: '',
  device: '',
  inspector: '',
  qualified: '',
  unqualified: '',
  defective: '',
  remark: ''
})

const route = useRoute()
const selectedCtx = reactive({
  orderNo: String(route.query.orderNo || ''),
  processName: String(route.query.processName || ''),
  machine: String(route.query.machine || ''),
  shift: String(route.query.shift || ''),
  date: String(route.query.date || '')
})

onMounted(async () => {
  try {
    const optsRes = await workOrderOptions()
    if (optsRes.code === 200 && optsRes.data) {
      taskList.value = optsRes.data.map((item: any) => ({
        workOrderId: item.work_order_id,
        productionOrderNo: item.work_order_no, // 模拟映射
        customerName: '待关联客户',
        contractNo: '待关联合同',
        productName: item.process_name,
        productSpec: '待关联规格',
        planQuantity: item.planned_quantity
      }))

      if (selectedCtx.orderNo) {
        processList.value = [
          { processName: selectedCtx.processName || (taskList.value[0]?.productName || '待关联'), productionOrderNo: selectedCtx.orderNo, productName: '待关联', productSpec: '待关联', morningShift: selectedCtx.shift === '白班' ? '待派工1' : '', middleShift: selectedCtx.shift === '中班' ? '待派工' : '', nightAction: selectedCtx.shift === '夜班' ? 'report' : 'wait' }
        ]
      } else {
        if (taskList.value.length > 0) {
          processList.value = [
            { processName: taskList.value[0].productName, productionOrderNo: taskList.value[0].productionOrderNo, productName: '待关联', productSpec: '待关联', morningShift: '待派工1', middleShift: '待派工', nightAction: 'wait' }
          ]
        }
      }
    }
    
    const refRes = await dispatchReference()
    if (refRes.code === 200 && refRes.data) {
      processDetail.dispatchNo = refRes.data.dispatch_no
      currentDate.value = refRes.data.default_date
    }
    if (processList.value.length > 0) {
      await loadProcessParams(processList.value[0])
    }
  } catch (error) {
    console.error(error)
  }
})

const loadProcessParams = async (row: any) => {
  try {
    const res = await fetchProcessList({
      name: row.productName,
      product_type: ''
    })
    if (res.code === 200 && Array.isArray(res.data) && res.data.length > 0) {
      const p = res.data[0]
      processDetail.operator = ''
      processDetail.thickness = p.grinding_center_thickness || p.fine_polish_center_thickness || ''
      processDetail.tolerance = p.grinding_tolerance || p.fine_polish_tolerance || ''
    } else {
      processDetail.operator = ''
      processDetail.thickness = ''
      processDetail.tolerance = ''
    }
  } catch {
    processDetail.operator = ''
    processDetail.thickness = ''
    processDetail.tolerance = ''
  }
}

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
