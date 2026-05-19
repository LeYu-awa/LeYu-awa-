<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产退库</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="resetForm">重置</el-button>
        </div>
      </div>

      <div class="search-area mb-20">
        <div class="search-form">
          <span class="search-label">派工单号：</span>
          <el-select
            v-model="searchDispatchNo"
            placeholder="请选择或搜索派工单号"
            class="search-input"
            filterable
            remote
            clearable
            reserve-keyword
            :remote-method="loadDispatchOptions"
            :loading="dispatchOptionLoading"
            @change="handleSearch"
          >
            <el-option
              v-for="item in dispatchOptions"
              :key="item.dispatch_no"
              :label="`${item.dispatch_no} / ${item.production_order_no || '-'} / ${item.process_name || '-'}`"
              :value="item.dispatch_no"
            />
          </el-select>
          <el-button type="primary" @click="handleSearch">查询</el-button>
        </div>
      </div>

      <div class="info-card mb-20">
        <div class="section-title">查询结果（退库信息）</div>
        <el-descriptions border :column="2" class="custom-descriptions">
          <el-descriptions-item label="派工单号">{{ dispatchInfo?.dispatch_order?.dispatch_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="生产单号">{{ dispatchInfo?.dispatch_order?.production_order_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ dispatchInfo?.dispatch_order?.product_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="工序">{{ dispatchInfo?.dispatch_order?.process_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="派工数量">{{ dispatchInfo?.dispatch_order?.plan_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="已退库数量">{{ dispatchInfo?.dispatch_order?.reported_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="剩余可退库">
            <span style="color: #f56c6c; font-weight: bold;">
              {{ remainQty }}
            </span>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="report-form-area">
        <div class="section-title">退库录入</div>
        <el-form :model="reportForm" :rules="rules" ref="reportFormRef" label-width="120px" class="report-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="本次完工数量" prop="reportQty">
                <el-input-number v-model="reportForm.reportQty" :min="0" :max="maxReportQty" :disabled="!dispatchInfo || remainQty === 0" placeholder="默认全数完成" style="width: 100%" @change="handleReportQtyChange" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="合格数量" prop="qualifiedQty">
                <el-input-number v-model="reportForm.qualifiedQty" :min="0" :max="reportForm.reportQty || remainQty" :disabled="!dispatchInfo || remainQty === 0" placeholder="默认全数合格" style="width: 100%" @change="handleQualifiedQtyChange" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="不良数量">
                <el-input v-model="reportForm.defectiveQty" readonly disabled style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="合格率(%)">
                <el-input v-model="reportForm.qualifiedRate" readonly disabled>
                  <template #append>%</template>
                </el-input>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="不良原因" v-if="reportForm.defectiveQty > 0">
                <el-select v-model="reportForm.defectiveReasons" placeholder="请选择不良原因" clearable style="width: 100%" :disabled="!dispatchInfo || remainQty === 0">
                  <el-option label="裂纹" value="裂纹" />
                  <el-option label="破损" value="破损" />
                  <el-option label="厚度超差" value="厚度超差" />
                  <el-option label="其他" value="其他" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="操作人" prop="operatorName">
                <el-select v-model="reportForm.operatorName" placeholder="请选择或输入操作人" filterable allow-create clearable :disabled="!dispatchInfo || remainQty === 0" style="width: 100%">
                  <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24">
              <el-form-item label="备注">
                <el-input v-model="reportForm.remark" type="textarea" placeholder="选填，异常情况或说明" :disabled="!dispatchInfo || remainQty === 0" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24" style="text-align: center; margin-top: 20px;">
              <el-button type="primary" size="large" @click="submitReport" :loading="submitting" :disabled="!dispatchInfo || remainQty === 0">
                保存退库
              </el-button>
              <el-button size="large" @click="resetForm" :disabled="submitting || !dispatchInfo">
                重置
              </el-button>
            </el-col>
          </el-row>
        </el-form>
      </div>

    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute } from 'vue-router'
import { getDispatchOrders, getWorkReportByDispatch, submitWorkReport } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
import type { FormInstance } from 'element-plus'

const route = useRoute()
const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
const employeeList = ref<any[]>([])
const dispatchOptions = ref<any[]>([])
const dispatchOptionLoading = ref(false)

onMounted(async () => {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      employeeList.value = res.data || []
    }
  } catch (error) {
    console.error('获取员工列表失败', error)
  }

  await loadDispatchOptions('')
  const queryDispatchNo = String(route.query.dispatchNo || '').trim()
  if (queryDispatchNo) {
    searchDispatchNo.value = queryDispatchNo
    await handleSearch()
  }
})

const reportForm = reactive({
  reportQty: undefined as number | undefined,
  qualifiedQty: undefined as number | undefined,
  defectiveQty: 0,
  qualifiedRate: '100.00',
  defectiveReasons: '',
  operatorName: '',
  remark: ''
})

const remainQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  const planQty = dispatchInfo.value.dispatch_order.plan_qty || 0
  const reportedQty = dispatchInfo.value.dispatch_order.reported_qty || 0
  return Math.max(0, planQty - reportedQty)
})

const maxReportQty = computed(() => {
  return Math.max(1, remainQty.value)
})

const rules = {
  reportQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (value !== undefined && value > remainQty.value) {
          callback(new Error(`完工数量不能超过剩余可退库数量(${remainQty.value})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  operatorName: [
    { required: false, message: '请输入操作人', trigger: 'blur' }
  ]
}

const loadDispatchOptions = async (keyword: string) => {
  dispatchOptionLoading.value = true
  try {
    const res = await getDispatchOrders({
      page: 1,
      page_size: 50,
      dispatch_no: keyword,
      report_status: 'pending'
    })
    if (res.code === 200) {
      dispatchOptions.value = res.data || []
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取派工单列表失败')
  } finally {
    dispatchOptionLoading.value = false
  }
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
      const planQty = res.data.dispatch_order?.plan_qty || 0
      const reportedQty = res.data.dispatch_order?.reported_qty || 0
      const rQty = Math.max(0, planQty - reportedQty)
      
      if (rQty === 0) {
        ElMessage.warning('该派工单已全部退库')
      }
      
      reportForm.reportQty = undefined
      reportForm.qualifiedQty = undefined
      reportForm.remark = ''
      reportForm.operatorName = res.data.dispatch_order?.operator_name || ''
      calculateRate()
    } else {
      ElMessage.error('未查询到对应的派工单信息')
      dispatchInfo.value = null
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询异常')
    dispatchInfo.value = null
  }
}

const handleReportQtyChange = () => {
  if (reportForm.reportQty !== undefined && reportForm.qualifiedQty !== undefined && reportForm.qualifiedQty > reportForm.reportQty) {
    reportForm.qualifiedQty = reportForm.reportQty
  }
  calculateRate()
}

const handleQualifiedQtyChange = () => {
  calculateRate()
}

const calculateRate = () => {
  const rQty = reportForm.reportQty ?? remainQty.value
  const qQty = reportForm.qualifiedQty ?? rQty

  reportForm.defectiveQty = Math.max(0, rQty - qQty)
  if (reportForm.defectiveQty <= 0) {
    reportForm.defectiveReasons = ''
  }
  
  if (rQty === 0) {
    reportForm.qualifiedRate = '0.00'
    return
  }
  const rate = (qQty / rQty) * 100
  reportForm.qualifiedRate = rate.toFixed(2)
}

const resetForm = () => {
  if (reportFormRef.value) {
    reportFormRef.value.resetFields()
  }
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.defectiveReasons = ''
  reportForm.operatorName = ''
}

const submitReport = async () => {
  if (!reportFormRef.value) return
  
  await reportFormRef.value.validate(async (valid) => {
    if (valid) {
      submitting.value = true
      try {
        const finalReportQty = reportForm.reportQty ?? remainQty.value
        const finalQualifiedQty = reportForm.qualifiedQty ?? finalReportQty
        const finalDefectiveQty = Math.max(0, finalReportQty - finalQualifiedQty)

        await submitWorkReport({
          dispatch_id: dispatchInfo.value.dispatch_order.dispatch_id,
          dispatch_no: dispatchInfo.value.dispatch_order.dispatch_no,
          report_qty: finalReportQty,
          qualified_qty: finalQualifiedQty,
          defective_qty: finalDefectiveQty,
          defective_reasons: reportForm.defectiveReasons,
          operator_name: reportForm.operatorName,
          qualified_rate: parseFloat(reportForm.qualifiedRate),
          remark: reportForm.remark
        })
        ElMessage.success('退库成功')
        resetForm()
      } catch (error: any) {
        ElMessage.error(error.message || '退库异常')
      } finally {
        submitting.value = false
      }
    }
  })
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
.search-area {
  margin-bottom: 20px;
}
.search-form {
  display: flex;
  align-items: center;
}
.search-label {
  font-size: 14px;
  color: #606266;
  margin-right: 8px;
}
.search-input {
  width: 300px;
  margin-right: 12px;
}
.empty-hint {
  margin-top: 60px;
}
</style>
