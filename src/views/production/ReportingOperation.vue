<template>
  <div class="reporting-operation-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产报工</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadDispatchOrders">刷新</el-button>
          <el-button link type="primary" @click="resetForm">重置</el-button>
        </div>
      </div>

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

      <div v-if="!dispatchInfo" class="empty-hint">
        <el-empty description="请先扫描、输入或点击上方派工单进行报工" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { FullScreen } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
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

const searchDispatchNo = ref('')
const dispatchInfo = ref<any>(null)
const dispatchOrderOptions = ref<DispatchOrderOption[]>([])
const submitting = ref(false)
const reportFormRef = ref<FormInstance>()
const router = useRouter()

const reportForm = reactive({
  reportQty: 0,
  qualifiedQty: 0,
  defectiveQty: 0,
  qualifiedRate: '100.00',
  defectiveReasons: [] as string[],
  remark: ''
})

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

const rules = {
  reportQty: [
    { required: true, message: '请输入完工数量', trigger: 'blur' },
    {
      validator: (_rule: any, value: any, callback: any) => {
        if (Number(value || 0) > availableReportQty.value) {
          callback(new Error(`完工数量不能超过剩余可报工数量(${availableReportQty.value})`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  qualifiedQty: [{ required: true, message: '请输入合格数量', trigger: 'blur' }]
}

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
    ElMessage.warning('请输入派工单号')
    return
  }

  try {
    const res = await getWorkReportByDispatch(dispatchNo)
    if (res.code === 200 && res.data?.dispatch_order) {
      dispatchInfo.value = res.data
      initReportForm(res.data.dispatch_order)
      return
    }
    dispatchInfo.value = null
    ElMessage.error('未查询到对应的派工单信息')
  } catch (error: any) {
    dispatchInfo.value = null
    ElMessage.error(error.message || '查询异常')
  }
}

async function selectDispatch(item: DispatchOrderOption) {
  searchDispatchNo.value = item.dispatch_no
  await handleSearch()
}

function handleReportQtyChange() {
  if (reportForm.qualifiedQty > reportForm.reportQty) {
    reportForm.qualifiedQty = reportForm.reportQty
  }
  calculateRate()
}

function handleQualifiedQtyChange() {
  calculateRate()
}

function calculateRate() {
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

function resetForm() {
  searchDispatchNo.value = ''
  dispatchInfo.value = null
  reportForm.defectiveReasons = []
  reportForm.remark = ''
  if (reportFormRef.value) {
    reportFormRef.value.resetFields()
  } else {
    reportForm.reportQty = 0
    reportForm.qualifiedQty = 0
    reportForm.defectiveQty = 0
    reportForm.qualifiedRate = '100.00'
  }
}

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
      }

      await handleSearch()
    } catch (error: any) {
      ElMessage.error(error.message || '报工异常')
    } finally {
      submitting.value = false
    }
  })
}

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

.empty-hint {
  margin-top: 60px;
}

@media (max-width: 960px) {
  .top-tools {
    grid-template-columns: 1fr;
  }
}
</style>
