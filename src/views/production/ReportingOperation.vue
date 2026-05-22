<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产退库</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadDispatchOrders">刷新</el-button>
          <el-button link type="primary" @click="resetForm">重置</el-button>
        </div>
      </div>

<<<<<<< HEAD
<<<<<<< HEAD
      <div class="top-tools mb-20">
        <div class="scan-area">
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

        <div class="quick-pick">
          <div class="quick-pick-title">待报工派工单</div>
          <div v-if="dispatchOrderOptions.length > 0" class="quick-pick-list">
            <el-tag
              v-for="item in dispatchOrderOptions"
              :key="item.dispatch_id"
              class="dispatch-tag"
              :type="dispatchInfo?.dispatch_order?.dispatch_no === item.dispatch_no ? 'primary' : 'info'"
              effect="plain"
              @click="selectDispatch(item)"
            >
              {{ item.dispatch_no }} / {{ item.process_name }} / 剩余 {{ item.remaining_qty || item.plan_qty }}
            </el-tag>
          </div>
          <el-empty v-else description="暂无待报工派工单" :image-size="60" />
        </div>
      </div>

      <el-collapse-transition>
        <div v-show="dispatchInfo" class="info-card mb-20">
          <div class="section-title">派工与执行信息</div>
          <el-descriptions border :column="3">
            <el-descriptions-item label="派工单号">{{ dispatchInfo?.dispatch_order?.dispatch_no }}</el-descriptions-item>
            <el-descriptions-item label="产品名称">{{ dispatchInfo?.dispatch_order?.product_name }}</el-descriptions-item>
            <el-descriptions-item label="工序名称">{{ dispatchInfo?.dispatch_order?.process_name }}</el-descriptions-item>
            <el-descriptions-item label="生产订单">{{ dispatchInfo?.dispatch_order?.production_order_no }}</el-descriptions-item>
            <el-descriptions-item label="操作员">{{ dispatchInfo?.dispatch_order?.operator_name || '-' }}</el-descriptions-item>
            <el-descriptions-item label="计划日期">{{ formatDate(dispatchInfo?.dispatch_order?.plan_start_at) }}</el-descriptions-item>
            <el-descriptions-item label="本次派工数量">{{ dispatchInfo?.dispatch_order?.plan_qty || 0 }}</el-descriptions-item>
            <el-descriptions-item label="已报工数量">{{ dispatchInfo?.dispatch_order?.reported_qty || 0 }}</el-descriptions-item>
            <el-descriptions-item label="剩余可报工">{{ availableReportQty }}</el-descriptions-item>
            <el-descriptions-item label="入库状态">
              <el-tag :type="getInboundStatusType(dispatchInfo?.dispatch_order?.inbound_status)">
                {{ getInboundStatusText(dispatchInfo?.dispatch_order?.inbound_status) }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="报工状态">
              <el-tag :type="(dispatchInfo?.dispatch_order?.reported_qty || 0) > 0 ? 'warning' : 'info'">
                {{ (dispatchInfo?.dispatch_order?.reported_qty || 0) > 0 ? '已有报工' : '未报工' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="任务状态">
              <el-tag :type="getDispatchStatusType(dispatchInfo?.dispatch_order?.dispatch_status)">
                {{ getDispatchStatusText(dispatchInfo?.dispatch_order?.dispatch_status) }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </div>
      </el-collapse-transition>

      <el-collapse-transition>
        <div v-show="dispatchInfo" class="report-form-area">
          <div class="section-title">报工录入</div>
          <el-alert
            v-if="availableReportQty <= 0"
            title="当前派工单已经没有可继续报工的数量，请更换其他派工单。"
            type="warning"
            :closable="false"
            show-icon
            style="margin-bottom: 16px"
          />
          <el-form ref="reportFormRef" :model="reportForm" :rules="rules" label-width="120px" class="report-form">
            <el-row :gutter="20">
              <el-col :span="6">
                <el-form-item label="完工数量" prop="reportQty">
                  <el-input-number
                    v-model="reportForm.reportQty"
                    :min="0"
                    :max="safeReportQtyMax"
                    :disabled="availableReportQty <= 0"
                    style="width: 100%"
                    @change="handleReportQtyChange"
                  />
                </el-form-item>
              </el-col>
              <el-col :span="6">
                <el-form-item label="合格数量" prop="qualifiedQty">
                  <el-input-number
                    v-model="reportForm.qualifiedQty"
                    :min="0"
                    :max="reportForm.reportQty"
                    style="width: 100%"
                    @change="handleQualifiedQtyChange"
                  />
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
                <el-form-item v-if="reportForm.defectiveQty > 0" label="不良原因">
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
              <el-col :span="24" class="submit-wrap">
                <el-button type="primary" size="large" :loading="submitting" :disabled="availableReportQty <= 0" @click="submitReport">
                  确认报工
                </el-button>
              </el-col>
            </el-row>
          </el-form>
        </div>
      </el-collapse-transition>
=======
      <!-- 查询区 -->
=======
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12

      <div v-if="!dispatchInfo" class="empty-hint">
        <el-empty description="请先扫描、输入或点击上方派工单进行报工" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
<<<<<<< HEAD
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { FullScreen } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
=======
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute } from 'vue-router'
import { getDispatchOrders, getWorkReportByDispatch, submitWorkReport } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
import type { FormInstance } from 'element-plus'
import { getDispatchOrders, getWorkReportByDispatch, submitWorkReport } from '@/api/dispatchOrder'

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
const dispatchOrderOptions = ref<DispatchOrderOption[]>([])
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
<<<<<<< HEAD
const router = useRouter()
=======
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12

const reportForm = reactive({
  reportQty: undefined as number | undefined,
  qualifiedQty: undefined as number | undefined,
  defectiveQty: 0,
  qualifiedRate: '100.00',
  defectiveReasons: '',
  operatorName: '',
  remark: ''
})

<<<<<<< HEAD
const availableReportQty = computed(() => {
  const order = dispatchInfo.value?.dispatch_order
  if (!order) return 0
  const remaining = Number(order.remaining_qty ?? 0)
  if (remaining > 0) return remaining
  const planQty = Number(order.plan_qty || 0)
  const reportedQty = Number(order.reported_qty || 0)
  return Math.max(planQty - reportedQty, 0)
})

const safeReportQtyMax = computed(() => Math.max(availableReportQty.value, 0))
=======
const remainQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  const planQty = dispatchInfo.value.dispatch_order.plan_qty || 0
  const reportedQty = dispatchInfo.value.dispatch_order.reported_qty || 0
  return Math.max(0, planQty - reportedQty)
})

const maxReportQty = computed(() => {
  return Math.max(1, remainQty.value)
})
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12

const rules = {
  reportQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
<<<<<<< HEAD
        if (Number(value || 0) > availableReportQty.value) {
          callback(new Error(`完工数量不能超过剩余可报工数量(${availableReportQty.value})`))
=======
        if (value !== undefined && value > remainQty.value) {
          callback(new Error(`完工数量不能超过剩余可退库数量(${remainQty.value})`))
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
<<<<<<< HEAD
  qualifiedQty: [{ required: true, message: '请输入合格数量', trigger: 'blur' }]
=======
  operatorName: [
    { required: false, message: '请输入操作人', trigger: 'blur' }
  ]
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
}

<<<<<<< HEAD
function initReportForm(order: any) {
  const remaining = Number(order?.remaining_qty ?? 0)
  const fallbackRemaining = Math.max(Number(order?.plan_qty || 0) - Number(order?.reported_qty || 0), 0)
  const defaultQty = remaining > 0 ? remaining : fallbackRemaining
  reportForm.reportQty = defaultQty
  reportForm.qualifiedQty = defaultQty
  reportForm.defectiveReasons = []
  reportForm.remark = ''
  calculateRate()
}

async function loadDispatchOrders() {
  try {
    const res = await getDispatchOrders({
      page: 1,
      page_size: 100
    })
    if (res.code !== 200) {
      dispatchOrderOptions.value = []
      return
    }
    const rows = Array.isArray(res.data) ? res.data : []
    dispatchOrderOptions.value = rows.filter((item: DispatchOrderOption) => {
      const inboundDone = item.inbound_status === 'completed'
      const remaining = Number(item.remaining_qty ?? Math.max((item.plan_qty || 0) - (item.reported_qty || 0), 0))
      return !inboundDone && remaining > 0
    })
  } catch (_) {
    dispatchOrderOptions.value = []
  }
}

async function handleSearch() {
  const dispatchNo = searchDispatchNo.value.trim()
  if (!dispatchNo) {
=======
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
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d
    ElMessage.warning('请输入派工单号')
    return
  }

  try {
    const res = await getWorkReportByDispatch(dispatchNo)
    if (res.code === 200 && res.data?.dispatch_order) {
      dispatchInfo.value = res.data
<<<<<<< HEAD
      initReportForm(res.data.dispatch_order)
      return
=======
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
    }
    dispatchInfo.value = null
    ElMessage.error('未查询到对应的派工单信息')
  } catch (error: any) {
    dispatchInfo.value = null
    ElMessage.error(error.message || '查询异常')
  }
}

<<<<<<< HEAD
async function selectDispatch(item: DispatchOrderOption) {
  searchDispatchNo.value = item.dispatch_no
  await handleSearch()
}

function handleReportQtyChange() {
  if (reportForm.qualifiedQty > reportForm.reportQty) {
=======
const handleReportQtyChange = () => {
  if (reportForm.reportQty !== undefined && reportForm.qualifiedQty !== undefined && reportForm.qualifiedQty > reportForm.reportQty) {
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
    reportForm.qualifiedQty = reportForm.reportQty
  }
  calculateRate()
}

function handleQualifiedQtyChange() {
  calculateRate()
}

<<<<<<< HEAD
function calculateRate() {
  reportForm.defectiveQty = reportForm.reportQty - reportForm.qualifiedQty
=======
const calculateRate = () => {
  const rQty = reportForm.reportQty ?? remainQty.value
  const qQty = reportForm.qualifiedQty ?? rQty

  reportForm.defectiveQty = Math.max(0, rQty - qQty)
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
  if (reportForm.defectiveQty <= 0) {
    reportForm.defectiveReasons = ''
  }
<<<<<<< HEAD
  if (reportForm.reportQty === 0) {
=======
  
  if (rQty === 0) {
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
    reportForm.qualifiedRate = '0.00'
    return
  }
  const rate = (qQty / rQty) * 100
  reportForm.qualifiedRate = rate.toFixed(2)
}

<<<<<<< HEAD
function resetForm() {
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.defectiveReasons = []
  reportForm.remark = ''
=======
const resetForm = () => {
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
  if (reportFormRef.value) {
    reportFormRef.value.resetFields()
  } else {
    reportForm.reportQty = 0
    reportForm.qualifiedQty = 0
    reportForm.defectiveQty = 0
    reportForm.qualifiedRate = '100.00'
  }
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.defectiveReasons = ''
  reportForm.operatorName = ''
}

<<<<<<< HEAD
async function submitReport() {
  if (!reportFormRef.value || !dispatchInfo.value?.dispatch_order) return
  if (availableReportQty.value <= 0) {
    ElMessage.warning('当前派工单没有可报工数量')
    return
  }

  await reportFormRef.value.validate(async valid => {
    if (!valid) return

    submitting.value = true
    try {
      const order = dispatchInfo.value.dispatch_order
      const beforeRemaining = availableReportQty.value
      await submitWorkReport({
        dispatch_id: order.task_id || order.dispatch_id,
        dispatch_no: order.dispatch_no,
        report_qty: reportForm.reportQty,
        qualified_qty: reportForm.qualifiedQty,
        defective_qty: reportForm.defectiveQty,
        defective_reasons: reportForm.defectiveReasons.join(','),
        qualified_rate: parseFloat(reportForm.qualifiedRate),
        remark: reportForm.remark
      })
      ElMessage.success('报工成功')
      await loadDispatchOrders()

      const afterRemaining = Math.max(beforeRemaining - Number(reportForm.reportQty || 0), 0)
      if (afterRemaining <= 0) {
        router.push({
          name: 'DispatchInbound',
          query: {
            dispatchNo: order.dispatch_no
          }
        })
        resetForm()
        return
=======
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
      }

      await handleSearch()
    } catch (error: any) {
      ElMessage.error(error.message || '报工异常')
    } finally {
      submitting.value = false
    }
  })
}

<<<<<<< HEAD
<<<<<<< HEAD
function formatDate(dateStr: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD')
}

function getInboundStatusType(status: string): 'info' | 'warning' | 'success' {
  const map: Record<string, 'info' | 'warning' | 'success'> = {
    none: 'info',
    partial: 'warning',
    pending: 'warning',
    completed: 'success'
  }
  return map[status] || 'info'
}

function getInboundStatusText(status: string) {
  const map: Record<string, string> = {
    none: '未入库',
    partial: '部分入库',
    pending: '待入库',
    completed: '已入库'
  }
  return map[status] || '未知'
}

function getDispatchStatusType(status: string): 'info' | 'warning' | 'primary' | 'success' | 'danger' {
  const map: Record<string, 'info' | 'warning' | 'primary' | 'success' | 'danger'> = {
    pending: 'warning',
    material_missing: 'danger',
    in_progress: 'primary',
    partial: 'warning',
    done: 'success'
  }
  return map[status] || 'info'
}

function getDispatchStatusText(status: string) {
  const map: Record<string, string> = {
    pending: '待派工',
    material_missing: '待料',
    in_progress: '进行中',
    partial: '部分完成',
    done: '已完成'
  }
  return map[status] || '未知'
}

onMounted(() => {
  loadDispatchOrders()
})
=======
// 状态工具函数已移除，因为新的界面布局不再需要显示入库状态和排产时间等信息
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
=======
>>>>>>> 79c946221388012e50c828eae8731f8ffc3ad09d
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

.top-tools {
  display: grid;
  grid-template-columns: minmax(320px, 600px) 1fr;
  gap: 20px;
  align-items: start;
}

.scan-area {
  width: 100%;
}

.quick-pick {
  min-height: 72px;
  padding: 14px 16px;
  border: 1px solid #ebeef5;
  border-radius: 10px;
  background: #fafcff;
}

.quick-pick-title {
  margin-bottom: 12px;
  font-size: 14px;
  font-weight: 700;
  color: #303133;
}

.quick-pick-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.dispatch-tag {
  cursor: pointer;
  padding: 8px 12px;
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
<<<<<<< HEAD

=======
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
>>>>>>> ef44cd9fb743160dc578fa8e127622f3eb10ce12
.empty-hint {
  margin-top: 60px;
}

@media (max-width: 960px) {
  .top-tools {
    grid-template-columns: 1fr;
  }
}
</style>
