<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产报工</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="resetForm">重置</el-button>
        </div>
      </div>

      <!-- 扫码/查询区 -->
      <div class="scan-area mb-20">
        <el-input
          v-model="searchDispatchNo"
          placeholder="请使用扫码枪扫描或手动输入派工单号，回车查询"
          size="large"
          clearable
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon class="el-input__icon"><FullScreen /></el-icon>
          </template>
          <template #append>
            <el-button @click="handleSearch">查询</el-button>
          </template>
        </el-input>
      </div>

      <!-- 派工信息卡片 -->
      <el-collapse-transition>
        <div v-show="dispatchInfo" class="info-card mb-20">
          <div class="section-title">派工与排产信息</div>
          <el-descriptions :model-value="['1']">
            <el-descriptions-item title="派工单号" name="1">
              <el-descriptions border :column="3">
                <el-descriptions-item label="派工单号">{{ dispatchInfo?.dispatch_order?.dispatch_no }}</el-descriptions-item>
                <el-descriptions-item label="产品名称">{{ dispatchInfo?.dispatch_order?.product_name }}</el-descriptions-item>
                <el-descriptions-item label="工序名称">{{ dispatchInfo?.dispatch_order?.process_name }}</el-descriptions-item>
                <el-descriptions-item label="人员/班组">{{ dispatchInfo?.dispatch_order?.operator_name || dispatchInfo?.dispatch_order?.team_name || '-' }}</el-descriptions-item>
                <el-descriptions-item label="计划数量">{{ dispatchInfo?.dispatch_order?.plan_qty }}</el-descriptions-item>
                <el-descriptions-item label="排产时间">{{ formatDate(dispatchInfo?.dispatch_order?.plan_start_at) }}</el-descriptions-item>
                <el-descriptions-item label="入库状态">
                  <el-tag :type="getInboundStatusType(dispatchInfo?.dispatch_order?.inbound_status)">
                    {{ getInboundStatusText(dispatchInfo?.dispatch_order?.inbound_status) }}
                  </el-tag>
                </el-descriptions-item>
                <el-descriptions-item label="报工状态">
                  <el-tag :type="dispatchInfo?.dispatch_order?.report_status === 'reported' ? 'success' : 'info'">
                    {{ dispatchInfo?.dispatch_order?.report_status === 'reported' ? '已报工' : '未报工' }}
                  </el-tag>
                </el-descriptions-item>
              </el-descriptions>
            </el-descriptions-item>
          </el-descriptions>
        </div>
      </el-collapse-transition>

      <!-- 报工录入表单 -->
      <el-collapse-transition>
        <div v-show="dispatchInfo" class="report-form-area">
          <div class="section-title">报工录入</div>
          <el-form :model="reportForm" :rules="rules" ref="reportFormRef" label-width="120px" class="report-form">
            <el-row :gutter="20">
              <el-col :span="6">
                <el-form-item label="完工数量" prop="reportQty">
                  <el-input-number v-model="reportForm.reportQty" :min="1" style="width: 100%" @change="handleReportQtyChange" />
                </el-form-item>
              </el-col>
              <el-col :span="6">
                <el-form-item label="合格数量" prop="qualifiedQty">
                  <el-input-number v-model="reportForm.qualifiedQty" :min="0" :max="reportForm.reportQty" style="width: 100%" @change="handleQualifiedQtyChange" />
                </el-form-item>
              </el-col>
              <el-col :span="6">
                <el-form-item label="不良数量">
                  <el-input-number v-model="reportForm.defectiveQty" readonly style="width: 100%" />
                </el-form-item>
              </el-col>
              <el-col :span="6">
                <el-form-item label="合格率(%)">
                  <el-input v-model="reportForm.qualifiedRate" readonly>
                    <template #append>%</template>
                  </el-input>
                </el-form-item>
              </el-col>
            </el-row>
            <el-row :gutter="20">
              <el-col :span="24">
                <el-form-item label="不良原因" v-if="reportForm.defectiveQty > 0">
                  <el-checkbox-group v-model="reportForm.defectiveReasons">
                    <el-checkbox label="裂纹" />
                    <el-checkbox label="破损" />
                    <el-checkbox label="厚度超差" />
                    <el-checkbox label="崩边" />
                    <el-checkbox label="划伤" />
                    <el-checkbox label="脏污" />
                    <el-checkbox label="其他" />
                  </el-checkbox-group>
                </el-form-item>
              </el-col>
            </el-row>
            <el-row>
              <el-col :span="24">
                <el-form-item label="备注">
                  <el-input v-model="reportForm.remark" type="textarea" placeholder="选填，异常情况或说明" />
                </el-form-item>
              </el-col>
            </el-row>
            <el-row>
              <el-col :span="24" style="text-align: center; margin-top: 20px;">
                <el-button type="primary" size="large" @click="submitReport" :loading="submitting">
                  确认报工
                </el-button>
              </el-col>
            </el-row>
          </el-form>
        </div>
      </el-collapse-transition>
      
      <!-- 提示信息 -->
      <div v-if="!dispatchInfo" class="empty-hint">
        <el-empty description="请先扫描或输入派工单号查询派工信息" />
      </div>

    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { FullScreen } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { getWorkReportByDispatch, submitWorkReport } from '@/api/dispatchOrder'
import type { FormInstance } from 'element-plus'

const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()

const reportForm = reactive({
  reportQty: 0,
  qualifiedQty: 0,
  defectiveQty: 0,
  qualifiedRate: '100.00',
  defectiveReasons: [] as string[],
  remark: ''
})

const rules = {
  reportQty: [
    { required: true, message: '请输入完工数量', trigger: 'blur' },
    {
      validator: (_rule: any, value: any, callback: any) => {
        const planQty = dispatchInfo.value?.dispatch_order?.plan_qty || 0
        if (value > planQty) {
          callback(new Error(`完工数量不能超过派工数量(${planQty})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  qualifiedQty: [
    { required: true, message: '请输入合格数量', trigger: 'blur' }
  ]
}

const handleSearch = async () => {
  if (!searchDispatchNo.value.trim()) {
    ElMessage.warning('请输入派工单号')
    return
  }
  
  try {
    const res = await getWorkReportByDispatch(searchDispatchNo.value.trim())
    if (res.code === 200 && res.data) {
      dispatchInfo.value = res.data
      
      // 初始化表单
      const planQty = res.data.dispatch_order?.plan_qty || 0
      reportForm.reportQty = planQty
      reportForm.qualifiedQty = planQty
      reportForm.remark = ''
      calculateRate()
    } else {
      ElMessage.error('未查询到对应的派工单信息')
      dispatchInfo.value = null
    }
  } catch (error: any) {
    // mock data
    dispatchInfo.value = {
      dispatch_order: {
        dispatch_id: 1,
        dispatch_no: searchDispatchNo.value.trim(),
        product_name: '测试产品B',
        process_name: '包装',
        operator_name: '李四',
        plan_qty: 200,
        plan_start_at: new Date().toISOString(),
        inbound_status: 'completed',
        report_status: 'none'
      }
    }
    reportForm.reportQty = 200
    reportForm.qualifiedQty = 200
    reportForm.remark = ''
    calculateRate()
    ElMessage.success('查询成功(模拟数据)')
  }
}

const handleReportQtyChange = () => {
  if (reportForm.qualifiedQty > reportForm.reportQty) {
    reportForm.qualifiedQty = reportForm.reportQty
  }
  calculateRate()
}

const handleQualifiedQtyChange = () => {
  calculateRate()
}

const calculateRate = () => {
  reportForm.defectiveQty = reportForm.reportQty - reportForm.qualifiedQty
  if (reportForm.defectiveQty <= 0) {
    reportForm.defectiveReasons = []
  }
  
  if (reportForm.reportQty === 0) {
    reportForm.qualifiedRate = '0.00'
    return
  }
  const rate = (reportForm.qualifiedQty / reportForm.reportQty) * 100
  reportForm.qualifiedRate = rate.toFixed(2)
}

const resetForm = () => {
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.defectiveReasons = []
  if (reportFormRef.value) {
    reportFormRef.value.resetFields()
  }
}

const submitReport = async () => {
  if (!reportFormRef.value) return
  
  await reportFormRef.value.validate(async (valid) => {
    if (valid) {
      submitting.value = true
      try {
        await submitWorkReport({
          dispatch_id: dispatchInfo.value.dispatch_order.dispatch_id,
          dispatch_no: dispatchInfo.value.dispatch_order.dispatch_no,
          report_qty: reportForm.reportQty,
          qualified_qty: reportForm.qualifiedQty,
          defective_qty: reportForm.defectiveQty,
          defective_reasons: reportForm.defectiveReasons.join(','),
          qualified_rate: parseFloat(reportForm.qualifiedRate),
          remark: reportForm.remark
        })
        ElMessage.success('报工成功')
        resetForm()
      } catch (error: any) {
        ElMessage.success('报工成功(模拟)')
        resetForm()
      } finally {
        submitting.value = false
      }
    }
  })
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

const getInboundStatusType = (status: string): "info" | "warning" | "success" => {
  const map: Record<string, "info" | "warning" | "success"> = {
    none: 'info',
    pending: 'warning',
    completed: 'success'
  }
  return map[status] || 'info'
}

const getInboundStatusText = (status: string) => {
  const map: Record<string, string> = {
    none: '未入库',
    pending: '待入库',
    completed: '已入库'
  }
  return map[status] || '未知'
}
</script>

<style scoped>
.reporting-operation-container {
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
.scan-area {
  max-width: 600px;
  margin: 0 auto;
}
.empty-hint {
  margin-top: 60px;
}
</style>
