<template>
  <div class="reporting-page">
    <div class="page-header">
      <div>
        <div class="page-title">生产登记</div>
        <div class="page-subtitle">按派工单闭环登记合格产出、废料、原材料回库和半成品留车间。</div>
      </div>
      <div class="header-actions">
        <el-button @click="refreshCurrentDispatchInfo" :disabled="!dispatchInfo">刷新</el-button>
        <el-button @click="resetForm">重置</el-button>
      </div>
    </div>

    <el-card class="page-card" shadow="never">
      <div class="search-row">
        <el-select
          v-model="searchDispatchNo"
          filterable
          remote
          clearable
          reserve-keyword
          :remote-method="loadDispatchOptions"
          :loading="dispatchOptionLoading"
          placeholder="请选择或输入派工单号"
          class="dispatch-select"
          @change="handleSearch"
        >
          <el-option
            v-for="item in dispatchOptions"
            :key="item.dispatch_no"
            :label="`${item.dispatch_no} / ${item.production_order_no || '-'} / ${item.process_name}`"
            :value="item.dispatch_no"
          />
        </el-select>
        <el-button type="primary" @click="handleSearch">查询</el-button>
      </div>

      <template v-if="dispatchInfo">
        <div class="section-title">派工单闭环</div>
        <el-descriptions :column="4" border class="status-grid">
          <el-descriptions-item label="派工单号">{{ order.dispatch_no }}</el-descriptions-item>
          <el-descriptions-item label="生产单号">{{ order.production_order_no || '-' }}</el-descriptions-item>
          <el-descriptions-item label="工序">{{ order.process_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="操作员">{{ order.operator_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="派工数量">{{ planQty }}</el-descriptions-item>
          <el-descriptions-item label="已登记合格">{{ order.qualified_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="已报废">{{ order.scrapped_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="已回库">{{ order.returned_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="已进在制品池">{{ order.wip_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="半成品留车间">{{ order.wip_hold_qty || 0 }}</el-descriptions-item>
          <el-descriptions-item label="剩余未闭环">
            <span :class="remainingUnclosedQty === 0 ? 'ok-text' : 'warn-text'">{{ remainingUnclosedQty }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="isClosed ? 'success' : 'warning'">{{ isClosed ? '已闭环' : '待闭环' }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>

        <div class="history-box">
          <div class="history-title">最近闭环记录</div>
          <div v-if="remainingActions.length" class="history-list">
            <div v-for="(item, index) in remainingActions" :key="item.action_id || index" class="history-item">
              <el-tag :type="getActionTagType(item.action_type)" size="small">{{ getActionLabel(item.action_type) }}</el-tag>
              <span>数量：{{ item.quantity }}</span>
              <span>操作人：{{ item.operator_name || '-' }}</span>
              <span>时间：{{ formatTime(item.action_at) }}</span>
              <span class="history-remark">备注：{{ item.remark || '-' }}</span>
            </div>
          </div>
          <el-empty v-else description="暂无闭环记录" :image-size="64" />
        </div>

        <el-form :model="settlementForm" label-width="130px" class="settlement-form">
          <div class="section-title">原材料结余</div>
          <el-alert
            :title="rawMaterialTip"
            type="info"
            :closable="false"
            show-icon
            class="form-alert"
          />
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="原材料回库">
                <el-input-number
                  v-model="settlementForm.rawReturnQty"
                  :min="0"
                  :max="planQty"
                  :disabled="formDisabled || hasPreviousProcess"
                  style="width: 100%"
                  @change="syncClosure"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="废料数量">
                <el-input-number
                  v-model="settlementForm.scrapQty"
                  :min="0"
                  :max="planQty"
                  :disabled="formDisabled"
                  style="width: 100%"
                  @change="syncClosure"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="剩余未闭环">
                <el-input :model-value="draftRemainingQty" readonly>
                  <template #append>片</template>
                </el-input>
              </el-form-item>
            </el-col>
          </el-row>

          <div class="section-title">生产登记</div>
          <el-alert
            :title="productionTip"
            type="warning"
            :closable="false"
            show-icon
            class="form-alert"
          />
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="合格产出">
                <el-input-number
                  v-model="settlementForm.qualifiedQty"
                  :min="0"
                  :max="planQty"
                  :disabled="formDisabled"
                  style="width: 100%"
                  @change="syncClosure"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="半成品留车间">
                <el-input-number
                  v-model="settlementForm.wipHoldQty"
                  :min="0"
                  :max="planQty"
                  :disabled="formDisabled || !hasPreviousProcess"
                  style="width: 100%"
                  @change="syncClosure"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="闭环合计">
                <el-input :model-value="closedDraftQty" readonly>
                  <template #append>/ {{ planQty }}</template>
                </el-input>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6" v-for="item in defectItems" :key="item.prop">
              <el-form-item :label="item.label">
                <el-input-number
                  v-model="settlementForm.defectDetails[item.prop]"
                  :min="0"
                  :disabled="formDisabled"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="操作人">
                <el-select
                  v-model="settlementForm.operatorName"
                  placeholder="请选择或输入操作人"
                  filterable
                  allow-create
                  clearable
                  :disabled="formDisabled"
                  style="width: 100%"
                >
                  <el-option v-for="emp in employeeList" :key="emp.id" :label="emp.name" :value="emp.name" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="16">
              <el-form-item label="备注">
                <el-input
                  v-model="settlementForm.remark"
                  type="textarea"
                  placeholder="填写废料原因、回库说明或半成品去处"
                  :disabled="formDisabled"
                />
              </el-form-item>
            </el-col>
          </el-row>

          <div class="submit-row">
            <el-alert
              v-if="draftRemainingQty !== 0"
              title="合格产出 + 废料 + 原材料回库 + 半成品留车间 必须等于派工数量，派工单才能闭环。"
              type="error"
              :closable="false"
              show-icon
            />
            <el-button type="primary" size="large" :loading="submitting" :disabled="formDisabled" @click="submitSettlement">
              保存并闭环派工单
            </el-button>
          </div>
        </el-form>
      </template>

      <el-empty v-else description="请先查询派工单" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { getDispatchOrders, getWorkReportByDispatch, submitDispatchSettlement } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
import { normalizeAssignedEmployees } from '@/utils/employee'

type DispatchOrderOption = {
  dispatch_no: string
  production_order_no?: string
  process_name?: string
}

const defectItems = [
  { label: '裂纹', prop: 'crack_qty' },
  { label: '划伤', prop: 'scratch_qty' },
  { label: '缺角', prop: 'missing_corner_qty' },
  { label: '脏污', prop: 'dirty_qty' },
  { label: '其他', prop: 'other_defect_qty' }
] as const

type DefectKey = typeof defectItems[number]['prop']

const route = useRoute()
const router = useRouter()
const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const dispatchOptions = ref<DispatchOrderOption[]>([])
const dispatchOptionLoading = ref(false)
const employeeList = ref<any[]>([])
const submitting = ref(false)

const createDefectDetails = (): Record<DefectKey, number> => ({
  crack_qty: 0,
  scratch_qty: 0,
  missing_corner_qty: 0,
  dirty_qty: 0,
  other_defect_qty: 0
})

const settlementForm = reactive({
  qualifiedQty: 0,
  scrapQty: 0,
  rawReturnQty: 0,
  wipHoldQty: 0,
  defectDetails: createDefectDetails(),
  operatorName: '',
  remark: ''
})

const order = computed(() => dispatchInfo.value?.dispatch_order || {})
const planQty = computed(() => Number(order.value.plan_qty || 0))
const hasPreviousProcess = computed(() => Boolean(order.value.has_previous_process))
const hasNextProcess = computed(() => Boolean(order.value.has_next_process))
const isClosed = computed(() => Boolean(order.value.is_closed) || Number(order.value.remaining_unclosed_qty || 0) <= 0)
const formDisabled = computed(() => !dispatchInfo.value || isClosed.value || submitting.value)
const remainingActions = computed(() => Array.isArray(dispatchInfo.value?.remaining_actions) ? dispatchInfo.value.remaining_actions : [])
const remainingUnclosedQty = computed(() => Math.max(0, Number(order.value.remaining_unclosed_qty ?? order.value.remaining_qty ?? 0)))

const closedDraftQty = computed(() =>
  Number(settlementForm.qualifiedQty || 0) +
  Number(settlementForm.scrapQty || 0) +
  Number(settlementForm.rawReturnQty || 0) +
  Number(settlementForm.wipHoldQty || 0)
)

const draftRemainingQty = computed(() => planQty.value - closedDraftQty.value)

const rawMaterialTip = computed(() => {
  if (hasPreviousProcess.value) {
    return '当前不是首道工序，输入来源是前道半成品，不能做原材料回库；没加工完的数量请填“半成品留车间”。'
  }
  return '只有没进入本工序加工的原材料才能回材料库存；加工失败的数量请填“废料数量”。'
})

const productionTip = computed(() => {
  if (hasNextProcess.value) {
    return '合格产出会进入车间在制品池，作为下一道工序的可派工数量。'
  }
  return '当前是最后一道工序，合格产出保存后作为产品入库候选，仍需到产品入库页手工确认。'
})

const loadDispatchOptions = async (keyword = '') => {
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
    ElMessage.error(error.message || '获取派工单失败')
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

function fillFormFromOrder(current: any) {
  settlementForm.qualifiedQty = isClosed.value ? Number(current.qualified_qty || 0) : 0
  settlementForm.scrapQty = isClosed.value ? Number(current.scrapped_qty || 0) : 0
  settlementForm.rawReturnQty = isClosed.value ? Number(current.returned_qty || 0) : 0
  settlementForm.wipHoldQty = isClosed.value ? Number(current.wip_hold_qty || 0) : 0
  settlementForm.operatorName = current.operator_name || ''
  settlementForm.remark = ''
  Object.assign(settlementForm.defectDetails, createDefectDetails())
}

async function setDispatchInfo(data: any) {
  dispatchInfo.value = data
  searchDispatchNo.value = data.dispatch_order.dispatch_no
  fillFormFromOrder(data.dispatch_order)
}

const handleSearch = async () => {
  const dispatchNo = searchDispatchNo.value.trim()
  if (!dispatchNo) {
    ElMessage.warning('请输入派工单号')
    return
  }
  const data = await fetchDispatchInfo(dispatchNo)
  if (!data) {
    dispatchInfo.value = null
    ElMessage.error('未查询到派工单')
    return
  }
  await setDispatchInfo(data)
}

async function refreshCurrentDispatchInfo() {
  const dispatchNo = order.value.dispatch_no
  await loadDispatchOptions('')
  if (!dispatchNo) return
  const data = await fetchDispatchInfo(dispatchNo)
  if (data) {
    await setDispatchInfo(data)
  }
}

function syncClosure() {
  if (!hasPreviousProcess.value) {
    settlementForm.wipHoldQty = 0
  } else {
    settlementForm.rawReturnQty = 0
  }
}

function buildDefectiveReasons() {
  const parts = defectItems
    .filter(item => Number(settlementForm.defectDetails[item.prop] || 0) > 0)
    .map(item => `${item.label}:${settlementForm.defectDetails[item.prop]}`)
  if (parts.length) return parts.join('；')
  return settlementForm.scrapQty > 0 ? `废料:${settlementForm.scrapQty}` : ''
}

async function submitSettlement() {
  if (!dispatchInfo.value?.dispatch_order) return
  syncClosure()
  if (!settlementForm.operatorName.trim()) {
    ElMessage.warning('请填写操作人')
    return
  }
  if (draftRemainingQty.value !== 0) {
    ElMessage.error(`数量未闭环，当前差额为 ${draftRemainingQty.value}`)
    return
  }

  try {
    await ElMessageBox.confirm(
      `确认闭环派工单 ${order.value.dispatch_no}？提交后该派工单不能再次登记。`,
      '派工单闭环确认',
      { type: 'warning', confirmButtonText: '确认闭环', cancelButtonText: '取消' }
    )
  } catch (_) {
    return
  }

  submitting.value = true
  try {
    const res = await submitDispatchSettlement(order.value.dispatch_id, {
      qualified_qty: Number(settlementForm.qualifiedQty || 0),
      scrap_qty: Number(settlementForm.scrapQty || 0),
      raw_return_qty: Number(settlementForm.rawReturnQty || 0),
      wip_hold_qty: Number(settlementForm.wipHoldQty || 0),
      defect_details: settlementForm.defectDetails,
      defective_reasons: buildDefectiveReasons(),
      operator_name: settlementForm.operatorName.trim(),
      remark: settlementForm.remark
    })
    if (res.code === 200) {
      ElMessage.success('派工单已闭环')
      await refreshCurrentDispatchInfo()
      if (!hasNextProcess.value && settlementForm.qualifiedQty > 0) {
        await goProductStockIn()
      }
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存闭环失败')
  } finally {
    submitting.value = false
  }
}

async function goProductStockIn() {
  try {
    await ElMessageBox.confirm('当前为最后一道工序，是否前往产品入库页确认合格品入库？', '下一步', {
      type: 'success',
      confirmButtonText: '去产品入库',
      cancelButtonText: '留在当前页'
    })
    router.push({
      name: 'ProductStockIn',
      query: {
        productionOrderNo: String(order.value.production_order_no || ''),
        inboundQty: String(settlementForm.qualifiedQty || 0),
        dispatchNo: String(order.value.dispatch_no || ''),
        remark: '生产登记闭环后待手工确认入库'
      }
    })
  } catch (_) {}
}

function getActionLabel(actionType?: string) {
  const map: Record<string, string> = {
    qualified_output: '合格产出',
    return_stock: '原材料回库',
    scrap: '转废料',
    semi_finished_hold: '半成品留车间',
    continue_use: '旧留线'
  }
  return map[actionType || ''] || actionType || '-'
}

function getActionTagType(actionType?: string) {
  if (actionType === 'scrap') return 'danger'
  if (actionType === 'return_stock') return 'success'
  if (actionType === 'qualified_output') return 'primary'
  return 'warning'
}

function formatTime(value?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}:${String(date.getSeconds()).padStart(2, '0')}`
}

function resetForm() {
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  settlementForm.qualifiedQty = 0
  settlementForm.scrapQty = 0
  settlementForm.rawReturnQty = 0
  settlementForm.wipHoldQty = 0
  settlementForm.operatorName = ''
  settlementForm.remark = ''
  Object.assign(settlementForm.defectDetails, createDefectDetails())
}

onMounted(async () => {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      employeeList.value = normalizeAssignedEmployees(res.data || [])
    }
  } catch (_) {}
  await loadDispatchOptions('')
  const routeDispatchNo = String(route.query.dispatchNo || route.query.dispatchNos || '').split(',')[0]?.trim()
  if (routeDispatchNo) {
    searchDispatchNo.value = routeDispatchNo
    await handleSearch()
  }
})
</script>

<style scoped>
.reporting-page {
  padding: 20px;
  background: #f5f7fb;
  min-height: 100vh;
}

.page-header {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
  margin-bottom: 16px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.page-subtitle {
  margin-top: 6px;
  color: #667085;
  font-size: 14px;
}

.header-actions,
.search-row,
.submit-row {
  display: flex;
  gap: 12px;
  align-items: center;
}

.page-card {
  border-radius: 8px;
}

.dispatch-select {
  width: min(680px, 100%);
}

.section-title {
  border-left: 4px solid #337ecc;
  padding-left: 10px;
  margin: 24px 0 14px;
  font-size: 17px;
  font-weight: 700;
  color: #1f2d3d;
}

.status-grid {
  margin-bottom: 18px;
}

.ok-text {
  color: #2f9e44;
  font-weight: 700;
}

.warn-text {
  color: #d97706;
  font-weight: 700;
}

.history-box {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 14px;
  background: #fff;
}

.history-title {
  font-weight: 700;
  margin-bottom: 10px;
}

.history-list {
  display: grid;
  gap: 8px;
}

.history-item {
  display: flex;
  gap: 14px;
  align-items: center;
  flex-wrap: wrap;
  color: #475467;
}

.history-remark {
  color: #667085;
}

.settlement-form {
  margin-top: 8px;
}

.form-alert {
  margin-bottom: 16px;
}

.submit-row {
  justify-content: flex-end;
  margin-top: 12px;
  flex-wrap: wrap;
}

@media (max-width: 900px) {
  .page-header,
  .search-row,
  .submit-row {
    align-items: stretch;
    flex-direction: column;
  }

  .dispatch-select {
    width: 100%;
  }
}
</style>
