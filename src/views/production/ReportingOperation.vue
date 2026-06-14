<template>
  <div class="reporting-operation-container">
    <el-card shadow="never" class="page-card">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产登记</div>
          <div class="page-subtitle">这里登记本次当前工序实际完成数量；未加工完的结余直接登记到半成品表，记录数量、规格、工序和存放位置。</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadDispatchOptions('')">刷新</el-button>
          <el-button link type="primary" @click="resetForm">重置</el-button>
        </div>
      </div>

      <div class="search-area mb-20">
        <div class="search-form">
          <div class="search-field search-field-dispatch">
            <span class="search-label">派工单号</span>
            <el-select
              v-model="searchDispatchNo"
              placeholder="请选择或搜索派工单号"
              class="search-input search-input-dispatch"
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
          </div>
          <el-button type="primary" class="search-btn" @click="handleSearch">查询</el-button>
        </div>
      </div>

      <div class="panel-card info-card mb-20">
        <div class="section-header panel-header">
          <div>
            <div class="section-title">查询结果（派工进度）</div>
            <div class="section-subtitle">先看这张派工单做了多少、还剩多少，再处理结余去向。</div>
          </div>
          <el-button type="warning" plain class="action-btn" :disabled="remainingActionDisabled || !dispatchInfo" @click="openRemainingActionDialog">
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
            <span class="number-danger">{{ remainQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="剩余未闭环">
            <span class="number-warning">{{ unclosedQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="当前可登记数量">
            <span class="number-success">{{ availableReportQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="已登记结余">{{ wipQty }}</el-descriptions-item>
          <el-descriptions-item label="操作员">{{ dispatchInfo?.dispatch_order?.operator_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="回仓库数量">{{ dispatchInfo?.dispatch_order?.returned_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="结余状态提示">
            <span v-if="remainingActionDisabled" class="text-muted">当前无可处理结余。</span>
            <span v-else class="number-warning">剩余数量直接登记到半成品表，记录这批料是什么、在哪道工序、放在哪里。</span>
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

      <div v-if="dispatchInfo" class="panel-card wip-record-card mb-20">
        <div class="section-header panel-header">
          <div>
            <div class="section-title">本派工结余半成品记录</div>
            <div class="section-subtitle">只看当前派工单结余进半成品表的记录，方便管理员当场确认这批料的去向。</div>
          </div>
          <el-button text type="primary" @click="openWipDetail">打开半成品明细</el-button>
        </div>
        <el-table v-loading="wipLoading" :data="dispatchWipList" border stripe empty-text="当前派工暂无半成品结余记录">
          <el-table-column prop="product_name" label="产品名称" min-width="120" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="width_spec" label="宽度" width="90" />
          <el-table-column prop="thickness_spec" label="厚度" width="90" />
          <el-table-column prop="current_process" label="当前工序" min-width="120" />
          <el-table-column prop="storage_state" label="状态" min-width="120">
            <template #default="{ row }">
              <el-tag type="warning">{{ row.storage_state || '结余待处理' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="workshop_location" label="工序库位" min-width="150" />
          <el-table-column prop="location_detail" label="位置明细" min-width="140" />
          <el-table-column prop="quantity" label="数量" width="100" />
          <el-table-column prop="operator_name" label="操作人" min-width="100" />
        </el-table>
      </div>

      <div class="panel-card report-form-area">
        <div class="section-title">生产登记</div>
        <div class="form-tip">这里只登记本次实际完成数量，不再区分异常明细、不良分类、合格率这些复杂内容。</div>
        <el-form ref="reportFormRef" :model="reportForm" :rules="rules" label-width="120px" class="report-form">
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="实际完成数量" prop="reportQty" class="compact-form-item">
                <el-input-number v-model="reportForm.reportQty" :min="0" :max="maxReportQty" :disabled="!dispatchInfo" class="compact-number-input" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="操作人" prop="operatorName" class="compact-form-item">
                <el-select v-model="reportForm.operatorName" placeholder="请选择或输入操作人" filterable allow-create clearable :disabled="!dispatchInfo" class="compact-select-input">
                  <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row>
            <el-col :span="24">
              <el-form-item label="备注">
                <el-input v-model="reportForm.remark" type="textarea" placeholder="选填，记录本次生产登记说明" :disabled="!dispatchInfo" />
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

    <el-dialog v-model="remainingActionVisible" title="结余处理" width="720px" destroy-on-close>
      <el-alert
        :title="remainingActionTip"
        type="warning"
        :closable="false"
        show-icon
        style="margin-bottom: 16px"
      />
      <el-form :model="remainingActionForm" label-width="110px">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="动作类型">
              <el-select v-model="remainingActionForm.action_type" placeholder="请选择动作类型" style="width: 100%">
                <el-option v-for="item in remainingActionOptions" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="数量">
              <el-input-number v-model="remainingActionForm.quantity" :min="1" :max="remainQty" :precision="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工序库位">
              <el-input v-model="remainingActionForm.workshop_location" placeholder="如 研磨片后暂存区 / 切割片线边暂存区" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="位置明细">
              <el-input v-model="remainingActionForm.location_detail" placeholder="如 2号架 / A区 / 机台旁" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="规格补充">
              <el-input v-model="remainingActionForm.specification" placeholder="如 85*0.25" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="宽度">
              <el-input v-model="remainingActionForm.width_spec" placeholder="如 85" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="厚度">
              <el-input v-model="remainingActionForm.thickness_spec" placeholder="如 0.25" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="操作人">
              <el-select v-model="remainingActionForm.operator_name" placeholder="请选择或输入操作人" filterable allow-create clearable style="width: 100%">
                <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注">
              <el-input v-model="remainingActionForm.remark" type="textarea" placeholder="填写这批结余半成品的去向说明" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { getDispatchOrders, getWorkReportByDispatch, submitDispatchRemainingAction, submitWorkReport } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
import { wipOverview } from '@/api/wip'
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
  production_order_no?: string
}

type WipRecordItem = {
  product_name?: string
  specification?: string
  width_spec?: string
  thickness_spec?: string
  current_process?: string
  storage_state?: string
  workshop_location?: string
  location_detail?: string
  quantity?: number
  operator_name?: string
  source_type?: string
}

const route = useRoute()
const router = useRouter()
const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
const employeeList = ref<any[]>([])
const dispatchOptions = ref<DispatchOrderOption[]>([])
const dispatchOptionLoading = ref(false)
const remainingActionVisible = ref(false)
const remainingActionSubmitting = ref(false)
const wipLoading = ref(false)
const dispatchWipList = ref<WipRecordItem[]>([])

const remainingActionOptions = [
  { label: '半成品结余', value: 'wip_hold' },
  { label: '原材料回库', value: 'return_stock' }
]

const reportForm = reactive({
  reportQty: undefined as number | undefined,
  operatorName: '',
  remark: ''
})

const remainingActionForm = reactive({
  action_type: 'wip_hold',
  quantity: 1,
  operator_name: '',
  workshop_location: '',
  location_detail: '',
  specification: '',
  width_spec: '',
  thickness_spec: '',
  remark: ''
})

const rules = {
  reportQty: [{ required: true, message: '请输入实际完成数量', trigger: 'blur' }],
  operatorName: [{ required: true, message: '请选择操作人', trigger: 'change' }]
}

const remainQty = computed(() => Math.max(0, Number(dispatchInfo.value?.dispatch_order?.remaining_qty ?? 0)))
const unclosedQty = computed(() => Math.max(0, Number(dispatchInfo.value?.dispatch_order?.remaining_unclosed_qty ?? remainQty.value)))
const wipQty = computed(() => Math.max(0, Number(dispatchInfo.value?.dispatch_order?.wip_qty ?? 0)))
const availableReportQty = computed(() => Math.max(0, Number(dispatchInfo.value?.dispatch_order?.available_report_qty ?? remainQty.value)))
const isDispatchClosed = computed(() => Boolean(dispatchInfo.value?.dispatch_order?.is_closed))
const remainingActionDisabled = computed(() => remainQty.value <= 0 || isDispatchClosed.value)
const remainingActions = computed(() => Array.isArray(dispatchInfo.value?.remaining_actions) ? dispatchInfo.value.remaining_actions : [])
const maxReportQty = computed(() => Math.max(0, availableReportQty.value))

const remainingActionTip = computed(() => {
  if (remainingActionForm.action_type === 'return_stock') {
    return '原材料回库只在确实需要退回仓库时使用。'
  }
  return '把结余数量直接记到半成品表，记录规格、工序、状态和存放位置，后面就能查到这批料的去向。'
})

function initReportForm(order: any) {
  const defaultQty = Math.max(0, Number(order?.available_report_qty ?? order?.remaining_qty ?? 0))
  reportForm.reportQty = defaultQty
  reportForm.operatorName = order?.operator_name || ''
  reportForm.remark = ''
}

async function loadEmployeeOptions() {
  try {
    const res = await getEmployeeList({ page: 1, page_size: 200 })
    const list = Array.isArray(res?.data) ? res.data : Array.isArray(res) ? res : []
    employeeList.value = normalizeAssignedEmployees(list)
  } catch {
    employeeList.value = []
  }
}

async function loadDispatchOptions(keyword: string) {
  dispatchOptionLoading.value = true
  try {
    const res = await getDispatchOrders({ page: 1, page_size: 50, dispatch_no: keyword || undefined })
    dispatchOptions.value = Array.isArray(res?.data) ? res.data : []
  } finally {
    dispatchOptionLoading.value = false
  }
}

function buildDispatchWipList(list: WipRecordItem[]) {
  return list.filter(item => item.source_type === 'dispatch_remaining' || item.storage_state === '结余待处理')
}

async function fetchDispatchWipList(dispatchNo?: string) {
  const currentDispatchNo = dispatchNo || searchDispatchNo.value
  if (!currentDispatchNo) {
    dispatchWipList.value = []
    return
  }
  wipLoading.value = true
  try {
    const res = await wipOverview({ dispatchNo: currentDispatchNo })
    const list = Array.isArray(res?.data) ? res.data : Array.isArray(res) ? res : []
    dispatchWipList.value = buildDispatchWipList(list)
  } catch {
    dispatchWipList.value = []
  } finally {
    wipLoading.value = false
  }
}

async function refreshCurrentDispatchInfo() {
  const dispatchNo = searchDispatchNo.value || dispatchInfo.value?.dispatch_order?.dispatch_no
  if (!dispatchNo) {
    dispatchInfo.value = null
    dispatchWipList.value = []
    return
  }
  const res = await getWorkReportByDispatch(dispatchNo)
  const data = res?.data || res
  if (!data?.dispatch_order) {
    dispatchInfo.value = null
    dispatchWipList.value = []
    return
  }
  dispatchInfo.value = data
  searchDispatchNo.value = data.dispatch_order.dispatch_no
  initReportForm(data.dispatch_order)
  remainingActionForm.operator_name = data.dispatch_order.operator_name || ''
  await fetchDispatchWipList(data.dispatch_order.dispatch_no)
}

async function handleSearch() {
  if (!searchDispatchNo.value) {
    dispatchInfo.value = null
    dispatchWipList.value = []
    return
  }
  try {
    await refreshCurrentDispatchInfo()
  } catch (error: any) {
    ElMessage.error(error.message || '查询派工单失败')
  }
}

function resetRemainingActionForm() {
  remainingActionForm.action_type = 'wip_hold'
  remainingActionForm.quantity = remainQty.value > 0 ? remainQty.value : 1
  remainingActionForm.operator_name = dispatchInfo.value?.dispatch_order?.operator_name || ''
  remainingActionForm.workshop_location = ''
  remainingActionForm.location_detail = ''
  remainingActionForm.specification = dispatchInfo.value?.dispatch_order?.product_spec || ''
  remainingActionForm.width_spec = ''
  remainingActionForm.thickness_spec = ''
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

function openWipDetail() {
  const dispatchNo = dispatchInfo.value?.dispatch_order?.dispatch_no
  router.push({ name: 'WipDetailByOrder', query: dispatchNo ? { dispatchNo } : {} })
}

function getRemainingActionLabel(actionType?: string) {
  return remainingActionOptions.find(item => item.value === actionType)?.label || actionType || '-'
}

function getRemainingActionTagType(actionType?: string) {
  if (actionType === 'wip_hold') return 'warning'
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
  if (remainingActionForm.action_type === 'wip_hold' && !remainingActionForm.workshop_location.trim()) {
    ElMessage.warning('请填写工序库位，便于后面查到这批半成品放在哪里')
    return
  }

  const actionLabel = getRemainingActionLabel(remainingActionForm.action_type)
  try {
    await ElMessageBox.confirm(`确认将 ${quantity} 登记为${actionLabel}？系统会记录到订单结余和半成品表。`, '结余处理确认', {
      confirmButtonText: '确认提交',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }

  remainingActionSubmitting.value = true
  try {
    await submitDispatchRemainingAction(dispatchOrder.dispatch_id || dispatchOrder.task_id, {
      action_type: remainingActionForm.action_type,
      quantity,
      operator_name: remainingActionForm.operator_name.trim(),
      workshop_location: remainingActionForm.workshop_location.trim(),
      location_detail: remainingActionForm.location_detail.trim(),
      specification: remainingActionForm.specification.trim(),
      width_spec: remainingActionForm.width_spec.trim(),
      thickness_spec: remainingActionForm.thickness_spec.trim(),
      remark: remainingActionForm.remark
    })
    remainingActionVisible.value = false
    ElMessage.success(remainingActionForm.action_type === 'return_stock' ? '已登记原材料回库' : '已登记半成品结余')
    await refreshCurrentDispatchInfo()
  } catch (error: any) {
    ElMessage.error(error.message || '结余处理提交失败')
  } finally {
    remainingActionSubmitting.value = false
  }
}

function resetForm() {
  reportFormRef.value?.clearValidate()
  if (dispatchInfo.value?.dispatch_order) {
    initReportForm(dispatchInfo.value.dispatch_order)
  }
}

async function submitReport() {
  if (!dispatchInfo.value?.dispatch_order) {
    ElMessage.warning('请先查询派工单')
    return
  }
  if (!reportFormRef.value) return
  try {
    await reportFormRef.value.validate()
  } catch {
    return
  }

  const dispatchOrder = dispatchInfo.value.dispatch_order
  const reportQty = Number(reportForm.reportQty || 0)

  if (reportQty <= 0) {
    ElMessage.warning('实际完成数量必须大于 0')
    return
  }

  submitting.value = true
  try {
    await submitWorkReport({
      dispatch_no: dispatchOrder.dispatch_no,
      report_qty: reportQty,
      qualified_qty: reportQty,
      defective_qty: 0,
      defective_reasons: '',
      operator_name: reportForm.operatorName,
      remark: reportForm.remark,
      defect_details: {}
    })
    ElMessage.success('生产登记已保存')
    await refreshCurrentDispatchInfo()
  } catch (error: any) {
    ElMessage.error(error.message || '生产登记提交失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadEmployeeOptions(), loadDispatchOptions('')])
  const dispatchNo = typeof route.query.dispatchNo === 'string' ? route.query.dispatchNo : ''
  if (dispatchNo) {
    searchDispatchNo.value = dispatchNo
    await handleSearch()
  }
})
</script>

<style scoped>
.reporting-operation-container {
  padding: 20px;
  background: #f5f7fa;
}

.page-card {
  border: none;
  border-radius: 16px;
}

.panel-card {
  padding: 20px;
  border: 1px solid #ebeef5;
  border-radius: 14px;
  background: #ffffff;
}

.page-header,
.section-header,
.search-form,
.remaining-history-main,
.submit-wrap,
.header-right {
  display: flex;
  align-items: center;
}

.page-header,
.section-header {
  justify-content: space-between;
}

.page-header {
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid #f0f2f5;
  gap: 16px;
}

.page-title-wrap {
  min-width: 0;
}

.header-right,
.submit-wrap {
  gap: 12px;
}

.page-title {
  font-size: 24px;
  line-height: 32px;
  font-weight: 700;
  color: #303133;
}

.page-subtitle,
.form-tip,
.section-subtitle {
  color: #606266;
  margin-top: 6px;
  line-height: 1.7;
}

.section-title,
.remaining-history-title {
  font-size: 16px;
  line-height: 24px;
  font-weight: 600;
  color: #303133;
}

.panel-header {
  margin-bottom: 16px;
  gap: 16px;
}

.mb-20 {
  margin-bottom: 20px;
}

.search-area {
  margin-bottom: 20px;
}

.search-form {
  gap: 12px;
  align-items: flex-end;
  flex-wrap: wrap;
}

.search-field {
  flex: 1;
  min-width: 320px;
}

.search-field-dispatch {
  flex: 0 1 520px;
}

.search-label {
  display: block;
  margin-bottom: 8px;
  font-size: 13px;
  line-height: 20px;
  color: #606266;
}

.search-input {
  width: 100%;
}

.search-input-dispatch {
  max-width: 520px;
}

.search-btn,
.action-btn {
  min-width: 96px;
}

.remaining-history {
  margin-top: 20px;
  padding-top: 18px;
  border-top: 1px solid #f0f2f5;
}

.remaining-history-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}

.remaining-history-item {
  padding: 14px 16px;
  border: 1px solid #ebeef5;
  border-radius: 12px;
  background: linear-gradient(180deg, #ffffff 0%, #fafafa 100%);
}

.remaining-history-main {
  gap: 12px;
  flex-wrap: wrap;
  color: #303133;
}

.remaining-history-remark {
  margin-top: 8px;
  color: #606266;
  line-height: 1.6;
}

.wip-record-card,
.report-form-area {
  margin-top: 0;
}

.report-form :deep(.el-form-item) {
  margin-bottom: 20px;
}

.report-form :deep(.el-form-item__label) {
  color: #606266;
  font-weight: 500;
}

.compact-form-item :deep(.el-form-item__content) {
  justify-content: flex-start;
}

.compact-number-input {
  width: 220px;
}

.compact-select-input {
  width: 260px;
  max-width: 100%;
}

.report-form :deep(.el-textarea__inner),
.report-form :deep(.el-input__wrapper),
.report-form :deep(.el-select__wrapper),
.report-form :deep(.el-input-number) {
  border-radius: 10px;
}

.number-danger {
  color: #f56c6c;
  font-weight: 700;
}

.number-warning {
  color: #e6a23c;
  font-weight: 700;
}

.number-success {
  color: #67c23a;
  font-weight: 700;
}

.text-muted {
  color: #909399;
}

.empty-hint {
  margin-top: 24px;
  padding: 20px 0 8px;
}

@media (max-width: 992px) {
  .reporting-operation-container {
    padding: 12px;
  }

  .page-header,
  .section-header,
  .search-form,
  .submit-wrap {
    flex-direction: column;
    align-items: stretch;
  }

  .header-right {
    justify-content: flex-start;
  }

  .search-field,
  .search-field-dispatch {
    min-width: 100%;
    flex-basis: 100%;
  }

  .search-input-dispatch,
  .compact-number-input,
  .compact-select-input {
    width: 100%;
    max-width: 100%;
  }

  .search-btn,
  .action-btn {
    width: 100%;
  }

  .panel-card {
    padding: 16px;
  }
}
</style>