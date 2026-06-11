<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产登记</div>
          <div class="page-subtitle">这里登记本次当前工序加工数量；废品在下方异常明细登记，未加工完的结余在上方按去处处理。</div>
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
        <div class="section-header">
          <div class="section-title">查询结果（派工进度）</div>
          <el-button type="warning" plain :disabled="remainingActionDisabled || !dispatchInfo" @click="openRemainingActionDialog">
            结余处理
          </el-button>
        </div>
        <el-descriptions border :column="2" class="custom-descriptions">
          <el-descriptions-item label="派工单号">{{ dispatchInfo?.dispatch_order?.dispatch_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="生产单号">{{ dispatchInfo?.dispatch_order?.production_order_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ dispatchInfo?.dispatch_order?.product_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="工序">{{ dispatchInfo?.dispatch_order?.process_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="派工数量">{{ dispatchInfo?.dispatch_order?.plan_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="累计已登记数量">{{ dispatchInfo?.dispatch_order?.reported_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="剩余待处理">
            <span style="color: #f56c6c; font-weight: bold;">
              {{ remainQty }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="剩余未闭环">
            <span style="color: #e6a23c; font-weight: bold;">
              {{ unclosedQty }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="当前可登记数量">
            <span style="color: #67c23a; font-weight: bold;">
              {{ availableReportQty }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="前道半成品结余">{{ wipQty }}</el-descriptions-item>
          <el-descriptions-item label="操作员">{{ dispatchInfo?.dispatch_order?.operator_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="废品数量">{{ dispatchInfo?.dispatch_order?.defective_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="回仓库数量">{{ dispatchInfo?.dispatch_order?.returned_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="结余状态提示">
            <span v-if="remainingActionDisabled" style="color: #909399;">当前无可处理结余；闭环只看累计生产登记 + 原材料回库是否等于派工数量。</span>
            <span v-else style="color: #e6a23c;">首道剩余只能原材料回库；后续工序剩余的前道半成品会累计到同工序下一张派工单。</span>
          </el-descriptions-item>
        </el-descriptions>

        <div class="remaining-history">
          <div class="remaining-history-title">结余历史</div>
          <div v-if="remainingActions.length" class="remaining-history-list">
            <div v-for="(item, index) in remainingActions" :key="item.action_id || item.id || item.action_at || item.action_time || item.created_at || index" class="remaining-history-item">
              <div class="remaining-history-main">
                <el-tag size="small" :type="getRemainingActionTagType(item.action_type)">{{ getRemainingActionLabel(item.action_type) }}</el-tag>
                <span>数量：{{ item.qty ?? item.quantity ?? 0 }}</span>
                <span>操作人：{{ item.operator_name || item.operator || '-' }}</span>
                <span>时间：{{ formatRemainingActionTime(item.action_at || item.action_time || item.created_at || item.createdAt) }}</span>
              </div>
              <div class="remaining-history-remark">备注：{{ getRemainingActionRemark(item) }}</div>
            </div>
          </div>
          <el-empty v-else description="暂无结余处理记录" :image-size="60" />
        </div>
      </div>

      <div class="report-form-area">
        <div class="section-title">生产登记</div>
        <div class="form-tip">先填写“实际生产数量”。系统默认按无异常全数合格处理；只有有不良、损耗或异常时，才需要填写下方异常明细。</div>
        <el-form :model="reportForm" :rules="rules" ref="reportFormRef" label-width="120px" class="report-form">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="加工数量" prop="reportQty">
                <el-input-number v-model="reportForm.reportQty" :min="0" :max="maxReportQty" :disabled="!dispatchInfo" style="width: 100%" @change="handleReportQtyChange" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="合格数量">
                <el-input :model-value="reportForm.qualifiedQty" readonly disabled style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="废品数量">
                <el-input v-model="reportForm.defectiveQty" readonly disabled style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>

          <div class="next-step-tip mb-20">
            合格数量进入下一道工序可派工；废品在下方异常明细登记；前道半成品结余会累计到同工序下一张派工单。
          </div>

          <el-row :gutter="20">
            <el-col :span="24">
              <div class="defect-toolbar">
                <div class="defect-toolbar-title">异常明细（没有异常就全部保持 0）</div>
                <el-switch
                  v-model="hasException"
                  active-text="本次有异常"
                  inactive-text="本次无异常"
                  :disabled="!dispatchInfo"
                  @change="handleExceptionSwitch"
                />
              </div>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col v-for="item in defectItems" :key="item.prop" :span="4">
              <el-form-item :label="item.label">
                <el-input-number
                  v-model="reportForm.defectDetails[item.prop]"
                  :min="0"
                  :disabled="!dispatchInfo || !hasException"
                  style="width: 100%"
                  @change="calculateRate"
                />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="异常率(%)">
                <el-input v-model="reportForm.defectRate" readonly disabled style="width: 100%">
                  <template #append>%</template>
                </el-input>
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
                <el-input v-model="reportForm.remark" type="textarea" placeholder="选填，仅在有异常情况时说明" :disabled="!dispatchInfo" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24" class="submit-wrap">
              <el-button type="primary" size="large" @click="submitReport" :loading="submitting" :disabled="!dispatchInfo || isDispatchClosed || availableReportQty <= 0">
                保存生产登记
              </el-button>
              <el-button size="large" @click="resetForm" :disabled="submitting || !dispatchInfo">
                重置
              </el-button>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <div v-if="!dispatchInfo" class="empty-hint">
        <el-empty description="请先扫描、输入或点击上方派工单进行生产登记" />
      </div>
    </el-card>

    <el-dialog v-model="remainingActionVisible" title="结余处理" width="560px" destroy-on-close>
      <el-form :model="remainingActionForm" label-width="90px">
        <el-form-item label="动作类型">
          <el-select v-model="remainingActionForm.action_type" placeholder="请选择动作类型" style="width: 100%">
            <el-option v-for="item in remainingActionOptions" :key="item.value" :label="item.label" :value="item.value" :disabled="isRemainingActionOptionDisabled(item.value)" />
          </el-select>
        </el-form-item>
        <el-form-item label="数量">
          <el-input-number v-model="remainingActionForm.quantity" :min="1" :max="remainQty" :precision="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="操作人">
          <el-select v-model="remainingActionForm.operator_name" placeholder="请选择或输入操作人" filterable allow-create clearable style="width: 100%">
            <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="remainingActionForm.remark" type="textarea" placeholder="选填，填写处理原因或说明" />
        </el-form-item>
      </el-form>
      <el-alert
        :title="remainingActionTip"
        type="warning"
        :closable="false"
        show-icon
        style="margin-bottom: 16px"
      />
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="remainingActionVisible = false" :disabled="remainingActionSubmitting">取消</el-button>
          <el-button type="primary" :loading="remainingActionSubmitting" @click="submitRemainingAction">确认提交</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import type { FormInstance } from 'element-plus'
import { getDispatchOrders, getWorkReportByDispatch, submitWorkReport, submitDispatchRemainingAction } from '@/api/dispatchOrder'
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

type SwitchValue = string | number | boolean

const route = useRoute()
const router = useRouter()
const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
const employeeList = ref<any[]>([])
const dispatchOptions = ref<DispatchOrderOption[]>([])
const dispatchOptionLoading = ref(false)
const hasException = ref(false)
const remainingActionVisible = ref(false)
const remainingActionSubmitting = ref(false)
const remainingActionOptions = [
  { label: '原材料回库', value: 'return_stock' },
  { label: '前道半成品结余', value: 'semi_finished_hold' }
]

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
  qualifiedQty: 0,
  defectiveQty: 0,
  qualifiedRate: '100.00',
  defectRate: '0.00',
  defectiveReasons: '',
  defectDetails: createDefectDetails(),
  operatorName: '',
  remark: ''
})

const remainingActionForm = reactive({
  action_type: 'return_stock',
  quantity: 1,
  operator_name: '',
  remark: ''
})

function getRemainQty(order: any) {
  return Math.max(0, Number(order?.remaining_qty ?? 0))
}

function getUnclosedQty(order: any) {
  return Math.max(0, Number(order?.remaining_unclosed_qty ?? getRemainQty(order)))
}

function getWipQty(order: any) {
  return Math.max(0, Number(order?.wip_qty ?? 0))
}

function getAvailableReportQty(order: any) {
  return Math.max(0, Number(order?.available_report_qty ?? getRemainQty(order)))
}

const remainQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  return getRemainQty(dispatchInfo.value.dispatch_order)
})

const unclosedQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  return getUnclosedQty(dispatchInfo.value.dispatch_order)
})

const wipQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  return getWipQty(dispatchInfo.value.dispatch_order)
})

const availableReportQty = computed(() => {
  if (!dispatchInfo.value?.dispatch_order) return 0
  return getAvailableReportQty(dispatchInfo.value.dispatch_order)
})

const isDispatchClosed = computed(() => Boolean(dispatchInfo.value?.dispatch_order?.is_closed))

const hasPreviousProcess = computed(() => Boolean(dispatchInfo.value?.dispatch_order?.has_previous_process))

const hasNextProcess = computed(() => Boolean(dispatchInfo.value?.dispatch_order?.has_next_process))

const remainingActionDisabled = computed(() => remainQty.value <= 0 || isDispatchClosed.value)

const remainingActions = computed(() => {
  const list = dispatchInfo.value?.remaining_actions
  return Array.isArray(list) ? list : []
})

const remainingActionTip = computed(() => {
  if (remainingActionForm.action_type === 'semi_finished_hold') {
    return '前道半成品结余表示这批料还没有完成当前工序，会累计回同一道工序的下一张派工单，不进入下一道工序。'
  }
  return '原材料回库用于首道工序未进入加工的剩余材料；后续工序的剩余前道半成品请选前道半成品结余。'
})

const maxReportQty = computed(() => Math.max(0, availableReportQty.value))

const rules = {
  reportQty: [
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (value !== undefined && Number(value) > availableReportQty.value) {
          callback(new Error(`本次加工数量不能超过当前可登记数量(${availableReportQty.value})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

const loadDispatchOptions = async (keyword: string) => {
  dispatchOptionLoading.value = true
  try {
    const res = await getDispatchOrders({
      page: 1,
      page_size: 50,
      dispatch_no: keyword,
      report_status: ''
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
  remainingActionForm.operator_name = data.dispatch_order.operator_name || ''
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

async function refreshCurrentDispatchInfo() {
  const currentDispatchNo = dispatchInfo.value?.dispatch_order?.dispatch_no
  if (!currentDispatchNo) return
  await loadDispatchOptions('')
  const latestData = await fetchDispatchInfo(currentDispatchNo)
  if (latestData) {
    await setDispatchInfo(latestData)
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
    if (getAvailableReportQty(data.dispatch_order) > 0) {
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
  const defaultQty = getAvailableReportQty(order)
  reportForm.reportQty = defaultQty
  reportForm.qualifiedQty = defaultQty
  reportForm.defectiveQty = 0
  reportForm.qualifiedRate = defaultQty > 0 ? '100.00' : '0.00'
  reportForm.defectRate = '0.00'
  reportForm.defectiveReasons = ''
  resetDefectDetails()
  reportForm.operatorName = order?.operator_name || ''
  reportForm.remark = ''
  hasException.value = false
}

function resetRemainingActionForm() {
  remainingActionForm.action_type = hasPreviousProcess.value ? 'semi_finished_hold' : 'return_stock'
  remainingActionForm.quantity = remainQty.value > 0 ? remainQty.value : 1
  remainingActionForm.operator_name = dispatchInfo.value?.dispatch_order?.operator_name || ''
  remainingActionForm.remark = ''
}

function openRemainingActionDialog() {
  if (!dispatchInfo.value?.dispatch_order) {
    ElMessage.warning('请先查询派工单')
    return
  }
  if (remainingActionDisabled.value) {
    ElMessage.warning('当前无可处理结余或派工单已闭环')
    return
  }
  resetRemainingActionForm()
  remainingActionVisible.value = true
}

function isRemainingActionOptionDisabled(actionType: string) {
  if (actionType === 'semi_finished_hold') return !hasPreviousProcess.value
  if (actionType === 'return_stock') return hasPreviousProcess.value
  return false
}

function getRemainingActionLabel(actionType?: string) {
  const current = remainingActionOptions.find(item => item.value === actionType)
  if (current?.label) return current.label
  if (actionType === 'continue_use') return '继续留用'
  if (actionType === 'scrap') return '转废料'
  return actionType || '-'
}

function getRemainingActionTagType(actionType?: string) {
  if (actionType === 'semi_finished_hold') return 'warning'
  if (actionType === 'continue_use') return 'warning'
  if (actionType === 'scrap') return 'danger'
  if (actionType === 'return_stock') return 'success'
  return 'info'
}

function getRemainingActionRemark(item: Record<string, any>) {
  const remark = item.remark ?? item.notes ?? item.comment ?? item.description
  return remark === '' || remark === null || remark === undefined ? '—' : remark
}

function formatRemainingActionTime(value?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const yyyy = date.getFullYear()
  const mm = String(date.getMonth() + 1).padStart(2, '0')
  const dd = String(date.getDate()).padStart(2, '0')
  const hh = String(date.getHours()).padStart(2, '0')
  const mi = String(date.getMinutes()).padStart(2, '0')
  const ss = String(date.getSeconds()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd} ${hh}:${mi}:${ss}`
}

async function submitRemainingAction() {
  const dispatchOrder = dispatchInfo.value?.dispatch_order
  if (!dispatchOrder) {
    ElMessage.warning('请先查询派工单')
    return
  }

  const quantity = Number(remainingActionForm.quantity || 0)
  if (quantity <= 0) {
    ElMessage.warning('结余处理数量必须大于 0')
    return
  }
  if (!remainingActionForm.operator_name.trim()) {
    ElMessage.warning('请填写操作人')
    return
  }
  if (isRemainingActionOptionDisabled(remainingActionForm.action_type)) {
    ElMessage.warning(remainingActionForm.action_type === 'semi_finished_hold' ? '首道工序剩余是原材料，不能登记为前道半成品结余' : '后续工序剩余是前道半成品，不能回材料库存')
    return
  }

  const actionLabel = getRemainingActionLabel(remainingActionForm.action_type)
  const confirmText = `确认将 ${quantity} 登记为${actionLabel}？系统会记录结余历史；派工单闭环仍按累计生产登记 + 原材料回库判断。`

  try {
    await ElMessageBox.confirm(confirmText, '结余处理确认', {
      confirmButtonText: '确认提交',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch (_) {
    return
  }

  remainingActionSubmitting.value = true
  try {
    await submitDispatchRemainingAction(dispatchOrder.dispatch_id || dispatchOrder.task_id, {
      action_type: remainingActionForm.action_type,
      quantity,
      operator_name: remainingActionForm.operator_name.trim(),
      remark: remainingActionForm.remark
    })
    remainingActionVisible.value = false
    const successText = remainingActionForm.action_type === 'semi_finished_hold'
      ? '已登记前道半成品结余'
      : '已登记原材料回库'
    ElMessage.success(successText)
    await refreshCurrentDispatchInfo()
  } catch (error: any) {
    ElMessage.error(error.message || '结余处理提交失败')
  } finally {
    remainingActionSubmitting.value = false
  }
}

const calculateRate = () => {
  const rQty = Number(reportForm.reportQty ?? availableReportQty.value)
  reportForm.defectiveQty = defectItems.reduce((sum, item) => sum + Number(reportForm.defectDetails[item.prop] || 0), 0)
  const qualifiedQty = Math.max(0, rQty - reportForm.defectiveQty)
  reportForm.qualifiedQty = qualifiedQty
  reportForm.defectiveReasons = defectItems
    .filter(item => Number(reportForm.defectDetails[item.prop] || 0) > 0)
    .map(item => `${item.label}:${reportForm.defectDetails[item.prop]}`)
    .join('，')
  if (rQty <= 0) {
    reportForm.qualifiedRate = '0.00'
    reportForm.defectRate = '0.00'
    return
  }
  reportForm.qualifiedRate = ((qualifiedQty / rQty) * 100).toFixed(2)
  reportForm.defectRate = ((reportForm.defectiveQty / rQty) * 100).toFixed(2)
}

const handleReportQtyChange = () => {
  if (!hasException.value) {
    reportForm.qualifiedQty = Number(reportForm.reportQty || 0)
  }
  calculateRate()
}

const handleExceptionSwitch = (value: SwitchValue) => {
  hasException.value = Boolean(value)
  if (!hasException.value) {
    resetDefectDetails()
  }
  calculateRate()
}

const resetForm = () => {
  if (reportFormRef.value) {
    reportFormRef.value.resetFields()
  }
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.reportQty = undefined
  reportForm.qualifiedQty = 0
  reportForm.defectiveQty = 0
  reportForm.qualifiedRate = '100.00'
  reportForm.defectRate = '0.00'
  reportForm.defectiveReasons = ''
  resetDefectDetails()
  reportForm.operatorName = ''
  reportForm.remark = ''
  hasException.value = false
  remainingActionVisible.value = false
}

const handlePostReportFlow = async (params: {
  productionOrderNo: string
  qualifiedQty: number
}) => {
  const { productionOrderNo, qualifiedQty } = params

  if (qualifiedQty <= 0) {
    return
  }

  try {
    await ElMessageBox.confirm(
      '本次生产登记已完成。下一步请到产品入库页手工确认合格品入库。是否现在前往？',
      '下一步去向',
      {
        confirmButtonText: '去产品入库',
        cancelButtonText: '留在当前页',
        type: 'success'
      }
    )
    router.push({
      name: 'ProductStockIn',
      query: {
        productionOrderNo,
        inboundQty: String(qualifiedQty),
        goodQty: String(qualifiedQty),
        currentInboundQty: '0',
        dispatchNo: String(dispatchInfo.value?.dispatch_order?.dispatch_no || ''),
        remark: '生产登记后待手工确认入库'
      }
    })
  } catch (_) {}
}

const submitReport = async () => {
  if (!reportFormRef.value || !dispatchInfo.value?.dispatch_order) return

  await reportFormRef.value.validate(async valid => {
    if (!valid) return
    submitting.value = true
    try {
      calculateRate()
      const finalReportQty = Number(reportForm.reportQty ?? availableReportQty.value)
      const finalQualifiedQty = Number(reportForm.qualifiedQty)
      const finalDefectiveQty = Number(reportForm.defectiveQty)
      const qualifiedRate = finalReportQty === 0 ? 0 : Number(((finalQualifiedQty / finalReportQty) * 100).toFixed(2))
      const productionOrderNo = String(dispatchInfo.value.dispatch_order.production_order_no || '')
      await submitWorkReport({
        dispatch_id: dispatchInfo.value.dispatch_order.dispatch_id || dispatchInfo.value.dispatch_order.task_id,
        dispatch_no: dispatchInfo.value.dispatch_order.dispatch_no,
        report_qty: finalReportQty,
        qualified_qty: finalQualifiedQty,
        defective_qty: finalDefectiveQty,
        shortage_qty: 0,
        stock_in_qty: 0,
        defective_reasons: reportForm.defectiveReasons,
        defect_details: reportForm.defectDetails,
        operator_name: reportForm.operatorName,
        qualified_rate: qualifiedRate,
        remark: reportForm.remark
      })
      ElMessage.success(hasNextProcess.value ? '生产登记成功，合格数量已进入下道可派工口径' : (hasException.value ? '异常登记成功，未自动入库' : '生产登记成功，未自动入库'))
      await refreshCurrentDispatchInfo()
      if (!hasNextProcess.value) {
        await handlePostReportFlow({
          productionOrderNo,
          qualifiedQty: finalQualifiedQty
        })
      }
    } catch (error: any) {
      ElMessage.error(error.message || '生产登记保存失败')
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
    if (String(route.query.openRemainingAction || '') === '1' && dispatchInfo.value?.dispatch_order) {
      openRemainingActionDialog()
    }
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

.page-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: #86909c;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 15px;
}

.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 15px;
  padding-left: 12px;
  border-left: 4px solid #50799e;
}

.section-header .section-title {
  margin-bottom: 0;
}

.form-tip {
  margin-bottom: 18px;
  padding: 10px 12px;
  background: #f4f8fb;
  border: 1px solid #d9ecff;
  border-radius: 8px;
  color: #606266;
  font-size: 13px;
}

.next-step-tip {
  margin-bottom: 18px;
  padding: 10px 12px;
  background: #fff7e6;
  border: 1px solid #f7d9a7;
  border-radius: 8px;
  color: #8c5a11;
  font-size: 13px;
}

.defect-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 4px;
  padding: 8px 12px;
  background: #fafafa;
  border: 1px solid #ebeef5;
  border-radius: 8px;
}

.defect-toolbar-title {
  font-size: 14px;
  color: #303133;
}

.info-card,
.report-form-area {
  padding: 18px 20px;
  border: 1px solid #ebeef5;
  border-radius: 10px;
  background: #fff;
}

.remaining-history {
  margin-top: 18px;
  padding: 14px 16px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  background: #fafafa;
}

.remaining-history-title {
  margin-bottom: 12px;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.remaining-history-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.remaining-history-item {
  padding: 12px;
  border-radius: 8px;
  background: #fff;
  border: 1px solid #ebeef5;
}

.remaining-history-main {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  color: #303133;
  font-size: 13px;
}

.remaining-history-remark {
  margin-top: 8px;
  color: #606266;
  font-size: 13px;
  line-height: 1.6;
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
