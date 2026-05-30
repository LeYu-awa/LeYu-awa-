<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产退库</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadDispatchOptions('')">刷新</el-button>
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
          <el-descriptions-item label="操作员">{{ dispatchInfo?.dispatch_order?.operator_name || '-' }}</el-descriptions-item>
        </el-descriptions>
      </div>

      <div class="report-form-area">
        <div class="section-title">退库录入</div>
        <el-form :model="reportForm" :rules="rules" ref="reportFormRef" label-width="120px" class="report-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="投入数量" prop="reportQty">
                <el-input-number v-model="reportForm.reportQty" :min="0" :max="maxReportQty" :disabled="!dispatchInfo" placeholder="默认全数投入" style="width: 100%" @change="handleReportQtyChange" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="合格数量" prop="qualifiedQty">
                <el-input-number v-model="reportForm.qualifiedQty" :min="0" :max="reportForm.reportQty || remainQty" :disabled="!dispatchInfo || remainQty === 0" placeholder="默认全数合格" style="width: 100%" @change="handleQualifiedQtyChange" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="不良合计">
                <el-input v-model="reportForm.defectiveQty" readonly disabled style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="少数">
                <el-input v-model="reportForm.shortageQty" readonly disabled style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col v-for="item in defectItems" :key="item.prop" :span="4">
              <el-form-item :label="item.label">
                <el-input-number v-model="reportForm.defectDetails[item.prop]" :min="0" :disabled="!dispatchInfo" style="width: 100%" @change="calculateRate" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="入库数量" prop="stockInQty">
                <el-input-number v-model="reportForm.stockInQty" :min="0" :max="reportForm.qualifiedQty ?? (reportForm.reportQty ?? maxReportQty)" :disabled="!dispatchInfo" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="合格率(%)">
                <el-input v-model="reportForm.qualifiedRate" readonly disabled>
                  <template #append>%</template>
                </el-input>
              </el-form-item>
            </el-col>
            <el-col :span="18">
              <el-form-item label="操作人" prop="operatorName">
                <el-select v-model="reportForm.operatorName" placeholder="请选择或输入操作人" filterable allow-create clearable :disabled="!dispatchInfo" style="width: 100%">
                  <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24">
              <el-form-item label="备注">
                <el-input v-model="reportForm.remark" type="textarea" placeholder="选填，异常情况或说明" :disabled="!dispatchInfo" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24" class="submit-wrap">
              <el-button type="primary" size="large" @click="submitReport" :loading="submitting" :disabled="!dispatchInfo">
                保存退库
              </el-button>
              <el-button size="large" @click="resetForm" :disabled="submitting || !dispatchInfo">
                重置
              </el-button>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <div v-if="!dispatchInfo" class="empty-hint">
        <el-empty description="请先扫描、输入或点击上方派工单进行退库" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute } from 'vue-router'
import type { FormInstance } from 'element-plus'
import { getDispatchOrders, getWorkReportByDispatch, submitWorkReport } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
import { normalizeAssignedEmployees } from '@/utils/employee'

type DispatchOrderOption = {
  dispatch_id: number
  dispatch_no: string
  product_name: string
  process_name: string
  operator_name: string
  plan_qty: number
  reported_qty?: number
  remaining_qty?: number
  inbound_status?: string
  report_status?: string
  dispatch_status?: string
  production_order_no?: string
  plan_start_at?: string
}

const route = useRoute()
const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
const employeeList = ref<any[]>([])
const dispatchOptions = ref<DispatchOrderOption[]>([])
const dispatchOptionLoading = ref(false)

const defectItems = [
  { label: '裂纹', prop: 'crack_qty' },
  { label: '划伤', prop: 'scratch_qty' },
  { label: '缺角', prop: 'missing_corner_qty' },
  { label: '脏污', prop: 'dirty_qty' },
  { label: '其他', prop: 'other_defect_qty' }
] as const

type DefectDetailKey = typeof defectItems[number]['prop']

const createDefectDetails = (): Record<DefectDetailKey, number> => ({
  crack_qty: 0,
  scratch_qty: 0,
  missing_corner_qty: 0,
  dirty_qty: 0,
  other_defect_qty: 0
})

const reportForm = reactive({
  reportQty: undefined as number | undefined,
  qualifiedQty: undefined as number | undefined,
  defectiveQty: 0,
  shortageQty: 0,
  stockInQty: undefined as number | undefined,
  qualifiedRate: '100.00',
  defectiveReasons: '',
  defectDetails: createDefectDetails(),
  operatorName: '',
  remark: ''
})

function getRemainQty(order: any) {
  const remaining = Number(order?.remaining_qty ?? 0)
  if (remaining > 0) return remaining
  const planQty = Number(order?.plan_qty || 0)
  const reportedQty = Number(order?.reported_qty || 0)
  return Math.max(0, planQty - reportedQty)
}

const remainQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  return getRemainQty(dispatchInfo.value.dispatch_order)
})

const maxReportQty = computed(() => {
  const planQty = Number(dispatchInfo.value?.dispatch_order?.plan_qty || 0)
  return Math.max(1, remainQty.value, planQty)
})

const rules = {
  reportQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (value !== undefined && Number(value) > remainQty.value) {
          callback(new Error(`完工数量不能超过剩余可退库数量(${remainQty.value})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  qualifiedQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        const reportQty = reportForm.reportQty ?? remainQty.value
        if (value !== undefined && Number(value) > reportQty) {
          callback(new Error(`合格数量不能超过投入数量(${reportQty})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  stockInQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        const qualifiedQty = reportForm.qualifiedQty ?? (reportForm.reportQty ?? remainQty.value)
        if (value !== undefined && Number(value) > qualifiedQty) {
          callback(new Error(`入库数量不能超过合格数量(${qualifiedQty})`))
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
      dispatchOptions.value = Array.isArray(res.data) ? res.data : []
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取派工单列表失败')
  } finally {
    dispatchOptionLoading.value = false
  }
}

async function fetchDispatchInfo(dispatchNo: string) {
  const res = await getWorkReportByDispatch(dispatchNo)
  if (res.code === 200 && res.data?.dispatch_order) {
    return res.data
  }
  return null
}

async function setDispatchInfo(data: any) {
  dispatchInfo.value = data
  searchDispatchNo.value = data.dispatch_order.dispatch_no
  initReportForm(data.dispatch_order)
}

const handleSearch = async () => {
  const dispatchNo = searchDispatchNo.value.trim()
  if (!dispatchNo) {
    ElMessage.warning('请输入派工单号')
    return
  }

  try {
    const data = await fetchDispatchInfo(dispatchNo)
    if (data) {
      await setDispatchInfo(data)
      return
    }
    dispatchInfo.value = null
    ElMessage.error('未查询到对应的派工单信息')
  } catch (error: any) {
    dispatchInfo.value = null
    ElMessage.error(error.message || '查询异常')
  }
}

async function loadDispatchFromRoute(dispatchNoList: string[]) {
  let fallbackData: any = null
  for (const dispatchNo of dispatchNoList) {
    const data = await fetchDispatchInfo(dispatchNo)
    if (!data) continue
    if (!fallbackData) {
      fallbackData = data
    }
    if (getRemainQty(data.dispatch_order) > 0) {
      await setDispatchInfo(data)
      return
    }
  }
  if (fallbackData) {
    await setDispatchInfo(fallbackData)
  }
}

function resetDefectDetails() {
  Object.assign(reportForm.defectDetails, createDefectDetails())
}

function initReportForm(order: any) {
  const remaining = Number(order?.remaining_qty ?? 0)
  const fallbackRemaining = Math.max(Number(order?.plan_qty || 0) - Number(order?.reported_qty || 0), 0)
  const defaultQty = remaining > 0 ? remaining : fallbackRemaining
  reportForm.reportQty = undefined
  reportForm.qualifiedQty = undefined
  reportForm.defectiveQty = 0
  reportForm.shortageQty = 0
  reportForm.stockInQty = undefined
  reportForm.qualifiedRate = defaultQty > 0 ? '100.00' : '0.00'
  reportForm.defectiveReasons = ''
  resetDefectDetails()
  reportForm.operatorName = order?.operator_name || ''
  reportForm.remark = ''
}

const handleReportQtyChange = () => {
  if (reportForm.reportQty !== undefined && reportForm.qualifiedQty !== undefined && reportForm.qualifiedQty > reportForm.reportQty) {
    reportForm.qualifiedQty = reportForm.reportQty
  }
  reportForm.stockInQty = reportForm.qualifiedQty ?? (reportForm.reportQty ?? remainQty.value)
  calculateRate()
}

function handleQualifiedQtyChange() {
  reportForm.stockInQty = reportForm.qualifiedQty ?? (reportForm.reportQty ?? remainQty.value)
  calculateRate()
}

const calculateRate = () => {
  const rQty = reportForm.reportQty ?? remainQty.value
  const qQty = reportForm.qualifiedQty ?? rQty
  reportForm.defectiveQty = defectItems.reduce((sum, item) => sum + Number(reportForm.defectDetails[item.prop] || 0), 0)
  reportForm.shortageQty = Math.max(0, rQty - qQty - reportForm.defectiveQty)
  reportForm.defectiveReasons = defectItems
    .filter(item => Number(reportForm.defectDetails[item.prop] || 0) > 0)
    .map(item => `${item.label}:${reportForm.defectDetails[item.prop]}`)
    .join('，')
  if (reportForm.stockInQty === undefined || reportForm.stockInQty > qQty) {
    reportForm.stockInQty = qQty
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
  reportForm.reportQty = undefined
  reportForm.qualifiedQty = undefined
  reportForm.defectiveQty = 0
  reportForm.shortageQty = 0
  reportForm.stockInQty = undefined
  reportForm.qualifiedRate = '100.00'
  reportForm.defectiveReasons = ''
  resetDefectDetails()
  reportForm.operatorName = ''
  reportForm.remark = ''
}

const submitReport = async () => {
  if (!reportFormRef.value || !dispatchInfo.value?.dispatch_order) return

  await reportFormRef.value.validate(async valid => {
    if (!valid) return
    submitting.value = true
    try {
      const finalReportQty = reportForm.reportQty ?? remainQty.value
      const finalQualifiedQty = reportForm.qualifiedQty ?? finalReportQty
      calculateRate()
      const finalDefectiveQty = reportForm.defectiveQty
      const finalShortageQty = Math.max(0, finalReportQty - finalQualifiedQty - finalDefectiveQty)
      const finalStockInQty = reportForm.stockInQty ?? finalQualifiedQty
      if (finalStockInQty > finalQualifiedQty) {
        ElMessage.warning('入库数量不能超过合格数量')
        return
      }
      const qualifiedRate = finalReportQty === 0 ? 0 : Number(((finalQualifiedQty / finalReportQty) * 100).toFixed(2))
      await submitWorkReport({
        dispatch_id: dispatchInfo.value.dispatch_order.dispatch_id || dispatchInfo.value.dispatch_order.task_id,
        dispatch_no: dispatchInfo.value.dispatch_order.dispatch_no,
        report_qty: finalReportQty,
        qualified_qty: finalQualifiedQty,
        defective_qty: finalDefectiveQty,
        shortage_qty: finalShortageQty,
        stock_in_qty: finalStockInQty,
        defective_reasons: reportForm.defectiveReasons,
        defect_details: reportForm.defectDetails,
        operator_name: reportForm.operatorName,
        qualified_rate: qualifiedRate,
        remark: reportForm.remark
      })
      ElMessage.success('退库成功')
      await loadDispatchOptions('')
      resetForm()
    } catch (error: any) {
      ElMessage.error(error.message || '退库异常')
    } finally {
      submitting.value = false
    }
  })
}

onMounted(async () => {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      employeeList.value = normalizeAssignedEmployees(res.data || [])
    }
  } catch (_) {}

  await loadDispatchOptions('')
  const routeDispatchNos = String(route.query.dispatchNos || route.query.dispatchNo || '')
    .split(',')
    .map(item => item.trim())
    .filter(Boolean)
  const firstRouteDispatchNo = routeDispatchNos[0]
  if (firstRouteDispatchNo) {
    searchDispatchNo.value = firstRouteDispatchNo
    await loadDispatchFromRoute(routeDispatchNos)
  }
})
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
  border-left: 4px solid #50799e;
}

.info-card,
.report-form-area {
  padding: 18px 20px;
  border: 1px solid #ebeef5;
  border-radius: 10px;
  background: #fff;
}

.submit-wrap {
  margin-top: 20px;
  text-align: center;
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
  width: 360px;
  margin-right: 12px;
}

.empty-hint {
  margin-top: 60px;
}
</style>
